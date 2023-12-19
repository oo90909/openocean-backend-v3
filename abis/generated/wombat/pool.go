// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package wombat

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

// WombatPoolMetaData contains all meta data concerning the WombatPool contract.
var WombatPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"CORE_UNDERFLOW\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WOMBAT_AMOUNT_TOO_LOW\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WOMBAT_ASSET_ALREADY_EXIST\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WOMBAT_ASSET_ALREADY_PAUSED\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WOMBAT_ASSET_NOT_EXISTS\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WOMBAT_ASSET_NOT_PAUSED\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WOMBAT_CASH_NOT_ENOUGH\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WOMBAT_COV_RATIO_LIMIT_EXCEEDED\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WOMBAT_EXPIRED\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WOMBAT_FORBIDDEN\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WOMBAT_INVALID_VALUE\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WOMBAT_SAME_ADDRESS\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WOMBAT_ZERO_ADDRESS\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WOMBAT_ZERO_AMOUNT\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WOMBAT_ZERO_LIQUIDITY\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"AssetAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"AssetRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Deposit\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"FillPool\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"PausedAsset\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"SetAmpFactor\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"}],\"name\":\"SetDev\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lpDividendRatio\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"retentionRatio\",\"type\":\"uint256\"}],\"name\":\"SetFee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"}],\"name\":\"SetFeeTo\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"SetHaircutRate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"}],\"name\":\"SetMasterWombat\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"SetMintFeeThreshold\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"toToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fromAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"toAmount\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"TransferTipBucket\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"UnpausedAsset\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Withdraw\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"addAsset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"addressOfAsset\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"ampFactor\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minimumLiquidity\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"shouldStake\",\"type\":\"bool\"}],\"name\":\"deposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"dev\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"endCovRatio\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"exchangeRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"xr\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeTo\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"fillPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTokens\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"globalEquilCovRatio\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"equilCovRatio\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"invariantInUint\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"haircutRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"ampFactor_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"haircutRate_\",\"type\":\"uint256\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"isPaused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lpDividendRatio\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"masterWombat\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"mintFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"feeCollected\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"mintFeeThreshold\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"pauseAsset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"toToken\",\"type\":\"address\"},{\"internalType\":\"int256\",\"name\":\"toAmount\",\"type\":\"int256\"}],\"name\":\"quoteAmountIn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"haircut\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"quotePotentialDeposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"reward\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"toToken\",\"type\":\"address\"},{\"internalType\":\"int256\",\"name\":\"fromAmount\",\"type\":\"int256\"}],\"name\":\"quotePotentialSwap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"potentialOutcome\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"haircut\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"}],\"name\":\"quotePotentialWithdraw\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"toToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"}],\"name\":\"quotePotentialWithdrawFromOtherAsset\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"withdrewAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"removeAsset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"retentionRatio\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"ampFactor_\",\"type\":\"uint256\"}],\"name\":\"setAmpFactor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint128\",\"name\":\"startCovRatio_\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"endCovRatio_\",\"type\":\"uint128\"}],\"name\":\"setCovRatioFeeParam\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"dev_\",\"type\":\"address\"}],\"name\":\"setDev\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"lpDividendRatio_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"retentionRatio_\",\"type\":\"uint256\"}],\"name\":\"setFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"feeTo_\",\"type\":\"address\"}],\"name\":\"setFeeTo\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"haircutRate_\",\"type\":\"uint256\"}],\"name\":\"setHaircutRate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"masterWombat_\",\"type\":\"address\"}],\"name\":\"setMasterWombat\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"mintFeeThreshold_\",\"type\":\"uint256\"}],\"name\":\"setMintFeeThreshold\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"startCovRatio\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"toToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"fromAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minimumToAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"swap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"actualToAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"haircut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"tipBucketBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"transferTipBucket\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"unpauseAsset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minimumAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"withdraw\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"toToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minimumAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"withdrawFromOtherAsset\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"toAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// WombatPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use WombatPoolMetaData.ABI instead.
var WombatPoolABI = WombatPoolMetaData.ABI

// WombatPool is an auto generated Go binding around an Ethereum contract.
type WombatPool struct {
	WombatPoolCaller     // Read-only binding to the contract
	WombatPoolTransactor // Write-only binding to the contract
	WombatPoolFilterer   // Log filterer for contract events
}

// WombatPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type WombatPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WombatPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type WombatPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WombatPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type WombatPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WombatPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type WombatPoolSession struct {
	Contract     *WombatPool       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// WombatPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type WombatPoolCallerSession struct {
	Contract *WombatPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// WombatPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type WombatPoolTransactorSession struct {
	Contract     *WombatPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// WombatPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type WombatPoolRaw struct {
	Contract *WombatPool // Generic contract binding to access the raw methods on
}

// WombatPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type WombatPoolCallerRaw struct {
	Contract *WombatPoolCaller // Generic read-only contract binding to access the raw methods on
}

// WombatPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type WombatPoolTransactorRaw struct {
	Contract *WombatPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewWombatPool creates a new instance of WombatPool, bound to a specific deployed contract.
func NewWombatPool(address common.Address, backend bind.ContractBackend) (*WombatPool, error) {
	contract, err := bindWombatPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &WombatPool{WombatPoolCaller: WombatPoolCaller{contract: contract}, WombatPoolTransactor: WombatPoolTransactor{contract: contract}, WombatPoolFilterer: WombatPoolFilterer{contract: contract}}, nil
}

// NewWombatPoolCaller creates a new read-only instance of WombatPool, bound to a specific deployed contract.
func NewWombatPoolCaller(address common.Address, caller bind.ContractCaller) (*WombatPoolCaller, error) {
	contract, err := bindWombatPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &WombatPoolCaller{contract: contract}, nil
}

// NewWombatPoolTransactor creates a new write-only instance of WombatPool, bound to a specific deployed contract.
func NewWombatPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*WombatPoolTransactor, error) {
	contract, err := bindWombatPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &WombatPoolTransactor{contract: contract}, nil
}

// NewWombatPoolFilterer creates a new log filterer instance of WombatPool, bound to a specific deployed contract.
func NewWombatPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*WombatPoolFilterer, error) {
	contract, err := bindWombatPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &WombatPoolFilterer{contract: contract}, nil
}

// bindWombatPool binds a generic wrapper to an already deployed contract.
func bindWombatPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := WombatPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_WombatPool *WombatPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _WombatPool.Contract.WombatPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_WombatPool *WombatPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WombatPool.Contract.WombatPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_WombatPool *WombatPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _WombatPool.Contract.WombatPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_WombatPool *WombatPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _WombatPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_WombatPool *WombatPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WombatPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_WombatPool *WombatPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _WombatPool.Contract.contract.Transact(opts, method, params...)
}

// AddressOfAsset is a free data retrieval call binding the contract method 0xe9249cc7.
//
// Solidity: function addressOfAsset(address token) view returns(address)
func (_WombatPool *WombatPoolCaller) AddressOfAsset(opts *bind.CallOpts, token common.Address) (common.Address, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "addressOfAsset", token)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AddressOfAsset is a free data retrieval call binding the contract method 0xe9249cc7.
//
// Solidity: function addressOfAsset(address token) view returns(address)
func (_WombatPool *WombatPoolSession) AddressOfAsset(token common.Address) (common.Address, error) {
	return _WombatPool.Contract.AddressOfAsset(&_WombatPool.CallOpts, token)
}

// AddressOfAsset is a free data retrieval call binding the contract method 0xe9249cc7.
//
// Solidity: function addressOfAsset(address token) view returns(address)
func (_WombatPool *WombatPoolCallerSession) AddressOfAsset(token common.Address) (common.Address, error) {
	return _WombatPool.Contract.AddressOfAsset(&_WombatPool.CallOpts, token)
}

// AmpFactor is a free data retrieval call binding the contract method 0x017b8292.
//
// Solidity: function ampFactor() view returns(uint256)
func (_WombatPool *WombatPoolCaller) AmpFactor(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "ampFactor")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AmpFactor is a free data retrieval call binding the contract method 0x017b8292.
//
// Solidity: function ampFactor() view returns(uint256)
func (_WombatPool *WombatPoolSession) AmpFactor() (*big.Int, error) {
	return _WombatPool.Contract.AmpFactor(&_WombatPool.CallOpts)
}

// AmpFactor is a free data retrieval call binding the contract method 0x017b8292.
//
// Solidity: function ampFactor() view returns(uint256)
func (_WombatPool *WombatPoolCallerSession) AmpFactor() (*big.Int, error) {
	return _WombatPool.Contract.AmpFactor(&_WombatPool.CallOpts)
}

// Dev is a free data retrieval call binding the contract method 0x91cca3db.
//
// Solidity: function dev() view returns(address)
func (_WombatPool *WombatPoolCaller) Dev(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "dev")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Dev is a free data retrieval call binding the contract method 0x91cca3db.
//
// Solidity: function dev() view returns(address)
func (_WombatPool *WombatPoolSession) Dev() (common.Address, error) {
	return _WombatPool.Contract.Dev(&_WombatPool.CallOpts)
}

// Dev is a free data retrieval call binding the contract method 0x91cca3db.
//
// Solidity: function dev() view returns(address)
func (_WombatPool *WombatPoolCallerSession) Dev() (common.Address, error) {
	return _WombatPool.Contract.Dev(&_WombatPool.CallOpts)
}

// EndCovRatio is a free data retrieval call binding the contract method 0x74cbbdb9.
//
// Solidity: function endCovRatio() view returns(uint128)
func (_WombatPool *WombatPoolCaller) EndCovRatio(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "endCovRatio")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// EndCovRatio is a free data retrieval call binding the contract method 0x74cbbdb9.
//
// Solidity: function endCovRatio() view returns(uint128)
func (_WombatPool *WombatPoolSession) EndCovRatio() (*big.Int, error) {
	return _WombatPool.Contract.EndCovRatio(&_WombatPool.CallOpts)
}

// EndCovRatio is a free data retrieval call binding the contract method 0x74cbbdb9.
//
// Solidity: function endCovRatio() view returns(uint128)
func (_WombatPool *WombatPoolCallerSession) EndCovRatio() (*big.Int, error) {
	return _WombatPool.Contract.EndCovRatio(&_WombatPool.CallOpts)
}

// ExchangeRate is a free data retrieval call binding the contract method 0xdc3b7c8b.
//
// Solidity: function exchangeRate(address token) view returns(uint256 xr)
func (_WombatPool *WombatPoolCaller) ExchangeRate(opts *bind.CallOpts, token common.Address) (*big.Int, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "exchangeRate", token)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ExchangeRate is a free data retrieval call binding the contract method 0xdc3b7c8b.
//
// Solidity: function exchangeRate(address token) view returns(uint256 xr)
func (_WombatPool *WombatPoolSession) ExchangeRate(token common.Address) (*big.Int, error) {
	return _WombatPool.Contract.ExchangeRate(&_WombatPool.CallOpts, token)
}

// ExchangeRate is a free data retrieval call binding the contract method 0xdc3b7c8b.
//
// Solidity: function exchangeRate(address token) view returns(uint256 xr)
func (_WombatPool *WombatPoolCallerSession) ExchangeRate(token common.Address) (*big.Int, error) {
	return _WombatPool.Contract.ExchangeRate(&_WombatPool.CallOpts, token)
}

// FeeTo is a free data retrieval call binding the contract method 0x017e7e58.
//
// Solidity: function feeTo() view returns(address)
func (_WombatPool *WombatPoolCaller) FeeTo(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "feeTo")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FeeTo is a free data retrieval call binding the contract method 0x017e7e58.
//
// Solidity: function feeTo() view returns(address)
func (_WombatPool *WombatPoolSession) FeeTo() (common.Address, error) {
	return _WombatPool.Contract.FeeTo(&_WombatPool.CallOpts)
}

// FeeTo is a free data retrieval call binding the contract method 0x017e7e58.
//
// Solidity: function feeTo() view returns(address)
func (_WombatPool *WombatPoolCallerSession) FeeTo() (common.Address, error) {
	return _WombatPool.Contract.FeeTo(&_WombatPool.CallOpts)
}

// GetTokens is a free data retrieval call binding the contract method 0xaa6ca808.
//
// Solidity: function getTokens() view returns(address[])
func (_WombatPool *WombatPoolCaller) GetTokens(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "getTokens")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetTokens is a free data retrieval call binding the contract method 0xaa6ca808.
//
// Solidity: function getTokens() view returns(address[])
func (_WombatPool *WombatPoolSession) GetTokens() ([]common.Address, error) {
	return _WombatPool.Contract.GetTokens(&_WombatPool.CallOpts)
}

// GetTokens is a free data retrieval call binding the contract method 0xaa6ca808.
//
// Solidity: function getTokens() view returns(address[])
func (_WombatPool *WombatPoolCallerSession) GetTokens() ([]common.Address, error) {
	return _WombatPool.Contract.GetTokens(&_WombatPool.CallOpts)
}

// GlobalEquilCovRatio is a free data retrieval call binding the contract method 0x8a2dfe09.
//
// Solidity: function globalEquilCovRatio() view returns(uint256 equilCovRatio, uint256 invariantInUint)
func (_WombatPool *WombatPoolCaller) GlobalEquilCovRatio(opts *bind.CallOpts) (struct {
	EquilCovRatio   *big.Int
	InvariantInUint *big.Int
}, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "globalEquilCovRatio")

	outstruct := new(struct {
		EquilCovRatio   *big.Int
		InvariantInUint *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.EquilCovRatio = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.InvariantInUint = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GlobalEquilCovRatio is a free data retrieval call binding the contract method 0x8a2dfe09.
//
// Solidity: function globalEquilCovRatio() view returns(uint256 equilCovRatio, uint256 invariantInUint)
func (_WombatPool *WombatPoolSession) GlobalEquilCovRatio() (struct {
	EquilCovRatio   *big.Int
	InvariantInUint *big.Int
}, error) {
	return _WombatPool.Contract.GlobalEquilCovRatio(&_WombatPool.CallOpts)
}

// GlobalEquilCovRatio is a free data retrieval call binding the contract method 0x8a2dfe09.
//
// Solidity: function globalEquilCovRatio() view returns(uint256 equilCovRatio, uint256 invariantInUint)
func (_WombatPool *WombatPoolCallerSession) GlobalEquilCovRatio() (struct {
	EquilCovRatio   *big.Int
	InvariantInUint *big.Int
}, error) {
	return _WombatPool.Contract.GlobalEquilCovRatio(&_WombatPool.CallOpts)
}

// HaircutRate is a free data retrieval call binding the contract method 0xd0dd0e56.
//
// Solidity: function haircutRate() view returns(uint256)
func (_WombatPool *WombatPoolCaller) HaircutRate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "haircutRate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// HaircutRate is a free data retrieval call binding the contract method 0xd0dd0e56.
//
// Solidity: function haircutRate() view returns(uint256)
func (_WombatPool *WombatPoolSession) HaircutRate() (*big.Int, error) {
	return _WombatPool.Contract.HaircutRate(&_WombatPool.CallOpts)
}

// HaircutRate is a free data retrieval call binding the contract method 0xd0dd0e56.
//
// Solidity: function haircutRate() view returns(uint256)
func (_WombatPool *WombatPoolCallerSession) HaircutRate() (*big.Int, error) {
	return _WombatPool.Contract.HaircutRate(&_WombatPool.CallOpts)
}

// IsPaused is a free data retrieval call binding the contract method 0x5b14f183.
//
// Solidity: function isPaused(address token) view returns(bool)
func (_WombatPool *WombatPoolCaller) IsPaused(opts *bind.CallOpts, token common.Address) (bool, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "isPaused", token)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPaused is a free data retrieval call binding the contract method 0x5b14f183.
//
// Solidity: function isPaused(address token) view returns(bool)
func (_WombatPool *WombatPoolSession) IsPaused(token common.Address) (bool, error) {
	return _WombatPool.Contract.IsPaused(&_WombatPool.CallOpts, token)
}

// IsPaused is a free data retrieval call binding the contract method 0x5b14f183.
//
// Solidity: function isPaused(address token) view returns(bool)
func (_WombatPool *WombatPoolCallerSession) IsPaused(token common.Address) (bool, error) {
	return _WombatPool.Contract.IsPaused(&_WombatPool.CallOpts, token)
}

// LpDividendRatio is a free data retrieval call binding the contract method 0x815bfd29.
//
// Solidity: function lpDividendRatio() view returns(uint256)
func (_WombatPool *WombatPoolCaller) LpDividendRatio(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "lpDividendRatio")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LpDividendRatio is a free data retrieval call binding the contract method 0x815bfd29.
//
// Solidity: function lpDividendRatio() view returns(uint256)
func (_WombatPool *WombatPoolSession) LpDividendRatio() (*big.Int, error) {
	return _WombatPool.Contract.LpDividendRatio(&_WombatPool.CallOpts)
}

// LpDividendRatio is a free data retrieval call binding the contract method 0x815bfd29.
//
// Solidity: function lpDividendRatio() view returns(uint256)
func (_WombatPool *WombatPoolCallerSession) LpDividendRatio() (*big.Int, error) {
	return _WombatPool.Contract.LpDividendRatio(&_WombatPool.CallOpts)
}

// MasterWombat is a free data retrieval call binding the contract method 0x3bd61ba8.
//
// Solidity: function masterWombat() view returns(address)
func (_WombatPool *WombatPoolCaller) MasterWombat(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "masterWombat")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MasterWombat is a free data retrieval call binding the contract method 0x3bd61ba8.
//
// Solidity: function masterWombat() view returns(address)
func (_WombatPool *WombatPoolSession) MasterWombat() (common.Address, error) {
	return _WombatPool.Contract.MasterWombat(&_WombatPool.CallOpts)
}

// MasterWombat is a free data retrieval call binding the contract method 0x3bd61ba8.
//
// Solidity: function masterWombat() view returns(address)
func (_WombatPool *WombatPoolCallerSession) MasterWombat() (common.Address, error) {
	return _WombatPool.Contract.MasterWombat(&_WombatPool.CallOpts)
}

// MintFeeThreshold is a free data retrieval call binding the contract method 0x5cfe092e.
//
// Solidity: function mintFeeThreshold() view returns(uint256)
func (_WombatPool *WombatPoolCaller) MintFeeThreshold(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "mintFeeThreshold")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MintFeeThreshold is a free data retrieval call binding the contract method 0x5cfe092e.
//
// Solidity: function mintFeeThreshold() view returns(uint256)
func (_WombatPool *WombatPoolSession) MintFeeThreshold() (*big.Int, error) {
	return _WombatPool.Contract.MintFeeThreshold(&_WombatPool.CallOpts)
}

// MintFeeThreshold is a free data retrieval call binding the contract method 0x5cfe092e.
//
// Solidity: function mintFeeThreshold() view returns(uint256)
func (_WombatPool *WombatPoolCallerSession) MintFeeThreshold() (*big.Int, error) {
	return _WombatPool.Contract.MintFeeThreshold(&_WombatPool.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_WombatPool *WombatPoolCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_WombatPool *WombatPoolSession) Owner() (common.Address, error) {
	return _WombatPool.Contract.Owner(&_WombatPool.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_WombatPool *WombatPoolCallerSession) Owner() (common.Address, error) {
	return _WombatPool.Contract.Owner(&_WombatPool.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_WombatPool *WombatPoolCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_WombatPool *WombatPoolSession) Paused() (bool, error) {
	return _WombatPool.Contract.Paused(&_WombatPool.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_WombatPool *WombatPoolCallerSession) Paused() (bool, error) {
	return _WombatPool.Contract.Paused(&_WombatPool.CallOpts)
}

// QuoteAmountIn is a free data retrieval call binding the contract method 0xfca8f308.
//
// Solidity: function quoteAmountIn(address fromToken, address toToken, int256 toAmount) view returns(uint256 amountIn, uint256 haircut)
func (_WombatPool *WombatPoolCaller) QuoteAmountIn(opts *bind.CallOpts, fromToken common.Address, toToken common.Address, toAmount *big.Int) (struct {
	AmountIn *big.Int
	Haircut  *big.Int
}, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "quoteAmountIn", fromToken, toToken, toAmount)

	outstruct := new(struct {
		AmountIn *big.Int
		Haircut  *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AmountIn = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Haircut = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// QuoteAmountIn is a free data retrieval call binding the contract method 0xfca8f308.
//
// Solidity: function quoteAmountIn(address fromToken, address toToken, int256 toAmount) view returns(uint256 amountIn, uint256 haircut)
func (_WombatPool *WombatPoolSession) QuoteAmountIn(fromToken common.Address, toToken common.Address, toAmount *big.Int) (struct {
	AmountIn *big.Int
	Haircut  *big.Int
}, error) {
	return _WombatPool.Contract.QuoteAmountIn(&_WombatPool.CallOpts, fromToken, toToken, toAmount)
}

// QuoteAmountIn is a free data retrieval call binding the contract method 0xfca8f308.
//
// Solidity: function quoteAmountIn(address fromToken, address toToken, int256 toAmount) view returns(uint256 amountIn, uint256 haircut)
func (_WombatPool *WombatPoolCallerSession) QuoteAmountIn(fromToken common.Address, toToken common.Address, toAmount *big.Int) (struct {
	AmountIn *big.Int
	Haircut  *big.Int
}, error) {
	return _WombatPool.Contract.QuoteAmountIn(&_WombatPool.CallOpts, fromToken, toToken, toAmount)
}

// QuotePotentialDeposit is a free data retrieval call binding the contract method 0x61858e23.
//
// Solidity: function quotePotentialDeposit(address token, uint256 amount) view returns(uint256 liquidity, uint256 reward)
func (_WombatPool *WombatPoolCaller) QuotePotentialDeposit(opts *bind.CallOpts, token common.Address, amount *big.Int) (struct {
	Liquidity *big.Int
	Reward    *big.Int
}, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "quotePotentialDeposit", token, amount)

	outstruct := new(struct {
		Liquidity *big.Int
		Reward    *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Liquidity = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Reward = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// QuotePotentialDeposit is a free data retrieval call binding the contract method 0x61858e23.
//
// Solidity: function quotePotentialDeposit(address token, uint256 amount) view returns(uint256 liquidity, uint256 reward)
func (_WombatPool *WombatPoolSession) QuotePotentialDeposit(token common.Address, amount *big.Int) (struct {
	Liquidity *big.Int
	Reward    *big.Int
}, error) {
	return _WombatPool.Contract.QuotePotentialDeposit(&_WombatPool.CallOpts, token, amount)
}

// QuotePotentialDeposit is a free data retrieval call binding the contract method 0x61858e23.
//
// Solidity: function quotePotentialDeposit(address token, uint256 amount) view returns(uint256 liquidity, uint256 reward)
func (_WombatPool *WombatPoolCallerSession) QuotePotentialDeposit(token common.Address, amount *big.Int) (struct {
	Liquidity *big.Int
	Reward    *big.Int
}, error) {
	return _WombatPool.Contract.QuotePotentialDeposit(&_WombatPool.CallOpts, token, amount)
}

// QuotePotentialSwap is a free data retrieval call binding the contract method 0x4fdd64e5.
//
// Solidity: function quotePotentialSwap(address fromToken, address toToken, int256 fromAmount) view returns(uint256 potentialOutcome, uint256 haircut)
func (_WombatPool *WombatPoolCaller) QuotePotentialSwap(opts *bind.CallOpts, fromToken common.Address, toToken common.Address, fromAmount *big.Int) (struct {
	PotentialOutcome *big.Int
	Haircut          *big.Int
}, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "quotePotentialSwap", fromToken, toToken, fromAmount)

	outstruct := new(struct {
		PotentialOutcome *big.Int
		Haircut          *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.PotentialOutcome = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Haircut = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// QuotePotentialSwap is a free data retrieval call binding the contract method 0x4fdd64e5.
//
// Solidity: function quotePotentialSwap(address fromToken, address toToken, int256 fromAmount) view returns(uint256 potentialOutcome, uint256 haircut)
func (_WombatPool *WombatPoolSession) QuotePotentialSwap(fromToken common.Address, toToken common.Address, fromAmount *big.Int) (struct {
	PotentialOutcome *big.Int
	Haircut          *big.Int
}, error) {
	return _WombatPool.Contract.QuotePotentialSwap(&_WombatPool.CallOpts, fromToken, toToken, fromAmount)
}

// QuotePotentialSwap is a free data retrieval call binding the contract method 0x4fdd64e5.
//
// Solidity: function quotePotentialSwap(address fromToken, address toToken, int256 fromAmount) view returns(uint256 potentialOutcome, uint256 haircut)
func (_WombatPool *WombatPoolCallerSession) QuotePotentialSwap(fromToken common.Address, toToken common.Address, fromAmount *big.Int) (struct {
	PotentialOutcome *big.Int
	Haircut          *big.Int
}, error) {
	return _WombatPool.Contract.QuotePotentialSwap(&_WombatPool.CallOpts, fromToken, toToken, fromAmount)
}

// QuotePotentialWithdraw is a free data retrieval call binding the contract method 0x907448ed.
//
// Solidity: function quotePotentialWithdraw(address token, uint256 liquidity) view returns(uint256 amount, uint256 fee)
func (_WombatPool *WombatPoolCaller) QuotePotentialWithdraw(opts *bind.CallOpts, token common.Address, liquidity *big.Int) (struct {
	Amount *big.Int
	Fee    *big.Int
}, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "quotePotentialWithdraw", token, liquidity)

	outstruct := new(struct {
		Amount *big.Int
		Fee    *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Amount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Fee = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// QuotePotentialWithdraw is a free data retrieval call binding the contract method 0x907448ed.
//
// Solidity: function quotePotentialWithdraw(address token, uint256 liquidity) view returns(uint256 amount, uint256 fee)
func (_WombatPool *WombatPoolSession) QuotePotentialWithdraw(token common.Address, liquidity *big.Int) (struct {
	Amount *big.Int
	Fee    *big.Int
}, error) {
	return _WombatPool.Contract.QuotePotentialWithdraw(&_WombatPool.CallOpts, token, liquidity)
}

// QuotePotentialWithdraw is a free data retrieval call binding the contract method 0x907448ed.
//
// Solidity: function quotePotentialWithdraw(address token, uint256 liquidity) view returns(uint256 amount, uint256 fee)
func (_WombatPool *WombatPoolCallerSession) QuotePotentialWithdraw(token common.Address, liquidity *big.Int) (struct {
	Amount *big.Int
	Fee    *big.Int
}, error) {
	return _WombatPool.Contract.QuotePotentialWithdraw(&_WombatPool.CallOpts, token, liquidity)
}

// QuotePotentialWithdrawFromOtherAsset is a free data retrieval call binding the contract method 0xa4275ceb.
//
// Solidity: function quotePotentialWithdrawFromOtherAsset(address fromToken, address toToken, uint256 liquidity) view returns(uint256 amount, uint256 withdrewAmount)
func (_WombatPool *WombatPoolCaller) QuotePotentialWithdrawFromOtherAsset(opts *bind.CallOpts, fromToken common.Address, toToken common.Address, liquidity *big.Int) (struct {
	Amount         *big.Int
	WithdrewAmount *big.Int
}, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "quotePotentialWithdrawFromOtherAsset", fromToken, toToken, liquidity)

	outstruct := new(struct {
		Amount         *big.Int
		WithdrewAmount *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Amount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.WithdrewAmount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// QuotePotentialWithdrawFromOtherAsset is a free data retrieval call binding the contract method 0xa4275ceb.
//
// Solidity: function quotePotentialWithdrawFromOtherAsset(address fromToken, address toToken, uint256 liquidity) view returns(uint256 amount, uint256 withdrewAmount)
func (_WombatPool *WombatPoolSession) QuotePotentialWithdrawFromOtherAsset(fromToken common.Address, toToken common.Address, liquidity *big.Int) (struct {
	Amount         *big.Int
	WithdrewAmount *big.Int
}, error) {
	return _WombatPool.Contract.QuotePotentialWithdrawFromOtherAsset(&_WombatPool.CallOpts, fromToken, toToken, liquidity)
}

// QuotePotentialWithdrawFromOtherAsset is a free data retrieval call binding the contract method 0xa4275ceb.
//
// Solidity: function quotePotentialWithdrawFromOtherAsset(address fromToken, address toToken, uint256 liquidity) view returns(uint256 amount, uint256 withdrewAmount)
func (_WombatPool *WombatPoolCallerSession) QuotePotentialWithdrawFromOtherAsset(fromToken common.Address, toToken common.Address, liquidity *big.Int) (struct {
	Amount         *big.Int
	WithdrewAmount *big.Int
}, error) {
	return _WombatPool.Contract.QuotePotentialWithdrawFromOtherAsset(&_WombatPool.CallOpts, fromToken, toToken, liquidity)
}

// RetentionRatio is a free data retrieval call binding the contract method 0x6922d5ca.
//
// Solidity: function retentionRatio() view returns(uint256)
func (_WombatPool *WombatPoolCaller) RetentionRatio(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "retentionRatio")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RetentionRatio is a free data retrieval call binding the contract method 0x6922d5ca.
//
// Solidity: function retentionRatio() view returns(uint256)
func (_WombatPool *WombatPoolSession) RetentionRatio() (*big.Int, error) {
	return _WombatPool.Contract.RetentionRatio(&_WombatPool.CallOpts)
}

// RetentionRatio is a free data retrieval call binding the contract method 0x6922d5ca.
//
// Solidity: function retentionRatio() view returns(uint256)
func (_WombatPool *WombatPoolCallerSession) RetentionRatio() (*big.Int, error) {
	return _WombatPool.Contract.RetentionRatio(&_WombatPool.CallOpts)
}

// StartCovRatio is a free data retrieval call binding the contract method 0xfb7f5cc2.
//
// Solidity: function startCovRatio() view returns(uint128)
func (_WombatPool *WombatPoolCaller) StartCovRatio(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "startCovRatio")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// StartCovRatio is a free data retrieval call binding the contract method 0xfb7f5cc2.
//
// Solidity: function startCovRatio() view returns(uint128)
func (_WombatPool *WombatPoolSession) StartCovRatio() (*big.Int, error) {
	return _WombatPool.Contract.StartCovRatio(&_WombatPool.CallOpts)
}

// StartCovRatio is a free data retrieval call binding the contract method 0xfb7f5cc2.
//
// Solidity: function startCovRatio() view returns(uint128)
func (_WombatPool *WombatPoolCallerSession) StartCovRatio() (*big.Int, error) {
	return _WombatPool.Contract.StartCovRatio(&_WombatPool.CallOpts)
}

// TipBucketBalance is a free data retrieval call binding the contract method 0xd30ffeda.
//
// Solidity: function tipBucketBalance(address token) view returns(uint256 balance)
func (_WombatPool *WombatPoolCaller) TipBucketBalance(opts *bind.CallOpts, token common.Address) (*big.Int, error) {
	var out []interface{}
	err := _WombatPool.contract.Call(opts, &out, "tipBucketBalance", token)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TipBucketBalance is a free data retrieval call binding the contract method 0xd30ffeda.
//
// Solidity: function tipBucketBalance(address token) view returns(uint256 balance)
func (_WombatPool *WombatPoolSession) TipBucketBalance(token common.Address) (*big.Int, error) {
	return _WombatPool.Contract.TipBucketBalance(&_WombatPool.CallOpts, token)
}

// TipBucketBalance is a free data retrieval call binding the contract method 0xd30ffeda.
//
// Solidity: function tipBucketBalance(address token) view returns(uint256 balance)
func (_WombatPool *WombatPoolCallerSession) TipBucketBalance(token common.Address) (*big.Int, error) {
	return _WombatPool.Contract.TipBucketBalance(&_WombatPool.CallOpts, token)
}

// AddAsset is a paid mutator transaction binding the contract method 0xda489997.
//
// Solidity: function addAsset(address token, address asset) returns()
func (_WombatPool *WombatPoolTransactor) AddAsset(opts *bind.TransactOpts, token common.Address, asset common.Address) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "addAsset", token, asset)
}

// AddAsset is a paid mutator transaction binding the contract method 0xda489997.
//
// Solidity: function addAsset(address token, address asset) returns()
func (_WombatPool *WombatPoolSession) AddAsset(token common.Address, asset common.Address) (*types.Transaction, error) {
	return _WombatPool.Contract.AddAsset(&_WombatPool.TransactOpts, token, asset)
}

// AddAsset is a paid mutator transaction binding the contract method 0xda489997.
//
// Solidity: function addAsset(address token, address asset) returns()
func (_WombatPool *WombatPoolTransactorSession) AddAsset(token common.Address, asset common.Address) (*types.Transaction, error) {
	return _WombatPool.Contract.AddAsset(&_WombatPool.TransactOpts, token, asset)
}

// Deposit is a paid mutator transaction binding the contract method 0x6281baef.
//
// Solidity: function deposit(address token, uint256 amount, uint256 minimumLiquidity, address to, uint256 deadline, bool shouldStake) returns(uint256 liquidity)
func (_WombatPool *WombatPoolTransactor) Deposit(opts *bind.TransactOpts, token common.Address, amount *big.Int, minimumLiquidity *big.Int, to common.Address, deadline *big.Int, shouldStake bool) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "deposit", token, amount, minimumLiquidity, to, deadline, shouldStake)
}

// Deposit is a paid mutator transaction binding the contract method 0x6281baef.
//
// Solidity: function deposit(address token, uint256 amount, uint256 minimumLiquidity, address to, uint256 deadline, bool shouldStake) returns(uint256 liquidity)
func (_WombatPool *WombatPoolSession) Deposit(token common.Address, amount *big.Int, minimumLiquidity *big.Int, to common.Address, deadline *big.Int, shouldStake bool) (*types.Transaction, error) {
	return _WombatPool.Contract.Deposit(&_WombatPool.TransactOpts, token, amount, minimumLiquidity, to, deadline, shouldStake)
}

// Deposit is a paid mutator transaction binding the contract method 0x6281baef.
//
// Solidity: function deposit(address token, uint256 amount, uint256 minimumLiquidity, address to, uint256 deadline, bool shouldStake) returns(uint256 liquidity)
func (_WombatPool *WombatPoolTransactorSession) Deposit(token common.Address, amount *big.Int, minimumLiquidity *big.Int, to common.Address, deadline *big.Int, shouldStake bool) (*types.Transaction, error) {
	return _WombatPool.Contract.Deposit(&_WombatPool.TransactOpts, token, amount, minimumLiquidity, to, deadline, shouldStake)
}

// FillPool is a paid mutator transaction binding the contract method 0x070f81d9.
//
// Solidity: function fillPool(address token, uint256 amount) returns()
func (_WombatPool *WombatPoolTransactor) FillPool(opts *bind.TransactOpts, token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "fillPool", token, amount)
}

// FillPool is a paid mutator transaction binding the contract method 0x070f81d9.
//
// Solidity: function fillPool(address token, uint256 amount) returns()
func (_WombatPool *WombatPoolSession) FillPool(token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WombatPool.Contract.FillPool(&_WombatPool.TransactOpts, token, amount)
}

// FillPool is a paid mutator transaction binding the contract method 0x070f81d9.
//
// Solidity: function fillPool(address token, uint256 amount) returns()
func (_WombatPool *WombatPoolTransactorSession) FillPool(token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WombatPool.Contract.FillPool(&_WombatPool.TransactOpts, token, amount)
}

// Initialize is a paid mutator transaction binding the contract method 0xe4a30116.
//
// Solidity: function initialize(uint256 ampFactor_, uint256 haircutRate_) returns()
func (_WombatPool *WombatPoolTransactor) Initialize(opts *bind.TransactOpts, ampFactor_ *big.Int, haircutRate_ *big.Int) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "initialize", ampFactor_, haircutRate_)
}

// Initialize is a paid mutator transaction binding the contract method 0xe4a30116.
//
// Solidity: function initialize(uint256 ampFactor_, uint256 haircutRate_) returns()
func (_WombatPool *WombatPoolSession) Initialize(ampFactor_ *big.Int, haircutRate_ *big.Int) (*types.Transaction, error) {
	return _WombatPool.Contract.Initialize(&_WombatPool.TransactOpts, ampFactor_, haircutRate_)
}

// Initialize is a paid mutator transaction binding the contract method 0xe4a30116.
//
// Solidity: function initialize(uint256 ampFactor_, uint256 haircutRate_) returns()
func (_WombatPool *WombatPoolTransactorSession) Initialize(ampFactor_ *big.Int, haircutRate_ *big.Int) (*types.Transaction, error) {
	return _WombatPool.Contract.Initialize(&_WombatPool.TransactOpts, ampFactor_, haircutRate_)
}

// MintFee is a paid mutator transaction binding the contract method 0xf8b49e72.
//
// Solidity: function mintFee(address token) returns(uint256 feeCollected)
func (_WombatPool *WombatPoolTransactor) MintFee(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "mintFee", token)
}

// MintFee is a paid mutator transaction binding the contract method 0xf8b49e72.
//
// Solidity: function mintFee(address token) returns(uint256 feeCollected)
func (_WombatPool *WombatPoolSession) MintFee(token common.Address) (*types.Transaction, error) {
	return _WombatPool.Contract.MintFee(&_WombatPool.TransactOpts, token)
}

// MintFee is a paid mutator transaction binding the contract method 0xf8b49e72.
//
// Solidity: function mintFee(address token) returns(uint256 feeCollected)
func (_WombatPool *WombatPoolTransactorSession) MintFee(token common.Address) (*types.Transaction, error) {
	return _WombatPool.Contract.MintFee(&_WombatPool.TransactOpts, token)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_WombatPool *WombatPoolTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_WombatPool *WombatPoolSession) Pause() (*types.Transaction, error) {
	return _WombatPool.Contract.Pause(&_WombatPool.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_WombatPool *WombatPoolTransactorSession) Pause() (*types.Transaction, error) {
	return _WombatPool.Contract.Pause(&_WombatPool.TransactOpts)
}

// PauseAsset is a paid mutator transaction binding the contract method 0x3753b14a.
//
// Solidity: function pauseAsset(address token) returns()
func (_WombatPool *WombatPoolTransactor) PauseAsset(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "pauseAsset", token)
}

// PauseAsset is a paid mutator transaction binding the contract method 0x3753b14a.
//
// Solidity: function pauseAsset(address token) returns()
func (_WombatPool *WombatPoolSession) PauseAsset(token common.Address) (*types.Transaction, error) {
	return _WombatPool.Contract.PauseAsset(&_WombatPool.TransactOpts, token)
}

// PauseAsset is a paid mutator transaction binding the contract method 0x3753b14a.
//
// Solidity: function pauseAsset(address token) returns()
func (_WombatPool *WombatPoolTransactorSession) PauseAsset(token common.Address) (*types.Transaction, error) {
	return _WombatPool.Contract.PauseAsset(&_WombatPool.TransactOpts, token)
}

// RemoveAsset is a paid mutator transaction binding the contract method 0x4a5e42b1.
//
// Solidity: function removeAsset(address token) returns()
func (_WombatPool *WombatPoolTransactor) RemoveAsset(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "removeAsset", token)
}

// RemoveAsset is a paid mutator transaction binding the contract method 0x4a5e42b1.
//
// Solidity: function removeAsset(address token) returns()
func (_WombatPool *WombatPoolSession) RemoveAsset(token common.Address) (*types.Transaction, error) {
	return _WombatPool.Contract.RemoveAsset(&_WombatPool.TransactOpts, token)
}

// RemoveAsset is a paid mutator transaction binding the contract method 0x4a5e42b1.
//
// Solidity: function removeAsset(address token) returns()
func (_WombatPool *WombatPoolTransactorSession) RemoveAsset(token common.Address) (*types.Transaction, error) {
	return _WombatPool.Contract.RemoveAsset(&_WombatPool.TransactOpts, token)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_WombatPool *WombatPoolTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_WombatPool *WombatPoolSession) RenounceOwnership() (*types.Transaction, error) {
	return _WombatPool.Contract.RenounceOwnership(&_WombatPool.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_WombatPool *WombatPoolTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _WombatPool.Contract.RenounceOwnership(&_WombatPool.TransactOpts)
}

// SetAmpFactor is a paid mutator transaction binding the contract method 0x9e4416b7.
//
// Solidity: function setAmpFactor(uint256 ampFactor_) returns()
func (_WombatPool *WombatPoolTransactor) SetAmpFactor(opts *bind.TransactOpts, ampFactor_ *big.Int) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "setAmpFactor", ampFactor_)
}

// SetAmpFactor is a paid mutator transaction binding the contract method 0x9e4416b7.
//
// Solidity: function setAmpFactor(uint256 ampFactor_) returns()
func (_WombatPool *WombatPoolSession) SetAmpFactor(ampFactor_ *big.Int) (*types.Transaction, error) {
	return _WombatPool.Contract.SetAmpFactor(&_WombatPool.TransactOpts, ampFactor_)
}

// SetAmpFactor is a paid mutator transaction binding the contract method 0x9e4416b7.
//
// Solidity: function setAmpFactor(uint256 ampFactor_) returns()
func (_WombatPool *WombatPoolTransactorSession) SetAmpFactor(ampFactor_ *big.Int) (*types.Transaction, error) {
	return _WombatPool.Contract.SetAmpFactor(&_WombatPool.TransactOpts, ampFactor_)
}

// SetCovRatioFeeParam is a paid mutator transaction binding the contract method 0x4a6fee0e.
//
// Solidity: function setCovRatioFeeParam(uint128 startCovRatio_, uint128 endCovRatio_) returns()
func (_WombatPool *WombatPoolTransactor) SetCovRatioFeeParam(opts *bind.TransactOpts, startCovRatio_ *big.Int, endCovRatio_ *big.Int) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "setCovRatioFeeParam", startCovRatio_, endCovRatio_)
}

// SetCovRatioFeeParam is a paid mutator transaction binding the contract method 0x4a6fee0e.
//
// Solidity: function setCovRatioFeeParam(uint128 startCovRatio_, uint128 endCovRatio_) returns()
func (_WombatPool *WombatPoolSession) SetCovRatioFeeParam(startCovRatio_ *big.Int, endCovRatio_ *big.Int) (*types.Transaction, error) {
	return _WombatPool.Contract.SetCovRatioFeeParam(&_WombatPool.TransactOpts, startCovRatio_, endCovRatio_)
}

// SetCovRatioFeeParam is a paid mutator transaction binding the contract method 0x4a6fee0e.
//
// Solidity: function setCovRatioFeeParam(uint128 startCovRatio_, uint128 endCovRatio_) returns()
func (_WombatPool *WombatPoolTransactorSession) SetCovRatioFeeParam(startCovRatio_ *big.Int, endCovRatio_ *big.Int) (*types.Transaction, error) {
	return _WombatPool.Contract.SetCovRatioFeeParam(&_WombatPool.TransactOpts, startCovRatio_, endCovRatio_)
}

// SetDev is a paid mutator transaction binding the contract method 0xd477f05f.
//
// Solidity: function setDev(address dev_) returns()
func (_WombatPool *WombatPoolTransactor) SetDev(opts *bind.TransactOpts, dev_ common.Address) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "setDev", dev_)
}

// SetDev is a paid mutator transaction binding the contract method 0xd477f05f.
//
// Solidity: function setDev(address dev_) returns()
func (_WombatPool *WombatPoolSession) SetDev(dev_ common.Address) (*types.Transaction, error) {
	return _WombatPool.Contract.SetDev(&_WombatPool.TransactOpts, dev_)
}

// SetDev is a paid mutator transaction binding the contract method 0xd477f05f.
//
// Solidity: function setDev(address dev_) returns()
func (_WombatPool *WombatPoolTransactorSession) SetDev(dev_ common.Address) (*types.Transaction, error) {
	return _WombatPool.Contract.SetDev(&_WombatPool.TransactOpts, dev_)
}

// SetFee is a paid mutator transaction binding the contract method 0x52f7c988.
//
// Solidity: function setFee(uint256 lpDividendRatio_, uint256 retentionRatio_) returns()
func (_WombatPool *WombatPoolTransactor) SetFee(opts *bind.TransactOpts, lpDividendRatio_ *big.Int, retentionRatio_ *big.Int) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "setFee", lpDividendRatio_, retentionRatio_)
}

// SetFee is a paid mutator transaction binding the contract method 0x52f7c988.
//
// Solidity: function setFee(uint256 lpDividendRatio_, uint256 retentionRatio_) returns()
func (_WombatPool *WombatPoolSession) SetFee(lpDividendRatio_ *big.Int, retentionRatio_ *big.Int) (*types.Transaction, error) {
	return _WombatPool.Contract.SetFee(&_WombatPool.TransactOpts, lpDividendRatio_, retentionRatio_)
}

// SetFee is a paid mutator transaction binding the contract method 0x52f7c988.
//
// Solidity: function setFee(uint256 lpDividendRatio_, uint256 retentionRatio_) returns()
func (_WombatPool *WombatPoolTransactorSession) SetFee(lpDividendRatio_ *big.Int, retentionRatio_ *big.Int) (*types.Transaction, error) {
	return _WombatPool.Contract.SetFee(&_WombatPool.TransactOpts, lpDividendRatio_, retentionRatio_)
}

// SetFeeTo is a paid mutator transaction binding the contract method 0xf46901ed.
//
// Solidity: function setFeeTo(address feeTo_) returns()
func (_WombatPool *WombatPoolTransactor) SetFeeTo(opts *bind.TransactOpts, feeTo_ common.Address) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "setFeeTo", feeTo_)
}

// SetFeeTo is a paid mutator transaction binding the contract method 0xf46901ed.
//
// Solidity: function setFeeTo(address feeTo_) returns()
func (_WombatPool *WombatPoolSession) SetFeeTo(feeTo_ common.Address) (*types.Transaction, error) {
	return _WombatPool.Contract.SetFeeTo(&_WombatPool.TransactOpts, feeTo_)
}

// SetFeeTo is a paid mutator transaction binding the contract method 0xf46901ed.
//
// Solidity: function setFeeTo(address feeTo_) returns()
func (_WombatPool *WombatPoolTransactorSession) SetFeeTo(feeTo_ common.Address) (*types.Transaction, error) {
	return _WombatPool.Contract.SetFeeTo(&_WombatPool.TransactOpts, feeTo_)
}

// SetHaircutRate is a paid mutator transaction binding the contract method 0xf57e84d5.
//
// Solidity: function setHaircutRate(uint256 haircutRate_) returns()
func (_WombatPool *WombatPoolTransactor) SetHaircutRate(opts *bind.TransactOpts, haircutRate_ *big.Int) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "setHaircutRate", haircutRate_)
}

// SetHaircutRate is a paid mutator transaction binding the contract method 0xf57e84d5.
//
// Solidity: function setHaircutRate(uint256 haircutRate_) returns()
func (_WombatPool *WombatPoolSession) SetHaircutRate(haircutRate_ *big.Int) (*types.Transaction, error) {
	return _WombatPool.Contract.SetHaircutRate(&_WombatPool.TransactOpts, haircutRate_)
}

// SetHaircutRate is a paid mutator transaction binding the contract method 0xf57e84d5.
//
// Solidity: function setHaircutRate(uint256 haircutRate_) returns()
func (_WombatPool *WombatPoolTransactorSession) SetHaircutRate(haircutRate_ *big.Int) (*types.Transaction, error) {
	return _WombatPool.Contract.SetHaircutRate(&_WombatPool.TransactOpts, haircutRate_)
}

// SetMasterWombat is a paid mutator transaction binding the contract method 0x0705999d.
//
// Solidity: function setMasterWombat(address masterWombat_) returns()
func (_WombatPool *WombatPoolTransactor) SetMasterWombat(opts *bind.TransactOpts, masterWombat_ common.Address) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "setMasterWombat", masterWombat_)
}

// SetMasterWombat is a paid mutator transaction binding the contract method 0x0705999d.
//
// Solidity: function setMasterWombat(address masterWombat_) returns()
func (_WombatPool *WombatPoolSession) SetMasterWombat(masterWombat_ common.Address) (*types.Transaction, error) {
	return _WombatPool.Contract.SetMasterWombat(&_WombatPool.TransactOpts, masterWombat_)
}

// SetMasterWombat is a paid mutator transaction binding the contract method 0x0705999d.
//
// Solidity: function setMasterWombat(address masterWombat_) returns()
func (_WombatPool *WombatPoolTransactorSession) SetMasterWombat(masterWombat_ common.Address) (*types.Transaction, error) {
	return _WombatPool.Contract.SetMasterWombat(&_WombatPool.TransactOpts, masterWombat_)
}

// SetMintFeeThreshold is a paid mutator transaction binding the contract method 0xd043c565.
//
// Solidity: function setMintFeeThreshold(uint256 mintFeeThreshold_) returns()
func (_WombatPool *WombatPoolTransactor) SetMintFeeThreshold(opts *bind.TransactOpts, mintFeeThreshold_ *big.Int) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "setMintFeeThreshold", mintFeeThreshold_)
}

// SetMintFeeThreshold is a paid mutator transaction binding the contract method 0xd043c565.
//
// Solidity: function setMintFeeThreshold(uint256 mintFeeThreshold_) returns()
func (_WombatPool *WombatPoolSession) SetMintFeeThreshold(mintFeeThreshold_ *big.Int) (*types.Transaction, error) {
	return _WombatPool.Contract.SetMintFeeThreshold(&_WombatPool.TransactOpts, mintFeeThreshold_)
}

// SetMintFeeThreshold is a paid mutator transaction binding the contract method 0xd043c565.
//
// Solidity: function setMintFeeThreshold(uint256 mintFeeThreshold_) returns()
func (_WombatPool *WombatPoolTransactorSession) SetMintFeeThreshold(mintFeeThreshold_ *big.Int) (*types.Transaction, error) {
	return _WombatPool.Contract.SetMintFeeThreshold(&_WombatPool.TransactOpts, mintFeeThreshold_)
}

// Swap is a paid mutator transaction binding the contract method 0x9908fc8b.
//
// Solidity: function swap(address fromToken, address toToken, uint256 fromAmount, uint256 minimumToAmount, address to, uint256 deadline) returns(uint256 actualToAmount, uint256 haircut)
func (_WombatPool *WombatPoolTransactor) Swap(opts *bind.TransactOpts, fromToken common.Address, toToken common.Address, fromAmount *big.Int, minimumToAmount *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "swap", fromToken, toToken, fromAmount, minimumToAmount, to, deadline)
}

// Swap is a paid mutator transaction binding the contract method 0x9908fc8b.
//
// Solidity: function swap(address fromToken, address toToken, uint256 fromAmount, uint256 minimumToAmount, address to, uint256 deadline) returns(uint256 actualToAmount, uint256 haircut)
func (_WombatPool *WombatPoolSession) Swap(fromToken common.Address, toToken common.Address, fromAmount *big.Int, minimumToAmount *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _WombatPool.Contract.Swap(&_WombatPool.TransactOpts, fromToken, toToken, fromAmount, minimumToAmount, to, deadline)
}

// Swap is a paid mutator transaction binding the contract method 0x9908fc8b.
//
// Solidity: function swap(address fromToken, address toToken, uint256 fromAmount, uint256 minimumToAmount, address to, uint256 deadline) returns(uint256 actualToAmount, uint256 haircut)
func (_WombatPool *WombatPoolTransactorSession) Swap(fromToken common.Address, toToken common.Address, fromAmount *big.Int, minimumToAmount *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _WombatPool.Contract.Swap(&_WombatPool.TransactOpts, fromToken, toToken, fromAmount, minimumToAmount, to, deadline)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_WombatPool *WombatPoolTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_WombatPool *WombatPoolSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _WombatPool.Contract.TransferOwnership(&_WombatPool.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_WombatPool *WombatPoolTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _WombatPool.Contract.TransferOwnership(&_WombatPool.TransactOpts, newOwner)
}

// TransferTipBucket is a paid mutator transaction binding the contract method 0x93aeea02.
//
// Solidity: function transferTipBucket(address token, uint256 amount, address to) returns()
func (_WombatPool *WombatPoolTransactor) TransferTipBucket(opts *bind.TransactOpts, token common.Address, amount *big.Int, to common.Address) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "transferTipBucket", token, amount, to)
}

// TransferTipBucket is a paid mutator transaction binding the contract method 0x93aeea02.
//
// Solidity: function transferTipBucket(address token, uint256 amount, address to) returns()
func (_WombatPool *WombatPoolSession) TransferTipBucket(token common.Address, amount *big.Int, to common.Address) (*types.Transaction, error) {
	return _WombatPool.Contract.TransferTipBucket(&_WombatPool.TransactOpts, token, amount, to)
}

// TransferTipBucket is a paid mutator transaction binding the contract method 0x93aeea02.
//
// Solidity: function transferTipBucket(address token, uint256 amount, address to) returns()
func (_WombatPool *WombatPoolTransactorSession) TransferTipBucket(token common.Address, amount *big.Int, to common.Address) (*types.Transaction, error) {
	return _WombatPool.Contract.TransferTipBucket(&_WombatPool.TransactOpts, token, amount, to)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_WombatPool *WombatPoolTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_WombatPool *WombatPoolSession) Unpause() (*types.Transaction, error) {
	return _WombatPool.Contract.Unpause(&_WombatPool.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_WombatPool *WombatPoolTransactorSession) Unpause() (*types.Transaction, error) {
	return _WombatPool.Contract.Unpause(&_WombatPool.TransactOpts)
}

// UnpauseAsset is a paid mutator transaction binding the contract method 0x9abacb41.
//
// Solidity: function unpauseAsset(address token) returns()
func (_WombatPool *WombatPoolTransactor) UnpauseAsset(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "unpauseAsset", token)
}

// UnpauseAsset is a paid mutator transaction binding the contract method 0x9abacb41.
//
// Solidity: function unpauseAsset(address token) returns()
func (_WombatPool *WombatPoolSession) UnpauseAsset(token common.Address) (*types.Transaction, error) {
	return _WombatPool.Contract.UnpauseAsset(&_WombatPool.TransactOpts, token)
}

// UnpauseAsset is a paid mutator transaction binding the contract method 0x9abacb41.
//
// Solidity: function unpauseAsset(address token) returns()
func (_WombatPool *WombatPoolTransactorSession) UnpauseAsset(token common.Address) (*types.Transaction, error) {
	return _WombatPool.Contract.UnpauseAsset(&_WombatPool.TransactOpts, token)
}

// Withdraw is a paid mutator transaction binding the contract method 0x09a5fca3.
//
// Solidity: function withdraw(address token, uint256 liquidity, uint256 minimumAmount, address to, uint256 deadline) returns(uint256 amount)
func (_WombatPool *WombatPoolTransactor) Withdraw(opts *bind.TransactOpts, token common.Address, liquidity *big.Int, minimumAmount *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "withdraw", token, liquidity, minimumAmount, to, deadline)
}

// Withdraw is a paid mutator transaction binding the contract method 0x09a5fca3.
//
// Solidity: function withdraw(address token, uint256 liquidity, uint256 minimumAmount, address to, uint256 deadline) returns(uint256 amount)
func (_WombatPool *WombatPoolSession) Withdraw(token common.Address, liquidity *big.Int, minimumAmount *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _WombatPool.Contract.Withdraw(&_WombatPool.TransactOpts, token, liquidity, minimumAmount, to, deadline)
}

// Withdraw is a paid mutator transaction binding the contract method 0x09a5fca3.
//
// Solidity: function withdraw(address token, uint256 liquidity, uint256 minimumAmount, address to, uint256 deadline) returns(uint256 amount)
func (_WombatPool *WombatPoolTransactorSession) Withdraw(token common.Address, liquidity *big.Int, minimumAmount *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _WombatPool.Contract.Withdraw(&_WombatPool.TransactOpts, token, liquidity, minimumAmount, to, deadline)
}

// WithdrawFromOtherAsset is a paid mutator transaction binding the contract method 0x0f91f06f.
//
// Solidity: function withdrawFromOtherAsset(address fromToken, address toToken, uint256 liquidity, uint256 minimumAmount, address to, uint256 deadline) returns(uint256 toAmount)
func (_WombatPool *WombatPoolTransactor) WithdrawFromOtherAsset(opts *bind.TransactOpts, fromToken common.Address, toToken common.Address, liquidity *big.Int, minimumAmount *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _WombatPool.contract.Transact(opts, "withdrawFromOtherAsset", fromToken, toToken, liquidity, minimumAmount, to, deadline)
}

// WithdrawFromOtherAsset is a paid mutator transaction binding the contract method 0x0f91f06f.
//
// Solidity: function withdrawFromOtherAsset(address fromToken, address toToken, uint256 liquidity, uint256 minimumAmount, address to, uint256 deadline) returns(uint256 toAmount)
func (_WombatPool *WombatPoolSession) WithdrawFromOtherAsset(fromToken common.Address, toToken common.Address, liquidity *big.Int, minimumAmount *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _WombatPool.Contract.WithdrawFromOtherAsset(&_WombatPool.TransactOpts, fromToken, toToken, liquidity, minimumAmount, to, deadline)
}

// WithdrawFromOtherAsset is a paid mutator transaction binding the contract method 0x0f91f06f.
//
// Solidity: function withdrawFromOtherAsset(address fromToken, address toToken, uint256 liquidity, uint256 minimumAmount, address to, uint256 deadline) returns(uint256 toAmount)
func (_WombatPool *WombatPoolTransactorSession) WithdrawFromOtherAsset(fromToken common.Address, toToken common.Address, liquidity *big.Int, minimumAmount *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _WombatPool.Contract.WithdrawFromOtherAsset(&_WombatPool.TransactOpts, fromToken, toToken, liquidity, minimumAmount, to, deadline)
}

// WombatPoolAssetAddedIterator is returned from FilterAssetAdded and is used to iterate over the raw logs and unpacked data for AssetAdded events raised by the WombatPool contract.
type WombatPoolAssetAddedIterator struct {
	Event *WombatPoolAssetAdded // Event containing the contract specifics and raw log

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
func (it *WombatPoolAssetAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WombatPoolAssetAdded)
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
		it.Event = new(WombatPoolAssetAdded)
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
func (it *WombatPoolAssetAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WombatPoolAssetAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WombatPoolAssetAdded represents a AssetAdded event raised by the WombatPool contract.
type WombatPoolAssetAdded struct {
	Token common.Address
	Asset common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterAssetAdded is a free log retrieval operation binding the contract event 0x0bb5715f0f217c2fe9a0c877ea87d474380c641102f3440ee2a4c8b9d9790918.
//
// Solidity: event AssetAdded(address indexed token, address indexed asset)
func (_WombatPool *WombatPoolFilterer) FilterAssetAdded(opts *bind.FilterOpts, token []common.Address, asset []common.Address) (*WombatPoolAssetAddedIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _WombatPool.contract.FilterLogs(opts, "AssetAdded", tokenRule, assetRule)
	if err != nil {
		return nil, err
	}
	return &WombatPoolAssetAddedIterator{contract: _WombatPool.contract, event: "AssetAdded", logs: logs, sub: sub}, nil
}

// WatchAssetAdded is a free log subscription operation binding the contract event 0x0bb5715f0f217c2fe9a0c877ea87d474380c641102f3440ee2a4c8b9d9790918.
//
// Solidity: event AssetAdded(address indexed token, address indexed asset)
func (_WombatPool *WombatPoolFilterer) WatchAssetAdded(opts *bind.WatchOpts, sink chan<- *WombatPoolAssetAdded, token []common.Address, asset []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _WombatPool.contract.WatchLogs(opts, "AssetAdded", tokenRule, assetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WombatPoolAssetAdded)
				if err := _WombatPool.contract.UnpackLog(event, "AssetAdded", log); err != nil {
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

// ParseAssetAdded is a log parse operation binding the contract event 0x0bb5715f0f217c2fe9a0c877ea87d474380c641102f3440ee2a4c8b9d9790918.
//
// Solidity: event AssetAdded(address indexed token, address indexed asset)
func (_WombatPool *WombatPoolFilterer) ParseAssetAdded(log types.Log) (*WombatPoolAssetAdded, error) {
	event := new(WombatPoolAssetAdded)
	if err := _WombatPool.contract.UnpackLog(event, "AssetAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WombatPoolAssetRemovedIterator is returned from FilterAssetRemoved and is used to iterate over the raw logs and unpacked data for AssetRemoved events raised by the WombatPool contract.
type WombatPoolAssetRemovedIterator struct {
	Event *WombatPoolAssetRemoved // Event containing the contract specifics and raw log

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
func (it *WombatPoolAssetRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WombatPoolAssetRemoved)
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
		it.Event = new(WombatPoolAssetRemoved)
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
func (it *WombatPoolAssetRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WombatPoolAssetRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WombatPoolAssetRemoved represents a AssetRemoved event raised by the WombatPool contract.
type WombatPoolAssetRemoved struct {
	Token common.Address
	Asset common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterAssetRemoved is a free log retrieval operation binding the contract event 0x0fa1e4606af435f32f05b3804033d2933e691fab32ee74d2db6fa82d2741f1ea.
//
// Solidity: event AssetRemoved(address indexed token, address indexed asset)
func (_WombatPool *WombatPoolFilterer) FilterAssetRemoved(opts *bind.FilterOpts, token []common.Address, asset []common.Address) (*WombatPoolAssetRemovedIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _WombatPool.contract.FilterLogs(opts, "AssetRemoved", tokenRule, assetRule)
	if err != nil {
		return nil, err
	}
	return &WombatPoolAssetRemovedIterator{contract: _WombatPool.contract, event: "AssetRemoved", logs: logs, sub: sub}, nil
}

// WatchAssetRemoved is a free log subscription operation binding the contract event 0x0fa1e4606af435f32f05b3804033d2933e691fab32ee74d2db6fa82d2741f1ea.
//
// Solidity: event AssetRemoved(address indexed token, address indexed asset)
func (_WombatPool *WombatPoolFilterer) WatchAssetRemoved(opts *bind.WatchOpts, sink chan<- *WombatPoolAssetRemoved, token []common.Address, asset []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _WombatPool.contract.WatchLogs(opts, "AssetRemoved", tokenRule, assetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WombatPoolAssetRemoved)
				if err := _WombatPool.contract.UnpackLog(event, "AssetRemoved", log); err != nil {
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

// ParseAssetRemoved is a log parse operation binding the contract event 0x0fa1e4606af435f32f05b3804033d2933e691fab32ee74d2db6fa82d2741f1ea.
//
// Solidity: event AssetRemoved(address indexed token, address indexed asset)
func (_WombatPool *WombatPoolFilterer) ParseAssetRemoved(log types.Log) (*WombatPoolAssetRemoved, error) {
	event := new(WombatPoolAssetRemoved)
	if err := _WombatPool.contract.UnpackLog(event, "AssetRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WombatPoolDepositIterator is returned from FilterDeposit and is used to iterate over the raw logs and unpacked data for Deposit events raised by the WombatPool contract.
type WombatPoolDepositIterator struct {
	Event *WombatPoolDeposit // Event containing the contract specifics and raw log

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
func (it *WombatPoolDepositIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WombatPoolDeposit)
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
		it.Event = new(WombatPoolDeposit)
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
func (it *WombatPoolDepositIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WombatPoolDepositIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WombatPoolDeposit represents a Deposit event raised by the WombatPool contract.
type WombatPoolDeposit struct {
	Sender    common.Address
	Token     common.Address
	Amount    *big.Int
	Liquidity *big.Int
	To        common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterDeposit is a free log retrieval operation binding the contract event 0xf5dd9317b9e63ac316ce44acc85f670b54b339cfa3e9076e1dd55065b922314b.
//
// Solidity: event Deposit(address indexed sender, address token, uint256 amount, uint256 liquidity, address indexed to)
func (_WombatPool *WombatPoolFilterer) FilterDeposit(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*WombatPoolDepositIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _WombatPool.contract.FilterLogs(opts, "Deposit", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &WombatPoolDepositIterator{contract: _WombatPool.contract, event: "Deposit", logs: logs, sub: sub}, nil
}

// WatchDeposit is a free log subscription operation binding the contract event 0xf5dd9317b9e63ac316ce44acc85f670b54b339cfa3e9076e1dd55065b922314b.
//
// Solidity: event Deposit(address indexed sender, address token, uint256 amount, uint256 liquidity, address indexed to)
func (_WombatPool *WombatPoolFilterer) WatchDeposit(opts *bind.WatchOpts, sink chan<- *WombatPoolDeposit, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _WombatPool.contract.WatchLogs(opts, "Deposit", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WombatPoolDeposit)
				if err := _WombatPool.contract.UnpackLog(event, "Deposit", log); err != nil {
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

// ParseDeposit is a log parse operation binding the contract event 0xf5dd9317b9e63ac316ce44acc85f670b54b339cfa3e9076e1dd55065b922314b.
//
// Solidity: event Deposit(address indexed sender, address token, uint256 amount, uint256 liquidity, address indexed to)
func (_WombatPool *WombatPoolFilterer) ParseDeposit(log types.Log) (*WombatPoolDeposit, error) {
	event := new(WombatPoolDeposit)
	if err := _WombatPool.contract.UnpackLog(event, "Deposit", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WombatPoolFillPoolIterator is returned from FilterFillPool and is used to iterate over the raw logs and unpacked data for FillPool events raised by the WombatPool contract.
type WombatPoolFillPoolIterator struct {
	Event *WombatPoolFillPool // Event containing the contract specifics and raw log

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
func (it *WombatPoolFillPoolIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WombatPoolFillPool)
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
		it.Event = new(WombatPoolFillPool)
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
func (it *WombatPoolFillPoolIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WombatPoolFillPoolIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WombatPoolFillPool represents a FillPool event raised by the WombatPool contract.
type WombatPoolFillPool struct {
	Token  common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterFillPool is a free log retrieval operation binding the contract event 0x4941e18a2bcbb0f9fa0081238f26793a8ad8c202b913ae8bf5f7e523f68ff137.
//
// Solidity: event FillPool(address token, uint256 amount)
func (_WombatPool *WombatPoolFilterer) FilterFillPool(opts *bind.FilterOpts) (*WombatPoolFillPoolIterator, error) {

	logs, sub, err := _WombatPool.contract.FilterLogs(opts, "FillPool")
	if err != nil {
		return nil, err
	}
	return &WombatPoolFillPoolIterator{contract: _WombatPool.contract, event: "FillPool", logs: logs, sub: sub}, nil
}

// WatchFillPool is a free log subscription operation binding the contract event 0x4941e18a2bcbb0f9fa0081238f26793a8ad8c202b913ae8bf5f7e523f68ff137.
//
// Solidity: event FillPool(address token, uint256 amount)
func (_WombatPool *WombatPoolFilterer) WatchFillPool(opts *bind.WatchOpts, sink chan<- *WombatPoolFillPool) (event.Subscription, error) {

	logs, sub, err := _WombatPool.contract.WatchLogs(opts, "FillPool")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WombatPoolFillPool)
				if err := _WombatPool.contract.UnpackLog(event, "FillPool", log); err != nil {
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

// ParseFillPool is a log parse operation binding the contract event 0x4941e18a2bcbb0f9fa0081238f26793a8ad8c202b913ae8bf5f7e523f68ff137.
//
// Solidity: event FillPool(address token, uint256 amount)
func (_WombatPool *WombatPoolFilterer) ParseFillPool(log types.Log) (*WombatPoolFillPool, error) {
	event := new(WombatPoolFillPool)
	if err := _WombatPool.contract.UnpackLog(event, "FillPool", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WombatPoolInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the WombatPool contract.
type WombatPoolInitializedIterator struct {
	Event *WombatPoolInitialized // Event containing the contract specifics and raw log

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
func (it *WombatPoolInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WombatPoolInitialized)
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
		it.Event = new(WombatPoolInitialized)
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
func (it *WombatPoolInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WombatPoolInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WombatPoolInitialized represents a Initialized event raised by the WombatPool contract.
type WombatPoolInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_WombatPool *WombatPoolFilterer) FilterInitialized(opts *bind.FilterOpts) (*WombatPoolInitializedIterator, error) {

	logs, sub, err := _WombatPool.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &WombatPoolInitializedIterator{contract: _WombatPool.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_WombatPool *WombatPoolFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *WombatPoolInitialized) (event.Subscription, error) {

	logs, sub, err := _WombatPool.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WombatPoolInitialized)
				if err := _WombatPool.contract.UnpackLog(event, "Initialized", log); err != nil {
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

// ParseInitialized is a log parse operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_WombatPool *WombatPoolFilterer) ParseInitialized(log types.Log) (*WombatPoolInitialized, error) {
	event := new(WombatPoolInitialized)
	if err := _WombatPool.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WombatPoolOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the WombatPool contract.
type WombatPoolOwnershipTransferredIterator struct {
	Event *WombatPoolOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *WombatPoolOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WombatPoolOwnershipTransferred)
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
		it.Event = new(WombatPoolOwnershipTransferred)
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
func (it *WombatPoolOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WombatPoolOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WombatPoolOwnershipTransferred represents a OwnershipTransferred event raised by the WombatPool contract.
type WombatPoolOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_WombatPool *WombatPoolFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*WombatPoolOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _WombatPool.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &WombatPoolOwnershipTransferredIterator{contract: _WombatPool.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_WombatPool *WombatPoolFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *WombatPoolOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _WombatPool.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WombatPoolOwnershipTransferred)
				if err := _WombatPool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_WombatPool *WombatPoolFilterer) ParseOwnershipTransferred(log types.Log) (*WombatPoolOwnershipTransferred, error) {
	event := new(WombatPoolOwnershipTransferred)
	if err := _WombatPool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WombatPoolPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the WombatPool contract.
type WombatPoolPausedIterator struct {
	Event *WombatPoolPaused // Event containing the contract specifics and raw log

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
func (it *WombatPoolPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WombatPoolPaused)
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
		it.Event = new(WombatPoolPaused)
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
func (it *WombatPoolPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WombatPoolPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WombatPoolPaused represents a Paused event raised by the WombatPool contract.
type WombatPoolPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_WombatPool *WombatPoolFilterer) FilterPaused(opts *bind.FilterOpts) (*WombatPoolPausedIterator, error) {

	logs, sub, err := _WombatPool.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &WombatPoolPausedIterator{contract: _WombatPool.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_WombatPool *WombatPoolFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *WombatPoolPaused) (event.Subscription, error) {

	logs, sub, err := _WombatPool.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WombatPoolPaused)
				if err := _WombatPool.contract.UnpackLog(event, "Paused", log); err != nil {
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

// ParsePaused is a log parse operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_WombatPool *WombatPoolFilterer) ParsePaused(log types.Log) (*WombatPoolPaused, error) {
	event := new(WombatPoolPaused)
	if err := _WombatPool.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WombatPoolPausedAssetIterator is returned from FilterPausedAsset and is used to iterate over the raw logs and unpacked data for PausedAsset events raised by the WombatPool contract.
type WombatPoolPausedAssetIterator struct {
	Event *WombatPoolPausedAsset // Event containing the contract specifics and raw log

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
func (it *WombatPoolPausedAssetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WombatPoolPausedAsset)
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
		it.Event = new(WombatPoolPausedAsset)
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
func (it *WombatPoolPausedAssetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WombatPoolPausedAssetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WombatPoolPausedAsset represents a PausedAsset event raised by the WombatPool contract.
type WombatPoolPausedAsset struct {
	Token   common.Address
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPausedAsset is a free log retrieval operation binding the contract event 0xdcb65c0553aaa433aadd180404ff195259c48f78aa50f877ebcb4bb215129a4e.
//
// Solidity: event PausedAsset(address token, address account)
func (_WombatPool *WombatPoolFilterer) FilterPausedAsset(opts *bind.FilterOpts) (*WombatPoolPausedAssetIterator, error) {

	logs, sub, err := _WombatPool.contract.FilterLogs(opts, "PausedAsset")
	if err != nil {
		return nil, err
	}
	return &WombatPoolPausedAssetIterator{contract: _WombatPool.contract, event: "PausedAsset", logs: logs, sub: sub}, nil
}

// WatchPausedAsset is a free log subscription operation binding the contract event 0xdcb65c0553aaa433aadd180404ff195259c48f78aa50f877ebcb4bb215129a4e.
//
// Solidity: event PausedAsset(address token, address account)
func (_WombatPool *WombatPoolFilterer) WatchPausedAsset(opts *bind.WatchOpts, sink chan<- *WombatPoolPausedAsset) (event.Subscription, error) {

	logs, sub, err := _WombatPool.contract.WatchLogs(opts, "PausedAsset")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WombatPoolPausedAsset)
				if err := _WombatPool.contract.UnpackLog(event, "PausedAsset", log); err != nil {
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

// ParsePausedAsset is a log parse operation binding the contract event 0xdcb65c0553aaa433aadd180404ff195259c48f78aa50f877ebcb4bb215129a4e.
//
// Solidity: event PausedAsset(address token, address account)
func (_WombatPool *WombatPoolFilterer) ParsePausedAsset(log types.Log) (*WombatPoolPausedAsset, error) {
	event := new(WombatPoolPausedAsset)
	if err := _WombatPool.contract.UnpackLog(event, "PausedAsset", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WombatPoolSetAmpFactorIterator is returned from FilterSetAmpFactor and is used to iterate over the raw logs and unpacked data for SetAmpFactor events raised by the WombatPool contract.
type WombatPoolSetAmpFactorIterator struct {
	Event *WombatPoolSetAmpFactor // Event containing the contract specifics and raw log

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
func (it *WombatPoolSetAmpFactorIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WombatPoolSetAmpFactor)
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
		it.Event = new(WombatPoolSetAmpFactor)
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
func (it *WombatPoolSetAmpFactorIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WombatPoolSetAmpFactorIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WombatPoolSetAmpFactor represents a SetAmpFactor event raised by the WombatPool contract.
type WombatPoolSetAmpFactor struct {
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterSetAmpFactor is a free log retrieval operation binding the contract event 0x294c562dcfcd9be941287844539aeba4ae641cd1fc9a2883337c6b2e87cbd98a.
//
// Solidity: event SetAmpFactor(uint256 value)
func (_WombatPool *WombatPoolFilterer) FilterSetAmpFactor(opts *bind.FilterOpts) (*WombatPoolSetAmpFactorIterator, error) {

	logs, sub, err := _WombatPool.contract.FilterLogs(opts, "SetAmpFactor")
	if err != nil {
		return nil, err
	}
	return &WombatPoolSetAmpFactorIterator{contract: _WombatPool.contract, event: "SetAmpFactor", logs: logs, sub: sub}, nil
}

// WatchSetAmpFactor is a free log subscription operation binding the contract event 0x294c562dcfcd9be941287844539aeba4ae641cd1fc9a2883337c6b2e87cbd98a.
//
// Solidity: event SetAmpFactor(uint256 value)
func (_WombatPool *WombatPoolFilterer) WatchSetAmpFactor(opts *bind.WatchOpts, sink chan<- *WombatPoolSetAmpFactor) (event.Subscription, error) {

	logs, sub, err := _WombatPool.contract.WatchLogs(opts, "SetAmpFactor")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WombatPoolSetAmpFactor)
				if err := _WombatPool.contract.UnpackLog(event, "SetAmpFactor", log); err != nil {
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

// ParseSetAmpFactor is a log parse operation binding the contract event 0x294c562dcfcd9be941287844539aeba4ae641cd1fc9a2883337c6b2e87cbd98a.
//
// Solidity: event SetAmpFactor(uint256 value)
func (_WombatPool *WombatPoolFilterer) ParseSetAmpFactor(log types.Log) (*WombatPoolSetAmpFactor, error) {
	event := new(WombatPoolSetAmpFactor)
	if err := _WombatPool.contract.UnpackLog(event, "SetAmpFactor", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WombatPoolSetDevIterator is returned from FilterSetDev and is used to iterate over the raw logs and unpacked data for SetDev events raised by the WombatPool contract.
type WombatPoolSetDevIterator struct {
	Event *WombatPoolSetDev // Event containing the contract specifics and raw log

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
func (it *WombatPoolSetDevIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WombatPoolSetDev)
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
		it.Event = new(WombatPoolSetDev)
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
func (it *WombatPoolSetDevIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WombatPoolSetDevIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WombatPoolSetDev represents a SetDev event raised by the WombatPool contract.
type WombatPoolSetDev struct {
	Addr common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterSetDev is a free log retrieval operation binding the contract event 0x8daa6bb00de042a7d51816fcee4a3d5c1e91a2128fd64fa1a9a38afa0d26beb5.
//
// Solidity: event SetDev(address addr)
func (_WombatPool *WombatPoolFilterer) FilterSetDev(opts *bind.FilterOpts) (*WombatPoolSetDevIterator, error) {

	logs, sub, err := _WombatPool.contract.FilterLogs(opts, "SetDev")
	if err != nil {
		return nil, err
	}
	return &WombatPoolSetDevIterator{contract: _WombatPool.contract, event: "SetDev", logs: logs, sub: sub}, nil
}

// WatchSetDev is a free log subscription operation binding the contract event 0x8daa6bb00de042a7d51816fcee4a3d5c1e91a2128fd64fa1a9a38afa0d26beb5.
//
// Solidity: event SetDev(address addr)
func (_WombatPool *WombatPoolFilterer) WatchSetDev(opts *bind.WatchOpts, sink chan<- *WombatPoolSetDev) (event.Subscription, error) {

	logs, sub, err := _WombatPool.contract.WatchLogs(opts, "SetDev")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WombatPoolSetDev)
				if err := _WombatPool.contract.UnpackLog(event, "SetDev", log); err != nil {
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

// ParseSetDev is a log parse operation binding the contract event 0x8daa6bb00de042a7d51816fcee4a3d5c1e91a2128fd64fa1a9a38afa0d26beb5.
//
// Solidity: event SetDev(address addr)
func (_WombatPool *WombatPoolFilterer) ParseSetDev(log types.Log) (*WombatPoolSetDev, error) {
	event := new(WombatPoolSetDev)
	if err := _WombatPool.contract.UnpackLog(event, "SetDev", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WombatPoolSetFeeIterator is returned from FilterSetFee and is used to iterate over the raw logs and unpacked data for SetFee events raised by the WombatPool contract.
type WombatPoolSetFeeIterator struct {
	Event *WombatPoolSetFee // Event containing the contract specifics and raw log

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
func (it *WombatPoolSetFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WombatPoolSetFee)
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
		it.Event = new(WombatPoolSetFee)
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
func (it *WombatPoolSetFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WombatPoolSetFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WombatPoolSetFee represents a SetFee event raised by the WombatPool contract.
type WombatPoolSetFee struct {
	LpDividendRatio *big.Int
	RetentionRatio  *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterSetFee is a free log retrieval operation binding the contract event 0x032dc6a2d839eb179729a55633fdf1c41a1fc4739394154117005db2b354b9b5.
//
// Solidity: event SetFee(uint256 lpDividendRatio, uint256 retentionRatio)
func (_WombatPool *WombatPoolFilterer) FilterSetFee(opts *bind.FilterOpts) (*WombatPoolSetFeeIterator, error) {

	logs, sub, err := _WombatPool.contract.FilterLogs(opts, "SetFee")
	if err != nil {
		return nil, err
	}
	return &WombatPoolSetFeeIterator{contract: _WombatPool.contract, event: "SetFee", logs: logs, sub: sub}, nil
}

// WatchSetFee is a free log subscription operation binding the contract event 0x032dc6a2d839eb179729a55633fdf1c41a1fc4739394154117005db2b354b9b5.
//
// Solidity: event SetFee(uint256 lpDividendRatio, uint256 retentionRatio)
func (_WombatPool *WombatPoolFilterer) WatchSetFee(opts *bind.WatchOpts, sink chan<- *WombatPoolSetFee) (event.Subscription, error) {

	logs, sub, err := _WombatPool.contract.WatchLogs(opts, "SetFee")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WombatPoolSetFee)
				if err := _WombatPool.contract.UnpackLog(event, "SetFee", log); err != nil {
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

// ParseSetFee is a log parse operation binding the contract event 0x032dc6a2d839eb179729a55633fdf1c41a1fc4739394154117005db2b354b9b5.
//
// Solidity: event SetFee(uint256 lpDividendRatio, uint256 retentionRatio)
func (_WombatPool *WombatPoolFilterer) ParseSetFee(log types.Log) (*WombatPoolSetFee, error) {
	event := new(WombatPoolSetFee)
	if err := _WombatPool.contract.UnpackLog(event, "SetFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WombatPoolSetFeeToIterator is returned from FilterSetFeeTo and is used to iterate over the raw logs and unpacked data for SetFeeTo events raised by the WombatPool contract.
type WombatPoolSetFeeToIterator struct {
	Event *WombatPoolSetFeeTo // Event containing the contract specifics and raw log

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
func (it *WombatPoolSetFeeToIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WombatPoolSetFeeTo)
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
		it.Event = new(WombatPoolSetFeeTo)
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
func (it *WombatPoolSetFeeToIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WombatPoolSetFeeToIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WombatPoolSetFeeTo represents a SetFeeTo event raised by the WombatPool contract.
type WombatPoolSetFeeTo struct {
	Addr common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterSetFeeTo is a free log retrieval operation binding the contract event 0xf6b59ffc88fbb27f33470b919e00b41139ee340eb349521f0cbbc1504ce29c3e.
//
// Solidity: event SetFeeTo(address addr)
func (_WombatPool *WombatPoolFilterer) FilterSetFeeTo(opts *bind.FilterOpts) (*WombatPoolSetFeeToIterator, error) {

	logs, sub, err := _WombatPool.contract.FilterLogs(opts, "SetFeeTo")
	if err != nil {
		return nil, err
	}
	return &WombatPoolSetFeeToIterator{contract: _WombatPool.contract, event: "SetFeeTo", logs: logs, sub: sub}, nil
}

// WatchSetFeeTo is a free log subscription operation binding the contract event 0xf6b59ffc88fbb27f33470b919e00b41139ee340eb349521f0cbbc1504ce29c3e.
//
// Solidity: event SetFeeTo(address addr)
func (_WombatPool *WombatPoolFilterer) WatchSetFeeTo(opts *bind.WatchOpts, sink chan<- *WombatPoolSetFeeTo) (event.Subscription, error) {

	logs, sub, err := _WombatPool.contract.WatchLogs(opts, "SetFeeTo")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WombatPoolSetFeeTo)
				if err := _WombatPool.contract.UnpackLog(event, "SetFeeTo", log); err != nil {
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

// ParseSetFeeTo is a log parse operation binding the contract event 0xf6b59ffc88fbb27f33470b919e00b41139ee340eb349521f0cbbc1504ce29c3e.
//
// Solidity: event SetFeeTo(address addr)
func (_WombatPool *WombatPoolFilterer) ParseSetFeeTo(log types.Log) (*WombatPoolSetFeeTo, error) {
	event := new(WombatPoolSetFeeTo)
	if err := _WombatPool.contract.UnpackLog(event, "SetFeeTo", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WombatPoolSetHaircutRateIterator is returned from FilterSetHaircutRate and is used to iterate over the raw logs and unpacked data for SetHaircutRate events raised by the WombatPool contract.
type WombatPoolSetHaircutRateIterator struct {
	Event *WombatPoolSetHaircutRate // Event containing the contract specifics and raw log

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
func (it *WombatPoolSetHaircutRateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WombatPoolSetHaircutRate)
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
		it.Event = new(WombatPoolSetHaircutRate)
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
func (it *WombatPoolSetHaircutRateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WombatPoolSetHaircutRateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WombatPoolSetHaircutRate represents a SetHaircutRate event raised by the WombatPool contract.
type WombatPoolSetHaircutRate struct {
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterSetHaircutRate is a free log retrieval operation binding the contract event 0xc6e60196bbe5909add58d5ae8a27082013670bce0855321773c33085af5c3243.
//
// Solidity: event SetHaircutRate(uint256 value)
func (_WombatPool *WombatPoolFilterer) FilterSetHaircutRate(opts *bind.FilterOpts) (*WombatPoolSetHaircutRateIterator, error) {

	logs, sub, err := _WombatPool.contract.FilterLogs(opts, "SetHaircutRate")
	if err != nil {
		return nil, err
	}
	return &WombatPoolSetHaircutRateIterator{contract: _WombatPool.contract, event: "SetHaircutRate", logs: logs, sub: sub}, nil
}

// WatchSetHaircutRate is a free log subscription operation binding the contract event 0xc6e60196bbe5909add58d5ae8a27082013670bce0855321773c33085af5c3243.
//
// Solidity: event SetHaircutRate(uint256 value)
func (_WombatPool *WombatPoolFilterer) WatchSetHaircutRate(opts *bind.WatchOpts, sink chan<- *WombatPoolSetHaircutRate) (event.Subscription, error) {

	logs, sub, err := _WombatPool.contract.WatchLogs(opts, "SetHaircutRate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WombatPoolSetHaircutRate)
				if err := _WombatPool.contract.UnpackLog(event, "SetHaircutRate", log); err != nil {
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

// ParseSetHaircutRate is a log parse operation binding the contract event 0xc6e60196bbe5909add58d5ae8a27082013670bce0855321773c33085af5c3243.
//
// Solidity: event SetHaircutRate(uint256 value)
func (_WombatPool *WombatPoolFilterer) ParseSetHaircutRate(log types.Log) (*WombatPoolSetHaircutRate, error) {
	event := new(WombatPoolSetHaircutRate)
	if err := _WombatPool.contract.UnpackLog(event, "SetHaircutRate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WombatPoolSetMasterWombatIterator is returned from FilterSetMasterWombat and is used to iterate over the raw logs and unpacked data for SetMasterWombat events raised by the WombatPool contract.
type WombatPoolSetMasterWombatIterator struct {
	Event *WombatPoolSetMasterWombat // Event containing the contract specifics and raw log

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
func (it *WombatPoolSetMasterWombatIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WombatPoolSetMasterWombat)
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
		it.Event = new(WombatPoolSetMasterWombat)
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
func (it *WombatPoolSetMasterWombatIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WombatPoolSetMasterWombatIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WombatPoolSetMasterWombat represents a SetMasterWombat event raised by the WombatPool contract.
type WombatPoolSetMasterWombat struct {
	Addr common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterSetMasterWombat is a free log retrieval operation binding the contract event 0xfeb9010869b6ccec4557ddbbce947afeace5efc66cdff52c5e533c09336a8f2d.
//
// Solidity: event SetMasterWombat(address addr)
func (_WombatPool *WombatPoolFilterer) FilterSetMasterWombat(opts *bind.FilterOpts) (*WombatPoolSetMasterWombatIterator, error) {

	logs, sub, err := _WombatPool.contract.FilterLogs(opts, "SetMasterWombat")
	if err != nil {
		return nil, err
	}
	return &WombatPoolSetMasterWombatIterator{contract: _WombatPool.contract, event: "SetMasterWombat", logs: logs, sub: sub}, nil
}

// WatchSetMasterWombat is a free log subscription operation binding the contract event 0xfeb9010869b6ccec4557ddbbce947afeace5efc66cdff52c5e533c09336a8f2d.
//
// Solidity: event SetMasterWombat(address addr)
func (_WombatPool *WombatPoolFilterer) WatchSetMasterWombat(opts *bind.WatchOpts, sink chan<- *WombatPoolSetMasterWombat) (event.Subscription, error) {

	logs, sub, err := _WombatPool.contract.WatchLogs(opts, "SetMasterWombat")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WombatPoolSetMasterWombat)
				if err := _WombatPool.contract.UnpackLog(event, "SetMasterWombat", log); err != nil {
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

// ParseSetMasterWombat is a log parse operation binding the contract event 0xfeb9010869b6ccec4557ddbbce947afeace5efc66cdff52c5e533c09336a8f2d.
//
// Solidity: event SetMasterWombat(address addr)
func (_WombatPool *WombatPoolFilterer) ParseSetMasterWombat(log types.Log) (*WombatPoolSetMasterWombat, error) {
	event := new(WombatPoolSetMasterWombat)
	if err := _WombatPool.contract.UnpackLog(event, "SetMasterWombat", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WombatPoolSetMintFeeThresholdIterator is returned from FilterSetMintFeeThreshold and is used to iterate over the raw logs and unpacked data for SetMintFeeThreshold events raised by the WombatPool contract.
type WombatPoolSetMintFeeThresholdIterator struct {
	Event *WombatPoolSetMintFeeThreshold // Event containing the contract specifics and raw log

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
func (it *WombatPoolSetMintFeeThresholdIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WombatPoolSetMintFeeThreshold)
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
		it.Event = new(WombatPoolSetMintFeeThreshold)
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
func (it *WombatPoolSetMintFeeThresholdIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WombatPoolSetMintFeeThresholdIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WombatPoolSetMintFeeThreshold represents a SetMintFeeThreshold event raised by the WombatPool contract.
type WombatPoolSetMintFeeThreshold struct {
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterSetMintFeeThreshold is a free log retrieval operation binding the contract event 0x935ce123b6388f8dbf76890f8240a48198f1e0a884f26939aa604a46bb65b706.
//
// Solidity: event SetMintFeeThreshold(uint256 value)
func (_WombatPool *WombatPoolFilterer) FilterSetMintFeeThreshold(opts *bind.FilterOpts) (*WombatPoolSetMintFeeThresholdIterator, error) {

	logs, sub, err := _WombatPool.contract.FilterLogs(opts, "SetMintFeeThreshold")
	if err != nil {
		return nil, err
	}
	return &WombatPoolSetMintFeeThresholdIterator{contract: _WombatPool.contract, event: "SetMintFeeThreshold", logs: logs, sub: sub}, nil
}

// WatchSetMintFeeThreshold is a free log subscription operation binding the contract event 0x935ce123b6388f8dbf76890f8240a48198f1e0a884f26939aa604a46bb65b706.
//
// Solidity: event SetMintFeeThreshold(uint256 value)
func (_WombatPool *WombatPoolFilterer) WatchSetMintFeeThreshold(opts *bind.WatchOpts, sink chan<- *WombatPoolSetMintFeeThreshold) (event.Subscription, error) {

	logs, sub, err := _WombatPool.contract.WatchLogs(opts, "SetMintFeeThreshold")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WombatPoolSetMintFeeThreshold)
				if err := _WombatPool.contract.UnpackLog(event, "SetMintFeeThreshold", log); err != nil {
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

// ParseSetMintFeeThreshold is a log parse operation binding the contract event 0x935ce123b6388f8dbf76890f8240a48198f1e0a884f26939aa604a46bb65b706.
//
// Solidity: event SetMintFeeThreshold(uint256 value)
func (_WombatPool *WombatPoolFilterer) ParseSetMintFeeThreshold(log types.Log) (*WombatPoolSetMintFeeThreshold, error) {
	event := new(WombatPoolSetMintFeeThreshold)
	if err := _WombatPool.contract.UnpackLog(event, "SetMintFeeThreshold", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WombatPoolSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the WombatPool contract.
type WombatPoolSwapIterator struct {
	Event *WombatPoolSwap // Event containing the contract specifics and raw log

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
func (it *WombatPoolSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WombatPoolSwap)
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
		it.Event = new(WombatPoolSwap)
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
func (it *WombatPoolSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WombatPoolSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WombatPoolSwap represents a Swap event raised by the WombatPool contract.
type WombatPoolSwap struct {
	Sender     common.Address
	FromToken  common.Address
	ToToken    common.Address
	FromAmount *big.Int
	ToAmount   *big.Int
	To         common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0x54787c404bb33c88e86f4baf88183a3b0141d0a848e6a9f7a13b66ae3a9b73d1.
//
// Solidity: event Swap(address indexed sender, address fromToken, address toToken, uint256 fromAmount, uint256 toAmount, address indexed to)
func (_WombatPool *WombatPoolFilterer) FilterSwap(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*WombatPoolSwapIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _WombatPool.contract.FilterLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &WombatPoolSwapIterator{contract: _WombatPool.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0x54787c404bb33c88e86f4baf88183a3b0141d0a848e6a9f7a13b66ae3a9b73d1.
//
// Solidity: event Swap(address indexed sender, address fromToken, address toToken, uint256 fromAmount, uint256 toAmount, address indexed to)
func (_WombatPool *WombatPoolFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *WombatPoolSwap, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _WombatPool.contract.WatchLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WombatPoolSwap)
				if err := _WombatPool.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0x54787c404bb33c88e86f4baf88183a3b0141d0a848e6a9f7a13b66ae3a9b73d1.
//
// Solidity: event Swap(address indexed sender, address fromToken, address toToken, uint256 fromAmount, uint256 toAmount, address indexed to)
func (_WombatPool *WombatPoolFilterer) ParseSwap(log types.Log) (*WombatPoolSwap, error) {
	event := new(WombatPoolSwap)
	if err := _WombatPool.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WombatPoolTransferTipBucketIterator is returned from FilterTransferTipBucket and is used to iterate over the raw logs and unpacked data for TransferTipBucket events raised by the WombatPool contract.
type WombatPoolTransferTipBucketIterator struct {
	Event *WombatPoolTransferTipBucket // Event containing the contract specifics and raw log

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
func (it *WombatPoolTransferTipBucketIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WombatPoolTransferTipBucket)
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
		it.Event = new(WombatPoolTransferTipBucket)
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
func (it *WombatPoolTransferTipBucketIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WombatPoolTransferTipBucketIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WombatPoolTransferTipBucket represents a TransferTipBucket event raised by the WombatPool contract.
type WombatPoolTransferTipBucket struct {
	Token  common.Address
	Amount *big.Int
	To     common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterTransferTipBucket is a free log retrieval operation binding the contract event 0x5f22a22ebe30686f71d42a70ccacf870a335e22ee2ac6d257af1b2551582eda6.
//
// Solidity: event TransferTipBucket(address token, uint256 amount, address to)
func (_WombatPool *WombatPoolFilterer) FilterTransferTipBucket(opts *bind.FilterOpts) (*WombatPoolTransferTipBucketIterator, error) {

	logs, sub, err := _WombatPool.contract.FilterLogs(opts, "TransferTipBucket")
	if err != nil {
		return nil, err
	}
	return &WombatPoolTransferTipBucketIterator{contract: _WombatPool.contract, event: "TransferTipBucket", logs: logs, sub: sub}, nil
}

// WatchTransferTipBucket is a free log subscription operation binding the contract event 0x5f22a22ebe30686f71d42a70ccacf870a335e22ee2ac6d257af1b2551582eda6.
//
// Solidity: event TransferTipBucket(address token, uint256 amount, address to)
func (_WombatPool *WombatPoolFilterer) WatchTransferTipBucket(opts *bind.WatchOpts, sink chan<- *WombatPoolTransferTipBucket) (event.Subscription, error) {

	logs, sub, err := _WombatPool.contract.WatchLogs(opts, "TransferTipBucket")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WombatPoolTransferTipBucket)
				if err := _WombatPool.contract.UnpackLog(event, "TransferTipBucket", log); err != nil {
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

// ParseTransferTipBucket is a log parse operation binding the contract event 0x5f22a22ebe30686f71d42a70ccacf870a335e22ee2ac6d257af1b2551582eda6.
//
// Solidity: event TransferTipBucket(address token, uint256 amount, address to)
func (_WombatPool *WombatPoolFilterer) ParseTransferTipBucket(log types.Log) (*WombatPoolTransferTipBucket, error) {
	event := new(WombatPoolTransferTipBucket)
	if err := _WombatPool.contract.UnpackLog(event, "TransferTipBucket", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WombatPoolUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the WombatPool contract.
type WombatPoolUnpausedIterator struct {
	Event *WombatPoolUnpaused // Event containing the contract specifics and raw log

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
func (it *WombatPoolUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WombatPoolUnpaused)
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
		it.Event = new(WombatPoolUnpaused)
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
func (it *WombatPoolUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WombatPoolUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WombatPoolUnpaused represents a Unpaused event raised by the WombatPool contract.
type WombatPoolUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_WombatPool *WombatPoolFilterer) FilterUnpaused(opts *bind.FilterOpts) (*WombatPoolUnpausedIterator, error) {

	logs, sub, err := _WombatPool.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &WombatPoolUnpausedIterator{contract: _WombatPool.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_WombatPool *WombatPoolFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *WombatPoolUnpaused) (event.Subscription, error) {

	logs, sub, err := _WombatPool.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WombatPoolUnpaused)
				if err := _WombatPool.contract.UnpackLog(event, "Unpaused", log); err != nil {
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

// ParseUnpaused is a log parse operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_WombatPool *WombatPoolFilterer) ParseUnpaused(log types.Log) (*WombatPoolUnpaused, error) {
	event := new(WombatPoolUnpaused)
	if err := _WombatPool.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WombatPoolUnpausedAssetIterator is returned from FilterUnpausedAsset and is used to iterate over the raw logs and unpacked data for UnpausedAsset events raised by the WombatPool contract.
type WombatPoolUnpausedAssetIterator struct {
	Event *WombatPoolUnpausedAsset // Event containing the contract specifics and raw log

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
func (it *WombatPoolUnpausedAssetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WombatPoolUnpausedAsset)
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
		it.Event = new(WombatPoolUnpausedAsset)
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
func (it *WombatPoolUnpausedAssetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WombatPoolUnpausedAssetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WombatPoolUnpausedAsset represents a UnpausedAsset event raised by the WombatPool contract.
type WombatPoolUnpausedAsset struct {
	Token   common.Address
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpausedAsset is a free log retrieval operation binding the contract event 0xdb198487a4c70aa000c3b1020f52688b4b86d3ebcedc84a793e03ed3b480902c.
//
// Solidity: event UnpausedAsset(address token, address account)
func (_WombatPool *WombatPoolFilterer) FilterUnpausedAsset(opts *bind.FilterOpts) (*WombatPoolUnpausedAssetIterator, error) {

	logs, sub, err := _WombatPool.contract.FilterLogs(opts, "UnpausedAsset")
	if err != nil {
		return nil, err
	}
	return &WombatPoolUnpausedAssetIterator{contract: _WombatPool.contract, event: "UnpausedAsset", logs: logs, sub: sub}, nil
}

// WatchUnpausedAsset is a free log subscription operation binding the contract event 0xdb198487a4c70aa000c3b1020f52688b4b86d3ebcedc84a793e03ed3b480902c.
//
// Solidity: event UnpausedAsset(address token, address account)
func (_WombatPool *WombatPoolFilterer) WatchUnpausedAsset(opts *bind.WatchOpts, sink chan<- *WombatPoolUnpausedAsset) (event.Subscription, error) {

	logs, sub, err := _WombatPool.contract.WatchLogs(opts, "UnpausedAsset")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WombatPoolUnpausedAsset)
				if err := _WombatPool.contract.UnpackLog(event, "UnpausedAsset", log); err != nil {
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

// ParseUnpausedAsset is a log parse operation binding the contract event 0xdb198487a4c70aa000c3b1020f52688b4b86d3ebcedc84a793e03ed3b480902c.
//
// Solidity: event UnpausedAsset(address token, address account)
func (_WombatPool *WombatPoolFilterer) ParseUnpausedAsset(log types.Log) (*WombatPoolUnpausedAsset, error) {
	event := new(WombatPoolUnpausedAsset)
	if err := _WombatPool.contract.UnpackLog(event, "UnpausedAsset", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WombatPoolWithdrawIterator is returned from FilterWithdraw and is used to iterate over the raw logs and unpacked data for Withdraw events raised by the WombatPool contract.
type WombatPoolWithdrawIterator struct {
	Event *WombatPoolWithdraw // Event containing the contract specifics and raw log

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
func (it *WombatPoolWithdrawIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WombatPoolWithdraw)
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
		it.Event = new(WombatPoolWithdraw)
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
func (it *WombatPoolWithdrawIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WombatPoolWithdrawIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WombatPoolWithdraw represents a Withdraw event raised by the WombatPool contract.
type WombatPoolWithdraw struct {
	Sender    common.Address
	Token     common.Address
	Amount    *big.Int
	Liquidity *big.Int
	To        common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterWithdraw is a free log retrieval operation binding the contract event 0xfb80d861da582b723be2d19507ce3e03851820c464abea89156ec77e089b1ad9.
//
// Solidity: event Withdraw(address indexed sender, address token, uint256 amount, uint256 liquidity, address indexed to)
func (_WombatPool *WombatPoolFilterer) FilterWithdraw(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*WombatPoolWithdrawIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _WombatPool.contract.FilterLogs(opts, "Withdraw", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &WombatPoolWithdrawIterator{contract: _WombatPool.contract, event: "Withdraw", logs: logs, sub: sub}, nil
}

// WatchWithdraw is a free log subscription operation binding the contract event 0xfb80d861da582b723be2d19507ce3e03851820c464abea89156ec77e089b1ad9.
//
// Solidity: event Withdraw(address indexed sender, address token, uint256 amount, uint256 liquidity, address indexed to)
func (_WombatPool *WombatPoolFilterer) WatchWithdraw(opts *bind.WatchOpts, sink chan<- *WombatPoolWithdraw, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _WombatPool.contract.WatchLogs(opts, "Withdraw", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WombatPoolWithdraw)
				if err := _WombatPool.contract.UnpackLog(event, "Withdraw", log); err != nil {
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

// ParseWithdraw is a log parse operation binding the contract event 0xfb80d861da582b723be2d19507ce3e03851820c464abea89156ec77e089b1ad9.
//
// Solidity: event Withdraw(address indexed sender, address token, uint256 amount, uint256 liquidity, address indexed to)
func (_WombatPool *WombatPoolFilterer) ParseWithdraw(log types.Log) (*WombatPoolWithdraw, error) {
	event := new(WombatPoolWithdraw)
	if err := _WombatPool.contract.UnpackLog(event, "Withdraw", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
