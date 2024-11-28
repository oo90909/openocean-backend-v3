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

// MarketState is an auto generated low-level Go binding around an user-defined struct.
type MarketState struct {
	TotalPt           *big.Int
	TotalSy           *big.Int
	TotalLp           *big.Int
	Treasury          common.Address
	ScalarRoot        *big.Int
	Expiry            *big.Int
	LnFeeRateRoot     *big.Int
	ReserveFeePercent *big.Int
	LastLnImpliedRate *big.Int
}

// PendleMarketMetaData contains all meta data concerning the PendleMarket contract.
var PendleMarketMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_PT\",\"type\":\"address\"},{\"internalType\":\"int256\",\"name\":\"_scalarRoot\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"_initialAnchor\",\"type\":\"int256\"},{\"internalType\":\"uint80\",\"name\":\"_lnFeeRateRoot\",\"type\":\"uint80\"},{\"internalType\":\"address\",\"name\":\"_vePendle\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_gaugeController\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"exchangeRate\",\"type\":\"int256\"}],\"name\":\"MarketExchangeRateBelowOne\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MarketExpired\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"currentAmount\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"requiredAmount\",\"type\":\"int256\"}],\"name\":\"MarketInsufficientPtForTrade\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"actualBalance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"requiredBalance\",\"type\":\"uint256\"}],\"name\":\"MarketInsufficientPtReceived\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"actualBalance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"requiredBalance\",\"type\":\"uint256\"}],\"name\":\"MarketInsufficientSyReceived\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MarketProportionMustNotEqualOne\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"proportion\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"maxProportion\",\"type\":\"int256\"}],\"name\":\"MarketProportionTooHigh\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"rateScalar\",\"type\":\"int256\"}],\"name\":\"MarketRateScalarBelowZero\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"scalarRoot\",\"type\":\"int256\"}],\"name\":\"MarketScalarRootBelowZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MarketZeroAmountsInput\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MarketZeroAmountsOutput\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MarketZeroLnImpliedRate\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"totalPt\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"totalAsset\",\"type\":\"int256\"}],\"name\":\"MarketZeroTotalPtOrTotalAsset\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiverSy\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiverPt\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netLpBurned\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyOut\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netPtOut\",\"type\":\"uint256\"}],\"name\":\"Burn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint16\",\"name\":\"observationCardinalityNextOld\",\"type\":\"uint16\"},{\"indexed\":false,\"internalType\":\"uint16\",\"name\":\"observationCardinalityNextNew\",\"type\":\"uint16\"}],\"name\":\"IncreaseObservationCardinalityNext\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netLpMinted\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyUsed\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netPtUsed\",\"type\":\"uint256\"}],\"name\":\"Mint\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"rewardsOut\",\"type\":\"uint256[]\"}],\"name\":\"RedeemRewards\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"netPtOut\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"netSyOut\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyFee\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyToReserve\",\"type\":\"uint256\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lnLastImpliedRate\",\"type\":\"uint256\"}],\"name\":\"UpdateImpliedRate\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"_storage\",\"outputs\":[{\"internalType\":\"int128\",\"name\":\"totalPt\",\"type\":\"int128\"},{\"internalType\":\"int128\",\"name\":\"totalSy\",\"type\":\"int128\"},{\"internalType\":\"uint96\",\"name\":\"lastLnImpliedRate\",\"type\":\"uint96\"},{\"internalType\":\"uint16\",\"name\":\"observationIndex\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"observationCardinality\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"observationCardinalityNext\",\"type\":\"uint16\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"activeBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiverSy\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiverPt\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"netLpToBurn\",\"type\":\"uint256\"}],\"name\":\"burn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"netSyOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netPtOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"expiry\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"factory\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNonOverrideLnFeeRateRoot\",\"outputs\":[{\"internalType\":\"uint80\",\"name\":\"\",\"type\":\"uint80\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRewardTokens\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"cardinalityNext\",\"type\":\"uint16\"}],\"name\":\"increaseObservationsCardinalityNext\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"isExpired\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lastRewardBlock\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"netSyDesired\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netPtDesired\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"netLpOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyUsed\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netPtUsed\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"observations\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"blockTimestamp\",\"type\":\"uint32\"},{\"internalType\":\"uint216\",\"name\":\"lnImpliedRateCumulative\",\"type\":\"uint216\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32[]\",\"name\":\"secondsAgos\",\"type\":\"uint32[]\"}],\"name\":\"observe\",\"outputs\":[{\"internalType\":\"uint216[]\",\"name\":\"lnImpliedRateCumulative\",\"type\":\"uint216[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"router\",\"type\":\"address\"}],\"name\":\"readState\",\"outputs\":[{\"components\":[{\"internalType\":\"int256\",\"name\":\"totalPt\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"totalSy\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"totalLp\",\"type\":\"int256\"},{\"internalType\":\"address\",\"name\":\"treasury\",\"type\":\"address\"},{\"internalType\":\"int256\",\"name\":\"scalarRoot\",\"type\":\"int256\"},{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lnFeeRateRoot\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"reserveFeePercent\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lastLnImpliedRate\",\"type\":\"uint256\"}],\"internalType\":\"structMarketState\",\"name\":\"market\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"readTokens\",\"outputs\":[{\"internalType\":\"contractIStandardizedYield\",\"name\":\"_SY\",\"type\":\"address\"},{\"internalType\":\"contractIPPrincipalToken\",\"name\":\"_PT\",\"type\":\"address\"},{\"internalType\":\"contractIPYieldToken\",\"name\":\"_YT\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"}],\"name\":\"redeemRewards\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"rewardState\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"index\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"lastBalance\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"skim\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactPtIn\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swapExactPtForSy\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"netSyOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyFee\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactPtOut\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swapSyForExactPt\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"netSyIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyFee\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalActiveSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"userReward\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"index\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"accrued\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// PendleMarketABI is the input ABI used to generate the binding from.
// Deprecated: Use PendleMarketMetaData.ABI instead.
var PendleMarketABI = PendleMarketMetaData.ABI

// PendleMarket is an auto generated Go binding around an Ethereum contract.
type PendleMarket struct {
	PendleMarketCaller     // Read-only binding to the contract
	PendleMarketTransactor // Write-only binding to the contract
	PendleMarketFilterer   // Log filterer for contract events
}

// PendleMarketCaller is an auto generated read-only Go binding around an Ethereum contract.
type PendleMarketCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PendleMarketTransactor is an auto generated write-only Go binding around an Ethereum contract.
type PendleMarketTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PendleMarketFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type PendleMarketFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PendleMarketSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type PendleMarketSession struct {
	Contract     *PendleMarket     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PendleMarketCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type PendleMarketCallerSession struct {
	Contract *PendleMarketCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// PendleMarketTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type PendleMarketTransactorSession struct {
	Contract     *PendleMarketTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// PendleMarketRaw is an auto generated low-level Go binding around an Ethereum contract.
type PendleMarketRaw struct {
	Contract *PendleMarket // Generic contract binding to access the raw methods on
}

// PendleMarketCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type PendleMarketCallerRaw struct {
	Contract *PendleMarketCaller // Generic read-only contract binding to access the raw methods on
}

// PendleMarketTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type PendleMarketTransactorRaw struct {
	Contract *PendleMarketTransactor // Generic write-only contract binding to access the raw methods on
}

// NewPendleMarket creates a new instance of PendleMarket, bound to a specific deployed contract.
func NewPendleMarket(address common.Address, backend bind.ContractBackend) (*PendleMarket, error) {
	contract, err := bindPendleMarket(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &PendleMarket{PendleMarketCaller: PendleMarketCaller{contract: contract}, PendleMarketTransactor: PendleMarketTransactor{contract: contract}, PendleMarketFilterer: PendleMarketFilterer{contract: contract}}, nil
}

// NewPendleMarketCaller creates a new read-only instance of PendleMarket, bound to a specific deployed contract.
func NewPendleMarketCaller(address common.Address, caller bind.ContractCaller) (*PendleMarketCaller, error) {
	contract, err := bindPendleMarket(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &PendleMarketCaller{contract: contract}, nil
}

// NewPendleMarketTransactor creates a new write-only instance of PendleMarket, bound to a specific deployed contract.
func NewPendleMarketTransactor(address common.Address, transactor bind.ContractTransactor) (*PendleMarketTransactor, error) {
	contract, err := bindPendleMarket(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &PendleMarketTransactor{contract: contract}, nil
}

// NewPendleMarketFilterer creates a new log filterer instance of PendleMarket, bound to a specific deployed contract.
func NewPendleMarketFilterer(address common.Address, filterer bind.ContractFilterer) (*PendleMarketFilterer, error) {
	contract, err := bindPendleMarket(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &PendleMarketFilterer{contract: contract}, nil
}

// bindPendleMarket binds a generic wrapper to an already deployed contract.
func bindPendleMarket(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := PendleMarketMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PendleMarket *PendleMarketRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PendleMarket.Contract.PendleMarketCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PendleMarket *PendleMarketRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PendleMarket.Contract.PendleMarketTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PendleMarket *PendleMarketRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PendleMarket.Contract.PendleMarketTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PendleMarket *PendleMarketCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PendleMarket.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PendleMarket *PendleMarketTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PendleMarket.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PendleMarket *PendleMarketTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PendleMarket.Contract.contract.Transact(opts, method, params...)
}

// Storage is a free data retrieval call binding the contract method 0xc3fb90d6.
//
// Solidity: function _storage() view returns(int128 totalPt, int128 totalSy, uint96 lastLnImpliedRate, uint16 observationIndex, uint16 observationCardinality, uint16 observationCardinalityNext)
func (_PendleMarket *PendleMarketCaller) Storage(opts *bind.CallOpts) (struct {
	TotalPt                    *big.Int
	TotalSy                    *big.Int
	LastLnImpliedRate          *big.Int
	ObservationIndex           uint16
	ObservationCardinality     uint16
	ObservationCardinalityNext uint16
}, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "_storage")

	outstruct := new(struct {
		TotalPt                    *big.Int
		TotalSy                    *big.Int
		LastLnImpliedRate          *big.Int
		ObservationIndex           uint16
		ObservationCardinality     uint16
		ObservationCardinalityNext uint16
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.TotalPt = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.TotalSy = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.LastLnImpliedRate = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.ObservationIndex = *abi.ConvertType(out[3], new(uint16)).(*uint16)
	outstruct.ObservationCardinality = *abi.ConvertType(out[4], new(uint16)).(*uint16)
	outstruct.ObservationCardinalityNext = *abi.ConvertType(out[5], new(uint16)).(*uint16)

	return *outstruct, err

}

// Storage is a free data retrieval call binding the contract method 0xc3fb90d6.
//
// Solidity: function _storage() view returns(int128 totalPt, int128 totalSy, uint96 lastLnImpliedRate, uint16 observationIndex, uint16 observationCardinality, uint16 observationCardinalityNext)
func (_PendleMarket *PendleMarketSession) Storage() (struct {
	TotalPt                    *big.Int
	TotalSy                    *big.Int
	LastLnImpliedRate          *big.Int
	ObservationIndex           uint16
	ObservationCardinality     uint16
	ObservationCardinalityNext uint16
}, error) {
	return _PendleMarket.Contract.Storage(&_PendleMarket.CallOpts)
}

// Storage is a free data retrieval call binding the contract method 0xc3fb90d6.
//
// Solidity: function _storage() view returns(int128 totalPt, int128 totalSy, uint96 lastLnImpliedRate, uint16 observationIndex, uint16 observationCardinality, uint16 observationCardinalityNext)
func (_PendleMarket *PendleMarketCallerSession) Storage() (struct {
	TotalPt                    *big.Int
	TotalSy                    *big.Int
	LastLnImpliedRate          *big.Int
	ObservationIndex           uint16
	ObservationCardinality     uint16
	ObservationCardinalityNext uint16
}, error) {
	return _PendleMarket.Contract.Storage(&_PendleMarket.CallOpts)
}

// ActiveBalance is a free data retrieval call binding the contract method 0x0892cd8b.
//
// Solidity: function activeBalance(address ) view returns(uint256)
func (_PendleMarket *PendleMarketCaller) ActiveBalance(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "activeBalance", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ActiveBalance is a free data retrieval call binding the contract method 0x0892cd8b.
//
// Solidity: function activeBalance(address ) view returns(uint256)
func (_PendleMarket *PendleMarketSession) ActiveBalance(arg0 common.Address) (*big.Int, error) {
	return _PendleMarket.Contract.ActiveBalance(&_PendleMarket.CallOpts, arg0)
}

// ActiveBalance is a free data retrieval call binding the contract method 0x0892cd8b.
//
// Solidity: function activeBalance(address ) view returns(uint256)
func (_PendleMarket *PendleMarketCallerSession) ActiveBalance(arg0 common.Address) (*big.Int, error) {
	return _PendleMarket.Contract.ActiveBalance(&_PendleMarket.CallOpts, arg0)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_PendleMarket *PendleMarketCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_PendleMarket *PendleMarketSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _PendleMarket.Contract.Allowance(&_PendleMarket.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_PendleMarket *PendleMarketCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _PendleMarket.Contract.Allowance(&_PendleMarket.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_PendleMarket *PendleMarketCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_PendleMarket *PendleMarketSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _PendleMarket.Contract.BalanceOf(&_PendleMarket.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_PendleMarket *PendleMarketCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _PendleMarket.Contract.BalanceOf(&_PendleMarket.CallOpts, account)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_PendleMarket *PendleMarketCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_PendleMarket *PendleMarketSession) Decimals() (uint8, error) {
	return _PendleMarket.Contract.Decimals(&_PendleMarket.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_PendleMarket *PendleMarketCallerSession) Decimals() (uint8, error) {
	return _PendleMarket.Contract.Decimals(&_PendleMarket.CallOpts)
}

// Expiry is a free data retrieval call binding the contract method 0xe184c9be.
//
// Solidity: function expiry() view returns(uint256)
func (_PendleMarket *PendleMarketCaller) Expiry(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "expiry")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Expiry is a free data retrieval call binding the contract method 0xe184c9be.
//
// Solidity: function expiry() view returns(uint256)
func (_PendleMarket *PendleMarketSession) Expiry() (*big.Int, error) {
	return _PendleMarket.Contract.Expiry(&_PendleMarket.CallOpts)
}

// Expiry is a free data retrieval call binding the contract method 0xe184c9be.
//
// Solidity: function expiry() view returns(uint256)
func (_PendleMarket *PendleMarketCallerSession) Expiry() (*big.Int, error) {
	return _PendleMarket.Contract.Expiry(&_PendleMarket.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_PendleMarket *PendleMarketCaller) Factory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "factory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_PendleMarket *PendleMarketSession) Factory() (common.Address, error) {
	return _PendleMarket.Contract.Factory(&_PendleMarket.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_PendleMarket *PendleMarketCallerSession) Factory() (common.Address, error) {
	return _PendleMarket.Contract.Factory(&_PendleMarket.CallOpts)
}

// GetNonOverrideLnFeeRateRoot is a free data retrieval call binding the contract method 0xe4f8b2e9.
//
// Solidity: function getNonOverrideLnFeeRateRoot() view returns(uint80)
func (_PendleMarket *PendleMarketCaller) GetNonOverrideLnFeeRateRoot(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "getNonOverrideLnFeeRateRoot")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetNonOverrideLnFeeRateRoot is a free data retrieval call binding the contract method 0xe4f8b2e9.
//
// Solidity: function getNonOverrideLnFeeRateRoot() view returns(uint80)
func (_PendleMarket *PendleMarketSession) GetNonOverrideLnFeeRateRoot() (*big.Int, error) {
	return _PendleMarket.Contract.GetNonOverrideLnFeeRateRoot(&_PendleMarket.CallOpts)
}

// GetNonOverrideLnFeeRateRoot is a free data retrieval call binding the contract method 0xe4f8b2e9.
//
// Solidity: function getNonOverrideLnFeeRateRoot() view returns(uint80)
func (_PendleMarket *PendleMarketCallerSession) GetNonOverrideLnFeeRateRoot() (*big.Int, error) {
	return _PendleMarket.Contract.GetNonOverrideLnFeeRateRoot(&_PendleMarket.CallOpts)
}

// GetRewardTokens is a free data retrieval call binding the contract method 0xc4f59f9b.
//
// Solidity: function getRewardTokens() view returns(address[])
func (_PendleMarket *PendleMarketCaller) GetRewardTokens(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "getRewardTokens")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetRewardTokens is a free data retrieval call binding the contract method 0xc4f59f9b.
//
// Solidity: function getRewardTokens() view returns(address[])
func (_PendleMarket *PendleMarketSession) GetRewardTokens() ([]common.Address, error) {
	return _PendleMarket.Contract.GetRewardTokens(&_PendleMarket.CallOpts)
}

// GetRewardTokens is a free data retrieval call binding the contract method 0xc4f59f9b.
//
// Solidity: function getRewardTokens() view returns(address[])
func (_PendleMarket *PendleMarketCallerSession) GetRewardTokens() ([]common.Address, error) {
	return _PendleMarket.Contract.GetRewardTokens(&_PendleMarket.CallOpts)
}

// IsExpired is a free data retrieval call binding the contract method 0x2f13b60c.
//
// Solidity: function isExpired() view returns(bool)
func (_PendleMarket *PendleMarketCaller) IsExpired(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "isExpired")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsExpired is a free data retrieval call binding the contract method 0x2f13b60c.
//
// Solidity: function isExpired() view returns(bool)
func (_PendleMarket *PendleMarketSession) IsExpired() (bool, error) {
	return _PendleMarket.Contract.IsExpired(&_PendleMarket.CallOpts)
}

// IsExpired is a free data retrieval call binding the contract method 0x2f13b60c.
//
// Solidity: function isExpired() view returns(bool)
func (_PendleMarket *PendleMarketCallerSession) IsExpired() (bool, error) {
	return _PendleMarket.Contract.IsExpired(&_PendleMarket.CallOpts)
}

// LastRewardBlock is a free data retrieval call binding the contract method 0xa9f8d181.
//
// Solidity: function lastRewardBlock() view returns(uint256)
func (_PendleMarket *PendleMarketCaller) LastRewardBlock(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "lastRewardBlock")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LastRewardBlock is a free data retrieval call binding the contract method 0xa9f8d181.
//
// Solidity: function lastRewardBlock() view returns(uint256)
func (_PendleMarket *PendleMarketSession) LastRewardBlock() (*big.Int, error) {
	return _PendleMarket.Contract.LastRewardBlock(&_PendleMarket.CallOpts)
}

// LastRewardBlock is a free data retrieval call binding the contract method 0xa9f8d181.
//
// Solidity: function lastRewardBlock() view returns(uint256)
func (_PendleMarket *PendleMarketCallerSession) LastRewardBlock() (*big.Int, error) {
	return _PendleMarket.Contract.LastRewardBlock(&_PendleMarket.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_PendleMarket *PendleMarketCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_PendleMarket *PendleMarketSession) Name() (string, error) {
	return _PendleMarket.Contract.Name(&_PendleMarket.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_PendleMarket *PendleMarketCallerSession) Name() (string, error) {
	return _PendleMarket.Contract.Name(&_PendleMarket.CallOpts)
}

// Observations is a free data retrieval call binding the contract method 0x252c09d7.
//
// Solidity: function observations(uint256 ) view returns(uint32 blockTimestamp, uint216 lnImpliedRateCumulative, bool initialized)
func (_PendleMarket *PendleMarketCaller) Observations(opts *bind.CallOpts, arg0 *big.Int) (struct {
	BlockTimestamp          uint32
	LnImpliedRateCumulative *big.Int
	Initialized             bool
}, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "observations", arg0)

	outstruct := new(struct {
		BlockTimestamp          uint32
		LnImpliedRateCumulative *big.Int
		Initialized             bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.BlockTimestamp = *abi.ConvertType(out[0], new(uint32)).(*uint32)
	outstruct.LnImpliedRateCumulative = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Initialized = *abi.ConvertType(out[2], new(bool)).(*bool)

	return *outstruct, err

}

// Observations is a free data retrieval call binding the contract method 0x252c09d7.
//
// Solidity: function observations(uint256 ) view returns(uint32 blockTimestamp, uint216 lnImpliedRateCumulative, bool initialized)
func (_PendleMarket *PendleMarketSession) Observations(arg0 *big.Int) (struct {
	BlockTimestamp          uint32
	LnImpliedRateCumulative *big.Int
	Initialized             bool
}, error) {
	return _PendleMarket.Contract.Observations(&_PendleMarket.CallOpts, arg0)
}

// Observations is a free data retrieval call binding the contract method 0x252c09d7.
//
// Solidity: function observations(uint256 ) view returns(uint32 blockTimestamp, uint216 lnImpliedRateCumulative, bool initialized)
func (_PendleMarket *PendleMarketCallerSession) Observations(arg0 *big.Int) (struct {
	BlockTimestamp          uint32
	LnImpliedRateCumulative *big.Int
	Initialized             bool
}, error) {
	return _PendleMarket.Contract.Observations(&_PendleMarket.CallOpts, arg0)
}

// Observe is a free data retrieval call binding the contract method 0x883bdbfd.
//
// Solidity: function observe(uint32[] secondsAgos) view returns(uint216[] lnImpliedRateCumulative)
func (_PendleMarket *PendleMarketCaller) Observe(opts *bind.CallOpts, secondsAgos []uint32) ([]*big.Int, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "observe", secondsAgos)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// Observe is a free data retrieval call binding the contract method 0x883bdbfd.
//
// Solidity: function observe(uint32[] secondsAgos) view returns(uint216[] lnImpliedRateCumulative)
func (_PendleMarket *PendleMarketSession) Observe(secondsAgos []uint32) ([]*big.Int, error) {
	return _PendleMarket.Contract.Observe(&_PendleMarket.CallOpts, secondsAgos)
}

// Observe is a free data retrieval call binding the contract method 0x883bdbfd.
//
// Solidity: function observe(uint32[] secondsAgos) view returns(uint216[] lnImpliedRateCumulative)
func (_PendleMarket *PendleMarketCallerSession) Observe(secondsAgos []uint32) ([]*big.Int, error) {
	return _PendleMarket.Contract.Observe(&_PendleMarket.CallOpts, secondsAgos)
}

// ReadState is a free data retrieval call binding the contract method 0x794052f3.
//
// Solidity: function readState(address router) view returns((int256,int256,int256,address,int256,uint256,uint256,uint256,uint256) market)
func (_PendleMarket *PendleMarketCaller) ReadState(opts *bind.CallOpts, router common.Address) (MarketState, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "readState", router)

	if err != nil {
		return *new(MarketState), err
	}

	out0 := *abi.ConvertType(out[0], new(MarketState)).(*MarketState)

	return out0, err

}

// ReadState is a free data retrieval call binding the contract method 0x794052f3.
//
// Solidity: function readState(address router) view returns((int256,int256,int256,address,int256,uint256,uint256,uint256,uint256) market)
func (_PendleMarket *PendleMarketSession) ReadState(router common.Address) (MarketState, error) {
	return _PendleMarket.Contract.ReadState(&_PendleMarket.CallOpts, router)
}

// ReadState is a free data retrieval call binding the contract method 0x794052f3.
//
// Solidity: function readState(address router) view returns((int256,int256,int256,address,int256,uint256,uint256,uint256,uint256) market)
func (_PendleMarket *PendleMarketCallerSession) ReadState(router common.Address) (MarketState, error) {
	return _PendleMarket.Contract.ReadState(&_PendleMarket.CallOpts, router)
}

// ReadTokens is a free data retrieval call binding the contract method 0x2c8ce6bc.
//
// Solidity: function readTokens() view returns(address _SY, address _PT, address _YT)
func (_PendleMarket *PendleMarketCaller) ReadTokens(opts *bind.CallOpts) (struct {
	SY common.Address
	PT common.Address
	YT common.Address
}, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "readTokens")

	outstruct := new(struct {
		SY common.Address
		PT common.Address
		YT common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.SY = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.PT = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	outstruct.YT = *abi.ConvertType(out[2], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// ReadTokens is a free data retrieval call binding the contract method 0x2c8ce6bc.
//
// Solidity: function readTokens() view returns(address _SY, address _PT, address _YT)
func (_PendleMarket *PendleMarketSession) ReadTokens() (struct {
	SY common.Address
	PT common.Address
	YT common.Address
}, error) {
	return _PendleMarket.Contract.ReadTokens(&_PendleMarket.CallOpts)
}

// ReadTokens is a free data retrieval call binding the contract method 0x2c8ce6bc.
//
// Solidity: function readTokens() view returns(address _SY, address _PT, address _YT)
func (_PendleMarket *PendleMarketCallerSession) ReadTokens() (struct {
	SY common.Address
	PT common.Address
	YT common.Address
}, error) {
	return _PendleMarket.Contract.ReadTokens(&_PendleMarket.CallOpts)
}

// RewardState is a free data retrieval call binding the contract method 0xea64a820.
//
// Solidity: function rewardState(address ) view returns(uint128 index, uint128 lastBalance)
func (_PendleMarket *PendleMarketCaller) RewardState(opts *bind.CallOpts, arg0 common.Address) (struct {
	Index       *big.Int
	LastBalance *big.Int
}, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "rewardState", arg0)

	outstruct := new(struct {
		Index       *big.Int
		LastBalance *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Index = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.LastBalance = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// RewardState is a free data retrieval call binding the contract method 0xea64a820.
//
// Solidity: function rewardState(address ) view returns(uint128 index, uint128 lastBalance)
func (_PendleMarket *PendleMarketSession) RewardState(arg0 common.Address) (struct {
	Index       *big.Int
	LastBalance *big.Int
}, error) {
	return _PendleMarket.Contract.RewardState(&_PendleMarket.CallOpts, arg0)
}

// RewardState is a free data retrieval call binding the contract method 0xea64a820.
//
// Solidity: function rewardState(address ) view returns(uint128 index, uint128 lastBalance)
func (_PendleMarket *PendleMarketCallerSession) RewardState(arg0 common.Address) (struct {
	Index       *big.Int
	LastBalance *big.Int
}, error) {
	return _PendleMarket.Contract.RewardState(&_PendleMarket.CallOpts, arg0)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_PendleMarket *PendleMarketCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_PendleMarket *PendleMarketSession) Symbol() (string, error) {
	return _PendleMarket.Contract.Symbol(&_PendleMarket.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_PendleMarket *PendleMarketCallerSession) Symbol() (string, error) {
	return _PendleMarket.Contract.Symbol(&_PendleMarket.CallOpts)
}

// TotalActiveSupply is a free data retrieval call binding the contract method 0x72069264.
//
// Solidity: function totalActiveSupply() view returns(uint256)
func (_PendleMarket *PendleMarketCaller) TotalActiveSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "totalActiveSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalActiveSupply is a free data retrieval call binding the contract method 0x72069264.
//
// Solidity: function totalActiveSupply() view returns(uint256)
func (_PendleMarket *PendleMarketSession) TotalActiveSupply() (*big.Int, error) {
	return _PendleMarket.Contract.TotalActiveSupply(&_PendleMarket.CallOpts)
}

// TotalActiveSupply is a free data retrieval call binding the contract method 0x72069264.
//
// Solidity: function totalActiveSupply() view returns(uint256)
func (_PendleMarket *PendleMarketCallerSession) TotalActiveSupply() (*big.Int, error) {
	return _PendleMarket.Contract.TotalActiveSupply(&_PendleMarket.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_PendleMarket *PendleMarketCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_PendleMarket *PendleMarketSession) TotalSupply() (*big.Int, error) {
	return _PendleMarket.Contract.TotalSupply(&_PendleMarket.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_PendleMarket *PendleMarketCallerSession) TotalSupply() (*big.Int, error) {
	return _PendleMarket.Contract.TotalSupply(&_PendleMarket.CallOpts)
}

// UserReward is a free data retrieval call binding the contract method 0x5cbadbe4.
//
// Solidity: function userReward(address , address ) view returns(uint128 index, uint128 accrued)
func (_PendleMarket *PendleMarketCaller) UserReward(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (struct {
	Index   *big.Int
	Accrued *big.Int
}, error) {
	var out []interface{}
	err := _PendleMarket.contract.Call(opts, &out, "userReward", arg0, arg1)

	outstruct := new(struct {
		Index   *big.Int
		Accrued *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Index = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Accrued = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// UserReward is a free data retrieval call binding the contract method 0x5cbadbe4.
//
// Solidity: function userReward(address , address ) view returns(uint128 index, uint128 accrued)
func (_PendleMarket *PendleMarketSession) UserReward(arg0 common.Address, arg1 common.Address) (struct {
	Index   *big.Int
	Accrued *big.Int
}, error) {
	return _PendleMarket.Contract.UserReward(&_PendleMarket.CallOpts, arg0, arg1)
}

// UserReward is a free data retrieval call binding the contract method 0x5cbadbe4.
//
// Solidity: function userReward(address , address ) view returns(uint128 index, uint128 accrued)
func (_PendleMarket *PendleMarketCallerSession) UserReward(arg0 common.Address, arg1 common.Address) (struct {
	Index   *big.Int
	Accrued *big.Int
}, error) {
	return _PendleMarket.Contract.UserReward(&_PendleMarket.CallOpts, arg0, arg1)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_PendleMarket *PendleMarketTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _PendleMarket.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_PendleMarket *PendleMarketSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _PendleMarket.Contract.Approve(&_PendleMarket.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_PendleMarket *PendleMarketTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _PendleMarket.Contract.Approve(&_PendleMarket.TransactOpts, spender, amount)
}

// Burn is a paid mutator transaction binding the contract method 0xf6b911bc.
//
// Solidity: function burn(address receiverSy, address receiverPt, uint256 netLpToBurn) returns(uint256 netSyOut, uint256 netPtOut)
func (_PendleMarket *PendleMarketTransactor) Burn(opts *bind.TransactOpts, receiverSy common.Address, receiverPt common.Address, netLpToBurn *big.Int) (*types.Transaction, error) {
	return _PendleMarket.contract.Transact(opts, "burn", receiverSy, receiverPt, netLpToBurn)
}

// Burn is a paid mutator transaction binding the contract method 0xf6b911bc.
//
// Solidity: function burn(address receiverSy, address receiverPt, uint256 netLpToBurn) returns(uint256 netSyOut, uint256 netPtOut)
func (_PendleMarket *PendleMarketSession) Burn(receiverSy common.Address, receiverPt common.Address, netLpToBurn *big.Int) (*types.Transaction, error) {
	return _PendleMarket.Contract.Burn(&_PendleMarket.TransactOpts, receiverSy, receiverPt, netLpToBurn)
}

// Burn is a paid mutator transaction binding the contract method 0xf6b911bc.
//
// Solidity: function burn(address receiverSy, address receiverPt, uint256 netLpToBurn) returns(uint256 netSyOut, uint256 netPtOut)
func (_PendleMarket *PendleMarketTransactorSession) Burn(receiverSy common.Address, receiverPt common.Address, netLpToBurn *big.Int) (*types.Transaction, error) {
	return _PendleMarket.Contract.Burn(&_PendleMarket.TransactOpts, receiverSy, receiverPt, netLpToBurn)
}

// IncreaseObservationsCardinalityNext is a paid mutator transaction binding the contract method 0x37d45e3a.
//
// Solidity: function increaseObservationsCardinalityNext(uint16 cardinalityNext) returns()
func (_PendleMarket *PendleMarketTransactor) IncreaseObservationsCardinalityNext(opts *bind.TransactOpts, cardinalityNext uint16) (*types.Transaction, error) {
	return _PendleMarket.contract.Transact(opts, "increaseObservationsCardinalityNext", cardinalityNext)
}

// IncreaseObservationsCardinalityNext is a paid mutator transaction binding the contract method 0x37d45e3a.
//
// Solidity: function increaseObservationsCardinalityNext(uint16 cardinalityNext) returns()
func (_PendleMarket *PendleMarketSession) IncreaseObservationsCardinalityNext(cardinalityNext uint16) (*types.Transaction, error) {
	return _PendleMarket.Contract.IncreaseObservationsCardinalityNext(&_PendleMarket.TransactOpts, cardinalityNext)
}

// IncreaseObservationsCardinalityNext is a paid mutator transaction binding the contract method 0x37d45e3a.
//
// Solidity: function increaseObservationsCardinalityNext(uint16 cardinalityNext) returns()
func (_PendleMarket *PendleMarketTransactorSession) IncreaseObservationsCardinalityNext(cardinalityNext uint16) (*types.Transaction, error) {
	return _PendleMarket.Contract.IncreaseObservationsCardinalityNext(&_PendleMarket.TransactOpts, cardinalityNext)
}

// Mint is a paid mutator transaction binding the contract method 0x156e29f6.
//
// Solidity: function mint(address receiver, uint256 netSyDesired, uint256 netPtDesired) returns(uint256 netLpOut, uint256 netSyUsed, uint256 netPtUsed)
func (_PendleMarket *PendleMarketTransactor) Mint(opts *bind.TransactOpts, receiver common.Address, netSyDesired *big.Int, netPtDesired *big.Int) (*types.Transaction, error) {
	return _PendleMarket.contract.Transact(opts, "mint", receiver, netSyDesired, netPtDesired)
}

// Mint is a paid mutator transaction binding the contract method 0x156e29f6.
//
// Solidity: function mint(address receiver, uint256 netSyDesired, uint256 netPtDesired) returns(uint256 netLpOut, uint256 netSyUsed, uint256 netPtUsed)
func (_PendleMarket *PendleMarketSession) Mint(receiver common.Address, netSyDesired *big.Int, netPtDesired *big.Int) (*types.Transaction, error) {
	return _PendleMarket.Contract.Mint(&_PendleMarket.TransactOpts, receiver, netSyDesired, netPtDesired)
}

// Mint is a paid mutator transaction binding the contract method 0x156e29f6.
//
// Solidity: function mint(address receiver, uint256 netSyDesired, uint256 netPtDesired) returns(uint256 netLpOut, uint256 netSyUsed, uint256 netPtUsed)
func (_PendleMarket *PendleMarketTransactorSession) Mint(receiver common.Address, netSyDesired *big.Int, netPtDesired *big.Int) (*types.Transaction, error) {
	return _PendleMarket.Contract.Mint(&_PendleMarket.TransactOpts, receiver, netSyDesired, netPtDesired)
}

// RedeemRewards is a paid mutator transaction binding the contract method 0x9262187b.
//
// Solidity: function redeemRewards(address user) returns(uint256[])
func (_PendleMarket *PendleMarketTransactor) RedeemRewards(opts *bind.TransactOpts, user common.Address) (*types.Transaction, error) {
	return _PendleMarket.contract.Transact(opts, "redeemRewards", user)
}

// RedeemRewards is a paid mutator transaction binding the contract method 0x9262187b.
//
// Solidity: function redeemRewards(address user) returns(uint256[])
func (_PendleMarket *PendleMarketSession) RedeemRewards(user common.Address) (*types.Transaction, error) {
	return _PendleMarket.Contract.RedeemRewards(&_PendleMarket.TransactOpts, user)
}

// RedeemRewards is a paid mutator transaction binding the contract method 0x9262187b.
//
// Solidity: function redeemRewards(address user) returns(uint256[])
func (_PendleMarket *PendleMarketTransactorSession) RedeemRewards(user common.Address) (*types.Transaction, error) {
	return _PendleMarket.Contract.RedeemRewards(&_PendleMarket.TransactOpts, user)
}

// Skim is a paid mutator transaction binding the contract method 0x1dd19cb4.
//
// Solidity: function skim() returns()
func (_PendleMarket *PendleMarketTransactor) Skim(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PendleMarket.contract.Transact(opts, "skim")
}

// Skim is a paid mutator transaction binding the contract method 0x1dd19cb4.
//
// Solidity: function skim() returns()
func (_PendleMarket *PendleMarketSession) Skim() (*types.Transaction, error) {
	return _PendleMarket.Contract.Skim(&_PendleMarket.TransactOpts)
}

// Skim is a paid mutator transaction binding the contract method 0x1dd19cb4.
//
// Solidity: function skim() returns()
func (_PendleMarket *PendleMarketTransactorSession) Skim() (*types.Transaction, error) {
	return _PendleMarket.Contract.Skim(&_PendleMarket.TransactOpts)
}

// SwapExactPtForSy is a paid mutator transaction binding the contract method 0x29910b11.
//
// Solidity: function swapExactPtForSy(address receiver, uint256 exactPtIn, bytes data) returns(uint256 netSyOut, uint256 netSyFee)
func (_PendleMarket *PendleMarketTransactor) SwapExactPtForSy(opts *bind.TransactOpts, receiver common.Address, exactPtIn *big.Int, data []byte) (*types.Transaction, error) {
	return _PendleMarket.contract.Transact(opts, "swapExactPtForSy", receiver, exactPtIn, data)
}

// SwapExactPtForSy is a paid mutator transaction binding the contract method 0x29910b11.
//
// Solidity: function swapExactPtForSy(address receiver, uint256 exactPtIn, bytes data) returns(uint256 netSyOut, uint256 netSyFee)
func (_PendleMarket *PendleMarketSession) SwapExactPtForSy(receiver common.Address, exactPtIn *big.Int, data []byte) (*types.Transaction, error) {
	return _PendleMarket.Contract.SwapExactPtForSy(&_PendleMarket.TransactOpts, receiver, exactPtIn, data)
}

// SwapExactPtForSy is a paid mutator transaction binding the contract method 0x29910b11.
//
// Solidity: function swapExactPtForSy(address receiver, uint256 exactPtIn, bytes data) returns(uint256 netSyOut, uint256 netSyFee)
func (_PendleMarket *PendleMarketTransactorSession) SwapExactPtForSy(receiver common.Address, exactPtIn *big.Int, data []byte) (*types.Transaction, error) {
	return _PendleMarket.Contract.SwapExactPtForSy(&_PendleMarket.TransactOpts, receiver, exactPtIn, data)
}

// SwapSyForExactPt is a paid mutator transaction binding the contract method 0x5b709f17.
//
// Solidity: function swapSyForExactPt(address receiver, uint256 exactPtOut, bytes data) returns(uint256 netSyIn, uint256 netSyFee)
func (_PendleMarket *PendleMarketTransactor) SwapSyForExactPt(opts *bind.TransactOpts, receiver common.Address, exactPtOut *big.Int, data []byte) (*types.Transaction, error) {
	return _PendleMarket.contract.Transact(opts, "swapSyForExactPt", receiver, exactPtOut, data)
}

// SwapSyForExactPt is a paid mutator transaction binding the contract method 0x5b709f17.
//
// Solidity: function swapSyForExactPt(address receiver, uint256 exactPtOut, bytes data) returns(uint256 netSyIn, uint256 netSyFee)
func (_PendleMarket *PendleMarketSession) SwapSyForExactPt(receiver common.Address, exactPtOut *big.Int, data []byte) (*types.Transaction, error) {
	return _PendleMarket.Contract.SwapSyForExactPt(&_PendleMarket.TransactOpts, receiver, exactPtOut, data)
}

// SwapSyForExactPt is a paid mutator transaction binding the contract method 0x5b709f17.
//
// Solidity: function swapSyForExactPt(address receiver, uint256 exactPtOut, bytes data) returns(uint256 netSyIn, uint256 netSyFee)
func (_PendleMarket *PendleMarketTransactorSession) SwapSyForExactPt(receiver common.Address, exactPtOut *big.Int, data []byte) (*types.Transaction, error) {
	return _PendleMarket.Contract.SwapSyForExactPt(&_PendleMarket.TransactOpts, receiver, exactPtOut, data)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_PendleMarket *PendleMarketTransactor) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _PendleMarket.contract.Transact(opts, "transfer", to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_PendleMarket *PendleMarketSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _PendleMarket.Contract.Transfer(&_PendleMarket.TransactOpts, to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_PendleMarket *PendleMarketTransactorSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _PendleMarket.Contract.Transfer(&_PendleMarket.TransactOpts, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_PendleMarket *PendleMarketTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _PendleMarket.contract.Transact(opts, "transferFrom", from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_PendleMarket *PendleMarketSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _PendleMarket.Contract.TransferFrom(&_PendleMarket.TransactOpts, from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_PendleMarket *PendleMarketTransactorSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _PendleMarket.Contract.TransferFrom(&_PendleMarket.TransactOpts, from, to, amount)
}

// PendleMarketApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the PendleMarket contract.
type PendleMarketApprovalIterator struct {
	Event *PendleMarketApproval // Event containing the contract specifics and raw log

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
func (it *PendleMarketApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleMarketApproval)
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
		it.Event = new(PendleMarketApproval)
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
func (it *PendleMarketApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleMarketApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleMarketApproval represents a Approval event raised by the PendleMarket contract.
type PendleMarketApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_PendleMarket *PendleMarketFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*PendleMarketApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _PendleMarket.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &PendleMarketApprovalIterator{contract: _PendleMarket.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_PendleMarket *PendleMarketFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *PendleMarketApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _PendleMarket.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleMarketApproval)
				if err := _PendleMarket.contract.UnpackLog(event, "Approval", log); err != nil {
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
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_PendleMarket *PendleMarketFilterer) ParseApproval(log types.Log) (*PendleMarketApproval, error) {
	event := new(PendleMarketApproval)
	if err := _PendleMarket.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleMarketBurnIterator is returned from FilterBurn and is used to iterate over the raw logs and unpacked data for Burn events raised by the PendleMarket contract.
type PendleMarketBurnIterator struct {
	Event *PendleMarketBurn // Event containing the contract specifics and raw log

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
func (it *PendleMarketBurnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleMarketBurn)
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
		it.Event = new(PendleMarketBurn)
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
func (it *PendleMarketBurnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleMarketBurnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleMarketBurn represents a Burn event raised by the PendleMarket contract.
type PendleMarketBurn struct {
	ReceiverSy  common.Address
	ReceiverPt  common.Address
	NetLpBurned *big.Int
	NetSyOut    *big.Int
	NetPtOut    *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterBurn is a free log retrieval operation binding the contract event 0x4cf25bc1d991c17529c25213d3cc0cda295eeaad5f13f361969b12ea48015f90.
//
// Solidity: event Burn(address indexed receiverSy, address indexed receiverPt, uint256 netLpBurned, uint256 netSyOut, uint256 netPtOut)
func (_PendleMarket *PendleMarketFilterer) FilterBurn(opts *bind.FilterOpts, receiverSy []common.Address, receiverPt []common.Address) (*PendleMarketBurnIterator, error) {

	var receiverSyRule []interface{}
	for _, receiverSyItem := range receiverSy {
		receiverSyRule = append(receiverSyRule, receiverSyItem)
	}
	var receiverPtRule []interface{}
	for _, receiverPtItem := range receiverPt {
		receiverPtRule = append(receiverPtRule, receiverPtItem)
	}

	logs, sub, err := _PendleMarket.contract.FilterLogs(opts, "Burn", receiverSyRule, receiverPtRule)
	if err != nil {
		return nil, err
	}
	return &PendleMarketBurnIterator{contract: _PendleMarket.contract, event: "Burn", logs: logs, sub: sub}, nil
}

// WatchBurn is a free log subscription operation binding the contract event 0x4cf25bc1d991c17529c25213d3cc0cda295eeaad5f13f361969b12ea48015f90.
//
// Solidity: event Burn(address indexed receiverSy, address indexed receiverPt, uint256 netLpBurned, uint256 netSyOut, uint256 netPtOut)
func (_PendleMarket *PendleMarketFilterer) WatchBurn(opts *bind.WatchOpts, sink chan<- *PendleMarketBurn, receiverSy []common.Address, receiverPt []common.Address) (event.Subscription, error) {

	var receiverSyRule []interface{}
	for _, receiverSyItem := range receiverSy {
		receiverSyRule = append(receiverSyRule, receiverSyItem)
	}
	var receiverPtRule []interface{}
	for _, receiverPtItem := range receiverPt {
		receiverPtRule = append(receiverPtRule, receiverPtItem)
	}

	logs, sub, err := _PendleMarket.contract.WatchLogs(opts, "Burn", receiverSyRule, receiverPtRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleMarketBurn)
				if err := _PendleMarket.contract.UnpackLog(event, "Burn", log); err != nil {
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

// ParseBurn is a log parse operation binding the contract event 0x4cf25bc1d991c17529c25213d3cc0cda295eeaad5f13f361969b12ea48015f90.
//
// Solidity: event Burn(address indexed receiverSy, address indexed receiverPt, uint256 netLpBurned, uint256 netSyOut, uint256 netPtOut)
func (_PendleMarket *PendleMarketFilterer) ParseBurn(log types.Log) (*PendleMarketBurn, error) {
	event := new(PendleMarketBurn)
	if err := _PendleMarket.contract.UnpackLog(event, "Burn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleMarketIncreaseObservationCardinalityNextIterator is returned from FilterIncreaseObservationCardinalityNext and is used to iterate over the raw logs and unpacked data for IncreaseObservationCardinalityNext events raised by the PendleMarket contract.
type PendleMarketIncreaseObservationCardinalityNextIterator struct {
	Event *PendleMarketIncreaseObservationCardinalityNext // Event containing the contract specifics and raw log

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
func (it *PendleMarketIncreaseObservationCardinalityNextIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleMarketIncreaseObservationCardinalityNext)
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
		it.Event = new(PendleMarketIncreaseObservationCardinalityNext)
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
func (it *PendleMarketIncreaseObservationCardinalityNextIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleMarketIncreaseObservationCardinalityNextIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleMarketIncreaseObservationCardinalityNext represents a IncreaseObservationCardinalityNext event raised by the PendleMarket contract.
type PendleMarketIncreaseObservationCardinalityNext struct {
	ObservationCardinalityNextOld uint16
	ObservationCardinalityNextNew uint16
	Raw                           types.Log // Blockchain specific contextual infos
}

// FilterIncreaseObservationCardinalityNext is a free log retrieval operation binding the contract event 0xac49e518f90a358f652e4400164f05a5d8f7e35e7747279bc3a93dbf584e125a.
//
// Solidity: event IncreaseObservationCardinalityNext(uint16 observationCardinalityNextOld, uint16 observationCardinalityNextNew)
func (_PendleMarket *PendleMarketFilterer) FilterIncreaseObservationCardinalityNext(opts *bind.FilterOpts) (*PendleMarketIncreaseObservationCardinalityNextIterator, error) {

	logs, sub, err := _PendleMarket.contract.FilterLogs(opts, "IncreaseObservationCardinalityNext")
	if err != nil {
		return nil, err
	}
	return &PendleMarketIncreaseObservationCardinalityNextIterator{contract: _PendleMarket.contract, event: "IncreaseObservationCardinalityNext", logs: logs, sub: sub}, nil
}

// WatchIncreaseObservationCardinalityNext is a free log subscription operation binding the contract event 0xac49e518f90a358f652e4400164f05a5d8f7e35e7747279bc3a93dbf584e125a.
//
// Solidity: event IncreaseObservationCardinalityNext(uint16 observationCardinalityNextOld, uint16 observationCardinalityNextNew)
func (_PendleMarket *PendleMarketFilterer) WatchIncreaseObservationCardinalityNext(opts *bind.WatchOpts, sink chan<- *PendleMarketIncreaseObservationCardinalityNext) (event.Subscription, error) {

	logs, sub, err := _PendleMarket.contract.WatchLogs(opts, "IncreaseObservationCardinalityNext")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleMarketIncreaseObservationCardinalityNext)
				if err := _PendleMarket.contract.UnpackLog(event, "IncreaseObservationCardinalityNext", log); err != nil {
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

// ParseIncreaseObservationCardinalityNext is a log parse operation binding the contract event 0xac49e518f90a358f652e4400164f05a5d8f7e35e7747279bc3a93dbf584e125a.
//
// Solidity: event IncreaseObservationCardinalityNext(uint16 observationCardinalityNextOld, uint16 observationCardinalityNextNew)
func (_PendleMarket *PendleMarketFilterer) ParseIncreaseObservationCardinalityNext(log types.Log) (*PendleMarketIncreaseObservationCardinalityNext, error) {
	event := new(PendleMarketIncreaseObservationCardinalityNext)
	if err := _PendleMarket.contract.UnpackLog(event, "IncreaseObservationCardinalityNext", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleMarketMintIterator is returned from FilterMint and is used to iterate over the raw logs and unpacked data for Mint events raised by the PendleMarket contract.
type PendleMarketMintIterator struct {
	Event *PendleMarketMint // Event containing the contract specifics and raw log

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
func (it *PendleMarketMintIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleMarketMint)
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
		it.Event = new(PendleMarketMint)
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
func (it *PendleMarketMintIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleMarketMintIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleMarketMint represents a Mint event raised by the PendleMarket contract.
type PendleMarketMint struct {
	Receiver    common.Address
	NetLpMinted *big.Int
	NetSyUsed   *big.Int
	NetPtUsed   *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterMint is a free log retrieval operation binding the contract event 0xb4c03061fb5b7fed76389d5af8f2e0ddb09f8c70d1333abbb62582835e10accb.
//
// Solidity: event Mint(address indexed receiver, uint256 netLpMinted, uint256 netSyUsed, uint256 netPtUsed)
func (_PendleMarket *PendleMarketFilterer) FilterMint(opts *bind.FilterOpts, receiver []common.Address) (*PendleMarketMintIterator, error) {

	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _PendleMarket.contract.FilterLogs(opts, "Mint", receiverRule)
	if err != nil {
		return nil, err
	}
	return &PendleMarketMintIterator{contract: _PendleMarket.contract, event: "Mint", logs: logs, sub: sub}, nil
}

// WatchMint is a free log subscription operation binding the contract event 0xb4c03061fb5b7fed76389d5af8f2e0ddb09f8c70d1333abbb62582835e10accb.
//
// Solidity: event Mint(address indexed receiver, uint256 netLpMinted, uint256 netSyUsed, uint256 netPtUsed)
func (_PendleMarket *PendleMarketFilterer) WatchMint(opts *bind.WatchOpts, sink chan<- *PendleMarketMint, receiver []common.Address) (event.Subscription, error) {

	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _PendleMarket.contract.WatchLogs(opts, "Mint", receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleMarketMint)
				if err := _PendleMarket.contract.UnpackLog(event, "Mint", log); err != nil {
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

// ParseMint is a log parse operation binding the contract event 0xb4c03061fb5b7fed76389d5af8f2e0ddb09f8c70d1333abbb62582835e10accb.
//
// Solidity: event Mint(address indexed receiver, uint256 netLpMinted, uint256 netSyUsed, uint256 netPtUsed)
func (_PendleMarket *PendleMarketFilterer) ParseMint(log types.Log) (*PendleMarketMint, error) {
	event := new(PendleMarketMint)
	if err := _PendleMarket.contract.UnpackLog(event, "Mint", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleMarketRedeemRewardsIterator is returned from FilterRedeemRewards and is used to iterate over the raw logs and unpacked data for RedeemRewards events raised by the PendleMarket contract.
type PendleMarketRedeemRewardsIterator struct {
	Event *PendleMarketRedeemRewards // Event containing the contract specifics and raw log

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
func (it *PendleMarketRedeemRewardsIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleMarketRedeemRewards)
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
		it.Event = new(PendleMarketRedeemRewards)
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
func (it *PendleMarketRedeemRewardsIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleMarketRedeemRewardsIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleMarketRedeemRewards represents a RedeemRewards event raised by the PendleMarket contract.
type PendleMarketRedeemRewards struct {
	User       common.Address
	RewardsOut []*big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterRedeemRewards is a free log retrieval operation binding the contract event 0x78d61a0c27b13f43911095f9f356f14daa3cd8b125eea1aa22421245e90e813d.
//
// Solidity: event RedeemRewards(address indexed user, uint256[] rewardsOut)
func (_PendleMarket *PendleMarketFilterer) FilterRedeemRewards(opts *bind.FilterOpts, user []common.Address) (*PendleMarketRedeemRewardsIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _PendleMarket.contract.FilterLogs(opts, "RedeemRewards", userRule)
	if err != nil {
		return nil, err
	}
	return &PendleMarketRedeemRewardsIterator{contract: _PendleMarket.contract, event: "RedeemRewards", logs: logs, sub: sub}, nil
}

// WatchRedeemRewards is a free log subscription operation binding the contract event 0x78d61a0c27b13f43911095f9f356f14daa3cd8b125eea1aa22421245e90e813d.
//
// Solidity: event RedeemRewards(address indexed user, uint256[] rewardsOut)
func (_PendleMarket *PendleMarketFilterer) WatchRedeemRewards(opts *bind.WatchOpts, sink chan<- *PendleMarketRedeemRewards, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _PendleMarket.contract.WatchLogs(opts, "RedeemRewards", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleMarketRedeemRewards)
				if err := _PendleMarket.contract.UnpackLog(event, "RedeemRewards", log); err != nil {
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

// ParseRedeemRewards is a log parse operation binding the contract event 0x78d61a0c27b13f43911095f9f356f14daa3cd8b125eea1aa22421245e90e813d.
//
// Solidity: event RedeemRewards(address indexed user, uint256[] rewardsOut)
func (_PendleMarket *PendleMarketFilterer) ParseRedeemRewards(log types.Log) (*PendleMarketRedeemRewards, error) {
	event := new(PendleMarketRedeemRewards)
	if err := _PendleMarket.contract.UnpackLog(event, "RedeemRewards", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleMarketSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the PendleMarket contract.
type PendleMarketSwapIterator struct {
	Event *PendleMarketSwap // Event containing the contract specifics and raw log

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
func (it *PendleMarketSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleMarketSwap)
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
		it.Event = new(PendleMarketSwap)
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
func (it *PendleMarketSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleMarketSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleMarketSwap represents a Swap event raised by the PendleMarket contract.
type PendleMarketSwap struct {
	Caller         common.Address
	Receiver       common.Address
	NetPtOut       *big.Int
	NetSyOut       *big.Int
	NetSyFee       *big.Int
	NetSyToReserve *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0x829000a5bc6a12d46e30cdcecd7c56b1efd88f6d7d059da6734a04f3764557c4.
//
// Solidity: event Swap(address indexed caller, address indexed receiver, int256 netPtOut, int256 netSyOut, uint256 netSyFee, uint256 netSyToReserve)
func (_PendleMarket *PendleMarketFilterer) FilterSwap(opts *bind.FilterOpts, caller []common.Address, receiver []common.Address) (*PendleMarketSwapIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _PendleMarket.contract.FilterLogs(opts, "Swap", callerRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &PendleMarketSwapIterator{contract: _PendleMarket.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0x829000a5bc6a12d46e30cdcecd7c56b1efd88f6d7d059da6734a04f3764557c4.
//
// Solidity: event Swap(address indexed caller, address indexed receiver, int256 netPtOut, int256 netSyOut, uint256 netSyFee, uint256 netSyToReserve)
func (_PendleMarket *PendleMarketFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *PendleMarketSwap, caller []common.Address, receiver []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _PendleMarket.contract.WatchLogs(opts, "Swap", callerRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleMarketSwap)
				if err := _PendleMarket.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0x829000a5bc6a12d46e30cdcecd7c56b1efd88f6d7d059da6734a04f3764557c4.
//
// Solidity: event Swap(address indexed caller, address indexed receiver, int256 netPtOut, int256 netSyOut, uint256 netSyFee, uint256 netSyToReserve)
func (_PendleMarket *PendleMarketFilterer) ParseSwap(log types.Log) (*PendleMarketSwap, error) {
	event := new(PendleMarketSwap)
	if err := _PendleMarket.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleMarketTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the PendleMarket contract.
type PendleMarketTransferIterator struct {
	Event *PendleMarketTransfer // Event containing the contract specifics and raw log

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
func (it *PendleMarketTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleMarketTransfer)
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
		it.Event = new(PendleMarketTransfer)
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
func (it *PendleMarketTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleMarketTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleMarketTransfer represents a Transfer event raised by the PendleMarket contract.
type PendleMarketTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_PendleMarket *PendleMarketFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*PendleMarketTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _PendleMarket.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &PendleMarketTransferIterator{contract: _PendleMarket.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_PendleMarket *PendleMarketFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *PendleMarketTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _PendleMarket.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleMarketTransfer)
				if err := _PendleMarket.contract.UnpackLog(event, "Transfer", log); err != nil {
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
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_PendleMarket *PendleMarketFilterer) ParseTransfer(log types.Log) (*PendleMarketTransfer, error) {
	event := new(PendleMarketTransfer)
	if err := _PendleMarket.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleMarketUpdateImpliedRateIterator is returned from FilterUpdateImpliedRate and is used to iterate over the raw logs and unpacked data for UpdateImpliedRate events raised by the PendleMarket contract.
type PendleMarketUpdateImpliedRateIterator struct {
	Event *PendleMarketUpdateImpliedRate // Event containing the contract specifics and raw log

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
func (it *PendleMarketUpdateImpliedRateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleMarketUpdateImpliedRate)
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
		it.Event = new(PendleMarketUpdateImpliedRate)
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
func (it *PendleMarketUpdateImpliedRateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleMarketUpdateImpliedRateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleMarketUpdateImpliedRate represents a UpdateImpliedRate event raised by the PendleMarket contract.
type PendleMarketUpdateImpliedRate struct {
	Timestamp         *big.Int
	LnLastImpliedRate *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterUpdateImpliedRate is a free log retrieval operation binding the contract event 0x5c0e21d57bb4cf91d8fe238d6f92e2685a695371b19209afcce6217b478f83e1.
//
// Solidity: event UpdateImpliedRate(uint256 indexed timestamp, uint256 lnLastImpliedRate)
func (_PendleMarket *PendleMarketFilterer) FilterUpdateImpliedRate(opts *bind.FilterOpts, timestamp []*big.Int) (*PendleMarketUpdateImpliedRateIterator, error) {

	var timestampRule []interface{}
	for _, timestampItem := range timestamp {
		timestampRule = append(timestampRule, timestampItem)
	}

	logs, sub, err := _PendleMarket.contract.FilterLogs(opts, "UpdateImpliedRate", timestampRule)
	if err != nil {
		return nil, err
	}
	return &PendleMarketUpdateImpliedRateIterator{contract: _PendleMarket.contract, event: "UpdateImpliedRate", logs: logs, sub: sub}, nil
}

// WatchUpdateImpliedRate is a free log subscription operation binding the contract event 0x5c0e21d57bb4cf91d8fe238d6f92e2685a695371b19209afcce6217b478f83e1.
//
// Solidity: event UpdateImpliedRate(uint256 indexed timestamp, uint256 lnLastImpliedRate)
func (_PendleMarket *PendleMarketFilterer) WatchUpdateImpliedRate(opts *bind.WatchOpts, sink chan<- *PendleMarketUpdateImpliedRate, timestamp []*big.Int) (event.Subscription, error) {

	var timestampRule []interface{}
	for _, timestampItem := range timestamp {
		timestampRule = append(timestampRule, timestampItem)
	}

	logs, sub, err := _PendleMarket.contract.WatchLogs(opts, "UpdateImpliedRate", timestampRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleMarketUpdateImpliedRate)
				if err := _PendleMarket.contract.UnpackLog(event, "UpdateImpliedRate", log); err != nil {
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

// ParseUpdateImpliedRate is a log parse operation binding the contract event 0x5c0e21d57bb4cf91d8fe238d6f92e2685a695371b19209afcce6217b478f83e1.
//
// Solidity: event UpdateImpliedRate(uint256 indexed timestamp, uint256 lnLastImpliedRate)
func (_PendleMarket *PendleMarketFilterer) ParseUpdateImpliedRate(log types.Log) (*PendleMarketUpdateImpliedRate, error) {
	event := new(PendleMarketUpdateImpliedRate)
	if err := _PendleMarket.contract.UnpackLog(event, "UpdateImpliedRate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
