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

// PMMPricingPMMState is an auto generated low-level Go binding around an user-defined struct.
type PMMPricingPMMState struct {
	I  *big.Int
	K  *big.Int
	B  *big.Int
	Q  *big.Int
	B0 *big.Int
	Q0 *big.Int
	R  uint8
}

// DodoV2PoolMetaData contains all meta data concerning the DodoV2Pool contract.
var DodoV2PoolMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Burn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"increaseShares\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"totalShares\",\"type\":\"uint256\"}],\"name\":\"BuyShares\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"borrower\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"assetTo\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"baseAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"quoteAmount\",\"type\":\"uint256\"}],\"name\":\"DODOFlashLoan\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"toToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fromAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"toAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"trader\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"DODOSwap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Mint\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"enumPMMPricing.RState\",\"name\":\"newRState\",\"type\":\"uint8\"}],\"name\":\"RChange\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"payer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"decreaseShares\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"totalShares\",\"type\":\"uint256\"}],\"name\":\"SellShares\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newLpFeeRate\",\"type\":\"uint256\"}],\"name\":\"LpFeeRateChange\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PERMIT_TYPEHASH\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_BASE_PRICE_CUMULATIVE_LAST_\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_BASE_RESERVE_\",\"outputs\":[{\"internalType\":\"uint112\",\"name\":\"\",\"type\":\"uint112\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_BASE_TARGET_\",\"outputs\":[{\"internalType\":\"uint112\",\"name\":\"\",\"type\":\"uint112\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_BASE_TOKEN_\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_BLOCK_TIMESTAMP_LAST_\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_IS_OPEN_TWAP_\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_I_\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_K_\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_LP_FEE_RATE_\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_MAINTAINER_\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_MT_FEE_RATE_MODEL_\",\"outputs\":[{\"internalType\":\"contractIFeeRateModel\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_QUOTE_RESERVE_\",\"outputs\":[{\"internalType\":\"uint112\",\"name\":\"\",\"type\":\"uint112\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_QUOTE_TARGET_\",\"outputs\":[{\"internalType\":\"uint112\",\"name\":\"\",\"type\":\"uint112\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_QUOTE_TOKEN_\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_RState_\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_addr\",\"type\":\"address\"}],\"name\":\"addressToShortString\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"buyShares\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"baseInput\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"quoteInput\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"correctRState\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"baseAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"quoteAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"assetTo\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"flashLoan\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getBaseInput\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"input\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMidPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"midPrice\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPMMState\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"i\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"K\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"B\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"Q\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"B0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"Q0\",\"type\":\"uint256\"},{\"internalType\":\"enumPMMPricing.RState\",\"name\":\"R\",\"type\":\"uint8\"}],\"internalType\":\"structPMMPricing.PMMState\",\"name\":\"state\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPMMStateForCall\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"i\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"K\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"B\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"Q\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"B0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"Q0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"R\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getQuoteInput\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"input\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"}],\"name\":\"getUserFeeRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"lpFeeRate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"mtFeeRate\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVaultReserve\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"baseReserve\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"quoteReserve\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"maintainer\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"baseTokenAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"quoteTokenAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"lpFeeRate\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"mtFeeRateModel\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"i\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"k\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"isOpenTWAP\",\"type\":\"bool\"}],\"name\":\"init\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"trader\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"payBaseAmount\",\"type\":\"uint256\"}],\"name\":\"querySellBase\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"receiveQuoteAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"mtFee\",\"type\":\"uint256\"},{\"internalType\":\"enumPMMPricing.RState\",\"name\":\"newRState\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"newBaseTarget\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"trader\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"payQuoteAmount\",\"type\":\"uint256\"}],\"name\":\"querySellQuote\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"receiveBaseAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"mtFee\",\"type\":\"uint256\"},{\"internalType\":\"enumPMMPricing.RState\",\"name\":\"newRState\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"newQuoteTarget\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"sellBase\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"receiveQuoteAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"sellQuote\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"receiveBaseAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shareAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"baseMinAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"quoteMinAmount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"sellShares\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"baseAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"quoteAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"sync\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
}

// DodoV2PoolABI is the input ABI used to generate the binding from.
// Deprecated: Use DodoV2PoolMetaData.ABI instead.
var DodoV2PoolABI = DodoV2PoolMetaData.ABI

// DodoV2Pool is an auto generated Go binding around an Ethereum contract.
type DodoV2Pool struct {
	DodoV2PoolCaller     // Read-only binding to the contract
	DodoV2PoolTransactor // Write-only binding to the contract
	DodoV2PoolFilterer   // Log filterer for contract events
}

// DodoV2PoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type DodoV2PoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DodoV2PoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type DodoV2PoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DodoV2PoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type DodoV2PoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DodoV2PoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type DodoV2PoolSession struct {
	Contract     *DodoV2Pool       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// DodoV2PoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type DodoV2PoolCallerSession struct {
	Contract *DodoV2PoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// DodoV2PoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type DodoV2PoolTransactorSession struct {
	Contract     *DodoV2PoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// DodoV2PoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type DodoV2PoolRaw struct {
	Contract *DodoV2Pool // Generic contract binding to access the raw methods on
}

// DodoV2PoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type DodoV2PoolCallerRaw struct {
	Contract *DodoV2PoolCaller // Generic read-only contract binding to access the raw methods on
}

// DodoV2PoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type DodoV2PoolTransactorRaw struct {
	Contract *DodoV2PoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewDodoV2Pool creates a new instance of DodoV2Pool, bound to a specific deployed contract.
func NewDodoV2Pool(address common.Address, backend bind.ContractBackend) (*DodoV2Pool, error) {
	contract, err := bindDodoV2Pool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &DodoV2Pool{DodoV2PoolCaller: DodoV2PoolCaller{contract: contract}, DodoV2PoolTransactor: DodoV2PoolTransactor{contract: contract}, DodoV2PoolFilterer: DodoV2PoolFilterer{contract: contract}}, nil
}

// NewDodoV2PoolCaller creates a new read-only instance of DodoV2Pool, bound to a specific deployed contract.
func NewDodoV2PoolCaller(address common.Address, caller bind.ContractCaller) (*DodoV2PoolCaller, error) {
	contract, err := bindDodoV2Pool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &DodoV2PoolCaller{contract: contract}, nil
}

// NewDodoV2PoolTransactor creates a new write-only instance of DodoV2Pool, bound to a specific deployed contract.
func NewDodoV2PoolTransactor(address common.Address, transactor bind.ContractTransactor) (*DodoV2PoolTransactor, error) {
	contract, err := bindDodoV2Pool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &DodoV2PoolTransactor{contract: contract}, nil
}

// NewDodoV2PoolFilterer creates a new log filterer instance of DodoV2Pool, bound to a specific deployed contract.
func NewDodoV2PoolFilterer(address common.Address, filterer bind.ContractFilterer) (*DodoV2PoolFilterer, error) {
	contract, err := bindDodoV2Pool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &DodoV2PoolFilterer{contract: contract}, nil
}

// bindDodoV2Pool binds a generic wrapper to an already deployed contract.
func bindDodoV2Pool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := DodoV2PoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DodoV2Pool *DodoV2PoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DodoV2Pool.Contract.DodoV2PoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DodoV2Pool *DodoV2PoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.DodoV2PoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DodoV2Pool *DodoV2PoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.DodoV2PoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DodoV2Pool *DodoV2PoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DodoV2Pool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DodoV2Pool *DodoV2PoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DodoV2Pool *DodoV2PoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_DodoV2Pool *DodoV2PoolCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_DodoV2Pool *DodoV2PoolSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _DodoV2Pool.Contract.DOMAINSEPARATOR(&_DodoV2Pool.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_DodoV2Pool *DodoV2PoolCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _DodoV2Pool.Contract.DOMAINSEPARATOR(&_DodoV2Pool.CallOpts)
}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_DodoV2Pool *DodoV2PoolCaller) PERMITTYPEHASH(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "PERMIT_TYPEHASH")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_DodoV2Pool *DodoV2PoolSession) PERMITTYPEHASH() ([32]byte, error) {
	return _DodoV2Pool.Contract.PERMITTYPEHASH(&_DodoV2Pool.CallOpts)
}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_DodoV2Pool *DodoV2PoolCallerSession) PERMITTYPEHASH() ([32]byte, error) {
	return _DodoV2Pool.Contract.PERMITTYPEHASH(&_DodoV2Pool.CallOpts)
}

// BASEPRICECUMULATIVELAST is a free data retrieval call binding the contract method 0xfe24cb7f.
//
// Solidity: function _BASE_PRICE_CUMULATIVE_LAST_() view returns(uint256)
func (_DodoV2Pool *DodoV2PoolCaller) BASEPRICECUMULATIVELAST(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "_BASE_PRICE_CUMULATIVE_LAST_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BASEPRICECUMULATIVELAST is a free data retrieval call binding the contract method 0xfe24cb7f.
//
// Solidity: function _BASE_PRICE_CUMULATIVE_LAST_() view returns(uint256)
func (_DodoV2Pool *DodoV2PoolSession) BASEPRICECUMULATIVELAST() (*big.Int, error) {
	return _DodoV2Pool.Contract.BASEPRICECUMULATIVELAST(&_DodoV2Pool.CallOpts)
}

// BASEPRICECUMULATIVELAST is a free data retrieval call binding the contract method 0xfe24cb7f.
//
// Solidity: function _BASE_PRICE_CUMULATIVE_LAST_() view returns(uint256)
func (_DodoV2Pool *DodoV2PoolCallerSession) BASEPRICECUMULATIVELAST() (*big.Int, error) {
	return _DodoV2Pool.Contract.BASEPRICECUMULATIVELAST(&_DodoV2Pool.CallOpts)
}

// BASERESERVE is a free data retrieval call binding the contract method 0x7d721504.
//
// Solidity: function _BASE_RESERVE_() view returns(uint112)
func (_DodoV2Pool *DodoV2PoolCaller) BASERESERVE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "_BASE_RESERVE_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BASERESERVE is a free data retrieval call binding the contract method 0x7d721504.
//
// Solidity: function _BASE_RESERVE_() view returns(uint112)
func (_DodoV2Pool *DodoV2PoolSession) BASERESERVE() (*big.Int, error) {
	return _DodoV2Pool.Contract.BASERESERVE(&_DodoV2Pool.CallOpts)
}

// BASERESERVE is a free data retrieval call binding the contract method 0x7d721504.
//
// Solidity: function _BASE_RESERVE_() view returns(uint112)
func (_DodoV2Pool *DodoV2PoolCallerSession) BASERESERVE() (*big.Int, error) {
	return _DodoV2Pool.Contract.BASERESERVE(&_DodoV2Pool.CallOpts)
}

// BASETARGET is a free data retrieval call binding the contract method 0xe539ef49.
//
// Solidity: function _BASE_TARGET_() view returns(uint112)
func (_DodoV2Pool *DodoV2PoolCaller) BASETARGET(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "_BASE_TARGET_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BASETARGET is a free data retrieval call binding the contract method 0xe539ef49.
//
// Solidity: function _BASE_TARGET_() view returns(uint112)
func (_DodoV2Pool *DodoV2PoolSession) BASETARGET() (*big.Int, error) {
	return _DodoV2Pool.Contract.BASETARGET(&_DodoV2Pool.CallOpts)
}

// BASETARGET is a free data retrieval call binding the contract method 0xe539ef49.
//
// Solidity: function _BASE_TARGET_() view returns(uint112)
func (_DodoV2Pool *DodoV2PoolCallerSession) BASETARGET() (*big.Int, error) {
	return _DodoV2Pool.Contract.BASETARGET(&_DodoV2Pool.CallOpts)
}

// BASETOKEN is a free data retrieval call binding the contract method 0x4a248d2a.
//
// Solidity: function _BASE_TOKEN_() view returns(address)
func (_DodoV2Pool *DodoV2PoolCaller) BASETOKEN(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "_BASE_TOKEN_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BASETOKEN is a free data retrieval call binding the contract method 0x4a248d2a.
//
// Solidity: function _BASE_TOKEN_() view returns(address)
func (_DodoV2Pool *DodoV2PoolSession) BASETOKEN() (common.Address, error) {
	return _DodoV2Pool.Contract.BASETOKEN(&_DodoV2Pool.CallOpts)
}

// BASETOKEN is a free data retrieval call binding the contract method 0x4a248d2a.
//
// Solidity: function _BASE_TOKEN_() view returns(address)
func (_DodoV2Pool *DodoV2PoolCallerSession) BASETOKEN() (common.Address, error) {
	return _DodoV2Pool.Contract.BASETOKEN(&_DodoV2Pool.CallOpts)
}

// BLOCKTIMESTAMPLAST is a free data retrieval call binding the contract method 0x880a4d87.
//
// Solidity: function _BLOCK_TIMESTAMP_LAST_() view returns(uint32)
func (_DodoV2Pool *DodoV2PoolCaller) BLOCKTIMESTAMPLAST(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "_BLOCK_TIMESTAMP_LAST_")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// BLOCKTIMESTAMPLAST is a free data retrieval call binding the contract method 0x880a4d87.
//
// Solidity: function _BLOCK_TIMESTAMP_LAST_() view returns(uint32)
func (_DodoV2Pool *DodoV2PoolSession) BLOCKTIMESTAMPLAST() (uint32, error) {
	return _DodoV2Pool.Contract.BLOCKTIMESTAMPLAST(&_DodoV2Pool.CallOpts)
}

// BLOCKTIMESTAMPLAST is a free data retrieval call binding the contract method 0x880a4d87.
//
// Solidity: function _BLOCK_TIMESTAMP_LAST_() view returns(uint32)
func (_DodoV2Pool *DodoV2PoolCallerSession) BLOCKTIMESTAMPLAST() (uint32, error) {
	return _DodoV2Pool.Contract.BLOCKTIMESTAMPLAST(&_DodoV2Pool.CallOpts)
}

// ISOPENTWAP is a free data retrieval call binding the contract method 0x2df6cb48.
//
// Solidity: function _IS_OPEN_TWAP_() view returns(bool)
func (_DodoV2Pool *DodoV2PoolCaller) ISOPENTWAP(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "_IS_OPEN_TWAP_")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ISOPENTWAP is a free data retrieval call binding the contract method 0x2df6cb48.
//
// Solidity: function _IS_OPEN_TWAP_() view returns(bool)
func (_DodoV2Pool *DodoV2PoolSession) ISOPENTWAP() (bool, error) {
	return _DodoV2Pool.Contract.ISOPENTWAP(&_DodoV2Pool.CallOpts)
}

// ISOPENTWAP is a free data retrieval call binding the contract method 0x2df6cb48.
//
// Solidity: function _IS_OPEN_TWAP_() view returns(bool)
func (_DodoV2Pool *DodoV2PoolCallerSession) ISOPENTWAP() (bool, error) {
	return _DodoV2Pool.Contract.ISOPENTWAP(&_DodoV2Pool.CallOpts)
}

// I is a free data retrieval call binding the contract method 0xf811d692.
//
// Solidity: function _I_() view returns(uint256)
func (_DodoV2Pool *DodoV2PoolCaller) I(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "_I_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// I is a free data retrieval call binding the contract method 0xf811d692.
//
// Solidity: function _I_() view returns(uint256)
func (_DodoV2Pool *DodoV2PoolSession) I() (*big.Int, error) {
	return _DodoV2Pool.Contract.I(&_DodoV2Pool.CallOpts)
}

// I is a free data retrieval call binding the contract method 0xf811d692.
//
// Solidity: function _I_() view returns(uint256)
func (_DodoV2Pool *DodoV2PoolCallerSession) I() (*big.Int, error) {
	return _DodoV2Pool.Contract.I(&_DodoV2Pool.CallOpts)
}

// K is a free data retrieval call binding the contract method 0xec2fd46d.
//
// Solidity: function _K_() view returns(uint256)
func (_DodoV2Pool *DodoV2PoolCaller) K(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "_K_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// K is a free data retrieval call binding the contract method 0xec2fd46d.
//
// Solidity: function _K_() view returns(uint256)
func (_DodoV2Pool *DodoV2PoolSession) K() (*big.Int, error) {
	return _DodoV2Pool.Contract.K(&_DodoV2Pool.CallOpts)
}

// K is a free data retrieval call binding the contract method 0xec2fd46d.
//
// Solidity: function _K_() view returns(uint256)
func (_DodoV2Pool *DodoV2PoolCallerSession) K() (*big.Int, error) {
	return _DodoV2Pool.Contract.K(&_DodoV2Pool.CallOpts)
}

// LPFEERATE is a free data retrieval call binding the contract method 0xab44a7a3.
//
// Solidity: function _LP_FEE_RATE_() view returns(uint256)
func (_DodoV2Pool *DodoV2PoolCaller) LPFEERATE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "_LP_FEE_RATE_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LPFEERATE is a free data retrieval call binding the contract method 0xab44a7a3.
//
// Solidity: function _LP_FEE_RATE_() view returns(uint256)
func (_DodoV2Pool *DodoV2PoolSession) LPFEERATE() (*big.Int, error) {
	return _DodoV2Pool.Contract.LPFEERATE(&_DodoV2Pool.CallOpts)
}

// LPFEERATE is a free data retrieval call binding the contract method 0xab44a7a3.
//
// Solidity: function _LP_FEE_RATE_() view returns(uint256)
func (_DodoV2Pool *DodoV2PoolCallerSession) LPFEERATE() (*big.Int, error) {
	return _DodoV2Pool.Contract.LPFEERATE(&_DodoV2Pool.CallOpts)
}

// MAINTAINER is a free data retrieval call binding the contract method 0x4322ec83.
//
// Solidity: function _MAINTAINER_() view returns(address)
func (_DodoV2Pool *DodoV2PoolCaller) MAINTAINER(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "_MAINTAINER_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MAINTAINER is a free data retrieval call binding the contract method 0x4322ec83.
//
// Solidity: function _MAINTAINER_() view returns(address)
func (_DodoV2Pool *DodoV2PoolSession) MAINTAINER() (common.Address, error) {
	return _DodoV2Pool.Contract.MAINTAINER(&_DodoV2Pool.CallOpts)
}

// MAINTAINER is a free data retrieval call binding the contract method 0x4322ec83.
//
// Solidity: function _MAINTAINER_() view returns(address)
func (_DodoV2Pool *DodoV2PoolCallerSession) MAINTAINER() (common.Address, error) {
	return _DodoV2Pool.Contract.MAINTAINER(&_DodoV2Pool.CallOpts)
}

// MTFEERATEMODEL is a free data retrieval call binding the contract method 0xf6b06e70.
//
// Solidity: function _MT_FEE_RATE_MODEL_() view returns(address)
func (_DodoV2Pool *DodoV2PoolCaller) MTFEERATEMODEL(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "_MT_FEE_RATE_MODEL_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MTFEERATEMODEL is a free data retrieval call binding the contract method 0xf6b06e70.
//
// Solidity: function _MT_FEE_RATE_MODEL_() view returns(address)
func (_DodoV2Pool *DodoV2PoolSession) MTFEERATEMODEL() (common.Address, error) {
	return _DodoV2Pool.Contract.MTFEERATEMODEL(&_DodoV2Pool.CallOpts)
}

// MTFEERATEMODEL is a free data retrieval call binding the contract method 0xf6b06e70.
//
// Solidity: function _MT_FEE_RATE_MODEL_() view returns(address)
func (_DodoV2Pool *DodoV2PoolCallerSession) MTFEERATEMODEL() (common.Address, error) {
	return _DodoV2Pool.Contract.MTFEERATEMODEL(&_DodoV2Pool.CallOpts)
}

// QUOTERESERVE is a free data retrieval call binding the contract method 0xbbf5ce78.
//
// Solidity: function _QUOTE_RESERVE_() view returns(uint112)
func (_DodoV2Pool *DodoV2PoolCaller) QUOTERESERVE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "_QUOTE_RESERVE_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// QUOTERESERVE is a free data retrieval call binding the contract method 0xbbf5ce78.
//
// Solidity: function _QUOTE_RESERVE_() view returns(uint112)
func (_DodoV2Pool *DodoV2PoolSession) QUOTERESERVE() (*big.Int, error) {
	return _DodoV2Pool.Contract.QUOTERESERVE(&_DodoV2Pool.CallOpts)
}

// QUOTERESERVE is a free data retrieval call binding the contract method 0xbbf5ce78.
//
// Solidity: function _QUOTE_RESERVE_() view returns(uint112)
func (_DodoV2Pool *DodoV2PoolCallerSession) QUOTERESERVE() (*big.Int, error) {
	return _DodoV2Pool.Contract.QUOTERESERVE(&_DodoV2Pool.CallOpts)
}

// QUOTETARGET is a free data retrieval call binding the contract method 0x77f58657.
//
// Solidity: function _QUOTE_TARGET_() view returns(uint112)
func (_DodoV2Pool *DodoV2PoolCaller) QUOTETARGET(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "_QUOTE_TARGET_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// QUOTETARGET is a free data retrieval call binding the contract method 0x77f58657.
//
// Solidity: function _QUOTE_TARGET_() view returns(uint112)
func (_DodoV2Pool *DodoV2PoolSession) QUOTETARGET() (*big.Int, error) {
	return _DodoV2Pool.Contract.QUOTETARGET(&_DodoV2Pool.CallOpts)
}

// QUOTETARGET is a free data retrieval call binding the contract method 0x77f58657.
//
// Solidity: function _QUOTE_TARGET_() view returns(uint112)
func (_DodoV2Pool *DodoV2PoolCallerSession) QUOTETARGET() (*big.Int, error) {
	return _DodoV2Pool.Contract.QUOTETARGET(&_DodoV2Pool.CallOpts)
}

// QUOTETOKEN is a free data retrieval call binding the contract method 0xd4b97046.
//
// Solidity: function _QUOTE_TOKEN_() view returns(address)
func (_DodoV2Pool *DodoV2PoolCaller) QUOTETOKEN(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "_QUOTE_TOKEN_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// QUOTETOKEN is a free data retrieval call binding the contract method 0xd4b97046.
//
// Solidity: function _QUOTE_TOKEN_() view returns(address)
func (_DodoV2Pool *DodoV2PoolSession) QUOTETOKEN() (common.Address, error) {
	return _DodoV2Pool.Contract.QUOTETOKEN(&_DodoV2Pool.CallOpts)
}

// QUOTETOKEN is a free data retrieval call binding the contract method 0xd4b97046.
//
// Solidity: function _QUOTE_TOKEN_() view returns(address)
func (_DodoV2Pool *DodoV2PoolCallerSession) QUOTETOKEN() (common.Address, error) {
	return _DodoV2Pool.Contract.QUOTETOKEN(&_DodoV2Pool.CallOpts)
}

// RState is a free data retrieval call binding the contract method 0xbf357dae.
//
// Solidity: function _RState_() view returns(uint32)
func (_DodoV2Pool *DodoV2PoolCaller) RState(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "_RState_")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// RState is a free data retrieval call binding the contract method 0xbf357dae.
//
// Solidity: function _RState_() view returns(uint32)
func (_DodoV2Pool *DodoV2PoolSession) RState() (uint32, error) {
	return _DodoV2Pool.Contract.RState(&_DodoV2Pool.CallOpts)
}

// RState is a free data retrieval call binding the contract method 0xbf357dae.
//
// Solidity: function _RState_() view returns(uint32)
func (_DodoV2Pool *DodoV2PoolCallerSession) RState() (uint32, error) {
	return _DodoV2Pool.Contract.RState(&_DodoV2Pool.CallOpts)
}

// AddressToShortString is a free data retrieval call binding the contract method 0x17101940.
//
// Solidity: function addressToShortString(address _addr) pure returns(string)
func (_DodoV2Pool *DodoV2PoolCaller) AddressToShortString(opts *bind.CallOpts, _addr common.Address) (string, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "addressToShortString", _addr)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// AddressToShortString is a free data retrieval call binding the contract method 0x17101940.
//
// Solidity: function addressToShortString(address _addr) pure returns(string)
func (_DodoV2Pool *DodoV2PoolSession) AddressToShortString(_addr common.Address) (string, error) {
	return _DodoV2Pool.Contract.AddressToShortString(&_DodoV2Pool.CallOpts, _addr)
}

// AddressToShortString is a free data retrieval call binding the contract method 0x17101940.
//
// Solidity: function addressToShortString(address _addr) pure returns(string)
func (_DodoV2Pool *DodoV2PoolCallerSession) AddressToShortString(_addr common.Address) (string, error) {
	return _DodoV2Pool.Contract.AddressToShortString(&_DodoV2Pool.CallOpts, _addr)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_DodoV2Pool *DodoV2PoolCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_DodoV2Pool *DodoV2PoolSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _DodoV2Pool.Contract.Allowance(&_DodoV2Pool.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_DodoV2Pool *DodoV2PoolCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _DodoV2Pool.Contract.Allowance(&_DodoV2Pool.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address owner) view returns(uint256 balance)
func (_DodoV2Pool *DodoV2PoolCaller) BalanceOf(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "balanceOf", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address owner) view returns(uint256 balance)
func (_DodoV2Pool *DodoV2PoolSession) BalanceOf(owner common.Address) (*big.Int, error) {
	return _DodoV2Pool.Contract.BalanceOf(&_DodoV2Pool.CallOpts, owner)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address owner) view returns(uint256 balance)
func (_DodoV2Pool *DodoV2PoolCallerSession) BalanceOf(owner common.Address) (*big.Int, error) {
	return _DodoV2Pool.Contract.BalanceOf(&_DodoV2Pool.CallOpts, owner)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_DodoV2Pool *DodoV2PoolCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_DodoV2Pool *DodoV2PoolSession) Decimals() (uint8, error) {
	return _DodoV2Pool.Contract.Decimals(&_DodoV2Pool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_DodoV2Pool *DodoV2PoolCallerSession) Decimals() (uint8, error) {
	return _DodoV2Pool.Contract.Decimals(&_DodoV2Pool.CallOpts)
}

// GetBaseInput is a free data retrieval call binding the contract method 0x65f6fcbb.
//
// Solidity: function getBaseInput() view returns(uint256 input)
func (_DodoV2Pool *DodoV2PoolCaller) GetBaseInput(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "getBaseInput")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetBaseInput is a free data retrieval call binding the contract method 0x65f6fcbb.
//
// Solidity: function getBaseInput() view returns(uint256 input)
func (_DodoV2Pool *DodoV2PoolSession) GetBaseInput() (*big.Int, error) {
	return _DodoV2Pool.Contract.GetBaseInput(&_DodoV2Pool.CallOpts)
}

// GetBaseInput is a free data retrieval call binding the contract method 0x65f6fcbb.
//
// Solidity: function getBaseInput() view returns(uint256 input)
func (_DodoV2Pool *DodoV2PoolCallerSession) GetBaseInput() (*big.Int, error) {
	return _DodoV2Pool.Contract.GetBaseInput(&_DodoV2Pool.CallOpts)
}

// GetMidPrice is a free data retrieval call binding the contract method 0xee27c689.
//
// Solidity: function getMidPrice() view returns(uint256 midPrice)
func (_DodoV2Pool *DodoV2PoolCaller) GetMidPrice(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "getMidPrice")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetMidPrice is a free data retrieval call binding the contract method 0xee27c689.
//
// Solidity: function getMidPrice() view returns(uint256 midPrice)
func (_DodoV2Pool *DodoV2PoolSession) GetMidPrice() (*big.Int, error) {
	return _DodoV2Pool.Contract.GetMidPrice(&_DodoV2Pool.CallOpts)
}

// GetMidPrice is a free data retrieval call binding the contract method 0xee27c689.
//
// Solidity: function getMidPrice() view returns(uint256 midPrice)
func (_DodoV2Pool *DodoV2PoolCallerSession) GetMidPrice() (*big.Int, error) {
	return _DodoV2Pool.Contract.GetMidPrice(&_DodoV2Pool.CallOpts)
}

// GetPMMState is a free data retrieval call binding the contract method 0xa382d1b9.
//
// Solidity: function getPMMState() view returns((uint256,uint256,uint256,uint256,uint256,uint256,uint8) state)
func (_DodoV2Pool *DodoV2PoolCaller) GetPMMState(opts *bind.CallOpts) (PMMPricingPMMState, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "getPMMState")

	if err != nil {
		return *new(PMMPricingPMMState), err
	}

	out0 := *abi.ConvertType(out[0], new(PMMPricingPMMState)).(*PMMPricingPMMState)

	return out0, err

}

// GetPMMState is a free data retrieval call binding the contract method 0xa382d1b9.
//
// Solidity: function getPMMState() view returns((uint256,uint256,uint256,uint256,uint256,uint256,uint8) state)
func (_DodoV2Pool *DodoV2PoolSession) GetPMMState() (PMMPricingPMMState, error) {
	return _DodoV2Pool.Contract.GetPMMState(&_DodoV2Pool.CallOpts)
}

// GetPMMState is a free data retrieval call binding the contract method 0xa382d1b9.
//
// Solidity: function getPMMState() view returns((uint256,uint256,uint256,uint256,uint256,uint256,uint8) state)
func (_DodoV2Pool *DodoV2PoolCallerSession) GetPMMState() (PMMPricingPMMState, error) {
	return _DodoV2Pool.Contract.GetPMMState(&_DodoV2Pool.CallOpts)
}

// GetPMMStateForCall is a free data retrieval call binding the contract method 0xfd1ed7e9.
//
// Solidity: function getPMMStateForCall() view returns(uint256 i, uint256 K, uint256 B, uint256 Q, uint256 B0, uint256 Q0, uint256 R)
func (_DodoV2Pool *DodoV2PoolCaller) GetPMMStateForCall(opts *bind.CallOpts) (struct {
	I  *big.Int
	K  *big.Int
	B  *big.Int
	Q  *big.Int
	B0 *big.Int
	Q0 *big.Int
	R  *big.Int
}, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "getPMMStateForCall")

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
func (_DodoV2Pool *DodoV2PoolSession) GetPMMStateForCall() (struct {
	I  *big.Int
	K  *big.Int
	B  *big.Int
	Q  *big.Int
	B0 *big.Int
	Q0 *big.Int
	R  *big.Int
}, error) {
	return _DodoV2Pool.Contract.GetPMMStateForCall(&_DodoV2Pool.CallOpts)
}

// GetPMMStateForCall is a free data retrieval call binding the contract method 0xfd1ed7e9.
//
// Solidity: function getPMMStateForCall() view returns(uint256 i, uint256 K, uint256 B, uint256 Q, uint256 B0, uint256 Q0, uint256 R)
func (_DodoV2Pool *DodoV2PoolCallerSession) GetPMMStateForCall() (struct {
	I  *big.Int
	K  *big.Int
	B  *big.Int
	Q  *big.Int
	B0 *big.Int
	Q0 *big.Int
	R  *big.Int
}, error) {
	return _DodoV2Pool.Contract.GetPMMStateForCall(&_DodoV2Pool.CallOpts)
}

// GetQuoteInput is a free data retrieval call binding the contract method 0x71f9100c.
//
// Solidity: function getQuoteInput() view returns(uint256 input)
func (_DodoV2Pool *DodoV2PoolCaller) GetQuoteInput(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "getQuoteInput")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetQuoteInput is a free data retrieval call binding the contract method 0x71f9100c.
//
// Solidity: function getQuoteInput() view returns(uint256 input)
func (_DodoV2Pool *DodoV2PoolSession) GetQuoteInput() (*big.Int, error) {
	return _DodoV2Pool.Contract.GetQuoteInput(&_DodoV2Pool.CallOpts)
}

// GetQuoteInput is a free data retrieval call binding the contract method 0x71f9100c.
//
// Solidity: function getQuoteInput() view returns(uint256 input)
func (_DodoV2Pool *DodoV2PoolCallerSession) GetQuoteInput() (*big.Int, error) {
	return _DodoV2Pool.Contract.GetQuoteInput(&_DodoV2Pool.CallOpts)
}

// GetUserFeeRate is a free data retrieval call binding the contract method 0x44096609.
//
// Solidity: function getUserFeeRate(address user) view returns(uint256 lpFeeRate, uint256 mtFeeRate)
func (_DodoV2Pool *DodoV2PoolCaller) GetUserFeeRate(opts *bind.CallOpts, user common.Address) (struct {
	LpFeeRate *big.Int
	MtFeeRate *big.Int
}, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "getUserFeeRate", user)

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
func (_DodoV2Pool *DodoV2PoolSession) GetUserFeeRate(user common.Address) (struct {
	LpFeeRate *big.Int
	MtFeeRate *big.Int
}, error) {
	return _DodoV2Pool.Contract.GetUserFeeRate(&_DodoV2Pool.CallOpts, user)
}

// GetUserFeeRate is a free data retrieval call binding the contract method 0x44096609.
//
// Solidity: function getUserFeeRate(address user) view returns(uint256 lpFeeRate, uint256 mtFeeRate)
func (_DodoV2Pool *DodoV2PoolCallerSession) GetUserFeeRate(user common.Address) (struct {
	LpFeeRate *big.Int
	MtFeeRate *big.Int
}, error) {
	return _DodoV2Pool.Contract.GetUserFeeRate(&_DodoV2Pool.CallOpts, user)
}

// GetVaultReserve is a free data retrieval call binding the contract method 0x36223ce9.
//
// Solidity: function getVaultReserve() view returns(uint256 baseReserve, uint256 quoteReserve)
func (_DodoV2Pool *DodoV2PoolCaller) GetVaultReserve(opts *bind.CallOpts) (struct {
	BaseReserve  *big.Int
	QuoteReserve *big.Int
}, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "getVaultReserve")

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

// GetVaultReserve is a free data retrieval call binding the contract method 0x36223ce9.
//
// Solidity: function getVaultReserve() view returns(uint256 baseReserve, uint256 quoteReserve)
func (_DodoV2Pool *DodoV2PoolSession) GetVaultReserve() (struct {
	BaseReserve  *big.Int
	QuoteReserve *big.Int
}, error) {
	return _DodoV2Pool.Contract.GetVaultReserve(&_DodoV2Pool.CallOpts)
}

// GetVaultReserve is a free data retrieval call binding the contract method 0x36223ce9.
//
// Solidity: function getVaultReserve() view returns(uint256 baseReserve, uint256 quoteReserve)
func (_DodoV2Pool *DodoV2PoolCallerSession) GetVaultReserve() (struct {
	BaseReserve  *big.Int
	QuoteReserve *big.Int
}, error) {
	return _DodoV2Pool.Contract.GetVaultReserve(&_DodoV2Pool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_DodoV2Pool *DodoV2PoolCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_DodoV2Pool *DodoV2PoolSession) Name() (string, error) {
	return _DodoV2Pool.Contract.Name(&_DodoV2Pool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_DodoV2Pool *DodoV2PoolCallerSession) Name() (string, error) {
	return _DodoV2Pool.Contract.Name(&_DodoV2Pool.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_DodoV2Pool *DodoV2PoolCaller) Nonces(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "nonces", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_DodoV2Pool *DodoV2PoolSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _DodoV2Pool.Contract.Nonces(&_DodoV2Pool.CallOpts, arg0)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_DodoV2Pool *DodoV2PoolCallerSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _DodoV2Pool.Contract.Nonces(&_DodoV2Pool.CallOpts, arg0)
}

// QuerySellBase is a free data retrieval call binding the contract method 0x79a04876.
//
// Solidity: function querySellBase(address trader, uint256 payBaseAmount) view returns(uint256 receiveQuoteAmount, uint256 mtFee, uint8 newRState, uint256 newBaseTarget)
func (_DodoV2Pool *DodoV2PoolCaller) QuerySellBase(opts *bind.CallOpts, trader common.Address, payBaseAmount *big.Int) (struct {
	ReceiveQuoteAmount *big.Int
	MtFee              *big.Int
	NewRState          uint8
	NewBaseTarget      *big.Int
}, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "querySellBase", trader, payBaseAmount)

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
func (_DodoV2Pool *DodoV2PoolSession) QuerySellBase(trader common.Address, payBaseAmount *big.Int) (struct {
	ReceiveQuoteAmount *big.Int
	MtFee              *big.Int
	NewRState          uint8
	NewBaseTarget      *big.Int
}, error) {
	return _DodoV2Pool.Contract.QuerySellBase(&_DodoV2Pool.CallOpts, trader, payBaseAmount)
}

// QuerySellBase is a free data retrieval call binding the contract method 0x79a04876.
//
// Solidity: function querySellBase(address trader, uint256 payBaseAmount) view returns(uint256 receiveQuoteAmount, uint256 mtFee, uint8 newRState, uint256 newBaseTarget)
func (_DodoV2Pool *DodoV2PoolCallerSession) QuerySellBase(trader common.Address, payBaseAmount *big.Int) (struct {
	ReceiveQuoteAmount *big.Int
	MtFee              *big.Int
	NewRState          uint8
	NewBaseTarget      *big.Int
}, error) {
	return _DodoV2Pool.Contract.QuerySellBase(&_DodoV2Pool.CallOpts, trader, payBaseAmount)
}

// QuerySellQuote is a free data retrieval call binding the contract method 0x66410a21.
//
// Solidity: function querySellQuote(address trader, uint256 payQuoteAmount) view returns(uint256 receiveBaseAmount, uint256 mtFee, uint8 newRState, uint256 newQuoteTarget)
func (_DodoV2Pool *DodoV2PoolCaller) QuerySellQuote(opts *bind.CallOpts, trader common.Address, payQuoteAmount *big.Int) (struct {
	ReceiveBaseAmount *big.Int
	MtFee             *big.Int
	NewRState         uint8
	NewQuoteTarget    *big.Int
}, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "querySellQuote", trader, payQuoteAmount)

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
func (_DodoV2Pool *DodoV2PoolSession) QuerySellQuote(trader common.Address, payQuoteAmount *big.Int) (struct {
	ReceiveBaseAmount *big.Int
	MtFee             *big.Int
	NewRState         uint8
	NewQuoteTarget    *big.Int
}, error) {
	return _DodoV2Pool.Contract.QuerySellQuote(&_DodoV2Pool.CallOpts, trader, payQuoteAmount)
}

// QuerySellQuote is a free data retrieval call binding the contract method 0x66410a21.
//
// Solidity: function querySellQuote(address trader, uint256 payQuoteAmount) view returns(uint256 receiveBaseAmount, uint256 mtFee, uint8 newRState, uint256 newQuoteTarget)
func (_DodoV2Pool *DodoV2PoolCallerSession) QuerySellQuote(trader common.Address, payQuoteAmount *big.Int) (struct {
	ReceiveBaseAmount *big.Int
	MtFee             *big.Int
	NewRState         uint8
	NewQuoteTarget    *big.Int
}, error) {
	return _DodoV2Pool.Contract.QuerySellQuote(&_DodoV2Pool.CallOpts, trader, payQuoteAmount)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_DodoV2Pool *DodoV2PoolCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_DodoV2Pool *DodoV2PoolSession) Symbol() (string, error) {
	return _DodoV2Pool.Contract.Symbol(&_DodoV2Pool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_DodoV2Pool *DodoV2PoolCallerSession) Symbol() (string, error) {
	return _DodoV2Pool.Contract.Symbol(&_DodoV2Pool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_DodoV2Pool *DodoV2PoolCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_DodoV2Pool *DodoV2PoolSession) TotalSupply() (*big.Int, error) {
	return _DodoV2Pool.Contract.TotalSupply(&_DodoV2Pool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_DodoV2Pool *DodoV2PoolCallerSession) TotalSupply() (*big.Int, error) {
	return _DodoV2Pool.Contract.TotalSupply(&_DodoV2Pool.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_DodoV2Pool *DodoV2PoolCaller) Version(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _DodoV2Pool.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_DodoV2Pool *DodoV2PoolSession) Version() (string, error) {
	return _DodoV2Pool.Contract.Version(&_DodoV2Pool.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_DodoV2Pool *DodoV2PoolCallerSession) Version() (string, error) {
	return _DodoV2Pool.Contract.Version(&_DodoV2Pool.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_DodoV2Pool *DodoV2PoolTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV2Pool.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_DodoV2Pool *DodoV2PoolSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.Approve(&_DodoV2Pool.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_DodoV2Pool *DodoV2PoolTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.Approve(&_DodoV2Pool.TransactOpts, spender, amount)
}

// BuyShares is a paid mutator transaction binding the contract method 0x4c85b425.
//
// Solidity: function buyShares(address to) returns(uint256 shares, uint256 baseInput, uint256 quoteInput)
func (_DodoV2Pool *DodoV2PoolTransactor) BuyShares(opts *bind.TransactOpts, to common.Address) (*types.Transaction, error) {
	return _DodoV2Pool.contract.Transact(opts, "buyShares", to)
}

// BuyShares is a paid mutator transaction binding the contract method 0x4c85b425.
//
// Solidity: function buyShares(address to) returns(uint256 shares, uint256 baseInput, uint256 quoteInput)
func (_DodoV2Pool *DodoV2PoolSession) BuyShares(to common.Address) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.BuyShares(&_DodoV2Pool.TransactOpts, to)
}

// BuyShares is a paid mutator transaction binding the contract method 0x4c85b425.
//
// Solidity: function buyShares(address to) returns(uint256 shares, uint256 baseInput, uint256 quoteInput)
func (_DodoV2Pool *DodoV2PoolTransactorSession) BuyShares(to common.Address) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.BuyShares(&_DodoV2Pool.TransactOpts, to)
}

// CorrectRState is a paid mutator transaction binding the contract method 0x73d74cf8.
//
// Solidity: function correctRState() returns()
func (_DodoV2Pool *DodoV2PoolTransactor) CorrectRState(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV2Pool.contract.Transact(opts, "correctRState")
}

// CorrectRState is a paid mutator transaction binding the contract method 0x73d74cf8.
//
// Solidity: function correctRState() returns()
func (_DodoV2Pool *DodoV2PoolSession) CorrectRState() (*types.Transaction, error) {
	return _DodoV2Pool.Contract.CorrectRState(&_DodoV2Pool.TransactOpts)
}

// CorrectRState is a paid mutator transaction binding the contract method 0x73d74cf8.
//
// Solidity: function correctRState() returns()
func (_DodoV2Pool *DodoV2PoolTransactorSession) CorrectRState() (*types.Transaction, error) {
	return _DodoV2Pool.Contract.CorrectRState(&_DodoV2Pool.TransactOpts)
}

// FlashLoan is a paid mutator transaction binding the contract method 0xd0a494e4.
//
// Solidity: function flashLoan(uint256 baseAmount, uint256 quoteAmount, address assetTo, bytes data) returns()
func (_DodoV2Pool *DodoV2PoolTransactor) FlashLoan(opts *bind.TransactOpts, baseAmount *big.Int, quoteAmount *big.Int, assetTo common.Address, data []byte) (*types.Transaction, error) {
	return _DodoV2Pool.contract.Transact(opts, "flashLoan", baseAmount, quoteAmount, assetTo, data)
}

// FlashLoan is a paid mutator transaction binding the contract method 0xd0a494e4.
//
// Solidity: function flashLoan(uint256 baseAmount, uint256 quoteAmount, address assetTo, bytes data) returns()
func (_DodoV2Pool *DodoV2PoolSession) FlashLoan(baseAmount *big.Int, quoteAmount *big.Int, assetTo common.Address, data []byte) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.FlashLoan(&_DodoV2Pool.TransactOpts, baseAmount, quoteAmount, assetTo, data)
}

// FlashLoan is a paid mutator transaction binding the contract method 0xd0a494e4.
//
// Solidity: function flashLoan(uint256 baseAmount, uint256 quoteAmount, address assetTo, bytes data) returns()
func (_DodoV2Pool *DodoV2PoolTransactorSession) FlashLoan(baseAmount *big.Int, quoteAmount *big.Int, assetTo common.Address, data []byte) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.FlashLoan(&_DodoV2Pool.TransactOpts, baseAmount, quoteAmount, assetTo, data)
}

// Init is a paid mutator transaction binding the contract method 0x5039972a.
//
// Solidity: function init(address maintainer, address baseTokenAddress, address quoteTokenAddress, uint256 lpFeeRate, address mtFeeRateModel, uint256 i, uint256 k, bool isOpenTWAP) returns()
func (_DodoV2Pool *DodoV2PoolTransactor) Init(opts *bind.TransactOpts, maintainer common.Address, baseTokenAddress common.Address, quoteTokenAddress common.Address, lpFeeRate *big.Int, mtFeeRateModel common.Address, i *big.Int, k *big.Int, isOpenTWAP bool) (*types.Transaction, error) {
	return _DodoV2Pool.contract.Transact(opts, "init", maintainer, baseTokenAddress, quoteTokenAddress, lpFeeRate, mtFeeRateModel, i, k, isOpenTWAP)
}

// Init is a paid mutator transaction binding the contract method 0x5039972a.
//
// Solidity: function init(address maintainer, address baseTokenAddress, address quoteTokenAddress, uint256 lpFeeRate, address mtFeeRateModel, uint256 i, uint256 k, bool isOpenTWAP) returns()
func (_DodoV2Pool *DodoV2PoolSession) Init(maintainer common.Address, baseTokenAddress common.Address, quoteTokenAddress common.Address, lpFeeRate *big.Int, mtFeeRateModel common.Address, i *big.Int, k *big.Int, isOpenTWAP bool) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.Init(&_DodoV2Pool.TransactOpts, maintainer, baseTokenAddress, quoteTokenAddress, lpFeeRate, mtFeeRateModel, i, k, isOpenTWAP)
}

// Init is a paid mutator transaction binding the contract method 0x5039972a.
//
// Solidity: function init(address maintainer, address baseTokenAddress, address quoteTokenAddress, uint256 lpFeeRate, address mtFeeRateModel, uint256 i, uint256 k, bool isOpenTWAP) returns()
func (_DodoV2Pool *DodoV2PoolTransactorSession) Init(maintainer common.Address, baseTokenAddress common.Address, quoteTokenAddress common.Address, lpFeeRate *big.Int, mtFeeRateModel common.Address, i *big.Int, k *big.Int, isOpenTWAP bool) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.Init(&_DodoV2Pool.TransactOpts, maintainer, baseTokenAddress, quoteTokenAddress, lpFeeRate, mtFeeRateModel, i, k, isOpenTWAP)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_DodoV2Pool *DodoV2PoolTransactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _DodoV2Pool.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_DodoV2Pool *DodoV2PoolSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.Permit(&_DodoV2Pool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_DodoV2Pool *DodoV2PoolTransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.Permit(&_DodoV2Pool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// SellBase is a paid mutator transaction binding the contract method 0xbd6015b4.
//
// Solidity: function sellBase(address to) returns(uint256 receiveQuoteAmount)
func (_DodoV2Pool *DodoV2PoolTransactor) SellBase(opts *bind.TransactOpts, to common.Address) (*types.Transaction, error) {
	return _DodoV2Pool.contract.Transact(opts, "sellBase", to)
}

// SellBase is a paid mutator transaction binding the contract method 0xbd6015b4.
//
// Solidity: function sellBase(address to) returns(uint256 receiveQuoteAmount)
func (_DodoV2Pool *DodoV2PoolSession) SellBase(to common.Address) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.SellBase(&_DodoV2Pool.TransactOpts, to)
}

// SellBase is a paid mutator transaction binding the contract method 0xbd6015b4.
//
// Solidity: function sellBase(address to) returns(uint256 receiveQuoteAmount)
func (_DodoV2Pool *DodoV2PoolTransactorSession) SellBase(to common.Address) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.SellBase(&_DodoV2Pool.TransactOpts, to)
}

// SellQuote is a paid mutator transaction binding the contract method 0xdd93f59a.
//
// Solidity: function sellQuote(address to) returns(uint256 receiveBaseAmount)
func (_DodoV2Pool *DodoV2PoolTransactor) SellQuote(opts *bind.TransactOpts, to common.Address) (*types.Transaction, error) {
	return _DodoV2Pool.contract.Transact(opts, "sellQuote", to)
}

// SellQuote is a paid mutator transaction binding the contract method 0xdd93f59a.
//
// Solidity: function sellQuote(address to) returns(uint256 receiveBaseAmount)
func (_DodoV2Pool *DodoV2PoolSession) SellQuote(to common.Address) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.SellQuote(&_DodoV2Pool.TransactOpts, to)
}

// SellQuote is a paid mutator transaction binding the contract method 0xdd93f59a.
//
// Solidity: function sellQuote(address to) returns(uint256 receiveBaseAmount)
func (_DodoV2Pool *DodoV2PoolTransactorSession) SellQuote(to common.Address) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.SellQuote(&_DodoV2Pool.TransactOpts, to)
}

// SellShares is a paid mutator transaction binding the contract method 0xb56ceaa6.
//
// Solidity: function sellShares(uint256 shareAmount, address to, uint256 baseMinAmount, uint256 quoteMinAmount, bytes data, uint256 deadline) returns(uint256 baseAmount, uint256 quoteAmount)
func (_DodoV2Pool *DodoV2PoolTransactor) SellShares(opts *bind.TransactOpts, shareAmount *big.Int, to common.Address, baseMinAmount *big.Int, quoteMinAmount *big.Int, data []byte, deadline *big.Int) (*types.Transaction, error) {
	return _DodoV2Pool.contract.Transact(opts, "sellShares", shareAmount, to, baseMinAmount, quoteMinAmount, data, deadline)
}

// SellShares is a paid mutator transaction binding the contract method 0xb56ceaa6.
//
// Solidity: function sellShares(uint256 shareAmount, address to, uint256 baseMinAmount, uint256 quoteMinAmount, bytes data, uint256 deadline) returns(uint256 baseAmount, uint256 quoteAmount)
func (_DodoV2Pool *DodoV2PoolSession) SellShares(shareAmount *big.Int, to common.Address, baseMinAmount *big.Int, quoteMinAmount *big.Int, data []byte, deadline *big.Int) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.SellShares(&_DodoV2Pool.TransactOpts, shareAmount, to, baseMinAmount, quoteMinAmount, data, deadline)
}

// SellShares is a paid mutator transaction binding the contract method 0xb56ceaa6.
//
// Solidity: function sellShares(uint256 shareAmount, address to, uint256 baseMinAmount, uint256 quoteMinAmount, bytes data, uint256 deadline) returns(uint256 baseAmount, uint256 quoteAmount)
func (_DodoV2Pool *DodoV2PoolTransactorSession) SellShares(shareAmount *big.Int, to common.Address, baseMinAmount *big.Int, quoteMinAmount *big.Int, data []byte, deadline *big.Int) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.SellShares(&_DodoV2Pool.TransactOpts, shareAmount, to, baseMinAmount, quoteMinAmount, data, deadline)
}

// Sync is a paid mutator transaction binding the contract method 0xfff6cae9.
//
// Solidity: function sync() returns()
func (_DodoV2Pool *DodoV2PoolTransactor) Sync(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV2Pool.contract.Transact(opts, "sync")
}

// Sync is a paid mutator transaction binding the contract method 0xfff6cae9.
//
// Solidity: function sync() returns()
func (_DodoV2Pool *DodoV2PoolSession) Sync() (*types.Transaction, error) {
	return _DodoV2Pool.Contract.Sync(&_DodoV2Pool.TransactOpts)
}

// Sync is a paid mutator transaction binding the contract method 0xfff6cae9.
//
// Solidity: function sync() returns()
func (_DodoV2Pool *DodoV2PoolTransactorSession) Sync() (*types.Transaction, error) {
	return _DodoV2Pool.Contract.Sync(&_DodoV2Pool.TransactOpts)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_DodoV2Pool *DodoV2PoolTransactor) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV2Pool.contract.Transact(opts, "transfer", to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_DodoV2Pool *DodoV2PoolSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.Transfer(&_DodoV2Pool.TransactOpts, to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_DodoV2Pool *DodoV2PoolTransactorSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.Transfer(&_DodoV2Pool.TransactOpts, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_DodoV2Pool *DodoV2PoolTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV2Pool.contract.Transact(opts, "transferFrom", from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_DodoV2Pool *DodoV2PoolSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.TransferFrom(&_DodoV2Pool.TransactOpts, from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_DodoV2Pool *DodoV2PoolTransactorSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DodoV2Pool.Contract.TransferFrom(&_DodoV2Pool.TransactOpts, from, to, amount)
}

// DodoV2PoolApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the DodoV2Pool contract.
type DodoV2PoolApprovalIterator struct {
	Event *DodoV2PoolApproval // Event containing the contract specifics and raw log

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
func (it *DodoV2PoolApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV2PoolApproval)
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
		it.Event = new(DodoV2PoolApproval)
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
func (it *DodoV2PoolApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV2PoolApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV2PoolApproval represents a Approval event raised by the DodoV2Pool contract.
type DodoV2PoolApproval struct {
	Owner   common.Address
	Spender common.Address
	Amount  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_DodoV2Pool *DodoV2PoolFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*DodoV2PoolApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _DodoV2Pool.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &DodoV2PoolApprovalIterator{contract: _DodoV2Pool.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_DodoV2Pool *DodoV2PoolFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *DodoV2PoolApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _DodoV2Pool.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV2PoolApproval)
				if err := _DodoV2Pool.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_DodoV2Pool *DodoV2PoolFilterer) ParseApproval(log types.Log) (*DodoV2PoolApproval, error) {
	event := new(DodoV2PoolApproval)
	if err := _DodoV2Pool.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV2PoolBurnIterator is returned from FilterBurn and is used to iterate over the raw logs and unpacked data for Burn events raised by the DodoV2Pool contract.
type DodoV2PoolBurnIterator struct {
	Event *DodoV2PoolBurn // Event containing the contract specifics and raw log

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
func (it *DodoV2PoolBurnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV2PoolBurn)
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
		it.Event = new(DodoV2PoolBurn)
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
func (it *DodoV2PoolBurnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV2PoolBurnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV2PoolBurn represents a Burn event raised by the DodoV2Pool contract.
type DodoV2PoolBurn struct {
	User  common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterBurn is a free log retrieval operation binding the contract event 0xcc16f5dbb4873280815c1ee09dbd06736cffcc184412cf7a71a0fdb75d397ca5.
//
// Solidity: event Burn(address indexed user, uint256 value)
func (_DodoV2Pool *DodoV2PoolFilterer) FilterBurn(opts *bind.FilterOpts, user []common.Address) (*DodoV2PoolBurnIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _DodoV2Pool.contract.FilterLogs(opts, "Burn", userRule)
	if err != nil {
		return nil, err
	}
	return &DodoV2PoolBurnIterator{contract: _DodoV2Pool.contract, event: "Burn", logs: logs, sub: sub}, nil
}

// WatchBurn is a free log subscription operation binding the contract event 0xcc16f5dbb4873280815c1ee09dbd06736cffcc184412cf7a71a0fdb75d397ca5.
//
// Solidity: event Burn(address indexed user, uint256 value)
func (_DodoV2Pool *DodoV2PoolFilterer) WatchBurn(opts *bind.WatchOpts, sink chan<- *DodoV2PoolBurn, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _DodoV2Pool.contract.WatchLogs(opts, "Burn", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV2PoolBurn)
				if err := _DodoV2Pool.contract.UnpackLog(event, "Burn", log); err != nil {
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

// ParseBurn is a log parse operation binding the contract event 0xcc16f5dbb4873280815c1ee09dbd06736cffcc184412cf7a71a0fdb75d397ca5.
//
// Solidity: event Burn(address indexed user, uint256 value)
func (_DodoV2Pool *DodoV2PoolFilterer) ParseBurn(log types.Log) (*DodoV2PoolBurn, error) {
	event := new(DodoV2PoolBurn)
	if err := _DodoV2Pool.contract.UnpackLog(event, "Burn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV2PoolBuySharesIterator is returned from FilterBuyShares and is used to iterate over the raw logs and unpacked data for BuyShares events raised by the DodoV2Pool contract.
type DodoV2PoolBuySharesIterator struct {
	Event *DodoV2PoolBuyShares // Event containing the contract specifics and raw log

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
func (it *DodoV2PoolBuySharesIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV2PoolBuyShares)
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
		it.Event = new(DodoV2PoolBuyShares)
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
func (it *DodoV2PoolBuySharesIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV2PoolBuySharesIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV2PoolBuyShares represents a BuyShares event raised by the DodoV2Pool contract.
type DodoV2PoolBuyShares struct {
	To             common.Address
	IncreaseShares *big.Int
	TotalShares    *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterBuyShares is a free log retrieval operation binding the contract event 0x1c172440bdebb59cd92a7f08f4227903a3305ab6f880cb25f93eddb66843a102.
//
// Solidity: event BuyShares(address to, uint256 increaseShares, uint256 totalShares)
func (_DodoV2Pool *DodoV2PoolFilterer) FilterBuyShares(opts *bind.FilterOpts) (*DodoV2PoolBuySharesIterator, error) {

	logs, sub, err := _DodoV2Pool.contract.FilterLogs(opts, "BuyShares")
	if err != nil {
		return nil, err
	}
	return &DodoV2PoolBuySharesIterator{contract: _DodoV2Pool.contract, event: "BuyShares", logs: logs, sub: sub}, nil
}

// WatchBuyShares is a free log subscription operation binding the contract event 0x1c172440bdebb59cd92a7f08f4227903a3305ab6f880cb25f93eddb66843a102.
//
// Solidity: event BuyShares(address to, uint256 increaseShares, uint256 totalShares)
func (_DodoV2Pool *DodoV2PoolFilterer) WatchBuyShares(opts *bind.WatchOpts, sink chan<- *DodoV2PoolBuyShares) (event.Subscription, error) {

	logs, sub, err := _DodoV2Pool.contract.WatchLogs(opts, "BuyShares")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV2PoolBuyShares)
				if err := _DodoV2Pool.contract.UnpackLog(event, "BuyShares", log); err != nil {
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
func (_DodoV2Pool *DodoV2PoolFilterer) ParseBuyShares(log types.Log) (*DodoV2PoolBuyShares, error) {
	event := new(DodoV2PoolBuyShares)
	if err := _DodoV2Pool.contract.UnpackLog(event, "BuyShares", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV2PoolDODOFlashLoanIterator is returned from FilterDODOFlashLoan and is used to iterate over the raw logs and unpacked data for DODOFlashLoan events raised by the DodoV2Pool contract.
type DodoV2PoolDODOFlashLoanIterator struct {
	Event *DodoV2PoolDODOFlashLoan // Event containing the contract specifics and raw log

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
func (it *DodoV2PoolDODOFlashLoanIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV2PoolDODOFlashLoan)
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
		it.Event = new(DodoV2PoolDODOFlashLoan)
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
func (it *DodoV2PoolDODOFlashLoanIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV2PoolDODOFlashLoanIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV2PoolDODOFlashLoan represents a DODOFlashLoan event raised by the DodoV2Pool contract.
type DodoV2PoolDODOFlashLoan struct {
	Borrower    common.Address
	AssetTo     common.Address
	BaseAmount  *big.Int
	QuoteAmount *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterDODOFlashLoan is a free log retrieval operation binding the contract event 0x0b82e93068db15abd9fbb2682c65462ea8a0a10582dce93a5664818e296f54eb.
//
// Solidity: event DODOFlashLoan(address borrower, address assetTo, uint256 baseAmount, uint256 quoteAmount)
func (_DodoV2Pool *DodoV2PoolFilterer) FilterDODOFlashLoan(opts *bind.FilterOpts) (*DodoV2PoolDODOFlashLoanIterator, error) {

	logs, sub, err := _DodoV2Pool.contract.FilterLogs(opts, "DODOFlashLoan")
	if err != nil {
		return nil, err
	}
	return &DodoV2PoolDODOFlashLoanIterator{contract: _DodoV2Pool.contract, event: "DODOFlashLoan", logs: logs, sub: sub}, nil
}

// WatchDODOFlashLoan is a free log subscription operation binding the contract event 0x0b82e93068db15abd9fbb2682c65462ea8a0a10582dce93a5664818e296f54eb.
//
// Solidity: event DODOFlashLoan(address borrower, address assetTo, uint256 baseAmount, uint256 quoteAmount)
func (_DodoV2Pool *DodoV2PoolFilterer) WatchDODOFlashLoan(opts *bind.WatchOpts, sink chan<- *DodoV2PoolDODOFlashLoan) (event.Subscription, error) {

	logs, sub, err := _DodoV2Pool.contract.WatchLogs(opts, "DODOFlashLoan")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV2PoolDODOFlashLoan)
				if err := _DodoV2Pool.contract.UnpackLog(event, "DODOFlashLoan", log); err != nil {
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

// ParseDODOFlashLoan is a log parse operation binding the contract event 0x0b82e93068db15abd9fbb2682c65462ea8a0a10582dce93a5664818e296f54eb.
//
// Solidity: event DODOFlashLoan(address borrower, address assetTo, uint256 baseAmount, uint256 quoteAmount)
func (_DodoV2Pool *DodoV2PoolFilterer) ParseDODOFlashLoan(log types.Log) (*DodoV2PoolDODOFlashLoan, error) {
	event := new(DodoV2PoolDODOFlashLoan)
	if err := _DodoV2Pool.contract.UnpackLog(event, "DODOFlashLoan", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV2PoolDODOSwapIterator is returned from FilterDODOSwap and is used to iterate over the raw logs and unpacked data for DODOSwap events raised by the DodoV2Pool contract.
type DodoV2PoolDODOSwapIterator struct {
	Event *DodoV2PoolDODOSwap // Event containing the contract specifics and raw log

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
func (it *DodoV2PoolDODOSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV2PoolDODOSwap)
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
		it.Event = new(DodoV2PoolDODOSwap)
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
func (it *DodoV2PoolDODOSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV2PoolDODOSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV2PoolDODOSwap represents a DODOSwap event raised by the DodoV2Pool contract.
type DodoV2PoolDODOSwap struct {
	FromToken  common.Address
	ToToken    common.Address
	FromAmount *big.Int
	ToAmount   *big.Int
	Trader     common.Address
	Receiver   common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterDODOSwap is a free log retrieval operation binding the contract event 0xc2c0245e056d5fb095f04cd6373bc770802ebd1e6c918eb78fdef843cdb37b0f.
//
// Solidity: event DODOSwap(address fromToken, address toToken, uint256 fromAmount, uint256 toAmount, address trader, address receiver)
func (_DodoV2Pool *DodoV2PoolFilterer) FilterDODOSwap(opts *bind.FilterOpts) (*DodoV2PoolDODOSwapIterator, error) {

	logs, sub, err := _DodoV2Pool.contract.FilterLogs(opts, "DODOSwap")
	if err != nil {
		return nil, err
	}
	return &DodoV2PoolDODOSwapIterator{contract: _DodoV2Pool.contract, event: "DODOSwap", logs: logs, sub: sub}, nil
}

// WatchDODOSwap is a free log subscription operation binding the contract event 0xc2c0245e056d5fb095f04cd6373bc770802ebd1e6c918eb78fdef843cdb37b0f.
//
// Solidity: event DODOSwap(address fromToken, address toToken, uint256 fromAmount, uint256 toAmount, address trader, address receiver)
func (_DodoV2Pool *DodoV2PoolFilterer) WatchDODOSwap(opts *bind.WatchOpts, sink chan<- *DodoV2PoolDODOSwap) (event.Subscription, error) {

	logs, sub, err := _DodoV2Pool.contract.WatchLogs(opts, "DODOSwap")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV2PoolDODOSwap)
				if err := _DodoV2Pool.contract.UnpackLog(event, "DODOSwap", log); err != nil {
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

// ParseDODOSwap is a log parse operation binding the contract event 0xc2c0245e056d5fb095f04cd6373bc770802ebd1e6c918eb78fdef843cdb37b0f.
//
// Solidity: event DODOSwap(address fromToken, address toToken, uint256 fromAmount, uint256 toAmount, address trader, address receiver)
func (_DodoV2Pool *DodoV2PoolFilterer) ParseDODOSwap(log types.Log) (*DodoV2PoolDODOSwap, error) {
	event := new(DodoV2PoolDODOSwap)
	if err := _DodoV2Pool.contract.UnpackLog(event, "DODOSwap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV2PoolLpFeeRateChangeIterator is returned from FilterLpFeeRateChange and is used to iterate over the raw logs and unpacked data for LpFeeRateChange events raised by the DodoV2Pool contract.
type DodoV2PoolLpFeeRateChangeIterator struct {
	Event *DodoV2PoolLpFeeRateChange // Event containing the contract specifics and raw log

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
func (it *DodoV2PoolLpFeeRateChangeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV2PoolLpFeeRateChange)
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
		it.Event = new(DodoV2PoolLpFeeRateChange)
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
func (it *DodoV2PoolLpFeeRateChangeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV2PoolLpFeeRateChangeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV2PoolLpFeeRateChange represents a LpFeeRateChange event raised by the DodoV2Pool contract.
type DodoV2PoolLpFeeRateChange struct {
	NewLpFeeRate *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterLpFeeRateChange is a free log retrieval operation binding the contract event 0x9950d5a2f2c7264863d40100bf993f0cdbc4711806caba6284d07e80fd500879.
//
// Solidity: event LpFeeRateChange(uint256 newLpFeeRate)
func (_DodoV2Pool *DodoV2PoolFilterer) FilterLpFeeRateChange(opts *bind.FilterOpts) (*DodoV2PoolLpFeeRateChangeIterator, error) {

	logs, sub, err := _DodoV2Pool.contract.FilterLogs(opts, "LpFeeRateChange")
	if err != nil {
		return nil, err
	}
	return &DodoV2PoolLpFeeRateChangeIterator{contract: _DodoV2Pool.contract, event: "LpFeeRateChange", logs: logs, sub: sub}, nil
}

// WatchLpFeeRateChange is a free log subscription operation binding the contract event 0x9950d5a2f2c7264863d40100bf993f0cdbc4711806caba6284d07e80fd500879.
//
// Solidity: event LpFeeRateChange(uint256 newLpFeeRate)
func (_DodoV2Pool *DodoV2PoolFilterer) WatchLpFeeRateChange(opts *bind.WatchOpts, sink chan<- *DodoV2PoolLpFeeRateChange) (event.Subscription, error) {

	logs, sub, err := _DodoV2Pool.contract.WatchLogs(opts, "LpFeeRateChange")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV2PoolLpFeeRateChange)
				if err := _DodoV2Pool.contract.UnpackLog(event, "LpFeeRateChange", log); err != nil {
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

// ParseLpFeeRateChange is a log parse operation binding the contract event 0x9950d5a2f2c7264863d40100bf993f0cdbc4711806caba6284d07e80fd500879.
//
// Solidity: event LpFeeRateChange(uint256 newLpFeeRate)
func (_DodoV2Pool *DodoV2PoolFilterer) ParseLpFeeRateChange(log types.Log) (*DodoV2PoolLpFeeRateChange, error) {
	event := new(DodoV2PoolLpFeeRateChange)
	if err := _DodoV2Pool.contract.UnpackLog(event, "LpFeeRateChange", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV2PoolMintIterator is returned from FilterMint and is used to iterate over the raw logs and unpacked data for Mint events raised by the DodoV2Pool contract.
type DodoV2PoolMintIterator struct {
	Event *DodoV2PoolMint // Event containing the contract specifics and raw log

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
func (it *DodoV2PoolMintIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV2PoolMint)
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
		it.Event = new(DodoV2PoolMint)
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
func (it *DodoV2PoolMintIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV2PoolMintIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV2PoolMint represents a Mint event raised by the DodoV2Pool contract.
type DodoV2PoolMint struct {
	User  common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterMint is a free log retrieval operation binding the contract event 0x0f6798a560793a54c3bcfe86a93cde1e73087d944c0ea20544137d4121396885.
//
// Solidity: event Mint(address indexed user, uint256 value)
func (_DodoV2Pool *DodoV2PoolFilterer) FilterMint(opts *bind.FilterOpts, user []common.Address) (*DodoV2PoolMintIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _DodoV2Pool.contract.FilterLogs(opts, "Mint", userRule)
	if err != nil {
		return nil, err
	}
	return &DodoV2PoolMintIterator{contract: _DodoV2Pool.contract, event: "Mint", logs: logs, sub: sub}, nil
}

// WatchMint is a free log subscription operation binding the contract event 0x0f6798a560793a54c3bcfe86a93cde1e73087d944c0ea20544137d4121396885.
//
// Solidity: event Mint(address indexed user, uint256 value)
func (_DodoV2Pool *DodoV2PoolFilterer) WatchMint(opts *bind.WatchOpts, sink chan<- *DodoV2PoolMint, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _DodoV2Pool.contract.WatchLogs(opts, "Mint", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV2PoolMint)
				if err := _DodoV2Pool.contract.UnpackLog(event, "Mint", log); err != nil {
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

// ParseMint is a log parse operation binding the contract event 0x0f6798a560793a54c3bcfe86a93cde1e73087d944c0ea20544137d4121396885.
//
// Solidity: event Mint(address indexed user, uint256 value)
func (_DodoV2Pool *DodoV2PoolFilterer) ParseMint(log types.Log) (*DodoV2PoolMint, error) {
	event := new(DodoV2PoolMint)
	if err := _DodoV2Pool.contract.UnpackLog(event, "Mint", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV2PoolRChangeIterator is returned from FilterRChange and is used to iterate over the raw logs and unpacked data for RChange events raised by the DodoV2Pool contract.
type DodoV2PoolRChangeIterator struct {
	Event *DodoV2PoolRChange // Event containing the contract specifics and raw log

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
func (it *DodoV2PoolRChangeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV2PoolRChange)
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
		it.Event = new(DodoV2PoolRChange)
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
func (it *DodoV2PoolRChangeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV2PoolRChangeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV2PoolRChange represents a RChange event raised by the DodoV2Pool contract.
type DodoV2PoolRChange struct {
	NewRState uint8
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterRChange is a free log retrieval operation binding the contract event 0xdf176ad18be4f9f32efaa32f06e9d1175476504739a745f1399a6d3fa4b75917.
//
// Solidity: event RChange(uint8 newRState)
func (_DodoV2Pool *DodoV2PoolFilterer) FilterRChange(opts *bind.FilterOpts) (*DodoV2PoolRChangeIterator, error) {

	logs, sub, err := _DodoV2Pool.contract.FilterLogs(opts, "RChange")
	if err != nil {
		return nil, err
	}
	return &DodoV2PoolRChangeIterator{contract: _DodoV2Pool.contract, event: "RChange", logs: logs, sub: sub}, nil
}

// WatchRChange is a free log subscription operation binding the contract event 0xdf176ad18be4f9f32efaa32f06e9d1175476504739a745f1399a6d3fa4b75917.
//
// Solidity: event RChange(uint8 newRState)
func (_DodoV2Pool *DodoV2PoolFilterer) WatchRChange(opts *bind.WatchOpts, sink chan<- *DodoV2PoolRChange) (event.Subscription, error) {

	logs, sub, err := _DodoV2Pool.contract.WatchLogs(opts, "RChange")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV2PoolRChange)
				if err := _DodoV2Pool.contract.UnpackLog(event, "RChange", log); err != nil {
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
func (_DodoV2Pool *DodoV2PoolFilterer) ParseRChange(log types.Log) (*DodoV2PoolRChange, error) {
	event := new(DodoV2PoolRChange)
	if err := _DodoV2Pool.contract.UnpackLog(event, "RChange", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV2PoolSellSharesIterator is returned from FilterSellShares and is used to iterate over the raw logs and unpacked data for SellShares events raised by the DodoV2Pool contract.
type DodoV2PoolSellSharesIterator struct {
	Event *DodoV2PoolSellShares // Event containing the contract specifics and raw log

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
func (it *DodoV2PoolSellSharesIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV2PoolSellShares)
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
		it.Event = new(DodoV2PoolSellShares)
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
func (it *DodoV2PoolSellSharesIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV2PoolSellSharesIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV2PoolSellShares represents a SellShares event raised by the DodoV2Pool contract.
type DodoV2PoolSellShares struct {
	Payer          common.Address
	To             common.Address
	DecreaseShares *big.Int
	TotalShares    *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterSellShares is a free log retrieval operation binding the contract event 0x55caccde83781f39bfc1296eff45655b6496729443a7d48958b18b3b685600a5.
//
// Solidity: event SellShares(address payer, address to, uint256 decreaseShares, uint256 totalShares)
func (_DodoV2Pool *DodoV2PoolFilterer) FilterSellShares(opts *bind.FilterOpts) (*DodoV2PoolSellSharesIterator, error) {

	logs, sub, err := _DodoV2Pool.contract.FilterLogs(opts, "SellShares")
	if err != nil {
		return nil, err
	}
	return &DodoV2PoolSellSharesIterator{contract: _DodoV2Pool.contract, event: "SellShares", logs: logs, sub: sub}, nil
}

// WatchSellShares is a free log subscription operation binding the contract event 0x55caccde83781f39bfc1296eff45655b6496729443a7d48958b18b3b685600a5.
//
// Solidity: event SellShares(address payer, address to, uint256 decreaseShares, uint256 totalShares)
func (_DodoV2Pool *DodoV2PoolFilterer) WatchSellShares(opts *bind.WatchOpts, sink chan<- *DodoV2PoolSellShares) (event.Subscription, error) {

	logs, sub, err := _DodoV2Pool.contract.WatchLogs(opts, "SellShares")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV2PoolSellShares)
				if err := _DodoV2Pool.contract.UnpackLog(event, "SellShares", log); err != nil {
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
func (_DodoV2Pool *DodoV2PoolFilterer) ParseSellShares(log types.Log) (*DodoV2PoolSellShares, error) {
	event := new(DodoV2PoolSellShares)
	if err := _DodoV2Pool.contract.UnpackLog(event, "SellShares", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV2PoolTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the DodoV2Pool contract.
type DodoV2PoolTransferIterator struct {
	Event *DodoV2PoolTransfer // Event containing the contract specifics and raw log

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
func (it *DodoV2PoolTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV2PoolTransfer)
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
		it.Event = new(DodoV2PoolTransfer)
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
func (it *DodoV2PoolTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV2PoolTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV2PoolTransfer represents a Transfer event raised by the DodoV2Pool contract.
type DodoV2PoolTransfer struct {
	From   common.Address
	To     common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_DodoV2Pool *DodoV2PoolFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*DodoV2PoolTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _DodoV2Pool.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &DodoV2PoolTransferIterator{contract: _DodoV2Pool.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_DodoV2Pool *DodoV2PoolFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *DodoV2PoolTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _DodoV2Pool.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV2PoolTransfer)
				if err := _DodoV2Pool.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_DodoV2Pool *DodoV2PoolFilterer) ParseTransfer(log types.Log) (*DodoV2PoolTransfer, error) {
	event := new(DodoV2PoolTransfer)
	if err := _DodoV2Pool.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
