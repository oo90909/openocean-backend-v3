// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package uniswap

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

// SmarPoolMetaData contains all meta data concerning the SmarPool contract.
var SmarPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"InvalidShortString\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"str\",\"type\":\"string\"}],\"name\":\"StringTooLong\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"}],\"name\":\"Burn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"EIP712DomainChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"feesLP\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"feesPool\",\"type\":\"uint256\"}],\"name\":\"FeesChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"}],\"name\":\"Mint\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"amount0\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"amount1\",\"type\":\"int256\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reserve0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reserve1\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fictiveReserve0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fictiveReserve1\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"priceAverage0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"priceAverage1\",\"type\":\"uint256\"}],\"name\":\"Sync\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"}],\"name\":\"burn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount0_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount1_\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"subtractedValue\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"eip712Domain\",\"outputs\":[{\"internalType\":\"bytes1\",\"name\":\"fields\",\"type\":\"bytes1\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"version\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"verifyingContract\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"extensions\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"factory\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFeeToAmounts\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"fees0_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fees1_\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFictiveReserves\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"fictiveReserve0_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fictiveReserve1_\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPairFees\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"feesLP_\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"feesPool_\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPriceAverage\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"priceAverage0_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"priceAverage1_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"priceAverageLastTimestamp_\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getReserves\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"reserve0_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"reserve1_\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_fictiveReserveIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_fictiveReserveOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_priceAverageLastTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_priceAverageIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_priceAverageOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_currentTimestamp\",\"type\":\"uint256\"}],\"name\":\"getUpdatedPriceAverage\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"priceAverageIn_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"priceAverageOut_\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_token1\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"_feesLP\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"_feesPool\",\"type\":\"uint128\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_amount1\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_payer\",\"type\":\"address\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"liquidity_\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint128\",\"name\":\"_feesLP\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"_feesPool\",\"type\":\"uint128\"}],\"name\":\"setFees\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"}],\"name\":\"skim\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_zeroForOne\",\"type\":\"bool\"},{\"internalType\":\"int256\",\"name\":\"_amountSpecified\",\"type\":\"int256\"},{\"internalType\":\"bytes\",\"name\":\"_data\",\"type\":\"bytes\"}],\"name\":\"swap\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"amount0_\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"amount1_\",\"type\":\"int256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token0\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token1\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// SmarPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use SmarPoolMetaData.ABI instead.
var SmarPoolABI = SmarPoolMetaData.ABI

// SmarPool is an auto generated Go binding around an Ethereum contract.
type SmarPool struct {
	SmarPoolCaller     // Read-only binding to the contract
	SmarPoolTransactor // Write-only binding to the contract
	SmarPoolFilterer   // Log filterer for contract events
}

// SmarPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type SmarPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SmarPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type SmarPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SmarPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SmarPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SmarPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SmarPoolSession struct {
	Contract     *SmarPool         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// SmarPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SmarPoolCallerSession struct {
	Contract *SmarPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// SmarPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SmarPoolTransactorSession struct {
	Contract     *SmarPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// SmarPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type SmarPoolRaw struct {
	Contract *SmarPool // Generic contract binding to access the raw methods on
}

// SmarPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SmarPoolCallerRaw struct {
	Contract *SmarPoolCaller // Generic read-only contract binding to access the raw methods on
}

// SmarPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SmarPoolTransactorRaw struct {
	Contract *SmarPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewSmarPool creates a new instance of SmarPool, bound to a specific deployed contract.
func NewSmarPool(address common.Address, backend bind.ContractBackend) (*SmarPool, error) {
	contract, err := bindSmarPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SmarPool{SmarPoolCaller: SmarPoolCaller{contract: contract}, SmarPoolTransactor: SmarPoolTransactor{contract: contract}, SmarPoolFilterer: SmarPoolFilterer{contract: contract}}, nil
}

// NewSmarPoolCaller creates a new read-only instance of SmarPool, bound to a specific deployed contract.
func NewSmarPoolCaller(address common.Address, caller bind.ContractCaller) (*SmarPoolCaller, error) {
	contract, err := bindSmarPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SmarPoolCaller{contract: contract}, nil
}

// NewSmarPoolTransactor creates a new write-only instance of SmarPool, bound to a specific deployed contract.
func NewSmarPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*SmarPoolTransactor, error) {
	contract, err := bindSmarPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SmarPoolTransactor{contract: contract}, nil
}

// NewSmarPoolFilterer creates a new log filterer instance of SmarPool, bound to a specific deployed contract.
func NewSmarPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*SmarPoolFilterer, error) {
	contract, err := bindSmarPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SmarPoolFilterer{contract: contract}, nil
}

// bindSmarPool binds a generic wrapper to an already deployed contract.
func bindSmarPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SmarPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SmarPool *SmarPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SmarPool.Contract.SmarPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SmarPool *SmarPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SmarPool.Contract.SmarPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SmarPool *SmarPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SmarPool.Contract.SmarPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SmarPool *SmarPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SmarPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SmarPool *SmarPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SmarPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SmarPool *SmarPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SmarPool.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_SmarPool *SmarPoolCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _SmarPool.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_SmarPool *SmarPoolSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _SmarPool.Contract.DOMAINSEPARATOR(&_SmarPool.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_SmarPool *SmarPoolCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _SmarPool.Contract.DOMAINSEPARATOR(&_SmarPool.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_SmarPool *SmarPoolCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SmarPool.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_SmarPool *SmarPoolSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _SmarPool.Contract.Allowance(&_SmarPool.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_SmarPool *SmarPoolCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _SmarPool.Contract.Allowance(&_SmarPool.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_SmarPool *SmarPoolCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SmarPool.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_SmarPool *SmarPoolSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _SmarPool.Contract.BalanceOf(&_SmarPool.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_SmarPool *SmarPoolCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _SmarPool.Contract.BalanceOf(&_SmarPool.CallOpts, account)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_SmarPool *SmarPoolCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _SmarPool.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_SmarPool *SmarPoolSession) Decimals() (uint8, error) {
	return _SmarPool.Contract.Decimals(&_SmarPool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_SmarPool *SmarPoolCallerSession) Decimals() (uint8, error) {
	return _SmarPool.Contract.Decimals(&_SmarPool.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_SmarPool *SmarPoolCaller) Eip712Domain(opts *bind.CallOpts) (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	var out []interface{}
	err := _SmarPool.contract.Call(opts, &out, "eip712Domain")

	outstruct := new(struct {
		Fields            [1]byte
		Name              string
		Version           string
		ChainId           *big.Int
		VerifyingContract common.Address
		Salt              [32]byte
		Extensions        []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Fields = *abi.ConvertType(out[0], new([1]byte)).(*[1]byte)
	outstruct.Name = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.Version = *abi.ConvertType(out[2], new(string)).(*string)
	outstruct.ChainId = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.VerifyingContract = *abi.ConvertType(out[4], new(common.Address)).(*common.Address)
	outstruct.Salt = *abi.ConvertType(out[5], new([32]byte)).(*[32]byte)
	outstruct.Extensions = *abi.ConvertType(out[6], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_SmarPool *SmarPoolSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _SmarPool.Contract.Eip712Domain(&_SmarPool.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_SmarPool *SmarPoolCallerSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _SmarPool.Contract.Eip712Domain(&_SmarPool.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_SmarPool *SmarPoolCaller) Factory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SmarPool.contract.Call(opts, &out, "factory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_SmarPool *SmarPoolSession) Factory() (common.Address, error) {
	return _SmarPool.Contract.Factory(&_SmarPool.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_SmarPool *SmarPoolCallerSession) Factory() (common.Address, error) {
	return _SmarPool.Contract.Factory(&_SmarPool.CallOpts)
}

// GetFeeToAmounts is a free data retrieval call binding the contract method 0xa6706e14.
//
// Solidity: function getFeeToAmounts() view returns(uint256 fees0_, uint256 fees1_)
func (_SmarPool *SmarPoolCaller) GetFeeToAmounts(opts *bind.CallOpts) (struct {
	Fees0 *big.Int
	Fees1 *big.Int
}, error) {
	var out []interface{}
	err := _SmarPool.contract.Call(opts, &out, "getFeeToAmounts")

	outstruct := new(struct {
		Fees0 *big.Int
		Fees1 *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Fees0 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Fees1 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetFeeToAmounts is a free data retrieval call binding the contract method 0xa6706e14.
//
// Solidity: function getFeeToAmounts() view returns(uint256 fees0_, uint256 fees1_)
func (_SmarPool *SmarPoolSession) GetFeeToAmounts() (struct {
	Fees0 *big.Int
	Fees1 *big.Int
}, error) {
	return _SmarPool.Contract.GetFeeToAmounts(&_SmarPool.CallOpts)
}

// GetFeeToAmounts is a free data retrieval call binding the contract method 0xa6706e14.
//
// Solidity: function getFeeToAmounts() view returns(uint256 fees0_, uint256 fees1_)
func (_SmarPool *SmarPoolCallerSession) GetFeeToAmounts() (struct {
	Fees0 *big.Int
	Fees1 *big.Int
}, error) {
	return _SmarPool.Contract.GetFeeToAmounts(&_SmarPool.CallOpts)
}

// GetFictiveReserves is a free data retrieval call binding the contract method 0x9a20767b.
//
// Solidity: function getFictiveReserves() view returns(uint256 fictiveReserve0_, uint256 fictiveReserve1_)
func (_SmarPool *SmarPoolCaller) GetFictiveReserves(opts *bind.CallOpts) (struct {
	FictiveReserve0 *big.Int
	FictiveReserve1 *big.Int
}, error) {
	var out []interface{}
	err := _SmarPool.contract.Call(opts, &out, "getFictiveReserves")

	outstruct := new(struct {
		FictiveReserve0 *big.Int
		FictiveReserve1 *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.FictiveReserve0 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.FictiveReserve1 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetFictiveReserves is a free data retrieval call binding the contract method 0x9a20767b.
//
// Solidity: function getFictiveReserves() view returns(uint256 fictiveReserve0_, uint256 fictiveReserve1_)
func (_SmarPool *SmarPoolSession) GetFictiveReserves() (struct {
	FictiveReserve0 *big.Int
	FictiveReserve1 *big.Int
}, error) {
	return _SmarPool.Contract.GetFictiveReserves(&_SmarPool.CallOpts)
}

// GetFictiveReserves is a free data retrieval call binding the contract method 0x9a20767b.
//
// Solidity: function getFictiveReserves() view returns(uint256 fictiveReserve0_, uint256 fictiveReserve1_)
func (_SmarPool *SmarPoolCallerSession) GetFictiveReserves() (struct {
	FictiveReserve0 *big.Int
	FictiveReserve1 *big.Int
}, error) {
	return _SmarPool.Contract.GetFictiveReserves(&_SmarPool.CallOpts)
}

// GetPairFees is a free data retrieval call binding the contract method 0x003b15fd.
//
// Solidity: function getPairFees() view returns(uint128 feesLP_, uint128 feesPool_)
func (_SmarPool *SmarPoolCaller) GetPairFees(opts *bind.CallOpts) (struct {
	FeesLP   *big.Int
	FeesPool *big.Int
}, error) {
	var out []interface{}
	err := _SmarPool.contract.Call(opts, &out, "getPairFees")

	outstruct := new(struct {
		FeesLP   *big.Int
		FeesPool *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.FeesLP = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.FeesPool = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetPairFees is a free data retrieval call binding the contract method 0x003b15fd.
//
// Solidity: function getPairFees() view returns(uint128 feesLP_, uint128 feesPool_)
func (_SmarPool *SmarPoolSession) GetPairFees() (struct {
	FeesLP   *big.Int
	FeesPool *big.Int
}, error) {
	return _SmarPool.Contract.GetPairFees(&_SmarPool.CallOpts)
}

// GetPairFees is a free data retrieval call binding the contract method 0x003b15fd.
//
// Solidity: function getPairFees() view returns(uint128 feesLP_, uint128 feesPool_)
func (_SmarPool *SmarPoolCallerSession) GetPairFees() (struct {
	FeesLP   *big.Int
	FeesPool *big.Int
}, error) {
	return _SmarPool.Contract.GetPairFees(&_SmarPool.CallOpts)
}

// GetPriceAverage is a free data retrieval call binding the contract method 0xee2046c7.
//
// Solidity: function getPriceAverage() view returns(uint256 priceAverage0_, uint256 priceAverage1_, uint256 priceAverageLastTimestamp_)
func (_SmarPool *SmarPoolCaller) GetPriceAverage(opts *bind.CallOpts) (struct {
	PriceAverage0             *big.Int
	PriceAverage1             *big.Int
	PriceAverageLastTimestamp *big.Int
}, error) {
	var out []interface{}
	err := _SmarPool.contract.Call(opts, &out, "getPriceAverage")

	outstruct := new(struct {
		PriceAverage0             *big.Int
		PriceAverage1             *big.Int
		PriceAverageLastTimestamp *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.PriceAverage0 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.PriceAverage1 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.PriceAverageLastTimestamp = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetPriceAverage is a free data retrieval call binding the contract method 0xee2046c7.
//
// Solidity: function getPriceAverage() view returns(uint256 priceAverage0_, uint256 priceAverage1_, uint256 priceAverageLastTimestamp_)
func (_SmarPool *SmarPoolSession) GetPriceAverage() (struct {
	PriceAverage0             *big.Int
	PriceAverage1             *big.Int
	PriceAverageLastTimestamp *big.Int
}, error) {
	return _SmarPool.Contract.GetPriceAverage(&_SmarPool.CallOpts)
}

// GetPriceAverage is a free data retrieval call binding the contract method 0xee2046c7.
//
// Solidity: function getPriceAverage() view returns(uint256 priceAverage0_, uint256 priceAverage1_, uint256 priceAverageLastTimestamp_)
func (_SmarPool *SmarPoolCallerSession) GetPriceAverage() (struct {
	PriceAverage0             *big.Int
	PriceAverage1             *big.Int
	PriceAverageLastTimestamp *big.Int
}, error) {
	return _SmarPool.Contract.GetPriceAverage(&_SmarPool.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256 reserve0_, uint256 reserve1_)
func (_SmarPool *SmarPoolCaller) GetReserves(opts *bind.CallOpts) (struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
}, error) {
	var out []interface{}
	err := _SmarPool.contract.Call(opts, &out, "getReserves")

	outstruct := new(struct {
		Reserve0 *big.Int
		Reserve1 *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Reserve0 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Reserve1 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256 reserve0_, uint256 reserve1_)
func (_SmarPool *SmarPoolSession) GetReserves() (struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
}, error) {
	return _SmarPool.Contract.GetReserves(&_SmarPool.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256 reserve0_, uint256 reserve1_)
func (_SmarPool *SmarPoolCallerSession) GetReserves() (struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
}, error) {
	return _SmarPool.Contract.GetReserves(&_SmarPool.CallOpts)
}

// GetUpdatedPriceAverage is a free data retrieval call binding the contract method 0xfb753b69.
//
// Solidity: function getUpdatedPriceAverage(uint256 _fictiveReserveIn, uint256 _fictiveReserveOut, uint256 _priceAverageLastTimestamp, uint256 _priceAverageIn, uint256 _priceAverageOut, uint256 _currentTimestamp) pure returns(uint256 priceAverageIn_, uint256 priceAverageOut_)
func (_SmarPool *SmarPoolCaller) GetUpdatedPriceAverage(opts *bind.CallOpts, _fictiveReserveIn *big.Int, _fictiveReserveOut *big.Int, _priceAverageLastTimestamp *big.Int, _priceAverageIn *big.Int, _priceAverageOut *big.Int, _currentTimestamp *big.Int) (struct {
	PriceAverageIn  *big.Int
	PriceAverageOut *big.Int
}, error) {
	var out []interface{}
	err := _SmarPool.contract.Call(opts, &out, "getUpdatedPriceAverage", _fictiveReserveIn, _fictiveReserveOut, _priceAverageLastTimestamp, _priceAverageIn, _priceAverageOut, _currentTimestamp)

	outstruct := new(struct {
		PriceAverageIn  *big.Int
		PriceAverageOut *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.PriceAverageIn = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.PriceAverageOut = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetUpdatedPriceAverage is a free data retrieval call binding the contract method 0xfb753b69.
//
// Solidity: function getUpdatedPriceAverage(uint256 _fictiveReserveIn, uint256 _fictiveReserveOut, uint256 _priceAverageLastTimestamp, uint256 _priceAverageIn, uint256 _priceAverageOut, uint256 _currentTimestamp) pure returns(uint256 priceAverageIn_, uint256 priceAverageOut_)
func (_SmarPool *SmarPoolSession) GetUpdatedPriceAverage(_fictiveReserveIn *big.Int, _fictiveReserveOut *big.Int, _priceAverageLastTimestamp *big.Int, _priceAverageIn *big.Int, _priceAverageOut *big.Int, _currentTimestamp *big.Int) (struct {
	PriceAverageIn  *big.Int
	PriceAverageOut *big.Int
}, error) {
	return _SmarPool.Contract.GetUpdatedPriceAverage(&_SmarPool.CallOpts, _fictiveReserveIn, _fictiveReserveOut, _priceAverageLastTimestamp, _priceAverageIn, _priceAverageOut, _currentTimestamp)
}

// GetUpdatedPriceAverage is a free data retrieval call binding the contract method 0xfb753b69.
//
// Solidity: function getUpdatedPriceAverage(uint256 _fictiveReserveIn, uint256 _fictiveReserveOut, uint256 _priceAverageLastTimestamp, uint256 _priceAverageIn, uint256 _priceAverageOut, uint256 _currentTimestamp) pure returns(uint256 priceAverageIn_, uint256 priceAverageOut_)
func (_SmarPool *SmarPoolCallerSession) GetUpdatedPriceAverage(_fictiveReserveIn *big.Int, _fictiveReserveOut *big.Int, _priceAverageLastTimestamp *big.Int, _priceAverageIn *big.Int, _priceAverageOut *big.Int, _currentTimestamp *big.Int) (struct {
	PriceAverageIn  *big.Int
	PriceAverageOut *big.Int
}, error) {
	return _SmarPool.Contract.GetUpdatedPriceAverage(&_SmarPool.CallOpts, _fictiveReserveIn, _fictiveReserveOut, _priceAverageLastTimestamp, _priceAverageIn, _priceAverageOut, _currentTimestamp)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_SmarPool *SmarPoolCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _SmarPool.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_SmarPool *SmarPoolSession) Name() (string, error) {
	return _SmarPool.Contract.Name(&_SmarPool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_SmarPool *SmarPoolCallerSession) Name() (string, error) {
	return _SmarPool.Contract.Name(&_SmarPool.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_SmarPool *SmarPoolCaller) Nonces(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SmarPool.contract.Call(opts, &out, "nonces", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_SmarPool *SmarPoolSession) Nonces(owner common.Address) (*big.Int, error) {
	return _SmarPool.Contract.Nonces(&_SmarPool.CallOpts, owner)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_SmarPool *SmarPoolCallerSession) Nonces(owner common.Address) (*big.Int, error) {
	return _SmarPool.Contract.Nonces(&_SmarPool.CallOpts, owner)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_SmarPool *SmarPoolCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _SmarPool.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_SmarPool *SmarPoolSession) Symbol() (string, error) {
	return _SmarPool.Contract.Symbol(&_SmarPool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_SmarPool *SmarPoolCallerSession) Symbol() (string, error) {
	return _SmarPool.Contract.Symbol(&_SmarPool.CallOpts)
}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_SmarPool *SmarPoolCaller) Token0(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SmarPool.contract.Call(opts, &out, "token0")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_SmarPool *SmarPoolSession) Token0() (common.Address, error) {
	return _SmarPool.Contract.Token0(&_SmarPool.CallOpts)
}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_SmarPool *SmarPoolCallerSession) Token0() (common.Address, error) {
	return _SmarPool.Contract.Token0(&_SmarPool.CallOpts)
}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_SmarPool *SmarPoolCaller) Token1(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SmarPool.contract.Call(opts, &out, "token1")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_SmarPool *SmarPoolSession) Token1() (common.Address, error) {
	return _SmarPool.Contract.Token1(&_SmarPool.CallOpts)
}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_SmarPool *SmarPoolCallerSession) Token1() (common.Address, error) {
	return _SmarPool.Contract.Token1(&_SmarPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_SmarPool *SmarPoolCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SmarPool.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_SmarPool *SmarPoolSession) TotalSupply() (*big.Int, error) {
	return _SmarPool.Contract.TotalSupply(&_SmarPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_SmarPool *SmarPoolCallerSession) TotalSupply() (*big.Int, error) {
	return _SmarPool.Contract.TotalSupply(&_SmarPool.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_SmarPool *SmarPoolTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SmarPool.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_SmarPool *SmarPoolSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SmarPool.Contract.Approve(&_SmarPool.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_SmarPool *SmarPoolTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SmarPool.Contract.Approve(&_SmarPool.TransactOpts, spender, amount)
}

// Burn is a paid mutator transaction binding the contract method 0x89afcb44.
//
// Solidity: function burn(address _to) returns(uint256 amount0_, uint256 amount1_)
func (_SmarPool *SmarPoolTransactor) Burn(opts *bind.TransactOpts, _to common.Address) (*types.Transaction, error) {
	return _SmarPool.contract.Transact(opts, "burn", _to)
}

// Burn is a paid mutator transaction binding the contract method 0x89afcb44.
//
// Solidity: function burn(address _to) returns(uint256 amount0_, uint256 amount1_)
func (_SmarPool *SmarPoolSession) Burn(_to common.Address) (*types.Transaction, error) {
	return _SmarPool.Contract.Burn(&_SmarPool.TransactOpts, _to)
}

// Burn is a paid mutator transaction binding the contract method 0x89afcb44.
//
// Solidity: function burn(address _to) returns(uint256 amount0_, uint256 amount1_)
func (_SmarPool *SmarPoolTransactorSession) Burn(_to common.Address) (*types.Transaction, error) {
	return _SmarPool.Contract.Burn(&_SmarPool.TransactOpts, _to)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_SmarPool *SmarPoolTransactor) DecreaseAllowance(opts *bind.TransactOpts, spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _SmarPool.contract.Transact(opts, "decreaseAllowance", spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_SmarPool *SmarPoolSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _SmarPool.Contract.DecreaseAllowance(&_SmarPool.TransactOpts, spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_SmarPool *SmarPoolTransactorSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _SmarPool.Contract.DecreaseAllowance(&_SmarPool.TransactOpts, spender, subtractedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_SmarPool *SmarPoolTransactor) IncreaseAllowance(opts *bind.TransactOpts, spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _SmarPool.contract.Transact(opts, "increaseAllowance", spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_SmarPool *SmarPoolSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _SmarPool.Contract.IncreaseAllowance(&_SmarPool.TransactOpts, spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_SmarPool *SmarPoolTransactorSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _SmarPool.Contract.IncreaseAllowance(&_SmarPool.TransactOpts, spender, addedValue)
}

// Initialize is a paid mutator transaction binding the contract method 0x123a456a.
//
// Solidity: function initialize(address _token0, address _token1, uint128 _feesLP, uint128 _feesPool) returns()
func (_SmarPool *SmarPoolTransactor) Initialize(opts *bind.TransactOpts, _token0 common.Address, _token1 common.Address, _feesLP *big.Int, _feesPool *big.Int) (*types.Transaction, error) {
	return _SmarPool.contract.Transact(opts, "initialize", _token0, _token1, _feesLP, _feesPool)
}

// Initialize is a paid mutator transaction binding the contract method 0x123a456a.
//
// Solidity: function initialize(address _token0, address _token1, uint128 _feesLP, uint128 _feesPool) returns()
func (_SmarPool *SmarPoolSession) Initialize(_token0 common.Address, _token1 common.Address, _feesLP *big.Int, _feesPool *big.Int) (*types.Transaction, error) {
	return _SmarPool.Contract.Initialize(&_SmarPool.TransactOpts, _token0, _token1, _feesLP, _feesPool)
}

// Initialize is a paid mutator transaction binding the contract method 0x123a456a.
//
// Solidity: function initialize(address _token0, address _token1, uint128 _feesLP, uint128 _feesPool) returns()
func (_SmarPool *SmarPoolTransactorSession) Initialize(_token0 common.Address, _token1 common.Address, _feesLP *big.Int, _feesPool *big.Int) (*types.Transaction, error) {
	return _SmarPool.Contract.Initialize(&_SmarPool.TransactOpts, _token0, _token1, _feesLP, _feesPool)
}

// Mint is a paid mutator transaction binding the contract method 0xf74bfe8e.
//
// Solidity: function mint(address _to, uint256 _amount0, uint256 _amount1, address _payer) returns(uint256 liquidity_)
func (_SmarPool *SmarPoolTransactor) Mint(opts *bind.TransactOpts, _to common.Address, _amount0 *big.Int, _amount1 *big.Int, _payer common.Address) (*types.Transaction, error) {
	return _SmarPool.contract.Transact(opts, "mint", _to, _amount0, _amount1, _payer)
}

// Mint is a paid mutator transaction binding the contract method 0xf74bfe8e.
//
// Solidity: function mint(address _to, uint256 _amount0, uint256 _amount1, address _payer) returns(uint256 liquidity_)
func (_SmarPool *SmarPoolSession) Mint(_to common.Address, _amount0 *big.Int, _amount1 *big.Int, _payer common.Address) (*types.Transaction, error) {
	return _SmarPool.Contract.Mint(&_SmarPool.TransactOpts, _to, _amount0, _amount1, _payer)
}

// Mint is a paid mutator transaction binding the contract method 0xf74bfe8e.
//
// Solidity: function mint(address _to, uint256 _amount0, uint256 _amount1, address _payer) returns(uint256 liquidity_)
func (_SmarPool *SmarPoolTransactorSession) Mint(_to common.Address, _amount0 *big.Int, _amount1 *big.Int, _payer common.Address) (*types.Transaction, error) {
	return _SmarPool.Contract.Mint(&_SmarPool.TransactOpts, _to, _amount0, _amount1, _payer)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_SmarPool *SmarPoolTransactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _SmarPool.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_SmarPool *SmarPoolSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _SmarPool.Contract.Permit(&_SmarPool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_SmarPool *SmarPoolTransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _SmarPool.Contract.Permit(&_SmarPool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// SetFees is a paid mutator transaction binding the contract method 0x32760c7a.
//
// Solidity: function setFees(uint128 _feesLP, uint128 _feesPool) returns()
func (_SmarPool *SmarPoolTransactor) SetFees(opts *bind.TransactOpts, _feesLP *big.Int, _feesPool *big.Int) (*types.Transaction, error) {
	return _SmarPool.contract.Transact(opts, "setFees", _feesLP, _feesPool)
}

// SetFees is a paid mutator transaction binding the contract method 0x32760c7a.
//
// Solidity: function setFees(uint128 _feesLP, uint128 _feesPool) returns()
func (_SmarPool *SmarPoolSession) SetFees(_feesLP *big.Int, _feesPool *big.Int) (*types.Transaction, error) {
	return _SmarPool.Contract.SetFees(&_SmarPool.TransactOpts, _feesLP, _feesPool)
}

// SetFees is a paid mutator transaction binding the contract method 0x32760c7a.
//
// Solidity: function setFees(uint128 _feesLP, uint128 _feesPool) returns()
func (_SmarPool *SmarPoolTransactorSession) SetFees(_feesLP *big.Int, _feesPool *big.Int) (*types.Transaction, error) {
	return _SmarPool.Contract.SetFees(&_SmarPool.TransactOpts, _feesLP, _feesPool)
}

// Skim is a paid mutator transaction binding the contract method 0xbc25cf77.
//
// Solidity: function skim(address _to) returns()
func (_SmarPool *SmarPoolTransactor) Skim(opts *bind.TransactOpts, _to common.Address) (*types.Transaction, error) {
	return _SmarPool.contract.Transact(opts, "skim", _to)
}

// Skim is a paid mutator transaction binding the contract method 0xbc25cf77.
//
// Solidity: function skim(address _to) returns()
func (_SmarPool *SmarPoolSession) Skim(_to common.Address) (*types.Transaction, error) {
	return _SmarPool.Contract.Skim(&_SmarPool.TransactOpts, _to)
}

// Skim is a paid mutator transaction binding the contract method 0xbc25cf77.
//
// Solidity: function skim(address _to) returns()
func (_SmarPool *SmarPoolTransactorSession) Skim(_to common.Address) (*types.Transaction, error) {
	return _SmarPool.Contract.Skim(&_SmarPool.TransactOpts, _to)
}

// Swap is a paid mutator transaction binding the contract method 0x1f18b371.
//
// Solidity: function swap(address _to, bool _zeroForOne, int256 _amountSpecified, bytes _data) returns(int256 amount0_, int256 amount1_)
func (_SmarPool *SmarPoolTransactor) Swap(opts *bind.TransactOpts, _to common.Address, _zeroForOne bool, _amountSpecified *big.Int, _data []byte) (*types.Transaction, error) {
	return _SmarPool.contract.Transact(opts, "swap", _to, _zeroForOne, _amountSpecified, _data)
}

// Swap is a paid mutator transaction binding the contract method 0x1f18b371.
//
// Solidity: function swap(address _to, bool _zeroForOne, int256 _amountSpecified, bytes _data) returns(int256 amount0_, int256 amount1_)
func (_SmarPool *SmarPoolSession) Swap(_to common.Address, _zeroForOne bool, _amountSpecified *big.Int, _data []byte) (*types.Transaction, error) {
	return _SmarPool.Contract.Swap(&_SmarPool.TransactOpts, _to, _zeroForOne, _amountSpecified, _data)
}

// Swap is a paid mutator transaction binding the contract method 0x1f18b371.
//
// Solidity: function swap(address _to, bool _zeroForOne, int256 _amountSpecified, bytes _data) returns(int256 amount0_, int256 amount1_)
func (_SmarPool *SmarPoolTransactorSession) Swap(_to common.Address, _zeroForOne bool, _amountSpecified *big.Int, _data []byte) (*types.Transaction, error) {
	return _SmarPool.Contract.Swap(&_SmarPool.TransactOpts, _to, _zeroForOne, _amountSpecified, _data)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_SmarPool *SmarPoolTransactor) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SmarPool.contract.Transact(opts, "transfer", to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_SmarPool *SmarPoolSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SmarPool.Contract.Transfer(&_SmarPool.TransactOpts, to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_SmarPool *SmarPoolTransactorSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SmarPool.Contract.Transfer(&_SmarPool.TransactOpts, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_SmarPool *SmarPoolTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SmarPool.contract.Transact(opts, "transferFrom", from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_SmarPool *SmarPoolSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SmarPool.Contract.TransferFrom(&_SmarPool.TransactOpts, from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_SmarPool *SmarPoolTransactorSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SmarPool.Contract.TransferFrom(&_SmarPool.TransactOpts, from, to, amount)
}

// SmarPoolApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the SmarPool contract.
type SmarPoolApprovalIterator struct {
	Event *SmarPoolApproval // Event containing the contract specifics and raw log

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
func (it *SmarPoolApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SmarPoolApproval)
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
		it.Event = new(SmarPoolApproval)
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
func (it *SmarPoolApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SmarPoolApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SmarPoolApproval represents a Approval event raised by the SmarPool contract.
type SmarPoolApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_SmarPool *SmarPoolFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*SmarPoolApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _SmarPool.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &SmarPoolApprovalIterator{contract: _SmarPool.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_SmarPool *SmarPoolFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *SmarPoolApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _SmarPool.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SmarPoolApproval)
				if err := _SmarPool.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_SmarPool *SmarPoolFilterer) ParseApproval(log types.Log) (*SmarPoolApproval, error) {
	event := new(SmarPoolApproval)
	if err := _SmarPool.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SmarPoolBurnIterator is returned from FilterBurn and is used to iterate over the raw logs and unpacked data for Burn events raised by the SmarPool contract.
type SmarPoolBurnIterator struct {
	Event *SmarPoolBurn // Event containing the contract specifics and raw log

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
func (it *SmarPoolBurnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SmarPoolBurn)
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
		it.Event = new(SmarPoolBurn)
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
func (it *SmarPoolBurnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SmarPoolBurnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SmarPoolBurn represents a Burn event raised by the SmarPool contract.
type SmarPoolBurn struct {
	Sender  common.Address
	To      common.Address
	Amount0 *big.Int
	Amount1 *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterBurn is a free log retrieval operation binding the contract event 0x5d624aa9c148153ab3446c1b154f660ee7701e549fe9b62dab7171b1c80e6fa2.
//
// Solidity: event Burn(address indexed sender, address indexed to, uint256 amount0, uint256 amount1)
func (_SmarPool *SmarPoolFilterer) FilterBurn(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*SmarPoolBurnIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SmarPool.contract.FilterLogs(opts, "Burn", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &SmarPoolBurnIterator{contract: _SmarPool.contract, event: "Burn", logs: logs, sub: sub}, nil
}

// WatchBurn is a free log subscription operation binding the contract event 0x5d624aa9c148153ab3446c1b154f660ee7701e549fe9b62dab7171b1c80e6fa2.
//
// Solidity: event Burn(address indexed sender, address indexed to, uint256 amount0, uint256 amount1)
func (_SmarPool *SmarPoolFilterer) WatchBurn(opts *bind.WatchOpts, sink chan<- *SmarPoolBurn, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SmarPool.contract.WatchLogs(opts, "Burn", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SmarPoolBurn)
				if err := _SmarPool.contract.UnpackLog(event, "Burn", log); err != nil {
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

// ParseBurn is a log parse operation binding the contract event 0x5d624aa9c148153ab3446c1b154f660ee7701e549fe9b62dab7171b1c80e6fa2.
//
// Solidity: event Burn(address indexed sender, address indexed to, uint256 amount0, uint256 amount1)
func (_SmarPool *SmarPoolFilterer) ParseBurn(log types.Log) (*SmarPoolBurn, error) {
	event := new(SmarPoolBurn)
	if err := _SmarPool.contract.UnpackLog(event, "Burn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SmarPoolEIP712DomainChangedIterator is returned from FilterEIP712DomainChanged and is used to iterate over the raw logs and unpacked data for EIP712DomainChanged events raised by the SmarPool contract.
type SmarPoolEIP712DomainChangedIterator struct {
	Event *SmarPoolEIP712DomainChanged // Event containing the contract specifics and raw log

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
func (it *SmarPoolEIP712DomainChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SmarPoolEIP712DomainChanged)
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
		it.Event = new(SmarPoolEIP712DomainChanged)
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
func (it *SmarPoolEIP712DomainChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SmarPoolEIP712DomainChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SmarPoolEIP712DomainChanged represents a EIP712DomainChanged event raised by the SmarPool contract.
type SmarPoolEIP712DomainChanged struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterEIP712DomainChanged is a free log retrieval operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_SmarPool *SmarPoolFilterer) FilterEIP712DomainChanged(opts *bind.FilterOpts) (*SmarPoolEIP712DomainChangedIterator, error) {

	logs, sub, err := _SmarPool.contract.FilterLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return &SmarPoolEIP712DomainChangedIterator{contract: _SmarPool.contract, event: "EIP712DomainChanged", logs: logs, sub: sub}, nil
}

// WatchEIP712DomainChanged is a free log subscription operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_SmarPool *SmarPoolFilterer) WatchEIP712DomainChanged(opts *bind.WatchOpts, sink chan<- *SmarPoolEIP712DomainChanged) (event.Subscription, error) {

	logs, sub, err := _SmarPool.contract.WatchLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SmarPoolEIP712DomainChanged)
				if err := _SmarPool.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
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

// ParseEIP712DomainChanged is a log parse operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_SmarPool *SmarPoolFilterer) ParseEIP712DomainChanged(log types.Log) (*SmarPoolEIP712DomainChanged, error) {
	event := new(SmarPoolEIP712DomainChanged)
	if err := _SmarPool.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SmarPoolFeesChangedIterator is returned from FilterFeesChanged and is used to iterate over the raw logs and unpacked data for FeesChanged events raised by the SmarPool contract.
type SmarPoolFeesChangedIterator struct {
	Event *SmarPoolFeesChanged // Event containing the contract specifics and raw log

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
func (it *SmarPoolFeesChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SmarPoolFeesChanged)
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
		it.Event = new(SmarPoolFeesChanged)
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
func (it *SmarPoolFeesChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SmarPoolFeesChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SmarPoolFeesChanged represents a FeesChanged event raised by the SmarPool contract.
type SmarPoolFeesChanged struct {
	FeesLP   *big.Int
	FeesPool *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterFeesChanged is a free log retrieval operation binding the contract event 0x64f84976d9c917a44796104a59950fdbd9b3c16a5dd348b546d738301f6bd068.
//
// Solidity: event FeesChanged(uint256 indexed feesLP, uint256 indexed feesPool)
func (_SmarPool *SmarPoolFilterer) FilterFeesChanged(opts *bind.FilterOpts, feesLP []*big.Int, feesPool []*big.Int) (*SmarPoolFeesChangedIterator, error) {

	var feesLPRule []interface{}
	for _, feesLPItem := range feesLP {
		feesLPRule = append(feesLPRule, feesLPItem)
	}
	var feesPoolRule []interface{}
	for _, feesPoolItem := range feesPool {
		feesPoolRule = append(feesPoolRule, feesPoolItem)
	}

	logs, sub, err := _SmarPool.contract.FilterLogs(opts, "FeesChanged", feesLPRule, feesPoolRule)
	if err != nil {
		return nil, err
	}
	return &SmarPoolFeesChangedIterator{contract: _SmarPool.contract, event: "FeesChanged", logs: logs, sub: sub}, nil
}

// WatchFeesChanged is a free log subscription operation binding the contract event 0x64f84976d9c917a44796104a59950fdbd9b3c16a5dd348b546d738301f6bd068.
//
// Solidity: event FeesChanged(uint256 indexed feesLP, uint256 indexed feesPool)
func (_SmarPool *SmarPoolFilterer) WatchFeesChanged(opts *bind.WatchOpts, sink chan<- *SmarPoolFeesChanged, feesLP []*big.Int, feesPool []*big.Int) (event.Subscription, error) {

	var feesLPRule []interface{}
	for _, feesLPItem := range feesLP {
		feesLPRule = append(feesLPRule, feesLPItem)
	}
	var feesPoolRule []interface{}
	for _, feesPoolItem := range feesPool {
		feesPoolRule = append(feesPoolRule, feesPoolItem)
	}

	logs, sub, err := _SmarPool.contract.WatchLogs(opts, "FeesChanged", feesLPRule, feesPoolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SmarPoolFeesChanged)
				if err := _SmarPool.contract.UnpackLog(event, "FeesChanged", log); err != nil {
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

// ParseFeesChanged is a log parse operation binding the contract event 0x64f84976d9c917a44796104a59950fdbd9b3c16a5dd348b546d738301f6bd068.
//
// Solidity: event FeesChanged(uint256 indexed feesLP, uint256 indexed feesPool)
func (_SmarPool *SmarPoolFilterer) ParseFeesChanged(log types.Log) (*SmarPoolFeesChanged, error) {
	event := new(SmarPoolFeesChanged)
	if err := _SmarPool.contract.UnpackLog(event, "FeesChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SmarPoolMintIterator is returned from FilterMint and is used to iterate over the raw logs and unpacked data for Mint events raised by the SmarPool contract.
type SmarPoolMintIterator struct {
	Event *SmarPoolMint // Event containing the contract specifics and raw log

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
func (it *SmarPoolMintIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SmarPoolMint)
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
		it.Event = new(SmarPoolMint)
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
func (it *SmarPoolMintIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SmarPoolMintIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SmarPoolMint represents a Mint event raised by the SmarPool contract.
type SmarPoolMint struct {
	Sender  common.Address
	To      common.Address
	Amount0 *big.Int
	Amount1 *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterMint is a free log retrieval operation binding the contract event 0x2f00e3cdd69a77be7ed215ec7b2a36784dd158f921fca79ac29deffa353fe6ee.
//
// Solidity: event Mint(address indexed sender, address indexed to, uint256 amount0, uint256 amount1)
func (_SmarPool *SmarPoolFilterer) FilterMint(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*SmarPoolMintIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SmarPool.contract.FilterLogs(opts, "Mint", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &SmarPoolMintIterator{contract: _SmarPool.contract, event: "Mint", logs: logs, sub: sub}, nil
}

// WatchMint is a free log subscription operation binding the contract event 0x2f00e3cdd69a77be7ed215ec7b2a36784dd158f921fca79ac29deffa353fe6ee.
//
// Solidity: event Mint(address indexed sender, address indexed to, uint256 amount0, uint256 amount1)
func (_SmarPool *SmarPoolFilterer) WatchMint(opts *bind.WatchOpts, sink chan<- *SmarPoolMint, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SmarPool.contract.WatchLogs(opts, "Mint", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SmarPoolMint)
				if err := _SmarPool.contract.UnpackLog(event, "Mint", log); err != nil {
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

// ParseMint is a log parse operation binding the contract event 0x2f00e3cdd69a77be7ed215ec7b2a36784dd158f921fca79ac29deffa353fe6ee.
//
// Solidity: event Mint(address indexed sender, address indexed to, uint256 amount0, uint256 amount1)
func (_SmarPool *SmarPoolFilterer) ParseMint(log types.Log) (*SmarPoolMint, error) {
	event := new(SmarPoolMint)
	if err := _SmarPool.contract.UnpackLog(event, "Mint", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SmarPoolSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the SmarPool contract.
type SmarPoolSwapIterator struct {
	Event *SmarPoolSwap // Event containing the contract specifics and raw log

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
func (it *SmarPoolSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SmarPoolSwap)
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
		it.Event = new(SmarPoolSwap)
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
func (it *SmarPoolSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SmarPoolSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SmarPoolSwap represents a Swap event raised by the SmarPool contract.
type SmarPoolSwap struct {
	Sender  common.Address
	To      common.Address
	Amount0 *big.Int
	Amount1 *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0xa4228e1eb11eb9b31069d9ed20e7af9a010ca1a02d4855cee54e08e188fcc32c.
//
// Solidity: event Swap(address indexed sender, address indexed to, int256 amount0, int256 amount1)
func (_SmarPool *SmarPoolFilterer) FilterSwap(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*SmarPoolSwapIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SmarPool.contract.FilterLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &SmarPoolSwapIterator{contract: _SmarPool.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0xa4228e1eb11eb9b31069d9ed20e7af9a010ca1a02d4855cee54e08e188fcc32c.
//
// Solidity: event Swap(address indexed sender, address indexed to, int256 amount0, int256 amount1)
func (_SmarPool *SmarPoolFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *SmarPoolSwap, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SmarPool.contract.WatchLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SmarPoolSwap)
				if err := _SmarPool.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0xa4228e1eb11eb9b31069d9ed20e7af9a010ca1a02d4855cee54e08e188fcc32c.
//
// Solidity: event Swap(address indexed sender, address indexed to, int256 amount0, int256 amount1)
func (_SmarPool *SmarPoolFilterer) ParseSwap(log types.Log) (*SmarPoolSwap, error) {
	event := new(SmarPoolSwap)
	if err := _SmarPool.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SmarPoolSyncIterator is returned from FilterSync and is used to iterate over the raw logs and unpacked data for Sync events raised by the SmarPool contract.
type SmarPoolSyncIterator struct {
	Event *SmarPoolSync // Event containing the contract specifics and raw log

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
func (it *SmarPoolSyncIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SmarPoolSync)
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
		it.Event = new(SmarPoolSync)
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
func (it *SmarPoolSyncIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SmarPoolSyncIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SmarPoolSync represents a Sync event raised by the SmarPool contract.
type SmarPoolSync struct {
	Reserve0        *big.Int
	Reserve1        *big.Int
	FictiveReserve0 *big.Int
	FictiveReserve1 *big.Int
	PriceAverage0   *big.Int
	PriceAverage1   *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterSync is a free log retrieval operation binding the contract event 0x2a368c7f33bb86e2d999940a3989d849031aff29b750f67947e6b8e8c3d2ffd6.
//
// Solidity: event Sync(uint256 reserve0, uint256 reserve1, uint256 fictiveReserve0, uint256 fictiveReserve1, uint256 priceAverage0, uint256 priceAverage1)
func (_SmarPool *SmarPoolFilterer) FilterSync(opts *bind.FilterOpts) (*SmarPoolSyncIterator, error) {

	logs, sub, err := _SmarPool.contract.FilterLogs(opts, "Sync")
	if err != nil {
		return nil, err
	}
	return &SmarPoolSyncIterator{contract: _SmarPool.contract, event: "Sync", logs: logs, sub: sub}, nil
}

// WatchSync is a free log subscription operation binding the contract event 0x2a368c7f33bb86e2d999940a3989d849031aff29b750f67947e6b8e8c3d2ffd6.
//
// Solidity: event Sync(uint256 reserve0, uint256 reserve1, uint256 fictiveReserve0, uint256 fictiveReserve1, uint256 priceAverage0, uint256 priceAverage1)
func (_SmarPool *SmarPoolFilterer) WatchSync(opts *bind.WatchOpts, sink chan<- *SmarPoolSync) (event.Subscription, error) {

	logs, sub, err := _SmarPool.contract.WatchLogs(opts, "Sync")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SmarPoolSync)
				if err := _SmarPool.contract.UnpackLog(event, "Sync", log); err != nil {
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

// ParseSync is a log parse operation binding the contract event 0x2a368c7f33bb86e2d999940a3989d849031aff29b750f67947e6b8e8c3d2ffd6.
//
// Solidity: event Sync(uint256 reserve0, uint256 reserve1, uint256 fictiveReserve0, uint256 fictiveReserve1, uint256 priceAverage0, uint256 priceAverage1)
func (_SmarPool *SmarPoolFilterer) ParseSync(log types.Log) (*SmarPoolSync, error) {
	event := new(SmarPoolSync)
	if err := _SmarPool.contract.UnpackLog(event, "Sync", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SmarPoolTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the SmarPool contract.
type SmarPoolTransferIterator struct {
	Event *SmarPoolTransfer // Event containing the contract specifics and raw log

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
func (it *SmarPoolTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SmarPoolTransfer)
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
		it.Event = new(SmarPoolTransfer)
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
func (it *SmarPoolTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SmarPoolTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SmarPoolTransfer represents a Transfer event raised by the SmarPool contract.
type SmarPoolTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_SmarPool *SmarPoolFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*SmarPoolTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SmarPool.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &SmarPoolTransferIterator{contract: _SmarPool.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_SmarPool *SmarPoolFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *SmarPoolTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SmarPool.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SmarPoolTransfer)
				if err := _SmarPool.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_SmarPool *SmarPoolFilterer) ParseTransfer(log types.Log) (*SmarPoolTransfer, error) {
	event := new(SmarPoolTransfer)
	if err := _SmarPool.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
