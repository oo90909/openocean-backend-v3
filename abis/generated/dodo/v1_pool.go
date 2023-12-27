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

// DodoV1PoolMetaData contains all meta data concerning the DodoV1Pool contract.
var DodoV1PoolMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"buyer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"receiveBase\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"payQuote\",\"type\":\"uint256\"}],\"name\":\"BuyBaseToken\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"maintainer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"isBaseToken\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"ChargeMaintainerFee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"payer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"isBaseToken\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"ChargePenalty\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"baseTokenAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"quoteTokenAmount\",\"type\":\"uint256\"}],\"name\":\"ClaimAssets\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"payer\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"isBaseToken\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lpTokenAmount\",\"type\":\"uint256\"}],\"name\":\"Deposit\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"isBaseToken\",\"type\":\"bool\"}],\"name\":\"Donate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferPrepared\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"seller\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"payBase\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"receiveQuote\",\"type\":\"uint256\"}],\"name\":\"SellBaseToken\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldGasPriceLimit\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newGasPriceLimit\",\"type\":\"uint256\"}],\"name\":\"UpdateGasPriceLimit\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldK\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newK\",\"type\":\"uint256\"}],\"name\":\"UpdateK\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldLiquidityProviderFeeRate\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newLiquidityProviderFeeRate\",\"type\":\"uint256\"}],\"name\":\"UpdateLiquidityProviderFeeRate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldMaintainerFeeRate\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newMaintainerFeeRate\",\"type\":\"uint256\"}],\"name\":\"UpdateMaintainerFeeRate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"payer\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"isBaseToken\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lpTokenAmount\",\"type\":\"uint256\"}],\"name\":\"Withdraw\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"_BASE_BALANCE_\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_BASE_CAPITAL_RECEIVE_QUOTE_\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_BASE_CAPITAL_TOKEN_\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_BASE_TOKEN_\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"_CLAIMED_\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_CLOSED_\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_DEPOSIT_BASE_ALLOWED_\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_DEPOSIT_QUOTE_ALLOWED_\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_GAS_PRICE_LIMIT_\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_K_\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_LP_FEE_RATE_\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_MAINTAINER_\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_MT_FEE_RATE_\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_NEW_OWNER_\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_ORACLE_\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_OWNER_\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_QUOTE_BALANCE_\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_QUOTE_CAPITAL_RECEIVE_BASE_\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_QUOTE_CAPITAL_TOKEN_\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_QUOTE_TOKEN_\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_R_STATUS_\",\"outputs\":[{\"internalType\":\"enumTypes.RStatus\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_SUPERVISOR_\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_TARGET_BASE_TOKEN_AMOUNT_\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_TARGET_QUOTE_TOKEN_AMOUNT_\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_TRADE_ALLOWED_\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxPayQuote\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"buyBaseToken\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"claimAssets\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"claimOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"depositBase\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"depositBaseTo\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"depositQuote\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"depositQuoteTo\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"disableBaseDeposit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"disableQuoteDeposit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"disableTrading\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"donateBaseToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"donateQuoteToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"enableBaseDeposit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"enableQuoteDeposit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"enableTrading\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"finalSettlement\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"lp\",\"type\":\"address\"}],\"name\":\"getBaseCapitalBalanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getExpectedTarget\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"baseTarget\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"quoteTarget\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"lp\",\"type\":\"address\"}],\"name\":\"getLpBaseBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"lpBalance\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"lp\",\"type\":\"address\"}],\"name\":\"getLpQuoteBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"lpBalance\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMidPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"midPrice\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getOraclePrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"lp\",\"type\":\"address\"}],\"name\":\"getQuoteCapitalBalanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalBaseCapital\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalQuoteCapital\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"getWithdrawBasePenalty\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"penalty\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"getWithdrawQuotePenalty\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"penalty\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"supervisor\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maintainer\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"baseToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"quoteToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"oracle\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"lpFeeRate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"mtFeeRate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"k\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"gasPriceLimit\",\"type\":\"uint256\"}],\"name\":\"init\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"queryBuyBaseToken\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"payQuote\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"querySellBaseToken\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"receiveQuote\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"retrieve\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minReceiveQuote\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"sellBaseToken\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newGasPriceLimit\",\"type\":\"uint256\"}],\"name\":\"setGasPriceLimit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newK\",\"type\":\"uint256\"}],\"name\":\"setK\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newLiquidityPorviderFeeRate\",\"type\":\"uint256\"}],\"name\":\"setLiquidityProviderFeeRate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newMaintainer\",\"type\":\"address\"}],\"name\":\"setMaintainer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newMaintainerFeeRate\",\"type\":\"uint256\"}],\"name\":\"setMaintainerFeeRate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOracle\",\"type\":\"address\"}],\"name\":\"setOracle\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newSupervisor\",\"type\":\"address\"}],\"name\":\"setSupervisor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdrawAllBase\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"withdrawAllBaseTo\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdrawAllQuote\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"withdrawAllQuoteTo\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"withdrawBase\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"withdrawBaseTo\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"withdrawQuote\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"withdrawQuoteTo\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// DodoV1PoolABI is the input ABI used to generate the binding from.
// Deprecated: Use DodoV1PoolMetaData.ABI instead.
var DodoV1PoolABI = DodoV1PoolMetaData.ABI

// DodoV1Pool is an auto generated Go binding around an Ethereum contract.
type DodoV1Pool struct {
	DodoV1PoolCaller     // Read-only binding to the contract
	DodoV1PoolTransactor // Write-only binding to the contract
	DodoV1PoolFilterer   // Log filterer for contract events
}

// DodoV1PoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type DodoV1PoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DodoV1PoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type DodoV1PoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DodoV1PoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type DodoV1PoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DodoV1PoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type DodoV1PoolSession struct {
	Contract     *DodoV1Pool       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// DodoV1PoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type DodoV1PoolCallerSession struct {
	Contract *DodoV1PoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// DodoV1PoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type DodoV1PoolTransactorSession struct {
	Contract     *DodoV1PoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// DodoV1PoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type DodoV1PoolRaw struct {
	Contract *DodoV1Pool // Generic contract binding to access the raw methods on
}

// DodoV1PoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type DodoV1PoolCallerRaw struct {
	Contract *DodoV1PoolCaller // Generic read-only contract binding to access the raw methods on
}

// DodoV1PoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type DodoV1PoolTransactorRaw struct {
	Contract *DodoV1PoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewDodoV1Pool creates a new instance of DodoV1Pool, bound to a specific deployed contract.
func NewDodoV1Pool(address common.Address, backend bind.ContractBackend) (*DodoV1Pool, error) {
	contract, err := bindDodoV1Pool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &DodoV1Pool{DodoV1PoolCaller: DodoV1PoolCaller{contract: contract}, DodoV1PoolTransactor: DodoV1PoolTransactor{contract: contract}, DodoV1PoolFilterer: DodoV1PoolFilterer{contract: contract}}, nil
}

// NewDodoV1PoolCaller creates a new read-only instance of DodoV1Pool, bound to a specific deployed contract.
func NewDodoV1PoolCaller(address common.Address, caller bind.ContractCaller) (*DodoV1PoolCaller, error) {
	contract, err := bindDodoV1Pool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &DodoV1PoolCaller{contract: contract}, nil
}

// NewDodoV1PoolTransactor creates a new write-only instance of DodoV1Pool, bound to a specific deployed contract.
func NewDodoV1PoolTransactor(address common.Address, transactor bind.ContractTransactor) (*DodoV1PoolTransactor, error) {
	contract, err := bindDodoV1Pool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &DodoV1PoolTransactor{contract: contract}, nil
}

// NewDodoV1PoolFilterer creates a new log filterer instance of DodoV1Pool, bound to a specific deployed contract.
func NewDodoV1PoolFilterer(address common.Address, filterer bind.ContractFilterer) (*DodoV1PoolFilterer, error) {
	contract, err := bindDodoV1Pool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &DodoV1PoolFilterer{contract: contract}, nil
}

// bindDodoV1Pool binds a generic wrapper to an already deployed contract.
func bindDodoV1Pool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := DodoV1PoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DodoV1Pool *DodoV1PoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DodoV1Pool.Contract.DodoV1PoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DodoV1Pool *DodoV1PoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.DodoV1PoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DodoV1Pool *DodoV1PoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.DodoV1PoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DodoV1Pool *DodoV1PoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DodoV1Pool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DodoV1Pool *DodoV1PoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DodoV1Pool *DodoV1PoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.contract.Transact(opts, method, params...)
}

// BASEBALANCE is a free data retrieval call binding the contract method 0xeab5d20e.
//
// Solidity: function _BASE_BALANCE_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCaller) BASEBALANCE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_BASE_BALANCE_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BASEBALANCE is a free data retrieval call binding the contract method 0xeab5d20e.
//
// Solidity: function _BASE_BALANCE_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) BASEBALANCE() (*big.Int, error) {
	return _DodoV1Pool.Contract.BASEBALANCE(&_DodoV1Pool.CallOpts)
}

// BASEBALANCE is a free data retrieval call binding the contract method 0xeab5d20e.
//
// Solidity: function _BASE_BALANCE_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCallerSession) BASEBALANCE() (*big.Int, error) {
	return _DodoV1Pool.Contract.BASEBALANCE(&_DodoV1Pool.CallOpts)
}

// BASECAPITALRECEIVEQUOTE is a free data retrieval call binding the contract method 0xc6b73cf9.
//
// Solidity: function _BASE_CAPITAL_RECEIVE_QUOTE_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCaller) BASECAPITALRECEIVEQUOTE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_BASE_CAPITAL_RECEIVE_QUOTE_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BASECAPITALRECEIVEQUOTE is a free data retrieval call binding the contract method 0xc6b73cf9.
//
// Solidity: function _BASE_CAPITAL_RECEIVE_QUOTE_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) BASECAPITALRECEIVEQUOTE() (*big.Int, error) {
	return _DodoV1Pool.Contract.BASECAPITALRECEIVEQUOTE(&_DodoV1Pool.CallOpts)
}

// BASECAPITALRECEIVEQUOTE is a free data retrieval call binding the contract method 0xc6b73cf9.
//
// Solidity: function _BASE_CAPITAL_RECEIVE_QUOTE_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCallerSession) BASECAPITALRECEIVEQUOTE() (*big.Int, error) {
	return _DodoV1Pool.Contract.BASECAPITALRECEIVEQUOTE(&_DodoV1Pool.CallOpts)
}

// BASECAPITALTOKEN is a free data retrieval call binding the contract method 0xd689107c.
//
// Solidity: function _BASE_CAPITAL_TOKEN_() view returns(address)
func (_DodoV1Pool *DodoV1PoolCaller) BASECAPITALTOKEN(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_BASE_CAPITAL_TOKEN_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BASECAPITALTOKEN is a free data retrieval call binding the contract method 0xd689107c.
//
// Solidity: function _BASE_CAPITAL_TOKEN_() view returns(address)
func (_DodoV1Pool *DodoV1PoolSession) BASECAPITALTOKEN() (common.Address, error) {
	return _DodoV1Pool.Contract.BASECAPITALTOKEN(&_DodoV1Pool.CallOpts)
}

// BASECAPITALTOKEN is a free data retrieval call binding the contract method 0xd689107c.
//
// Solidity: function _BASE_CAPITAL_TOKEN_() view returns(address)
func (_DodoV1Pool *DodoV1PoolCallerSession) BASECAPITALTOKEN() (common.Address, error) {
	return _DodoV1Pool.Contract.BASECAPITALTOKEN(&_DodoV1Pool.CallOpts)
}

// BASETOKEN is a free data retrieval call binding the contract method 0x4a248d2a.
//
// Solidity: function _BASE_TOKEN_() view returns(address)
func (_DodoV1Pool *DodoV1PoolCaller) BASETOKEN(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_BASE_TOKEN_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BASETOKEN is a free data retrieval call binding the contract method 0x4a248d2a.
//
// Solidity: function _BASE_TOKEN_() view returns(address)
func (_DodoV1Pool *DodoV1PoolSession) BASETOKEN() (common.Address, error) {
	return _DodoV1Pool.Contract.BASETOKEN(&_DodoV1Pool.CallOpts)
}

// BASETOKEN is a free data retrieval call binding the contract method 0x4a248d2a.
//
// Solidity: function _BASE_TOKEN_() view returns(address)
func (_DodoV1Pool *DodoV1PoolCallerSession) BASETOKEN() (common.Address, error) {
	return _DodoV1Pool.Contract.BASETOKEN(&_DodoV1Pool.CallOpts)
}

// CLAIMED is a free data retrieval call binding the contract method 0x68be20ad.
//
// Solidity: function _CLAIMED_(address ) view returns(bool)
func (_DodoV1Pool *DodoV1PoolCaller) CLAIMED(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_CLAIMED_", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// CLAIMED is a free data retrieval call binding the contract method 0x68be20ad.
//
// Solidity: function _CLAIMED_(address ) view returns(bool)
func (_DodoV1Pool *DodoV1PoolSession) CLAIMED(arg0 common.Address) (bool, error) {
	return _DodoV1Pool.Contract.CLAIMED(&_DodoV1Pool.CallOpts, arg0)
}

// CLAIMED is a free data retrieval call binding the contract method 0x68be20ad.
//
// Solidity: function _CLAIMED_(address ) view returns(bool)
func (_DodoV1Pool *DodoV1PoolCallerSession) CLAIMED(arg0 common.Address) (bool, error) {
	return _DodoV1Pool.Contract.CLAIMED(&_DodoV1Pool.CallOpts, arg0)
}

// CLOSED is a free data retrieval call binding the contract method 0x6ec6a58d.
//
// Solidity: function _CLOSED_() view returns(bool)
func (_DodoV1Pool *DodoV1PoolCaller) CLOSED(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_CLOSED_")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// CLOSED is a free data retrieval call binding the contract method 0x6ec6a58d.
//
// Solidity: function _CLOSED_() view returns(bool)
func (_DodoV1Pool *DodoV1PoolSession) CLOSED() (bool, error) {
	return _DodoV1Pool.Contract.CLOSED(&_DodoV1Pool.CallOpts)
}

// CLOSED is a free data retrieval call binding the contract method 0x6ec6a58d.
//
// Solidity: function _CLOSED_() view returns(bool)
func (_DodoV1Pool *DodoV1PoolCallerSession) CLOSED() (bool, error) {
	return _DodoV1Pool.Contract.CLOSED(&_DodoV1Pool.CallOpts)
}

// DEPOSITBASEALLOWED is a free data retrieval call binding the contract method 0xa598aca7.
//
// Solidity: function _DEPOSIT_BASE_ALLOWED_() view returns(bool)
func (_DodoV1Pool *DodoV1PoolCaller) DEPOSITBASEALLOWED(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_DEPOSIT_BASE_ALLOWED_")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// DEPOSITBASEALLOWED is a free data retrieval call binding the contract method 0xa598aca7.
//
// Solidity: function _DEPOSIT_BASE_ALLOWED_() view returns(bool)
func (_DodoV1Pool *DodoV1PoolSession) DEPOSITBASEALLOWED() (bool, error) {
	return _DodoV1Pool.Contract.DEPOSITBASEALLOWED(&_DodoV1Pool.CallOpts)
}

// DEPOSITBASEALLOWED is a free data retrieval call binding the contract method 0xa598aca7.
//
// Solidity: function _DEPOSIT_BASE_ALLOWED_() view returns(bool)
func (_DodoV1Pool *DodoV1PoolCallerSession) DEPOSITBASEALLOWED() (bool, error) {
	return _DodoV1Pool.Contract.DEPOSITBASEALLOWED(&_DodoV1Pool.CallOpts)
}

// DEPOSITQUOTEALLOWED is a free data retrieval call binding the contract method 0xc5bbffe8.
//
// Solidity: function _DEPOSIT_QUOTE_ALLOWED_() view returns(bool)
func (_DodoV1Pool *DodoV1PoolCaller) DEPOSITQUOTEALLOWED(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_DEPOSIT_QUOTE_ALLOWED_")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// DEPOSITQUOTEALLOWED is a free data retrieval call binding the contract method 0xc5bbffe8.
//
// Solidity: function _DEPOSIT_QUOTE_ALLOWED_() view returns(bool)
func (_DodoV1Pool *DodoV1PoolSession) DEPOSITQUOTEALLOWED() (bool, error) {
	return _DodoV1Pool.Contract.DEPOSITQUOTEALLOWED(&_DodoV1Pool.CallOpts)
}

// DEPOSITQUOTEALLOWED is a free data retrieval call binding the contract method 0xc5bbffe8.
//
// Solidity: function _DEPOSIT_QUOTE_ALLOWED_() view returns(bool)
func (_DodoV1Pool *DodoV1PoolCallerSession) DEPOSITQUOTEALLOWED() (bool, error) {
	return _DodoV1Pool.Contract.DEPOSITQUOTEALLOWED(&_DodoV1Pool.CallOpts)
}

// GASPRICELIMIT is a free data retrieval call binding the contract method 0x4de4527e.
//
// Solidity: function _GAS_PRICE_LIMIT_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCaller) GASPRICELIMIT(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_GAS_PRICE_LIMIT_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GASPRICELIMIT is a free data retrieval call binding the contract method 0x4de4527e.
//
// Solidity: function _GAS_PRICE_LIMIT_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) GASPRICELIMIT() (*big.Int, error) {
	return _DodoV1Pool.Contract.GASPRICELIMIT(&_DodoV1Pool.CallOpts)
}

// GASPRICELIMIT is a free data retrieval call binding the contract method 0x4de4527e.
//
// Solidity: function _GAS_PRICE_LIMIT_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCallerSession) GASPRICELIMIT() (*big.Int, error) {
	return _DodoV1Pool.Contract.GASPRICELIMIT(&_DodoV1Pool.CallOpts)
}

// K is a free data retrieval call binding the contract method 0xec2fd46d.
//
// Solidity: function _K_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCaller) K(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_K_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// K is a free data retrieval call binding the contract method 0xec2fd46d.
//
// Solidity: function _K_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) K() (*big.Int, error) {
	return _DodoV1Pool.Contract.K(&_DodoV1Pool.CallOpts)
}

// K is a free data retrieval call binding the contract method 0xec2fd46d.
//
// Solidity: function _K_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCallerSession) K() (*big.Int, error) {
	return _DodoV1Pool.Contract.K(&_DodoV1Pool.CallOpts)
}

// LPFEERATE is a free data retrieval call binding the contract method 0xab44a7a3.
//
// Solidity: function _LP_FEE_RATE_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCaller) LPFEERATE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_LP_FEE_RATE_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LPFEERATE is a free data retrieval call binding the contract method 0xab44a7a3.
//
// Solidity: function _LP_FEE_RATE_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) LPFEERATE() (*big.Int, error) {
	return _DodoV1Pool.Contract.LPFEERATE(&_DodoV1Pool.CallOpts)
}

// LPFEERATE is a free data retrieval call binding the contract method 0xab44a7a3.
//
// Solidity: function _LP_FEE_RATE_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCallerSession) LPFEERATE() (*big.Int, error) {
	return _DodoV1Pool.Contract.LPFEERATE(&_DodoV1Pool.CallOpts)
}

// MAINTAINER is a free data retrieval call binding the contract method 0x4322ec83.
//
// Solidity: function _MAINTAINER_() view returns(address)
func (_DodoV1Pool *DodoV1PoolCaller) MAINTAINER(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_MAINTAINER_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MAINTAINER is a free data retrieval call binding the contract method 0x4322ec83.
//
// Solidity: function _MAINTAINER_() view returns(address)
func (_DodoV1Pool *DodoV1PoolSession) MAINTAINER() (common.Address, error) {
	return _DodoV1Pool.Contract.MAINTAINER(&_DodoV1Pool.CallOpts)
}

// MAINTAINER is a free data retrieval call binding the contract method 0x4322ec83.
//
// Solidity: function _MAINTAINER_() view returns(address)
func (_DodoV1Pool *DodoV1PoolCallerSession) MAINTAINER() (common.Address, error) {
	return _DodoV1Pool.Contract.MAINTAINER(&_DodoV1Pool.CallOpts)
}

// MTFEERATE is a free data retrieval call binding the contract method 0xc0ffa178.
//
// Solidity: function _MT_FEE_RATE_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCaller) MTFEERATE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_MT_FEE_RATE_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MTFEERATE is a free data retrieval call binding the contract method 0xc0ffa178.
//
// Solidity: function _MT_FEE_RATE_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) MTFEERATE() (*big.Int, error) {
	return _DodoV1Pool.Contract.MTFEERATE(&_DodoV1Pool.CallOpts)
}

// MTFEERATE is a free data retrieval call binding the contract method 0xc0ffa178.
//
// Solidity: function _MT_FEE_RATE_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCallerSession) MTFEERATE() (*big.Int, error) {
	return _DodoV1Pool.Contract.MTFEERATE(&_DodoV1Pool.CallOpts)
}

// NEWOWNER is a free data retrieval call binding the contract method 0x8456db15.
//
// Solidity: function _NEW_OWNER_() view returns(address)
func (_DodoV1Pool *DodoV1PoolCaller) NEWOWNER(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_NEW_OWNER_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NEWOWNER is a free data retrieval call binding the contract method 0x8456db15.
//
// Solidity: function _NEW_OWNER_() view returns(address)
func (_DodoV1Pool *DodoV1PoolSession) NEWOWNER() (common.Address, error) {
	return _DodoV1Pool.Contract.NEWOWNER(&_DodoV1Pool.CallOpts)
}

// NEWOWNER is a free data retrieval call binding the contract method 0x8456db15.
//
// Solidity: function _NEW_OWNER_() view returns(address)
func (_DodoV1Pool *DodoV1PoolCallerSession) NEWOWNER() (common.Address, error) {
	return _DodoV1Pool.Contract.NEWOWNER(&_DodoV1Pool.CallOpts)
}

// ORACLE is a free data retrieval call binding the contract method 0x73a2ab7c.
//
// Solidity: function _ORACLE_() view returns(address)
func (_DodoV1Pool *DodoV1PoolCaller) ORACLE(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_ORACLE_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ORACLE is a free data retrieval call binding the contract method 0x73a2ab7c.
//
// Solidity: function _ORACLE_() view returns(address)
func (_DodoV1Pool *DodoV1PoolSession) ORACLE() (common.Address, error) {
	return _DodoV1Pool.Contract.ORACLE(&_DodoV1Pool.CallOpts)
}

// ORACLE is a free data retrieval call binding the contract method 0x73a2ab7c.
//
// Solidity: function _ORACLE_() view returns(address)
func (_DodoV1Pool *DodoV1PoolCallerSession) ORACLE() (common.Address, error) {
	return _DodoV1Pool.Contract.ORACLE(&_DodoV1Pool.CallOpts)
}

// OWNER is a free data retrieval call binding the contract method 0x16048bc4.
//
// Solidity: function _OWNER_() view returns(address)
func (_DodoV1Pool *DodoV1PoolCaller) OWNER(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_OWNER_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// OWNER is a free data retrieval call binding the contract method 0x16048bc4.
//
// Solidity: function _OWNER_() view returns(address)
func (_DodoV1Pool *DodoV1PoolSession) OWNER() (common.Address, error) {
	return _DodoV1Pool.Contract.OWNER(&_DodoV1Pool.CallOpts)
}

// OWNER is a free data retrieval call binding the contract method 0x16048bc4.
//
// Solidity: function _OWNER_() view returns(address)
func (_DodoV1Pool *DodoV1PoolCallerSession) OWNER() (common.Address, error) {
	return _DodoV1Pool.Contract.OWNER(&_DodoV1Pool.CallOpts)
}

// QUOTEBALANCE is a free data retrieval call binding the contract method 0x7c9b8e89.
//
// Solidity: function _QUOTE_BALANCE_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCaller) QUOTEBALANCE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_QUOTE_BALANCE_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// QUOTEBALANCE is a free data retrieval call binding the contract method 0x7c9b8e89.
//
// Solidity: function _QUOTE_BALANCE_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) QUOTEBALANCE() (*big.Int, error) {
	return _DodoV1Pool.Contract.QUOTEBALANCE(&_DodoV1Pool.CallOpts)
}

// QUOTEBALANCE is a free data retrieval call binding the contract method 0x7c9b8e89.
//
// Solidity: function _QUOTE_BALANCE_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCallerSession) QUOTEBALANCE() (*big.Int, error) {
	return _DodoV1Pool.Contract.QUOTEBALANCE(&_DodoV1Pool.CallOpts)
}

// QUOTECAPITALRECEIVEBASE is a free data retrieval call binding the contract method 0x0e6518e9.
//
// Solidity: function _QUOTE_CAPITAL_RECEIVE_BASE_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCaller) QUOTECAPITALRECEIVEBASE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_QUOTE_CAPITAL_RECEIVE_BASE_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// QUOTECAPITALRECEIVEBASE is a free data retrieval call binding the contract method 0x0e6518e9.
//
// Solidity: function _QUOTE_CAPITAL_RECEIVE_BASE_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) QUOTECAPITALRECEIVEBASE() (*big.Int, error) {
	return _DodoV1Pool.Contract.QUOTECAPITALRECEIVEBASE(&_DodoV1Pool.CallOpts)
}

// QUOTECAPITALRECEIVEBASE is a free data retrieval call binding the contract method 0x0e6518e9.
//
// Solidity: function _QUOTE_CAPITAL_RECEIVE_BASE_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCallerSession) QUOTECAPITALRECEIVEBASE() (*big.Int, error) {
	return _DodoV1Pool.Contract.QUOTECAPITALRECEIVEBASE(&_DodoV1Pool.CallOpts)
}

// QUOTECAPITALTOKEN is a free data retrieval call binding the contract method 0xac1fbc98.
//
// Solidity: function _QUOTE_CAPITAL_TOKEN_() view returns(address)
func (_DodoV1Pool *DodoV1PoolCaller) QUOTECAPITALTOKEN(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_QUOTE_CAPITAL_TOKEN_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// QUOTECAPITALTOKEN is a free data retrieval call binding the contract method 0xac1fbc98.
//
// Solidity: function _QUOTE_CAPITAL_TOKEN_() view returns(address)
func (_DodoV1Pool *DodoV1PoolSession) QUOTECAPITALTOKEN() (common.Address, error) {
	return _DodoV1Pool.Contract.QUOTECAPITALTOKEN(&_DodoV1Pool.CallOpts)
}

// QUOTECAPITALTOKEN is a free data retrieval call binding the contract method 0xac1fbc98.
//
// Solidity: function _QUOTE_CAPITAL_TOKEN_() view returns(address)
func (_DodoV1Pool *DodoV1PoolCallerSession) QUOTECAPITALTOKEN() (common.Address, error) {
	return _DodoV1Pool.Contract.QUOTECAPITALTOKEN(&_DodoV1Pool.CallOpts)
}

// QUOTETOKEN is a free data retrieval call binding the contract method 0xd4b97046.
//
// Solidity: function _QUOTE_TOKEN_() view returns(address)
func (_DodoV1Pool *DodoV1PoolCaller) QUOTETOKEN(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_QUOTE_TOKEN_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// QUOTETOKEN is a free data retrieval call binding the contract method 0xd4b97046.
//
// Solidity: function _QUOTE_TOKEN_() view returns(address)
func (_DodoV1Pool *DodoV1PoolSession) QUOTETOKEN() (common.Address, error) {
	return _DodoV1Pool.Contract.QUOTETOKEN(&_DodoV1Pool.CallOpts)
}

// QUOTETOKEN is a free data retrieval call binding the contract method 0xd4b97046.
//
// Solidity: function _QUOTE_TOKEN_() view returns(address)
func (_DodoV1Pool *DodoV1PoolCallerSession) QUOTETOKEN() (common.Address, error) {
	return _DodoV1Pool.Contract.QUOTETOKEN(&_DodoV1Pool.CallOpts)
}

// RSTATUS is a free data retrieval call binding the contract method 0x17be952e.
//
// Solidity: function _R_STATUS_() view returns(uint8)
func (_DodoV1Pool *DodoV1PoolCaller) RSTATUS(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_R_STATUS_")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// RSTATUS is a free data retrieval call binding the contract method 0x17be952e.
//
// Solidity: function _R_STATUS_() view returns(uint8)
func (_DodoV1Pool *DodoV1PoolSession) RSTATUS() (uint8, error) {
	return _DodoV1Pool.Contract.RSTATUS(&_DodoV1Pool.CallOpts)
}

// RSTATUS is a free data retrieval call binding the contract method 0x17be952e.
//
// Solidity: function _R_STATUS_() view returns(uint8)
func (_DodoV1Pool *DodoV1PoolCallerSession) RSTATUS() (uint8, error) {
	return _DodoV1Pool.Contract.RSTATUS(&_DodoV1Pool.CallOpts)
}

// SUPERVISOR is a free data retrieval call binding the contract method 0x3960f142.
//
// Solidity: function _SUPERVISOR_() view returns(address)
func (_DodoV1Pool *DodoV1PoolCaller) SUPERVISOR(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_SUPERVISOR_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SUPERVISOR is a free data retrieval call binding the contract method 0x3960f142.
//
// Solidity: function _SUPERVISOR_() view returns(address)
func (_DodoV1Pool *DodoV1PoolSession) SUPERVISOR() (common.Address, error) {
	return _DodoV1Pool.Contract.SUPERVISOR(&_DodoV1Pool.CallOpts)
}

// SUPERVISOR is a free data retrieval call binding the contract method 0x3960f142.
//
// Solidity: function _SUPERVISOR_() view returns(address)
func (_DodoV1Pool *DodoV1PoolCallerSession) SUPERVISOR() (common.Address, error) {
	return _DodoV1Pool.Contract.SUPERVISOR(&_DodoV1Pool.CallOpts)
}

// TARGETBASETOKENAMOUNT is a free data retrieval call binding the contract method 0xb2094fd3.
//
// Solidity: function _TARGET_BASE_TOKEN_AMOUNT_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCaller) TARGETBASETOKENAMOUNT(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_TARGET_BASE_TOKEN_AMOUNT_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TARGETBASETOKENAMOUNT is a free data retrieval call binding the contract method 0xb2094fd3.
//
// Solidity: function _TARGET_BASE_TOKEN_AMOUNT_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) TARGETBASETOKENAMOUNT() (*big.Int, error) {
	return _DodoV1Pool.Contract.TARGETBASETOKENAMOUNT(&_DodoV1Pool.CallOpts)
}

// TARGETBASETOKENAMOUNT is a free data retrieval call binding the contract method 0xb2094fd3.
//
// Solidity: function _TARGET_BASE_TOKEN_AMOUNT_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCallerSession) TARGETBASETOKENAMOUNT() (*big.Int, error) {
	return _DodoV1Pool.Contract.TARGETBASETOKENAMOUNT(&_DodoV1Pool.CallOpts)
}

// TARGETQUOTETOKENAMOUNT is a free data retrieval call binding the contract method 0x245c9685.
//
// Solidity: function _TARGET_QUOTE_TOKEN_AMOUNT_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCaller) TARGETQUOTETOKENAMOUNT(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_TARGET_QUOTE_TOKEN_AMOUNT_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TARGETQUOTETOKENAMOUNT is a free data retrieval call binding the contract method 0x245c9685.
//
// Solidity: function _TARGET_QUOTE_TOKEN_AMOUNT_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) TARGETQUOTETOKENAMOUNT() (*big.Int, error) {
	return _DodoV1Pool.Contract.TARGETQUOTETOKENAMOUNT(&_DodoV1Pool.CallOpts)
}

// TARGETQUOTETOKENAMOUNT is a free data retrieval call binding the contract method 0x245c9685.
//
// Solidity: function _TARGET_QUOTE_TOKEN_AMOUNT_() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCallerSession) TARGETQUOTETOKENAMOUNT() (*big.Int, error) {
	return _DodoV1Pool.Contract.TARGETQUOTETOKENAMOUNT(&_DodoV1Pool.CallOpts)
}

// TRADEALLOWED is a free data retrieval call binding the contract method 0xdd58b41c.
//
// Solidity: function _TRADE_ALLOWED_() view returns(bool)
func (_DodoV1Pool *DodoV1PoolCaller) TRADEALLOWED(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "_TRADE_ALLOWED_")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// TRADEALLOWED is a free data retrieval call binding the contract method 0xdd58b41c.
//
// Solidity: function _TRADE_ALLOWED_() view returns(bool)
func (_DodoV1Pool *DodoV1PoolSession) TRADEALLOWED() (bool, error) {
	return _DodoV1Pool.Contract.TRADEALLOWED(&_DodoV1Pool.CallOpts)
}

// TRADEALLOWED is a free data retrieval call binding the contract method 0xdd58b41c.
//
// Solidity: function _TRADE_ALLOWED_() view returns(bool)
func (_DodoV1Pool *DodoV1PoolCallerSession) TRADEALLOWED() (bool, error) {
	return _DodoV1Pool.Contract.TRADEALLOWED(&_DodoV1Pool.CallOpts)
}

// GetBaseCapitalBalanceOf is a free data retrieval call binding the contract method 0x7aed942d.
//
// Solidity: function getBaseCapitalBalanceOf(address lp) view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCaller) GetBaseCapitalBalanceOf(opts *bind.CallOpts, lp common.Address) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "getBaseCapitalBalanceOf", lp)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetBaseCapitalBalanceOf is a free data retrieval call binding the contract method 0x7aed942d.
//
// Solidity: function getBaseCapitalBalanceOf(address lp) view returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) GetBaseCapitalBalanceOf(lp common.Address) (*big.Int, error) {
	return _DodoV1Pool.Contract.GetBaseCapitalBalanceOf(&_DodoV1Pool.CallOpts, lp)
}

// GetBaseCapitalBalanceOf is a free data retrieval call binding the contract method 0x7aed942d.
//
// Solidity: function getBaseCapitalBalanceOf(address lp) view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCallerSession) GetBaseCapitalBalanceOf(lp common.Address) (*big.Int, error) {
	return _DodoV1Pool.Contract.GetBaseCapitalBalanceOf(&_DodoV1Pool.CallOpts, lp)
}

// GetExpectedTarget is a free data retrieval call binding the contract method 0xffa64225.
//
// Solidity: function getExpectedTarget() view returns(uint256 baseTarget, uint256 quoteTarget)
func (_DodoV1Pool *DodoV1PoolCaller) GetExpectedTarget(opts *bind.CallOpts) (struct {
	BaseTarget  *big.Int
	QuoteTarget *big.Int
}, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "getExpectedTarget")

	outstruct := new(struct {
		BaseTarget  *big.Int
		QuoteTarget *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.BaseTarget = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.QuoteTarget = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetExpectedTarget is a free data retrieval call binding the contract method 0xffa64225.
//
// Solidity: function getExpectedTarget() view returns(uint256 baseTarget, uint256 quoteTarget)
func (_DodoV1Pool *DodoV1PoolSession) GetExpectedTarget() (struct {
	BaseTarget  *big.Int
	QuoteTarget *big.Int
}, error) {
	return _DodoV1Pool.Contract.GetExpectedTarget(&_DodoV1Pool.CallOpts)
}

// GetExpectedTarget is a free data retrieval call binding the contract method 0xffa64225.
//
// Solidity: function getExpectedTarget() view returns(uint256 baseTarget, uint256 quoteTarget)
func (_DodoV1Pool *DodoV1PoolCallerSession) GetExpectedTarget() (struct {
	BaseTarget  *big.Int
	QuoteTarget *big.Int
}, error) {
	return _DodoV1Pool.Contract.GetExpectedTarget(&_DodoV1Pool.CallOpts)
}

// GetLpBaseBalance is a free data retrieval call binding the contract method 0x95faa5f6.
//
// Solidity: function getLpBaseBalance(address lp) view returns(uint256 lpBalance)
func (_DodoV1Pool *DodoV1PoolCaller) GetLpBaseBalance(opts *bind.CallOpts, lp common.Address) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "getLpBaseBalance", lp)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLpBaseBalance is a free data retrieval call binding the contract method 0x95faa5f6.
//
// Solidity: function getLpBaseBalance(address lp) view returns(uint256 lpBalance)
func (_DodoV1Pool *DodoV1PoolSession) GetLpBaseBalance(lp common.Address) (*big.Int, error) {
	return _DodoV1Pool.Contract.GetLpBaseBalance(&_DodoV1Pool.CallOpts, lp)
}

// GetLpBaseBalance is a free data retrieval call binding the contract method 0x95faa5f6.
//
// Solidity: function getLpBaseBalance(address lp) view returns(uint256 lpBalance)
func (_DodoV1Pool *DodoV1PoolCallerSession) GetLpBaseBalance(lp common.Address) (*big.Int, error) {
	return _DodoV1Pool.Contract.GetLpBaseBalance(&_DodoV1Pool.CallOpts, lp)
}

// GetLpQuoteBalance is a free data retrieval call binding the contract method 0x36a53bbb.
//
// Solidity: function getLpQuoteBalance(address lp) view returns(uint256 lpBalance)
func (_DodoV1Pool *DodoV1PoolCaller) GetLpQuoteBalance(opts *bind.CallOpts, lp common.Address) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "getLpQuoteBalance", lp)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLpQuoteBalance is a free data retrieval call binding the contract method 0x36a53bbb.
//
// Solidity: function getLpQuoteBalance(address lp) view returns(uint256 lpBalance)
func (_DodoV1Pool *DodoV1PoolSession) GetLpQuoteBalance(lp common.Address) (*big.Int, error) {
	return _DodoV1Pool.Contract.GetLpQuoteBalance(&_DodoV1Pool.CallOpts, lp)
}

// GetLpQuoteBalance is a free data retrieval call binding the contract method 0x36a53bbb.
//
// Solidity: function getLpQuoteBalance(address lp) view returns(uint256 lpBalance)
func (_DodoV1Pool *DodoV1PoolCallerSession) GetLpQuoteBalance(lp common.Address) (*big.Int, error) {
	return _DodoV1Pool.Contract.GetLpQuoteBalance(&_DodoV1Pool.CallOpts, lp)
}

// GetMidPrice is a free data retrieval call binding the contract method 0xee27c689.
//
// Solidity: function getMidPrice() view returns(uint256 midPrice)
func (_DodoV1Pool *DodoV1PoolCaller) GetMidPrice(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "getMidPrice")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetMidPrice is a free data retrieval call binding the contract method 0xee27c689.
//
// Solidity: function getMidPrice() view returns(uint256 midPrice)
func (_DodoV1Pool *DodoV1PoolSession) GetMidPrice() (*big.Int, error) {
	return _DodoV1Pool.Contract.GetMidPrice(&_DodoV1Pool.CallOpts)
}

// GetMidPrice is a free data retrieval call binding the contract method 0xee27c689.
//
// Solidity: function getMidPrice() view returns(uint256 midPrice)
func (_DodoV1Pool *DodoV1PoolCallerSession) GetMidPrice() (*big.Int, error) {
	return _DodoV1Pool.Contract.GetMidPrice(&_DodoV1Pool.CallOpts)
}

// GetOraclePrice is a free data retrieval call binding the contract method 0x796da7af.
//
// Solidity: function getOraclePrice() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCaller) GetOraclePrice(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "getOraclePrice")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetOraclePrice is a free data retrieval call binding the contract method 0x796da7af.
//
// Solidity: function getOraclePrice() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) GetOraclePrice() (*big.Int, error) {
	return _DodoV1Pool.Contract.GetOraclePrice(&_DodoV1Pool.CallOpts)
}

// GetOraclePrice is a free data retrieval call binding the contract method 0x796da7af.
//
// Solidity: function getOraclePrice() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCallerSession) GetOraclePrice() (*big.Int, error) {
	return _DodoV1Pool.Contract.GetOraclePrice(&_DodoV1Pool.CallOpts)
}

// GetQuoteCapitalBalanceOf is a free data retrieval call binding the contract method 0xf67ed448.
//
// Solidity: function getQuoteCapitalBalanceOf(address lp) view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCaller) GetQuoteCapitalBalanceOf(opts *bind.CallOpts, lp common.Address) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "getQuoteCapitalBalanceOf", lp)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetQuoteCapitalBalanceOf is a free data retrieval call binding the contract method 0xf67ed448.
//
// Solidity: function getQuoteCapitalBalanceOf(address lp) view returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) GetQuoteCapitalBalanceOf(lp common.Address) (*big.Int, error) {
	return _DodoV1Pool.Contract.GetQuoteCapitalBalanceOf(&_DodoV1Pool.CallOpts, lp)
}

// GetQuoteCapitalBalanceOf is a free data retrieval call binding the contract method 0xf67ed448.
//
// Solidity: function getQuoteCapitalBalanceOf(address lp) view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCallerSession) GetQuoteCapitalBalanceOf(lp common.Address) (*big.Int, error) {
	return _DodoV1Pool.Contract.GetQuoteCapitalBalanceOf(&_DodoV1Pool.CallOpts, lp)
}

// GetTotalBaseCapital is a free data retrieval call binding the contract method 0x0cd1667d.
//
// Solidity: function getTotalBaseCapital() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCaller) GetTotalBaseCapital(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "getTotalBaseCapital")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTotalBaseCapital is a free data retrieval call binding the contract method 0x0cd1667d.
//
// Solidity: function getTotalBaseCapital() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) GetTotalBaseCapital() (*big.Int, error) {
	return _DodoV1Pool.Contract.GetTotalBaseCapital(&_DodoV1Pool.CallOpts)
}

// GetTotalBaseCapital is a free data retrieval call binding the contract method 0x0cd1667d.
//
// Solidity: function getTotalBaseCapital() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCallerSession) GetTotalBaseCapital() (*big.Int, error) {
	return _DodoV1Pool.Contract.GetTotalBaseCapital(&_DodoV1Pool.CallOpts)
}

// GetTotalQuoteCapital is a free data retrieval call binding the contract method 0x2aa82c65.
//
// Solidity: function getTotalQuoteCapital() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCaller) GetTotalQuoteCapital(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "getTotalQuoteCapital")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTotalQuoteCapital is a free data retrieval call binding the contract method 0x2aa82c65.
//
// Solidity: function getTotalQuoteCapital() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) GetTotalQuoteCapital() (*big.Int, error) {
	return _DodoV1Pool.Contract.GetTotalQuoteCapital(&_DodoV1Pool.CallOpts)
}

// GetTotalQuoteCapital is a free data retrieval call binding the contract method 0x2aa82c65.
//
// Solidity: function getTotalQuoteCapital() view returns(uint256)
func (_DodoV1Pool *DodoV1PoolCallerSession) GetTotalQuoteCapital() (*big.Int, error) {
	return _DodoV1Pool.Contract.GetTotalQuoteCapital(&_DodoV1Pool.CallOpts)
}

// GetWithdrawBasePenalty is a free data retrieval call binding the contract method 0xee5150b3.
//
// Solidity: function getWithdrawBasePenalty(uint256 amount) view returns(uint256 penalty)
func (_DodoV1Pool *DodoV1PoolCaller) GetWithdrawBasePenalty(opts *bind.CallOpts, amount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "getWithdrawBasePenalty", amount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetWithdrawBasePenalty is a free data retrieval call binding the contract method 0xee5150b3.
//
// Solidity: function getWithdrawBasePenalty(uint256 amount) view returns(uint256 penalty)
func (_DodoV1Pool *DodoV1PoolSession) GetWithdrawBasePenalty(amount *big.Int) (*big.Int, error) {
	return _DodoV1Pool.Contract.GetWithdrawBasePenalty(&_DodoV1Pool.CallOpts, amount)
}

// GetWithdrawBasePenalty is a free data retrieval call binding the contract method 0xee5150b3.
//
// Solidity: function getWithdrawBasePenalty(uint256 amount) view returns(uint256 penalty)
func (_DodoV1Pool *DodoV1PoolCallerSession) GetWithdrawBasePenalty(amount *big.Int) (*big.Int, error) {
	return _DodoV1Pool.Contract.GetWithdrawBasePenalty(&_DodoV1Pool.CallOpts, amount)
}

// GetWithdrawQuotePenalty is a free data retrieval call binding the contract method 0x0c9f7bd0.
//
// Solidity: function getWithdrawQuotePenalty(uint256 amount) view returns(uint256 penalty)
func (_DodoV1Pool *DodoV1PoolCaller) GetWithdrawQuotePenalty(opts *bind.CallOpts, amount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "getWithdrawQuotePenalty", amount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetWithdrawQuotePenalty is a free data retrieval call binding the contract method 0x0c9f7bd0.
//
// Solidity: function getWithdrawQuotePenalty(uint256 amount) view returns(uint256 penalty)
func (_DodoV1Pool *DodoV1PoolSession) GetWithdrawQuotePenalty(amount *big.Int) (*big.Int, error) {
	return _DodoV1Pool.Contract.GetWithdrawQuotePenalty(&_DodoV1Pool.CallOpts, amount)
}

// GetWithdrawQuotePenalty is a free data retrieval call binding the contract method 0x0c9f7bd0.
//
// Solidity: function getWithdrawQuotePenalty(uint256 amount) view returns(uint256 penalty)
func (_DodoV1Pool *DodoV1PoolCallerSession) GetWithdrawQuotePenalty(amount *big.Int) (*big.Int, error) {
	return _DodoV1Pool.Contract.GetWithdrawQuotePenalty(&_DodoV1Pool.CallOpts, amount)
}

// QueryBuyBaseToken is a free data retrieval call binding the contract method 0x18c0bbe4.
//
// Solidity: function queryBuyBaseToken(uint256 amount) view returns(uint256 payQuote)
func (_DodoV1Pool *DodoV1PoolCaller) QueryBuyBaseToken(opts *bind.CallOpts, amount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "queryBuyBaseToken", amount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// QueryBuyBaseToken is a free data retrieval call binding the contract method 0x18c0bbe4.
//
// Solidity: function queryBuyBaseToken(uint256 amount) view returns(uint256 payQuote)
func (_DodoV1Pool *DodoV1PoolSession) QueryBuyBaseToken(amount *big.Int) (*big.Int, error) {
	return _DodoV1Pool.Contract.QueryBuyBaseToken(&_DodoV1Pool.CallOpts, amount)
}

// QueryBuyBaseToken is a free data retrieval call binding the contract method 0x18c0bbe4.
//
// Solidity: function queryBuyBaseToken(uint256 amount) view returns(uint256 payQuote)
func (_DodoV1Pool *DodoV1PoolCallerSession) QueryBuyBaseToken(amount *big.Int) (*big.Int, error) {
	return _DodoV1Pool.Contract.QueryBuyBaseToken(&_DodoV1Pool.CallOpts, amount)
}

// QuerySellBaseToken is a free data retrieval call binding the contract method 0xa2801e16.
//
// Solidity: function querySellBaseToken(uint256 amount) view returns(uint256 receiveQuote)
func (_DodoV1Pool *DodoV1PoolCaller) QuerySellBaseToken(opts *bind.CallOpts, amount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "querySellBaseToken", amount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// QuerySellBaseToken is a free data retrieval call binding the contract method 0xa2801e16.
//
// Solidity: function querySellBaseToken(uint256 amount) view returns(uint256 receiveQuote)
func (_DodoV1Pool *DodoV1PoolSession) QuerySellBaseToken(amount *big.Int) (*big.Int, error) {
	return _DodoV1Pool.Contract.QuerySellBaseToken(&_DodoV1Pool.CallOpts, amount)
}

// QuerySellBaseToken is a free data retrieval call binding the contract method 0xa2801e16.
//
// Solidity: function querySellBaseToken(uint256 amount) view returns(uint256 receiveQuote)
func (_DodoV1Pool *DodoV1PoolCallerSession) QuerySellBaseToken(amount *big.Int) (*big.Int, error) {
	return _DodoV1Pool.Contract.QuerySellBaseToken(&_DodoV1Pool.CallOpts, amount)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(uint256)
func (_DodoV1Pool *DodoV1PoolCaller) Version(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV1Pool.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) Version() (*big.Int, error) {
	return _DodoV1Pool.Contract.Version(&_DodoV1Pool.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(uint256)
func (_DodoV1Pool *DodoV1PoolCallerSession) Version() (*big.Int, error) {
	return _DodoV1Pool.Contract.Version(&_DodoV1Pool.CallOpts)
}

// BuyBaseToken is a paid mutator transaction binding the contract method 0xe67ce706.
//
// Solidity: function buyBaseToken(uint256 amount, uint256 maxPayQuote, bytes data) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactor) BuyBaseToken(opts *bind.TransactOpts, amount *big.Int, maxPayQuote *big.Int, data []byte) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "buyBaseToken", amount, maxPayQuote, data)
}

// BuyBaseToken is a paid mutator transaction binding the contract method 0xe67ce706.
//
// Solidity: function buyBaseToken(uint256 amount, uint256 maxPayQuote, bytes data) returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) BuyBaseToken(amount *big.Int, maxPayQuote *big.Int, data []byte) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.BuyBaseToken(&_DodoV1Pool.TransactOpts, amount, maxPayQuote, data)
}

// BuyBaseToken is a paid mutator transaction binding the contract method 0xe67ce706.
//
// Solidity: function buyBaseToken(uint256 amount, uint256 maxPayQuote, bytes data) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactorSession) BuyBaseToken(amount *big.Int, maxPayQuote *big.Int, data []byte) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.BuyBaseToken(&_DodoV1Pool.TransactOpts, amount, maxPayQuote, data)
}

// ClaimAssets is a paid mutator transaction binding the contract method 0x1f3c156e.
//
// Solidity: function claimAssets() returns()
func (_DodoV1Pool *DodoV1PoolTransactor) ClaimAssets(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "claimAssets")
}

// ClaimAssets is a paid mutator transaction binding the contract method 0x1f3c156e.
//
// Solidity: function claimAssets() returns()
func (_DodoV1Pool *DodoV1PoolSession) ClaimAssets() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.ClaimAssets(&_DodoV1Pool.TransactOpts)
}

// ClaimAssets is a paid mutator transaction binding the contract method 0x1f3c156e.
//
// Solidity: function claimAssets() returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) ClaimAssets() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.ClaimAssets(&_DodoV1Pool.TransactOpts)
}

// ClaimOwnership is a paid mutator transaction binding the contract method 0x4e71e0c8.
//
// Solidity: function claimOwnership() returns()
func (_DodoV1Pool *DodoV1PoolTransactor) ClaimOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "claimOwnership")
}

// ClaimOwnership is a paid mutator transaction binding the contract method 0x4e71e0c8.
//
// Solidity: function claimOwnership() returns()
func (_DodoV1Pool *DodoV1PoolSession) ClaimOwnership() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.ClaimOwnership(&_DodoV1Pool.TransactOpts)
}

// ClaimOwnership is a paid mutator transaction binding the contract method 0x4e71e0c8.
//
// Solidity: function claimOwnership() returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) ClaimOwnership() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.ClaimOwnership(&_DodoV1Pool.TransactOpts)
}

// DepositBase is a paid mutator transaction binding the contract method 0x27bed8ee.
//
// Solidity: function depositBase(uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactor) DepositBase(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "depositBase", amount)
}

// DepositBase is a paid mutator transaction binding the contract method 0x27bed8ee.
//
// Solidity: function depositBase(uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) DepositBase(amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.DepositBase(&_DodoV1Pool.TransactOpts, amount)
}

// DepositBase is a paid mutator transaction binding the contract method 0x27bed8ee.
//
// Solidity: function depositBase(uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactorSession) DepositBase(amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.DepositBase(&_DodoV1Pool.TransactOpts, amount)
}

// DepositBaseTo is a paid mutator transaction binding the contract method 0xaa06ce9b.
//
// Solidity: function depositBaseTo(address to, uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactor) DepositBaseTo(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "depositBaseTo", to, amount)
}

// DepositBaseTo is a paid mutator transaction binding the contract method 0xaa06ce9b.
//
// Solidity: function depositBaseTo(address to, uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) DepositBaseTo(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.DepositBaseTo(&_DodoV1Pool.TransactOpts, to, amount)
}

// DepositBaseTo is a paid mutator transaction binding the contract method 0xaa06ce9b.
//
// Solidity: function depositBaseTo(address to, uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactorSession) DepositBaseTo(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.DepositBaseTo(&_DodoV1Pool.TransactOpts, to, amount)
}

// DepositQuote is a paid mutator transaction binding the contract method 0xf3ae6c5f.
//
// Solidity: function depositQuote(uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactor) DepositQuote(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "depositQuote", amount)
}

// DepositQuote is a paid mutator transaction binding the contract method 0xf3ae6c5f.
//
// Solidity: function depositQuote(uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) DepositQuote(amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.DepositQuote(&_DodoV1Pool.TransactOpts, amount)
}

// DepositQuote is a paid mutator transaction binding the contract method 0xf3ae6c5f.
//
// Solidity: function depositQuote(uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactorSession) DepositQuote(amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.DepositQuote(&_DodoV1Pool.TransactOpts, amount)
}

// DepositQuoteTo is a paid mutator transaction binding the contract method 0x5f179f64.
//
// Solidity: function depositQuoteTo(address to, uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactor) DepositQuoteTo(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "depositQuoteTo", to, amount)
}

// DepositQuoteTo is a paid mutator transaction binding the contract method 0x5f179f64.
//
// Solidity: function depositQuoteTo(address to, uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) DepositQuoteTo(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.DepositQuoteTo(&_DodoV1Pool.TransactOpts, to, amount)
}

// DepositQuoteTo is a paid mutator transaction binding the contract method 0x5f179f64.
//
// Solidity: function depositQuoteTo(address to, uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactorSession) DepositQuoteTo(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.DepositQuoteTo(&_DodoV1Pool.TransactOpts, to, amount)
}

// DisableBaseDeposit is a paid mutator transaction binding the contract method 0x13c57624.
//
// Solidity: function disableBaseDeposit() returns()
func (_DodoV1Pool *DodoV1PoolTransactor) DisableBaseDeposit(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "disableBaseDeposit")
}

// DisableBaseDeposit is a paid mutator transaction binding the contract method 0x13c57624.
//
// Solidity: function disableBaseDeposit() returns()
func (_DodoV1Pool *DodoV1PoolSession) DisableBaseDeposit() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.DisableBaseDeposit(&_DodoV1Pool.TransactOpts)
}

// DisableBaseDeposit is a paid mutator transaction binding the contract method 0x13c57624.
//
// Solidity: function disableBaseDeposit() returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) DisableBaseDeposit() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.DisableBaseDeposit(&_DodoV1Pool.TransactOpts)
}

// DisableQuoteDeposit is a paid mutator transaction binding the contract method 0xbc7d679d.
//
// Solidity: function disableQuoteDeposit() returns()
func (_DodoV1Pool *DodoV1PoolTransactor) DisableQuoteDeposit(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "disableQuoteDeposit")
}

// DisableQuoteDeposit is a paid mutator transaction binding the contract method 0xbc7d679d.
//
// Solidity: function disableQuoteDeposit() returns()
func (_DodoV1Pool *DodoV1PoolSession) DisableQuoteDeposit() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.DisableQuoteDeposit(&_DodoV1Pool.TransactOpts)
}

// DisableQuoteDeposit is a paid mutator transaction binding the contract method 0xbc7d679d.
//
// Solidity: function disableQuoteDeposit() returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) DisableQuoteDeposit() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.DisableQuoteDeposit(&_DodoV1Pool.TransactOpts)
}

// DisableTrading is a paid mutator transaction binding the contract method 0x17700f01.
//
// Solidity: function disableTrading() returns()
func (_DodoV1Pool *DodoV1PoolTransactor) DisableTrading(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "disableTrading")
}

// DisableTrading is a paid mutator transaction binding the contract method 0x17700f01.
//
// Solidity: function disableTrading() returns()
func (_DodoV1Pool *DodoV1PoolSession) DisableTrading() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.DisableTrading(&_DodoV1Pool.TransactOpts)
}

// DisableTrading is a paid mutator transaction binding the contract method 0x17700f01.
//
// Solidity: function disableTrading() returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) DisableTrading() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.DisableTrading(&_DodoV1Pool.TransactOpts)
}

// DonateBaseToken is a paid mutator transaction binding the contract method 0xed0aa428.
//
// Solidity: function donateBaseToken(uint256 amount) returns()
func (_DodoV1Pool *DodoV1PoolTransactor) DonateBaseToken(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "donateBaseToken", amount)
}

// DonateBaseToken is a paid mutator transaction binding the contract method 0xed0aa428.
//
// Solidity: function donateBaseToken(uint256 amount) returns()
func (_DodoV1Pool *DodoV1PoolSession) DonateBaseToken(amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.DonateBaseToken(&_DodoV1Pool.TransactOpts, amount)
}

// DonateBaseToken is a paid mutator transaction binding the contract method 0xed0aa428.
//
// Solidity: function donateBaseToken(uint256 amount) returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) DonateBaseToken(amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.DonateBaseToken(&_DodoV1Pool.TransactOpts, amount)
}

// DonateQuoteToken is a paid mutator transaction binding the contract method 0x387b0c11.
//
// Solidity: function donateQuoteToken(uint256 amount) returns()
func (_DodoV1Pool *DodoV1PoolTransactor) DonateQuoteToken(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "donateQuoteToken", amount)
}

// DonateQuoteToken is a paid mutator transaction binding the contract method 0x387b0c11.
//
// Solidity: function donateQuoteToken(uint256 amount) returns()
func (_DodoV1Pool *DodoV1PoolSession) DonateQuoteToken(amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.DonateQuoteToken(&_DodoV1Pool.TransactOpts, amount)
}

// DonateQuoteToken is a paid mutator transaction binding the contract method 0x387b0c11.
//
// Solidity: function donateQuoteToken(uint256 amount) returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) DonateQuoteToken(amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.DonateQuoteToken(&_DodoV1Pool.TransactOpts, amount)
}

// EnableBaseDeposit is a paid mutator transaction binding the contract method 0x1184d8be.
//
// Solidity: function enableBaseDeposit() returns()
func (_DodoV1Pool *DodoV1PoolTransactor) EnableBaseDeposit(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "enableBaseDeposit")
}

// EnableBaseDeposit is a paid mutator transaction binding the contract method 0x1184d8be.
//
// Solidity: function enableBaseDeposit() returns()
func (_DodoV1Pool *DodoV1PoolSession) EnableBaseDeposit() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.EnableBaseDeposit(&_DodoV1Pool.TransactOpts)
}

// EnableBaseDeposit is a paid mutator transaction binding the contract method 0x1184d8be.
//
// Solidity: function enableBaseDeposit() returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) EnableBaseDeposit() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.EnableBaseDeposit(&_DodoV1Pool.TransactOpts)
}

// EnableQuoteDeposit is a paid mutator transaction binding the contract method 0x36ac41a8.
//
// Solidity: function enableQuoteDeposit() returns()
func (_DodoV1Pool *DodoV1PoolTransactor) EnableQuoteDeposit(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "enableQuoteDeposit")
}

// EnableQuoteDeposit is a paid mutator transaction binding the contract method 0x36ac41a8.
//
// Solidity: function enableQuoteDeposit() returns()
func (_DodoV1Pool *DodoV1PoolSession) EnableQuoteDeposit() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.EnableQuoteDeposit(&_DodoV1Pool.TransactOpts)
}

// EnableQuoteDeposit is a paid mutator transaction binding the contract method 0x36ac41a8.
//
// Solidity: function enableQuoteDeposit() returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) EnableQuoteDeposit() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.EnableQuoteDeposit(&_DodoV1Pool.TransactOpts)
}

// EnableTrading is a paid mutator transaction binding the contract method 0x8a8c523c.
//
// Solidity: function enableTrading() returns()
func (_DodoV1Pool *DodoV1PoolTransactor) EnableTrading(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "enableTrading")
}

// EnableTrading is a paid mutator transaction binding the contract method 0x8a8c523c.
//
// Solidity: function enableTrading() returns()
func (_DodoV1Pool *DodoV1PoolSession) EnableTrading() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.EnableTrading(&_DodoV1Pool.TransactOpts)
}

// EnableTrading is a paid mutator transaction binding the contract method 0x8a8c523c.
//
// Solidity: function enableTrading() returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) EnableTrading() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.EnableTrading(&_DodoV1Pool.TransactOpts)
}

// FinalSettlement is a paid mutator transaction binding the contract method 0x648a4fac.
//
// Solidity: function finalSettlement() returns()
func (_DodoV1Pool *DodoV1PoolTransactor) FinalSettlement(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "finalSettlement")
}

// FinalSettlement is a paid mutator transaction binding the contract method 0x648a4fac.
//
// Solidity: function finalSettlement() returns()
func (_DodoV1Pool *DodoV1PoolSession) FinalSettlement() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.FinalSettlement(&_DodoV1Pool.TransactOpts)
}

// FinalSettlement is a paid mutator transaction binding the contract method 0x648a4fac.
//
// Solidity: function finalSettlement() returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) FinalSettlement() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.FinalSettlement(&_DodoV1Pool.TransactOpts)
}

// Init is a paid mutator transaction binding the contract method 0xf00f9a09.
//
// Solidity: function init(address owner, address supervisor, address maintainer, address baseToken, address quoteToken, address oracle, uint256 lpFeeRate, uint256 mtFeeRate, uint256 k, uint256 gasPriceLimit) returns()
func (_DodoV1Pool *DodoV1PoolTransactor) Init(opts *bind.TransactOpts, owner common.Address, supervisor common.Address, maintainer common.Address, baseToken common.Address, quoteToken common.Address, oracle common.Address, lpFeeRate *big.Int, mtFeeRate *big.Int, k *big.Int, gasPriceLimit *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "init", owner, supervisor, maintainer, baseToken, quoteToken, oracle, lpFeeRate, mtFeeRate, k, gasPriceLimit)
}

// Init is a paid mutator transaction binding the contract method 0xf00f9a09.
//
// Solidity: function init(address owner, address supervisor, address maintainer, address baseToken, address quoteToken, address oracle, uint256 lpFeeRate, uint256 mtFeeRate, uint256 k, uint256 gasPriceLimit) returns()
func (_DodoV1Pool *DodoV1PoolSession) Init(owner common.Address, supervisor common.Address, maintainer common.Address, baseToken common.Address, quoteToken common.Address, oracle common.Address, lpFeeRate *big.Int, mtFeeRate *big.Int, k *big.Int, gasPriceLimit *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.Init(&_DodoV1Pool.TransactOpts, owner, supervisor, maintainer, baseToken, quoteToken, oracle, lpFeeRate, mtFeeRate, k, gasPriceLimit)
}

// Init is a paid mutator transaction binding the contract method 0xf00f9a09.
//
// Solidity: function init(address owner, address supervisor, address maintainer, address baseToken, address quoteToken, address oracle, uint256 lpFeeRate, uint256 mtFeeRate, uint256 k, uint256 gasPriceLimit) returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) Init(owner common.Address, supervisor common.Address, maintainer common.Address, baseToken common.Address, quoteToken common.Address, oracle common.Address, lpFeeRate *big.Int, mtFeeRate *big.Int, k *big.Int, gasPriceLimit *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.Init(&_DodoV1Pool.TransactOpts, owner, supervisor, maintainer, baseToken, quoteToken, oracle, lpFeeRate, mtFeeRate, k, gasPriceLimit)
}

// Retrieve is a paid mutator transaction binding the contract method 0xc3a2a665.
//
// Solidity: function retrieve(address token, uint256 amount) returns()
func (_DodoV1Pool *DodoV1PoolTransactor) Retrieve(opts *bind.TransactOpts, token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "retrieve", token, amount)
}

// Retrieve is a paid mutator transaction binding the contract method 0xc3a2a665.
//
// Solidity: function retrieve(address token, uint256 amount) returns()
func (_DodoV1Pool *DodoV1PoolSession) Retrieve(token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.Retrieve(&_DodoV1Pool.TransactOpts, token, amount)
}

// Retrieve is a paid mutator transaction binding the contract method 0xc3a2a665.
//
// Solidity: function retrieve(address token, uint256 amount) returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) Retrieve(token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.Retrieve(&_DodoV1Pool.TransactOpts, token, amount)
}

// SellBaseToken is a paid mutator transaction binding the contract method 0x8dae7333.
//
// Solidity: function sellBaseToken(uint256 amount, uint256 minReceiveQuote, bytes data) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactor) SellBaseToken(opts *bind.TransactOpts, amount *big.Int, minReceiveQuote *big.Int, data []byte) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "sellBaseToken", amount, minReceiveQuote, data)
}

// SellBaseToken is a paid mutator transaction binding the contract method 0x8dae7333.
//
// Solidity: function sellBaseToken(uint256 amount, uint256 minReceiveQuote, bytes data) returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) SellBaseToken(amount *big.Int, minReceiveQuote *big.Int, data []byte) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.SellBaseToken(&_DodoV1Pool.TransactOpts, amount, minReceiveQuote, data)
}

// SellBaseToken is a paid mutator transaction binding the contract method 0x8dae7333.
//
// Solidity: function sellBaseToken(uint256 amount, uint256 minReceiveQuote, bytes data) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactorSession) SellBaseToken(amount *big.Int, minReceiveQuote *big.Int, data []byte) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.SellBaseToken(&_DodoV1Pool.TransactOpts, amount, minReceiveQuote, data)
}

// SetGasPriceLimit is a paid mutator transaction binding the contract method 0x09231602.
//
// Solidity: function setGasPriceLimit(uint256 newGasPriceLimit) returns()
func (_DodoV1Pool *DodoV1PoolTransactor) SetGasPriceLimit(opts *bind.TransactOpts, newGasPriceLimit *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "setGasPriceLimit", newGasPriceLimit)
}

// SetGasPriceLimit is a paid mutator transaction binding the contract method 0x09231602.
//
// Solidity: function setGasPriceLimit(uint256 newGasPriceLimit) returns()
func (_DodoV1Pool *DodoV1PoolSession) SetGasPriceLimit(newGasPriceLimit *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.SetGasPriceLimit(&_DodoV1Pool.TransactOpts, newGasPriceLimit)
}

// SetGasPriceLimit is a paid mutator transaction binding the contract method 0x09231602.
//
// Solidity: function setGasPriceLimit(uint256 newGasPriceLimit) returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) SetGasPriceLimit(newGasPriceLimit *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.SetGasPriceLimit(&_DodoV1Pool.TransactOpts, newGasPriceLimit)
}

// SetK is a paid mutator transaction binding the contract method 0x67de8be9.
//
// Solidity: function setK(uint256 newK) returns()
func (_DodoV1Pool *DodoV1PoolTransactor) SetK(opts *bind.TransactOpts, newK *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "setK", newK)
}

// SetK is a paid mutator transaction binding the contract method 0x67de8be9.
//
// Solidity: function setK(uint256 newK) returns()
func (_DodoV1Pool *DodoV1PoolSession) SetK(newK *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.SetK(&_DodoV1Pool.TransactOpts, newK)
}

// SetK is a paid mutator transaction binding the contract method 0x67de8be9.
//
// Solidity: function setK(uint256 newK) returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) SetK(newK *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.SetK(&_DodoV1Pool.TransactOpts, newK)
}

// SetLiquidityProviderFeeRate is a paid mutator transaction binding the contract method 0x5bb7552a.
//
// Solidity: function setLiquidityProviderFeeRate(uint256 newLiquidityPorviderFeeRate) returns()
func (_DodoV1Pool *DodoV1PoolTransactor) SetLiquidityProviderFeeRate(opts *bind.TransactOpts, newLiquidityPorviderFeeRate *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "setLiquidityProviderFeeRate", newLiquidityPorviderFeeRate)
}

// SetLiquidityProviderFeeRate is a paid mutator transaction binding the contract method 0x5bb7552a.
//
// Solidity: function setLiquidityProviderFeeRate(uint256 newLiquidityPorviderFeeRate) returns()
func (_DodoV1Pool *DodoV1PoolSession) SetLiquidityProviderFeeRate(newLiquidityPorviderFeeRate *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.SetLiquidityProviderFeeRate(&_DodoV1Pool.TransactOpts, newLiquidityPorviderFeeRate)
}

// SetLiquidityProviderFeeRate is a paid mutator transaction binding the contract method 0x5bb7552a.
//
// Solidity: function setLiquidityProviderFeeRate(uint256 newLiquidityPorviderFeeRate) returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) SetLiquidityProviderFeeRate(newLiquidityPorviderFeeRate *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.SetLiquidityProviderFeeRate(&_DodoV1Pool.TransactOpts, newLiquidityPorviderFeeRate)
}

// SetMaintainer is a paid mutator transaction binding the contract method 0x13ea5d29.
//
// Solidity: function setMaintainer(address newMaintainer) returns()
func (_DodoV1Pool *DodoV1PoolTransactor) SetMaintainer(opts *bind.TransactOpts, newMaintainer common.Address) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "setMaintainer", newMaintainer)
}

// SetMaintainer is a paid mutator transaction binding the contract method 0x13ea5d29.
//
// Solidity: function setMaintainer(address newMaintainer) returns()
func (_DodoV1Pool *DodoV1PoolSession) SetMaintainer(newMaintainer common.Address) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.SetMaintainer(&_DodoV1Pool.TransactOpts, newMaintainer)
}

// SetMaintainer is a paid mutator transaction binding the contract method 0x13ea5d29.
//
// Solidity: function setMaintainer(address newMaintainer) returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) SetMaintainer(newMaintainer common.Address) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.SetMaintainer(&_DodoV1Pool.TransactOpts, newMaintainer)
}

// SetMaintainerFeeRate is a paid mutator transaction binding the contract method 0xf2220416.
//
// Solidity: function setMaintainerFeeRate(uint256 newMaintainerFeeRate) returns()
func (_DodoV1Pool *DodoV1PoolTransactor) SetMaintainerFeeRate(opts *bind.TransactOpts, newMaintainerFeeRate *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "setMaintainerFeeRate", newMaintainerFeeRate)
}

// SetMaintainerFeeRate is a paid mutator transaction binding the contract method 0xf2220416.
//
// Solidity: function setMaintainerFeeRate(uint256 newMaintainerFeeRate) returns()
func (_DodoV1Pool *DodoV1PoolSession) SetMaintainerFeeRate(newMaintainerFeeRate *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.SetMaintainerFeeRate(&_DodoV1Pool.TransactOpts, newMaintainerFeeRate)
}

// SetMaintainerFeeRate is a paid mutator transaction binding the contract method 0xf2220416.
//
// Solidity: function setMaintainerFeeRate(uint256 newMaintainerFeeRate) returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) SetMaintainerFeeRate(newMaintainerFeeRate *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.SetMaintainerFeeRate(&_DodoV1Pool.TransactOpts, newMaintainerFeeRate)
}

// SetOracle is a paid mutator transaction binding the contract method 0x7adbf973.
//
// Solidity: function setOracle(address newOracle) returns()
func (_DodoV1Pool *DodoV1PoolTransactor) SetOracle(opts *bind.TransactOpts, newOracle common.Address) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "setOracle", newOracle)
}

// SetOracle is a paid mutator transaction binding the contract method 0x7adbf973.
//
// Solidity: function setOracle(address newOracle) returns()
func (_DodoV1Pool *DodoV1PoolSession) SetOracle(newOracle common.Address) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.SetOracle(&_DodoV1Pool.TransactOpts, newOracle)
}

// SetOracle is a paid mutator transaction binding the contract method 0x7adbf973.
//
// Solidity: function setOracle(address newOracle) returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) SetOracle(newOracle common.Address) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.SetOracle(&_DodoV1Pool.TransactOpts, newOracle)
}

// SetSupervisor is a paid mutator transaction binding the contract method 0x9299eb30.
//
// Solidity: function setSupervisor(address newSupervisor) returns()
func (_DodoV1Pool *DodoV1PoolTransactor) SetSupervisor(opts *bind.TransactOpts, newSupervisor common.Address) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "setSupervisor", newSupervisor)
}

// SetSupervisor is a paid mutator transaction binding the contract method 0x9299eb30.
//
// Solidity: function setSupervisor(address newSupervisor) returns()
func (_DodoV1Pool *DodoV1PoolSession) SetSupervisor(newSupervisor common.Address) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.SetSupervisor(&_DodoV1Pool.TransactOpts, newSupervisor)
}

// SetSupervisor is a paid mutator transaction binding the contract method 0x9299eb30.
//
// Solidity: function setSupervisor(address newSupervisor) returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) SetSupervisor(newSupervisor common.Address) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.SetSupervisor(&_DodoV1Pool.TransactOpts, newSupervisor)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_DodoV1Pool *DodoV1PoolTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_DodoV1Pool *DodoV1PoolSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.TransferOwnership(&_DodoV1Pool.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_DodoV1Pool *DodoV1PoolTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.TransferOwnership(&_DodoV1Pool.TransactOpts, newOwner)
}

// WithdrawAllBase is a paid mutator transaction binding the contract method 0xd47eaa37.
//
// Solidity: function withdrawAllBase() returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactor) WithdrawAllBase(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "withdrawAllBase")
}

// WithdrawAllBase is a paid mutator transaction binding the contract method 0xd47eaa37.
//
// Solidity: function withdrawAllBase() returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) WithdrawAllBase() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.WithdrawAllBase(&_DodoV1Pool.TransactOpts)
}

// WithdrawAllBase is a paid mutator transaction binding the contract method 0xd47eaa37.
//
// Solidity: function withdrawAllBase() returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactorSession) WithdrawAllBase() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.WithdrawAllBase(&_DodoV1Pool.TransactOpts)
}

// WithdrawAllBaseTo is a paid mutator transaction binding the contract method 0x1e34b9cc.
//
// Solidity: function withdrawAllBaseTo(address to) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactor) WithdrawAllBaseTo(opts *bind.TransactOpts, to common.Address) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "withdrawAllBaseTo", to)
}

// WithdrawAllBaseTo is a paid mutator transaction binding the contract method 0x1e34b9cc.
//
// Solidity: function withdrawAllBaseTo(address to) returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) WithdrawAllBaseTo(to common.Address) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.WithdrawAllBaseTo(&_DodoV1Pool.TransactOpts, to)
}

// WithdrawAllBaseTo is a paid mutator transaction binding the contract method 0x1e34b9cc.
//
// Solidity: function withdrawAllBaseTo(address to) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactorSession) WithdrawAllBaseTo(to common.Address) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.WithdrawAllBaseTo(&_DodoV1Pool.TransactOpts, to)
}

// WithdrawAllQuote is a paid mutator transaction binding the contract method 0xc59203af.
//
// Solidity: function withdrawAllQuote() returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactor) WithdrawAllQuote(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "withdrawAllQuote")
}

// WithdrawAllQuote is a paid mutator transaction binding the contract method 0xc59203af.
//
// Solidity: function withdrawAllQuote() returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) WithdrawAllQuote() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.WithdrawAllQuote(&_DodoV1Pool.TransactOpts)
}

// WithdrawAllQuote is a paid mutator transaction binding the contract method 0xc59203af.
//
// Solidity: function withdrawAllQuote() returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactorSession) WithdrawAllQuote() (*types.Transaction, error) {
	return _DodoV1Pool.Contract.WithdrawAllQuote(&_DodoV1Pool.TransactOpts)
}

// WithdrawAllQuoteTo is a paid mutator transaction binding the contract method 0x04512dc4.
//
// Solidity: function withdrawAllQuoteTo(address to) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactor) WithdrawAllQuoteTo(opts *bind.TransactOpts, to common.Address) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "withdrawAllQuoteTo", to)
}

// WithdrawAllQuoteTo is a paid mutator transaction binding the contract method 0x04512dc4.
//
// Solidity: function withdrawAllQuoteTo(address to) returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) WithdrawAllQuoteTo(to common.Address) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.WithdrawAllQuoteTo(&_DodoV1Pool.TransactOpts, to)
}

// WithdrawAllQuoteTo is a paid mutator transaction binding the contract method 0x04512dc4.
//
// Solidity: function withdrawAllQuoteTo(address to) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactorSession) WithdrawAllQuoteTo(to common.Address) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.WithdrawAllQuoteTo(&_DodoV1Pool.TransactOpts, to)
}

// WithdrawBase is a paid mutator transaction binding the contract method 0xf98bea15.
//
// Solidity: function withdrawBase(uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactor) WithdrawBase(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "withdrawBase", amount)
}

// WithdrawBase is a paid mutator transaction binding the contract method 0xf98bea15.
//
// Solidity: function withdrawBase(uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) WithdrawBase(amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.WithdrawBase(&_DodoV1Pool.TransactOpts, amount)
}

// WithdrawBase is a paid mutator transaction binding the contract method 0xf98bea15.
//
// Solidity: function withdrawBase(uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactorSession) WithdrawBase(amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.WithdrawBase(&_DodoV1Pool.TransactOpts, amount)
}

// WithdrawBaseTo is a paid mutator transaction binding the contract method 0x947cf92b.
//
// Solidity: function withdrawBaseTo(address to, uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactor) WithdrawBaseTo(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "withdrawBaseTo", to, amount)
}

// WithdrawBaseTo is a paid mutator transaction binding the contract method 0x947cf92b.
//
// Solidity: function withdrawBaseTo(address to, uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) WithdrawBaseTo(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.WithdrawBaseTo(&_DodoV1Pool.TransactOpts, to, amount)
}

// WithdrawBaseTo is a paid mutator transaction binding the contract method 0x947cf92b.
//
// Solidity: function withdrawBaseTo(address to, uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactorSession) WithdrawBaseTo(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.WithdrawBaseTo(&_DodoV1Pool.TransactOpts, to, amount)
}

// WithdrawQuote is a paid mutator transaction binding the contract method 0xc0a5f6ff.
//
// Solidity: function withdrawQuote(uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactor) WithdrawQuote(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "withdrawQuote", amount)
}

// WithdrawQuote is a paid mutator transaction binding the contract method 0xc0a5f6ff.
//
// Solidity: function withdrawQuote(uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) WithdrawQuote(amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.WithdrawQuote(&_DodoV1Pool.TransactOpts, amount)
}

// WithdrawQuote is a paid mutator transaction binding the contract method 0xc0a5f6ff.
//
// Solidity: function withdrawQuote(uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactorSession) WithdrawQuote(amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.WithdrawQuote(&_DodoV1Pool.TransactOpts, amount)
}

// WithdrawQuoteTo is a paid mutator transaction binding the contract method 0x108db744.
//
// Solidity: function withdrawQuoteTo(address to, uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactor) WithdrawQuoteTo(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.contract.Transact(opts, "withdrawQuoteTo", to, amount)
}

// WithdrawQuoteTo is a paid mutator transaction binding the contract method 0x108db744.
//
// Solidity: function withdrawQuoteTo(address to, uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolSession) WithdrawQuoteTo(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.WithdrawQuoteTo(&_DodoV1Pool.TransactOpts, to, amount)
}

// WithdrawQuoteTo is a paid mutator transaction binding the contract method 0x108db744.
//
// Solidity: function withdrawQuoteTo(address to, uint256 amount) returns(uint256)
func (_DodoV1Pool *DodoV1PoolTransactorSession) WithdrawQuoteTo(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV1Pool.Contract.WithdrawQuoteTo(&_DodoV1Pool.TransactOpts, to, amount)
}

// DodoV1PoolBuyBaseTokenIterator is returned from FilterBuyBaseToken and is used to iterate over the raw logs and unpacked data for BuyBaseToken events raised by the DodoV1Pool contract.
type DodoV1PoolBuyBaseTokenIterator struct {
	Event *DodoV1PoolBuyBaseToken // Event containing the contract specifics and raw log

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
func (it *DodoV1PoolBuyBaseTokenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV1PoolBuyBaseToken)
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
		it.Event = new(DodoV1PoolBuyBaseToken)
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
func (it *DodoV1PoolBuyBaseTokenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV1PoolBuyBaseTokenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV1PoolBuyBaseToken represents a BuyBaseToken event raised by the DodoV1Pool contract.
type DodoV1PoolBuyBaseToken struct {
	Buyer       common.Address
	ReceiveBase *big.Int
	PayQuote    *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterBuyBaseToken is a free log retrieval operation binding the contract event 0xe93ad76094f247c0dafc1c61adc2187de1ac2738f7a3b49cb20b2263420251a3.
//
// Solidity: event BuyBaseToken(address indexed buyer, uint256 receiveBase, uint256 payQuote)
func (_DodoV1Pool *DodoV1PoolFilterer) FilterBuyBaseToken(opts *bind.FilterOpts, buyer []common.Address) (*DodoV1PoolBuyBaseTokenIterator, error) {

	var buyerRule []interface{}
	for _, buyerItem := range buyer {
		buyerRule = append(buyerRule, buyerItem)
	}

	logs, sub, err := _DodoV1Pool.contract.FilterLogs(opts, "BuyBaseToken", buyerRule)
	if err != nil {
		return nil, err
	}
	return &DodoV1PoolBuyBaseTokenIterator{contract: _DodoV1Pool.contract, event: "BuyBaseToken", logs: logs, sub: sub}, nil
}

// WatchBuyBaseToken is a free log subscription operation binding the contract event 0xe93ad76094f247c0dafc1c61adc2187de1ac2738f7a3b49cb20b2263420251a3.
//
// Solidity: event BuyBaseToken(address indexed buyer, uint256 receiveBase, uint256 payQuote)
func (_DodoV1Pool *DodoV1PoolFilterer) WatchBuyBaseToken(opts *bind.WatchOpts, sink chan<- *DodoV1PoolBuyBaseToken, buyer []common.Address) (event.Subscription, error) {

	var buyerRule []interface{}
	for _, buyerItem := range buyer {
		buyerRule = append(buyerRule, buyerItem)
	}

	logs, sub, err := _DodoV1Pool.contract.WatchLogs(opts, "BuyBaseToken", buyerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV1PoolBuyBaseToken)
				if err := _DodoV1Pool.contract.UnpackLog(event, "BuyBaseToken", log); err != nil {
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

// ParseBuyBaseToken is a log parse operation binding the contract event 0xe93ad76094f247c0dafc1c61adc2187de1ac2738f7a3b49cb20b2263420251a3.
//
// Solidity: event BuyBaseToken(address indexed buyer, uint256 receiveBase, uint256 payQuote)
func (_DodoV1Pool *DodoV1PoolFilterer) ParseBuyBaseToken(log types.Log) (*DodoV1PoolBuyBaseToken, error) {
	event := new(DodoV1PoolBuyBaseToken)
	if err := _DodoV1Pool.contract.UnpackLog(event, "BuyBaseToken", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV1PoolChargeMaintainerFeeIterator is returned from FilterChargeMaintainerFee and is used to iterate over the raw logs and unpacked data for ChargeMaintainerFee events raised by the DodoV1Pool contract.
type DodoV1PoolChargeMaintainerFeeIterator struct {
	Event *DodoV1PoolChargeMaintainerFee // Event containing the contract specifics and raw log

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
func (it *DodoV1PoolChargeMaintainerFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV1PoolChargeMaintainerFee)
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
		it.Event = new(DodoV1PoolChargeMaintainerFee)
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
func (it *DodoV1PoolChargeMaintainerFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV1PoolChargeMaintainerFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV1PoolChargeMaintainerFee represents a ChargeMaintainerFee event raised by the DodoV1Pool contract.
type DodoV1PoolChargeMaintainerFee struct {
	Maintainer  common.Address
	IsBaseToken bool
	Amount      *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterChargeMaintainerFee is a free log retrieval operation binding the contract event 0xe4fed5362e2669c70e5da5a18942d1e617d8917f6adc0164d9668bd3a6d0cebe.
//
// Solidity: event ChargeMaintainerFee(address indexed maintainer, bool isBaseToken, uint256 amount)
func (_DodoV1Pool *DodoV1PoolFilterer) FilterChargeMaintainerFee(opts *bind.FilterOpts, maintainer []common.Address) (*DodoV1PoolChargeMaintainerFeeIterator, error) {

	var maintainerRule []interface{}
	for _, maintainerItem := range maintainer {
		maintainerRule = append(maintainerRule, maintainerItem)
	}

	logs, sub, err := _DodoV1Pool.contract.FilterLogs(opts, "ChargeMaintainerFee", maintainerRule)
	if err != nil {
		return nil, err
	}
	return &DodoV1PoolChargeMaintainerFeeIterator{contract: _DodoV1Pool.contract, event: "ChargeMaintainerFee", logs: logs, sub: sub}, nil
}

// WatchChargeMaintainerFee is a free log subscription operation binding the contract event 0xe4fed5362e2669c70e5da5a18942d1e617d8917f6adc0164d9668bd3a6d0cebe.
//
// Solidity: event ChargeMaintainerFee(address indexed maintainer, bool isBaseToken, uint256 amount)
func (_DodoV1Pool *DodoV1PoolFilterer) WatchChargeMaintainerFee(opts *bind.WatchOpts, sink chan<- *DodoV1PoolChargeMaintainerFee, maintainer []common.Address) (event.Subscription, error) {

	var maintainerRule []interface{}
	for _, maintainerItem := range maintainer {
		maintainerRule = append(maintainerRule, maintainerItem)
	}

	logs, sub, err := _DodoV1Pool.contract.WatchLogs(opts, "ChargeMaintainerFee", maintainerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV1PoolChargeMaintainerFee)
				if err := _DodoV1Pool.contract.UnpackLog(event, "ChargeMaintainerFee", log); err != nil {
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

// ParseChargeMaintainerFee is a log parse operation binding the contract event 0xe4fed5362e2669c70e5da5a18942d1e617d8917f6adc0164d9668bd3a6d0cebe.
//
// Solidity: event ChargeMaintainerFee(address indexed maintainer, bool isBaseToken, uint256 amount)
func (_DodoV1Pool *DodoV1PoolFilterer) ParseChargeMaintainerFee(log types.Log) (*DodoV1PoolChargeMaintainerFee, error) {
	event := new(DodoV1PoolChargeMaintainerFee)
	if err := _DodoV1Pool.contract.UnpackLog(event, "ChargeMaintainerFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV1PoolChargePenaltyIterator is returned from FilterChargePenalty and is used to iterate over the raw logs and unpacked data for ChargePenalty events raised by the DodoV1Pool contract.
type DodoV1PoolChargePenaltyIterator struct {
	Event *DodoV1PoolChargePenalty // Event containing the contract specifics and raw log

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
func (it *DodoV1PoolChargePenaltyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV1PoolChargePenalty)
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
		it.Event = new(DodoV1PoolChargePenalty)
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
func (it *DodoV1PoolChargePenaltyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV1PoolChargePenaltyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV1PoolChargePenalty represents a ChargePenalty event raised by the DodoV1Pool contract.
type DodoV1PoolChargePenalty struct {
	Payer       common.Address
	IsBaseToken bool
	Amount      *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterChargePenalty is a free log retrieval operation binding the contract event 0x581f351e2bdb9fa9021bb2a24def989f06ac236f8a92aac14bcbc618ddf3826a.
//
// Solidity: event ChargePenalty(address indexed payer, bool isBaseToken, uint256 amount)
func (_DodoV1Pool *DodoV1PoolFilterer) FilterChargePenalty(opts *bind.FilterOpts, payer []common.Address) (*DodoV1PoolChargePenaltyIterator, error) {

	var payerRule []interface{}
	for _, payerItem := range payer {
		payerRule = append(payerRule, payerItem)
	}

	logs, sub, err := _DodoV1Pool.contract.FilterLogs(opts, "ChargePenalty", payerRule)
	if err != nil {
		return nil, err
	}
	return &DodoV1PoolChargePenaltyIterator{contract: _DodoV1Pool.contract, event: "ChargePenalty", logs: logs, sub: sub}, nil
}

// WatchChargePenalty is a free log subscription operation binding the contract event 0x581f351e2bdb9fa9021bb2a24def989f06ac236f8a92aac14bcbc618ddf3826a.
//
// Solidity: event ChargePenalty(address indexed payer, bool isBaseToken, uint256 amount)
func (_DodoV1Pool *DodoV1PoolFilterer) WatchChargePenalty(opts *bind.WatchOpts, sink chan<- *DodoV1PoolChargePenalty, payer []common.Address) (event.Subscription, error) {

	var payerRule []interface{}
	for _, payerItem := range payer {
		payerRule = append(payerRule, payerItem)
	}

	logs, sub, err := _DodoV1Pool.contract.WatchLogs(opts, "ChargePenalty", payerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV1PoolChargePenalty)
				if err := _DodoV1Pool.contract.UnpackLog(event, "ChargePenalty", log); err != nil {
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

// ParseChargePenalty is a log parse operation binding the contract event 0x581f351e2bdb9fa9021bb2a24def989f06ac236f8a92aac14bcbc618ddf3826a.
//
// Solidity: event ChargePenalty(address indexed payer, bool isBaseToken, uint256 amount)
func (_DodoV1Pool *DodoV1PoolFilterer) ParseChargePenalty(log types.Log) (*DodoV1PoolChargePenalty, error) {
	event := new(DodoV1PoolChargePenalty)
	if err := _DodoV1Pool.contract.UnpackLog(event, "ChargePenalty", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV1PoolClaimAssetsIterator is returned from FilterClaimAssets and is used to iterate over the raw logs and unpacked data for ClaimAssets events raised by the DodoV1Pool contract.
type DodoV1PoolClaimAssetsIterator struct {
	Event *DodoV1PoolClaimAssets // Event containing the contract specifics and raw log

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
func (it *DodoV1PoolClaimAssetsIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV1PoolClaimAssets)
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
		it.Event = new(DodoV1PoolClaimAssets)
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
func (it *DodoV1PoolClaimAssetsIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV1PoolClaimAssetsIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV1PoolClaimAssets represents a ClaimAssets event raised by the DodoV1Pool contract.
type DodoV1PoolClaimAssets struct {
	User             common.Address
	BaseTokenAmount  *big.Int
	QuoteTokenAmount *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterClaimAssets is a free log retrieval operation binding the contract event 0xbe5f7fe66d16c6a87bb5b8b08a96634fe4f1c2bac9e5e413efe41a782d4d0c43.
//
// Solidity: event ClaimAssets(address indexed user, uint256 baseTokenAmount, uint256 quoteTokenAmount)
func (_DodoV1Pool *DodoV1PoolFilterer) FilterClaimAssets(opts *bind.FilterOpts, user []common.Address) (*DodoV1PoolClaimAssetsIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _DodoV1Pool.contract.FilterLogs(opts, "ClaimAssets", userRule)
	if err != nil {
		return nil, err
	}
	return &DodoV1PoolClaimAssetsIterator{contract: _DodoV1Pool.contract, event: "ClaimAssets", logs: logs, sub: sub}, nil
}

// WatchClaimAssets is a free log subscription operation binding the contract event 0xbe5f7fe66d16c6a87bb5b8b08a96634fe4f1c2bac9e5e413efe41a782d4d0c43.
//
// Solidity: event ClaimAssets(address indexed user, uint256 baseTokenAmount, uint256 quoteTokenAmount)
func (_DodoV1Pool *DodoV1PoolFilterer) WatchClaimAssets(opts *bind.WatchOpts, sink chan<- *DodoV1PoolClaimAssets, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _DodoV1Pool.contract.WatchLogs(opts, "ClaimAssets", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV1PoolClaimAssets)
				if err := _DodoV1Pool.contract.UnpackLog(event, "ClaimAssets", log); err != nil {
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

// ParseClaimAssets is a log parse operation binding the contract event 0xbe5f7fe66d16c6a87bb5b8b08a96634fe4f1c2bac9e5e413efe41a782d4d0c43.
//
// Solidity: event ClaimAssets(address indexed user, uint256 baseTokenAmount, uint256 quoteTokenAmount)
func (_DodoV1Pool *DodoV1PoolFilterer) ParseClaimAssets(log types.Log) (*DodoV1PoolClaimAssets, error) {
	event := new(DodoV1PoolClaimAssets)
	if err := _DodoV1Pool.contract.UnpackLog(event, "ClaimAssets", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV1PoolDepositIterator is returned from FilterDeposit and is used to iterate over the raw logs and unpacked data for Deposit events raised by the DodoV1Pool contract.
type DodoV1PoolDepositIterator struct {
	Event *DodoV1PoolDeposit // Event containing the contract specifics and raw log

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
func (it *DodoV1PoolDepositIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV1PoolDeposit)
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
		it.Event = new(DodoV1PoolDeposit)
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
func (it *DodoV1PoolDepositIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV1PoolDepositIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV1PoolDeposit represents a Deposit event raised by the DodoV1Pool contract.
type DodoV1PoolDeposit struct {
	Payer         common.Address
	Receiver      common.Address
	IsBaseToken   bool
	Amount        *big.Int
	LpTokenAmount *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterDeposit is a free log retrieval operation binding the contract event 0x18081cde2fa64894914e1080b98cca17bb6d1acf633e57f6e26ebdb945ad830b.
//
// Solidity: event Deposit(address indexed payer, address indexed receiver, bool isBaseToken, uint256 amount, uint256 lpTokenAmount)
func (_DodoV1Pool *DodoV1PoolFilterer) FilterDeposit(opts *bind.FilterOpts, payer []common.Address, receiver []common.Address) (*DodoV1PoolDepositIterator, error) {

	var payerRule []interface{}
	for _, payerItem := range payer {
		payerRule = append(payerRule, payerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _DodoV1Pool.contract.FilterLogs(opts, "Deposit", payerRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &DodoV1PoolDepositIterator{contract: _DodoV1Pool.contract, event: "Deposit", logs: logs, sub: sub}, nil
}

// WatchDeposit is a free log subscription operation binding the contract event 0x18081cde2fa64894914e1080b98cca17bb6d1acf633e57f6e26ebdb945ad830b.
//
// Solidity: event Deposit(address indexed payer, address indexed receiver, bool isBaseToken, uint256 amount, uint256 lpTokenAmount)
func (_DodoV1Pool *DodoV1PoolFilterer) WatchDeposit(opts *bind.WatchOpts, sink chan<- *DodoV1PoolDeposit, payer []common.Address, receiver []common.Address) (event.Subscription, error) {

	var payerRule []interface{}
	for _, payerItem := range payer {
		payerRule = append(payerRule, payerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _DodoV1Pool.contract.WatchLogs(opts, "Deposit", payerRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV1PoolDeposit)
				if err := _DodoV1Pool.contract.UnpackLog(event, "Deposit", log); err != nil {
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

// ParseDeposit is a log parse operation binding the contract event 0x18081cde2fa64894914e1080b98cca17bb6d1acf633e57f6e26ebdb945ad830b.
//
// Solidity: event Deposit(address indexed payer, address indexed receiver, bool isBaseToken, uint256 amount, uint256 lpTokenAmount)
func (_DodoV1Pool *DodoV1PoolFilterer) ParseDeposit(log types.Log) (*DodoV1PoolDeposit, error) {
	event := new(DodoV1PoolDeposit)
	if err := _DodoV1Pool.contract.UnpackLog(event, "Deposit", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV1PoolDonateIterator is returned from FilterDonate and is used to iterate over the raw logs and unpacked data for Donate events raised by the DodoV1Pool contract.
type DodoV1PoolDonateIterator struct {
	Event *DodoV1PoolDonate // Event containing the contract specifics and raw log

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
func (it *DodoV1PoolDonateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV1PoolDonate)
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
		it.Event = new(DodoV1PoolDonate)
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
func (it *DodoV1PoolDonateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV1PoolDonateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV1PoolDonate represents a Donate event raised by the DodoV1Pool contract.
type DodoV1PoolDonate struct {
	Amount      *big.Int
	IsBaseToken bool
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterDonate is a free log retrieval operation binding the contract event 0xa259c93818139b6bc90fb80e8feb75122b42edaae49560f81392cf4e1946726e.
//
// Solidity: event Donate(uint256 amount, bool isBaseToken)
func (_DodoV1Pool *DodoV1PoolFilterer) FilterDonate(opts *bind.FilterOpts) (*DodoV1PoolDonateIterator, error) {

	logs, sub, err := _DodoV1Pool.contract.FilterLogs(opts, "Donate")
	if err != nil {
		return nil, err
	}
	return &DodoV1PoolDonateIterator{contract: _DodoV1Pool.contract, event: "Donate", logs: logs, sub: sub}, nil
}

// WatchDonate is a free log subscription operation binding the contract event 0xa259c93818139b6bc90fb80e8feb75122b42edaae49560f81392cf4e1946726e.
//
// Solidity: event Donate(uint256 amount, bool isBaseToken)
func (_DodoV1Pool *DodoV1PoolFilterer) WatchDonate(opts *bind.WatchOpts, sink chan<- *DodoV1PoolDonate) (event.Subscription, error) {

	logs, sub, err := _DodoV1Pool.contract.WatchLogs(opts, "Donate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV1PoolDonate)
				if err := _DodoV1Pool.contract.UnpackLog(event, "Donate", log); err != nil {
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

// ParseDonate is a log parse operation binding the contract event 0xa259c93818139b6bc90fb80e8feb75122b42edaae49560f81392cf4e1946726e.
//
// Solidity: event Donate(uint256 amount, bool isBaseToken)
func (_DodoV1Pool *DodoV1PoolFilterer) ParseDonate(log types.Log) (*DodoV1PoolDonate, error) {
	event := new(DodoV1PoolDonate)
	if err := _DodoV1Pool.contract.UnpackLog(event, "Donate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV1PoolOwnershipTransferPreparedIterator is returned from FilterOwnershipTransferPrepared and is used to iterate over the raw logs and unpacked data for OwnershipTransferPrepared events raised by the DodoV1Pool contract.
type DodoV1PoolOwnershipTransferPreparedIterator struct {
	Event *DodoV1PoolOwnershipTransferPrepared // Event containing the contract specifics and raw log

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
func (it *DodoV1PoolOwnershipTransferPreparedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV1PoolOwnershipTransferPrepared)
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
		it.Event = new(DodoV1PoolOwnershipTransferPrepared)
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
func (it *DodoV1PoolOwnershipTransferPreparedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV1PoolOwnershipTransferPreparedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV1PoolOwnershipTransferPrepared represents a OwnershipTransferPrepared event raised by the DodoV1Pool contract.
type DodoV1PoolOwnershipTransferPrepared struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferPrepared is a free log retrieval operation binding the contract event 0xdcf55418cee3220104fef63f979ff3c4097ad240c0c43dcb33ce837748983e62.
//
// Solidity: event OwnershipTransferPrepared(address indexed previousOwner, address indexed newOwner)
func (_DodoV1Pool *DodoV1PoolFilterer) FilterOwnershipTransferPrepared(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*DodoV1PoolOwnershipTransferPreparedIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _DodoV1Pool.contract.FilterLogs(opts, "OwnershipTransferPrepared", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &DodoV1PoolOwnershipTransferPreparedIterator{contract: _DodoV1Pool.contract, event: "OwnershipTransferPrepared", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferPrepared is a free log subscription operation binding the contract event 0xdcf55418cee3220104fef63f979ff3c4097ad240c0c43dcb33ce837748983e62.
//
// Solidity: event OwnershipTransferPrepared(address indexed previousOwner, address indexed newOwner)
func (_DodoV1Pool *DodoV1PoolFilterer) WatchOwnershipTransferPrepared(opts *bind.WatchOpts, sink chan<- *DodoV1PoolOwnershipTransferPrepared, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _DodoV1Pool.contract.WatchLogs(opts, "OwnershipTransferPrepared", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV1PoolOwnershipTransferPrepared)
				if err := _DodoV1Pool.contract.UnpackLog(event, "OwnershipTransferPrepared", log); err != nil {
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

// ParseOwnershipTransferPrepared is a log parse operation binding the contract event 0xdcf55418cee3220104fef63f979ff3c4097ad240c0c43dcb33ce837748983e62.
//
// Solidity: event OwnershipTransferPrepared(address indexed previousOwner, address indexed newOwner)
func (_DodoV1Pool *DodoV1PoolFilterer) ParseOwnershipTransferPrepared(log types.Log) (*DodoV1PoolOwnershipTransferPrepared, error) {
	event := new(DodoV1PoolOwnershipTransferPrepared)
	if err := _DodoV1Pool.contract.UnpackLog(event, "OwnershipTransferPrepared", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV1PoolOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the DodoV1Pool contract.
type DodoV1PoolOwnershipTransferredIterator struct {
	Event *DodoV1PoolOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *DodoV1PoolOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV1PoolOwnershipTransferred)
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
		it.Event = new(DodoV1PoolOwnershipTransferred)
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
func (it *DodoV1PoolOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV1PoolOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV1PoolOwnershipTransferred represents a OwnershipTransferred event raised by the DodoV1Pool contract.
type DodoV1PoolOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_DodoV1Pool *DodoV1PoolFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*DodoV1PoolOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _DodoV1Pool.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &DodoV1PoolOwnershipTransferredIterator{contract: _DodoV1Pool.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_DodoV1Pool *DodoV1PoolFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *DodoV1PoolOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _DodoV1Pool.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV1PoolOwnershipTransferred)
				if err := _DodoV1Pool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_DodoV1Pool *DodoV1PoolFilterer) ParseOwnershipTransferred(log types.Log) (*DodoV1PoolOwnershipTransferred, error) {
	event := new(DodoV1PoolOwnershipTransferred)
	if err := _DodoV1Pool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV1PoolSellBaseTokenIterator is returned from FilterSellBaseToken and is used to iterate over the raw logs and unpacked data for SellBaseToken events raised by the DodoV1Pool contract.
type DodoV1PoolSellBaseTokenIterator struct {
	Event *DodoV1PoolSellBaseToken // Event containing the contract specifics and raw log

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
func (it *DodoV1PoolSellBaseTokenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV1PoolSellBaseToken)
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
		it.Event = new(DodoV1PoolSellBaseToken)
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
func (it *DodoV1PoolSellBaseTokenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV1PoolSellBaseTokenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV1PoolSellBaseToken represents a SellBaseToken event raised by the DodoV1Pool contract.
type DodoV1PoolSellBaseToken struct {
	Seller       common.Address
	PayBase      *big.Int
	ReceiveQuote *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterSellBaseToken is a free log retrieval operation binding the contract event 0xd8648b6ac54162763c86fd54bf2005af8ecd2f9cb273a5775921fd7f91e17b2d.
//
// Solidity: event SellBaseToken(address indexed seller, uint256 payBase, uint256 receiveQuote)
func (_DodoV1Pool *DodoV1PoolFilterer) FilterSellBaseToken(opts *bind.FilterOpts, seller []common.Address) (*DodoV1PoolSellBaseTokenIterator, error) {

	var sellerRule []interface{}
	for _, sellerItem := range seller {
		sellerRule = append(sellerRule, sellerItem)
	}

	logs, sub, err := _DodoV1Pool.contract.FilterLogs(opts, "SellBaseToken", sellerRule)
	if err != nil {
		return nil, err
	}
	return &DodoV1PoolSellBaseTokenIterator{contract: _DodoV1Pool.contract, event: "SellBaseToken", logs: logs, sub: sub}, nil
}

// WatchSellBaseToken is a free log subscription operation binding the contract event 0xd8648b6ac54162763c86fd54bf2005af8ecd2f9cb273a5775921fd7f91e17b2d.
//
// Solidity: event SellBaseToken(address indexed seller, uint256 payBase, uint256 receiveQuote)
func (_DodoV1Pool *DodoV1PoolFilterer) WatchSellBaseToken(opts *bind.WatchOpts, sink chan<- *DodoV1PoolSellBaseToken, seller []common.Address) (event.Subscription, error) {

	var sellerRule []interface{}
	for _, sellerItem := range seller {
		sellerRule = append(sellerRule, sellerItem)
	}

	logs, sub, err := _DodoV1Pool.contract.WatchLogs(opts, "SellBaseToken", sellerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV1PoolSellBaseToken)
				if err := _DodoV1Pool.contract.UnpackLog(event, "SellBaseToken", log); err != nil {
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

// ParseSellBaseToken is a log parse operation binding the contract event 0xd8648b6ac54162763c86fd54bf2005af8ecd2f9cb273a5775921fd7f91e17b2d.
//
// Solidity: event SellBaseToken(address indexed seller, uint256 payBase, uint256 receiveQuote)
func (_DodoV1Pool *DodoV1PoolFilterer) ParseSellBaseToken(log types.Log) (*DodoV1PoolSellBaseToken, error) {
	event := new(DodoV1PoolSellBaseToken)
	if err := _DodoV1Pool.contract.UnpackLog(event, "SellBaseToken", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV1PoolUpdateGasPriceLimitIterator is returned from FilterUpdateGasPriceLimit and is used to iterate over the raw logs and unpacked data for UpdateGasPriceLimit events raised by the DodoV1Pool contract.
type DodoV1PoolUpdateGasPriceLimitIterator struct {
	Event *DodoV1PoolUpdateGasPriceLimit // Event containing the contract specifics and raw log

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
func (it *DodoV1PoolUpdateGasPriceLimitIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV1PoolUpdateGasPriceLimit)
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
		it.Event = new(DodoV1PoolUpdateGasPriceLimit)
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
func (it *DodoV1PoolUpdateGasPriceLimitIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV1PoolUpdateGasPriceLimitIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV1PoolUpdateGasPriceLimit represents a UpdateGasPriceLimit event raised by the DodoV1Pool contract.
type DodoV1PoolUpdateGasPriceLimit struct {
	OldGasPriceLimit *big.Int
	NewGasPriceLimit *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterUpdateGasPriceLimit is a free log retrieval operation binding the contract event 0x808f99cfd15f1be6019f93dc76c81d5bd82e0b3e0b3d23a54f5a2e647a6cc3cc.
//
// Solidity: event UpdateGasPriceLimit(uint256 oldGasPriceLimit, uint256 newGasPriceLimit)
func (_DodoV1Pool *DodoV1PoolFilterer) FilterUpdateGasPriceLimit(opts *bind.FilterOpts) (*DodoV1PoolUpdateGasPriceLimitIterator, error) {

	logs, sub, err := _DodoV1Pool.contract.FilterLogs(opts, "UpdateGasPriceLimit")
	if err != nil {
		return nil, err
	}
	return &DodoV1PoolUpdateGasPriceLimitIterator{contract: _DodoV1Pool.contract, event: "UpdateGasPriceLimit", logs: logs, sub: sub}, nil
}

// WatchUpdateGasPriceLimit is a free log subscription operation binding the contract event 0x808f99cfd15f1be6019f93dc76c81d5bd82e0b3e0b3d23a54f5a2e647a6cc3cc.
//
// Solidity: event UpdateGasPriceLimit(uint256 oldGasPriceLimit, uint256 newGasPriceLimit)
func (_DodoV1Pool *DodoV1PoolFilterer) WatchUpdateGasPriceLimit(opts *bind.WatchOpts, sink chan<- *DodoV1PoolUpdateGasPriceLimit) (event.Subscription, error) {

	logs, sub, err := _DodoV1Pool.contract.WatchLogs(opts, "UpdateGasPriceLimit")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV1PoolUpdateGasPriceLimit)
				if err := _DodoV1Pool.contract.UnpackLog(event, "UpdateGasPriceLimit", log); err != nil {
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

// ParseUpdateGasPriceLimit is a log parse operation binding the contract event 0x808f99cfd15f1be6019f93dc76c81d5bd82e0b3e0b3d23a54f5a2e647a6cc3cc.
//
// Solidity: event UpdateGasPriceLimit(uint256 oldGasPriceLimit, uint256 newGasPriceLimit)
func (_DodoV1Pool *DodoV1PoolFilterer) ParseUpdateGasPriceLimit(log types.Log) (*DodoV1PoolUpdateGasPriceLimit, error) {
	event := new(DodoV1PoolUpdateGasPriceLimit)
	if err := _DodoV1Pool.contract.UnpackLog(event, "UpdateGasPriceLimit", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV1PoolUpdateKIterator is returned from FilterUpdateK and is used to iterate over the raw logs and unpacked data for UpdateK events raised by the DodoV1Pool contract.
type DodoV1PoolUpdateKIterator struct {
	Event *DodoV1PoolUpdateK // Event containing the contract specifics and raw log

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
func (it *DodoV1PoolUpdateKIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV1PoolUpdateK)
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
		it.Event = new(DodoV1PoolUpdateK)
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
func (it *DodoV1PoolUpdateKIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV1PoolUpdateKIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV1PoolUpdateK represents a UpdateK event raised by the DodoV1Pool contract.
type DodoV1PoolUpdateK struct {
	OldK *big.Int
	NewK *big.Int
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterUpdateK is a free log retrieval operation binding the contract event 0x023a40bebf7ac113f81c3d628073246cf9e0bc49980a9d6a9531498ce9e3dd1c.
//
// Solidity: event UpdateK(uint256 oldK, uint256 newK)
func (_DodoV1Pool *DodoV1PoolFilterer) FilterUpdateK(opts *bind.FilterOpts) (*DodoV1PoolUpdateKIterator, error) {

	logs, sub, err := _DodoV1Pool.contract.FilterLogs(opts, "UpdateK")
	if err != nil {
		return nil, err
	}
	return &DodoV1PoolUpdateKIterator{contract: _DodoV1Pool.contract, event: "UpdateK", logs: logs, sub: sub}, nil
}

// WatchUpdateK is a free log subscription operation binding the contract event 0x023a40bebf7ac113f81c3d628073246cf9e0bc49980a9d6a9531498ce9e3dd1c.
//
// Solidity: event UpdateK(uint256 oldK, uint256 newK)
func (_DodoV1Pool *DodoV1PoolFilterer) WatchUpdateK(opts *bind.WatchOpts, sink chan<- *DodoV1PoolUpdateK) (event.Subscription, error) {

	logs, sub, err := _DodoV1Pool.contract.WatchLogs(opts, "UpdateK")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV1PoolUpdateK)
				if err := _DodoV1Pool.contract.UnpackLog(event, "UpdateK", log); err != nil {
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

// ParseUpdateK is a log parse operation binding the contract event 0x023a40bebf7ac113f81c3d628073246cf9e0bc49980a9d6a9531498ce9e3dd1c.
//
// Solidity: event UpdateK(uint256 oldK, uint256 newK)
func (_DodoV1Pool *DodoV1PoolFilterer) ParseUpdateK(log types.Log) (*DodoV1PoolUpdateK, error) {
	event := new(DodoV1PoolUpdateK)
	if err := _DodoV1Pool.contract.UnpackLog(event, "UpdateK", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV1PoolUpdateLiquidityProviderFeeRateIterator is returned from FilterUpdateLiquidityProviderFeeRate and is used to iterate over the raw logs and unpacked data for UpdateLiquidityProviderFeeRate events raised by the DodoV1Pool contract.
type DodoV1PoolUpdateLiquidityProviderFeeRateIterator struct {
	Event *DodoV1PoolUpdateLiquidityProviderFeeRate // Event containing the contract specifics and raw log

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
func (it *DodoV1PoolUpdateLiquidityProviderFeeRateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV1PoolUpdateLiquidityProviderFeeRate)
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
		it.Event = new(DodoV1PoolUpdateLiquidityProviderFeeRate)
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
func (it *DodoV1PoolUpdateLiquidityProviderFeeRateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV1PoolUpdateLiquidityProviderFeeRateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV1PoolUpdateLiquidityProviderFeeRate represents a UpdateLiquidityProviderFeeRate event raised by the DodoV1Pool contract.
type DodoV1PoolUpdateLiquidityProviderFeeRate struct {
	OldLiquidityProviderFeeRate *big.Int
	NewLiquidityProviderFeeRate *big.Int
	Raw                         types.Log // Blockchain specific contextual infos
}

// FilterUpdateLiquidityProviderFeeRate is a free log retrieval operation binding the contract event 0x3ce6ea91adda496b7a0546fa6558e5b52c3a509de6015820efb00ca4020e0a07.
//
// Solidity: event UpdateLiquidityProviderFeeRate(uint256 oldLiquidityProviderFeeRate, uint256 newLiquidityProviderFeeRate)
func (_DodoV1Pool *DodoV1PoolFilterer) FilterUpdateLiquidityProviderFeeRate(opts *bind.FilterOpts) (*DodoV1PoolUpdateLiquidityProviderFeeRateIterator, error) {

	logs, sub, err := _DodoV1Pool.contract.FilterLogs(opts, "UpdateLiquidityProviderFeeRate")
	if err != nil {
		return nil, err
	}
	return &DodoV1PoolUpdateLiquidityProviderFeeRateIterator{contract: _DodoV1Pool.contract, event: "UpdateLiquidityProviderFeeRate", logs: logs, sub: sub}, nil
}

// WatchUpdateLiquidityProviderFeeRate is a free log subscription operation binding the contract event 0x3ce6ea91adda496b7a0546fa6558e5b52c3a509de6015820efb00ca4020e0a07.
//
// Solidity: event UpdateLiquidityProviderFeeRate(uint256 oldLiquidityProviderFeeRate, uint256 newLiquidityProviderFeeRate)
func (_DodoV1Pool *DodoV1PoolFilterer) WatchUpdateLiquidityProviderFeeRate(opts *bind.WatchOpts, sink chan<- *DodoV1PoolUpdateLiquidityProviderFeeRate) (event.Subscription, error) {

	logs, sub, err := _DodoV1Pool.contract.WatchLogs(opts, "UpdateLiquidityProviderFeeRate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV1PoolUpdateLiquidityProviderFeeRate)
				if err := _DodoV1Pool.contract.UnpackLog(event, "UpdateLiquidityProviderFeeRate", log); err != nil {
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

// ParseUpdateLiquidityProviderFeeRate is a log parse operation binding the contract event 0x3ce6ea91adda496b7a0546fa6558e5b52c3a509de6015820efb00ca4020e0a07.
//
// Solidity: event UpdateLiquidityProviderFeeRate(uint256 oldLiquidityProviderFeeRate, uint256 newLiquidityProviderFeeRate)
func (_DodoV1Pool *DodoV1PoolFilterer) ParseUpdateLiquidityProviderFeeRate(log types.Log) (*DodoV1PoolUpdateLiquidityProviderFeeRate, error) {
	event := new(DodoV1PoolUpdateLiquidityProviderFeeRate)
	if err := _DodoV1Pool.contract.UnpackLog(event, "UpdateLiquidityProviderFeeRate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV1PoolUpdateMaintainerFeeRateIterator is returned from FilterUpdateMaintainerFeeRate and is used to iterate over the raw logs and unpacked data for UpdateMaintainerFeeRate events raised by the DodoV1Pool contract.
type DodoV1PoolUpdateMaintainerFeeRateIterator struct {
	Event *DodoV1PoolUpdateMaintainerFeeRate // Event containing the contract specifics and raw log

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
func (it *DodoV1PoolUpdateMaintainerFeeRateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV1PoolUpdateMaintainerFeeRate)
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
		it.Event = new(DodoV1PoolUpdateMaintainerFeeRate)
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
func (it *DodoV1PoolUpdateMaintainerFeeRateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV1PoolUpdateMaintainerFeeRateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV1PoolUpdateMaintainerFeeRate represents a UpdateMaintainerFeeRate event raised by the DodoV1Pool contract.
type DodoV1PoolUpdateMaintainerFeeRate struct {
	OldMaintainerFeeRate *big.Int
	NewMaintainerFeeRate *big.Int
	Raw                  types.Log // Blockchain specific contextual infos
}

// FilterUpdateMaintainerFeeRate is a free log retrieval operation binding the contract event 0x6b04da3d58e4b37d99652babb3ea2bc25ce94379bfff3059f03d61b26c59e553.
//
// Solidity: event UpdateMaintainerFeeRate(uint256 oldMaintainerFeeRate, uint256 newMaintainerFeeRate)
func (_DodoV1Pool *DodoV1PoolFilterer) FilterUpdateMaintainerFeeRate(opts *bind.FilterOpts) (*DodoV1PoolUpdateMaintainerFeeRateIterator, error) {

	logs, sub, err := _DodoV1Pool.contract.FilterLogs(opts, "UpdateMaintainerFeeRate")
	if err != nil {
		return nil, err
	}
	return &DodoV1PoolUpdateMaintainerFeeRateIterator{contract: _DodoV1Pool.contract, event: "UpdateMaintainerFeeRate", logs: logs, sub: sub}, nil
}

// WatchUpdateMaintainerFeeRate is a free log subscription operation binding the contract event 0x6b04da3d58e4b37d99652babb3ea2bc25ce94379bfff3059f03d61b26c59e553.
//
// Solidity: event UpdateMaintainerFeeRate(uint256 oldMaintainerFeeRate, uint256 newMaintainerFeeRate)
func (_DodoV1Pool *DodoV1PoolFilterer) WatchUpdateMaintainerFeeRate(opts *bind.WatchOpts, sink chan<- *DodoV1PoolUpdateMaintainerFeeRate) (event.Subscription, error) {

	logs, sub, err := _DodoV1Pool.contract.WatchLogs(opts, "UpdateMaintainerFeeRate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV1PoolUpdateMaintainerFeeRate)
				if err := _DodoV1Pool.contract.UnpackLog(event, "UpdateMaintainerFeeRate", log); err != nil {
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

// ParseUpdateMaintainerFeeRate is a log parse operation binding the contract event 0x6b04da3d58e4b37d99652babb3ea2bc25ce94379bfff3059f03d61b26c59e553.
//
// Solidity: event UpdateMaintainerFeeRate(uint256 oldMaintainerFeeRate, uint256 newMaintainerFeeRate)
func (_DodoV1Pool *DodoV1PoolFilterer) ParseUpdateMaintainerFeeRate(log types.Log) (*DodoV1PoolUpdateMaintainerFeeRate, error) {
	event := new(DodoV1PoolUpdateMaintainerFeeRate)
	if err := _DodoV1Pool.contract.UnpackLog(event, "UpdateMaintainerFeeRate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV1PoolWithdrawIterator is returned from FilterWithdraw and is used to iterate over the raw logs and unpacked data for Withdraw events raised by the DodoV1Pool contract.
type DodoV1PoolWithdrawIterator struct {
	Event *DodoV1PoolWithdraw // Event containing the contract specifics and raw log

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
func (it *DodoV1PoolWithdrawIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV1PoolWithdraw)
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
		it.Event = new(DodoV1PoolWithdraw)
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
func (it *DodoV1PoolWithdrawIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV1PoolWithdrawIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV1PoolWithdraw represents a Withdraw event raised by the DodoV1Pool contract.
type DodoV1PoolWithdraw struct {
	Payer         common.Address
	Receiver      common.Address
	IsBaseToken   bool
	Amount        *big.Int
	LpTokenAmount *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterWithdraw is a free log retrieval operation binding the contract event 0xe89c586bd81ee35a18f7eac22a732b56e589a2821497cce12a0208828540a36d.
//
// Solidity: event Withdraw(address indexed payer, address indexed receiver, bool isBaseToken, uint256 amount, uint256 lpTokenAmount)
func (_DodoV1Pool *DodoV1PoolFilterer) FilterWithdraw(opts *bind.FilterOpts, payer []common.Address, receiver []common.Address) (*DodoV1PoolWithdrawIterator, error) {

	var payerRule []interface{}
	for _, payerItem := range payer {
		payerRule = append(payerRule, payerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _DodoV1Pool.contract.FilterLogs(opts, "Withdraw", payerRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &DodoV1PoolWithdrawIterator{contract: _DodoV1Pool.contract, event: "Withdraw", logs: logs, sub: sub}, nil
}

// WatchWithdraw is a free log subscription operation binding the contract event 0xe89c586bd81ee35a18f7eac22a732b56e589a2821497cce12a0208828540a36d.
//
// Solidity: event Withdraw(address indexed payer, address indexed receiver, bool isBaseToken, uint256 amount, uint256 lpTokenAmount)
func (_DodoV1Pool *DodoV1PoolFilterer) WatchWithdraw(opts *bind.WatchOpts, sink chan<- *DodoV1PoolWithdraw, payer []common.Address, receiver []common.Address) (event.Subscription, error) {

	var payerRule []interface{}
	for _, payerItem := range payer {
		payerRule = append(payerRule, payerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _DodoV1Pool.contract.WatchLogs(opts, "Withdraw", payerRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV1PoolWithdraw)
				if err := _DodoV1Pool.contract.UnpackLog(event, "Withdraw", log); err != nil {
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

// ParseWithdraw is a log parse operation binding the contract event 0xe89c586bd81ee35a18f7eac22a732b56e589a2821497cce12a0208828540a36d.
//
// Solidity: event Withdraw(address indexed payer, address indexed receiver, bool isBaseToken, uint256 amount, uint256 lpTokenAmount)
func (_DodoV1Pool *DodoV1PoolFilterer) ParseWithdraw(log types.Log) (*DodoV1PoolWithdraw, error) {
	event := new(DodoV1PoolWithdraw)
	if err := _DodoV1Pool.contract.UnpackLog(event, "Withdraw", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
