// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package velocore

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

// ConstantProductPoolMetaData contains all meta data concerning the ConstantProductPool contract.
var ConstantProductPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractConstantProductLibrary\",\"name\":\"lib_\",\"type\":\"address\"},{\"internalType\":\"contractIVault\",\"name\":\"vault_\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"_name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_symbol\",\"type\":\"string\"},{\"internalType\":\"Token[]\",\"name\":\"tokens\",\"type\":\"bytes32[]\"},{\"internalType\":\"uint256[]\",\"name\":\"weights\",\"type\":\"uint256[]\"},{\"internalType\":\"uint32\",\"name\":\"fee1e9_\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"decay\",\"type\":\"uint32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"y\",\"type\":\"uint256\"}],\"name\":\"PRBMath_MulDiv18_Overflow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"y\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"denominator\",\"type\":\"uint256\"}],\"name\":\"PRBMath_MulDiv_Overflow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"x\",\"type\":\"int256\"}],\"name\":\"PRBMath_SD59x18_Convert_Overflow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"x\",\"type\":\"int256\"}],\"name\":\"PRBMath_SD59x18_Convert_Underflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PRBMath_SD59x18_Div_InputTooSmall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"SD59x18\",\"name\":\"x\",\"type\":\"int256\"},{\"internalType\":\"SD59x18\",\"name\":\"y\",\"type\":\"int256\"}],\"name\":\"PRBMath_SD59x18_Div_Overflow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"SD59x18\",\"name\":\"x\",\"type\":\"int256\"}],\"name\":\"PRBMath_SD59x18_Exp2_InputTooBig\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"SD59x18\",\"name\":\"x\",\"type\":\"int256\"}],\"name\":\"PRBMath_SD59x18_Log_InputTooSmall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PRBMath_SD59x18_Mul_InputTooSmall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"SD59x18\",\"name\":\"x\",\"type\":\"int256\"},{\"internalType\":\"SD59x18\",\"name\":\"y\",\"type\":\"int256\"}],\"name\":\"PRBMath_SD59x18_Mul_Overflow\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"decay\",\"type\":\"uint256\"}],\"name\":\"DecayChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee1e18\",\"type\":\"uint256\"}],\"name\":\"FeeChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIGauge\",\"name\":\"gauge\",\"type\":\"address\"}],\"name\":\"bribeRates\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIGauge\",\"name\":\"gauge\",\"type\":\"address\"}],\"name\":\"bribeTokens\",\"outputs\":[{\"internalType\":\"Token[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decayRate\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_subtractedValue\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"}],\"name\":\"emissionShare\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fee1e9\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeMultiplier\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lastWithdrawTimestamp\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"listedTokens\",\"outputs\":[{\"internalType\":\"Token[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lpTokens\",\"outputs\":[{\"internalType\":\"Token[]\",\"name\":\"ret\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"naturalBribes\",\"outputs\":[{\"internalType\":\"Token[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint128\",\"name\":\"m\",\"type\":\"uint128\"}],\"name\":\"notifyBurn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint128\",\"name\":\"m\",\"type\":\"uint128\"}],\"name\":\"notifyMint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint128\",\"name\":\"m\",\"type\":\"uint128\"}],\"name\":\"notifyWithdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolBalances\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolParams\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"relevantTokens\",\"outputs\":[{\"internalType\":\"Token[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"setFeeToZero\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"fee1e9_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"decayRate_\",\"type\":\"uint256\"}],\"name\":\"setParam\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stake\",\"outputs\":[{\"internalType\":\"Token\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stakeableTokens\",\"outputs\":[{\"internalType\":\"Token[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"}],\"name\":\"stakedTokens\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stakedTokens\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"swapType\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenWeights\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"tok\",\"type\":\"bytes32\"}],\"name\":\"underlyingTokens\",\"outputs\":[{\"internalType\":\"Token[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIGauge\",\"name\":\"gauge\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"elapsed\",\"type\":\"uint256\"}],\"name\":\"velocore__bribe\",\"outputs\":[{\"internalType\":\"Token[]\",\"name\":\"bribeTokens\",\"type\":\"bytes32[]\"},{\"internalType\":\"int128[]\",\"name\":\"deltaGauge\",\"type\":\"int128[]\"},{\"internalType\":\"int128[]\",\"name\":\"deltaPool\",\"type\":\"int128[]\"},{\"internalType\":\"int128[]\",\"name\":\"deltaExternal\",\"type\":\"int128[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newEmissions\",\"type\":\"uint256\"}],\"name\":\"velocore__emission\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"Token[]\",\"name\":\"tokens\",\"type\":\"bytes32[]\"},{\"internalType\":\"int128[]\",\"name\":\"r\",\"type\":\"int128[]\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"velocore__execute\",\"outputs\":[{\"internalType\":\"int128[]\",\"name\":\"\",\"type\":\"int128[]\"},{\"internalType\":\"int128[]\",\"name\":\"\",\"type\":\"int128[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"internalType\":\"Token[]\",\"name\":\"tokens\",\"type\":\"bytes32[]\"},{\"internalType\":\"int128[]\",\"name\":\"amounts\",\"type\":\"int128[]\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"name\":\"velocore__gauge\",\"outputs\":[{\"internalType\":\"int128[]\",\"name\":\"deltaGauge\",\"type\":\"int128[]\"},{\"internalType\":\"int128[]\",\"name\":\"deltaPool\",\"type\":\"int128[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// ConstantProductPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use ConstantProductPoolMetaData.ABI instead.
var ConstantProductPoolABI = ConstantProductPoolMetaData.ABI

// ConstantProductPool is an auto generated Go binding around an Ethereum contract.
type ConstantProductPool struct {
	ConstantProductPoolCaller     // Read-only binding to the contract
	ConstantProductPoolTransactor // Write-only binding to the contract
	ConstantProductPoolFilterer   // Log filterer for contract events
}

// ConstantProductPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type ConstantProductPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ConstantProductPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ConstantProductPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ConstantProductPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ConstantProductPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ConstantProductPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ConstantProductPoolSession struct {
	Contract     *ConstantProductPool // Generic contract binding to set the session for
	CallOpts     bind.CallOpts        // Call options to use throughout this session
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// ConstantProductPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ConstantProductPoolCallerSession struct {
	Contract *ConstantProductPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts              // Call options to use throughout this session
}

// ConstantProductPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ConstantProductPoolTransactorSession struct {
	Contract     *ConstantProductPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts              // Transaction auth options to use throughout this session
}

// ConstantProductPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type ConstantProductPoolRaw struct {
	Contract *ConstantProductPool // Generic contract binding to access the raw methods on
}

// ConstantProductPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ConstantProductPoolCallerRaw struct {
	Contract *ConstantProductPoolCaller // Generic read-only contract binding to access the raw methods on
}

// ConstantProductPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ConstantProductPoolTransactorRaw struct {
	Contract *ConstantProductPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewConstantProductPool creates a new instance of ConstantProductPool, bound to a specific deployed contract.
func NewConstantProductPool(address common.Address, backend bind.ContractBackend) (*ConstantProductPool, error) {
	contract, err := bindConstantProductPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ConstantProductPool{ConstantProductPoolCaller: ConstantProductPoolCaller{contract: contract}, ConstantProductPoolTransactor: ConstantProductPoolTransactor{contract: contract}, ConstantProductPoolFilterer: ConstantProductPoolFilterer{contract: contract}}, nil
}

// NewConstantProductPoolCaller creates a new read-only instance of ConstantProductPool, bound to a specific deployed contract.
func NewConstantProductPoolCaller(address common.Address, caller bind.ContractCaller) (*ConstantProductPoolCaller, error) {
	contract, err := bindConstantProductPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ConstantProductPoolCaller{contract: contract}, nil
}

// NewConstantProductPoolTransactor creates a new write-only instance of ConstantProductPool, bound to a specific deployed contract.
func NewConstantProductPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*ConstantProductPoolTransactor, error) {
	contract, err := bindConstantProductPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ConstantProductPoolTransactor{contract: contract}, nil
}

// NewConstantProductPoolFilterer creates a new log filterer instance of ConstantProductPool, bound to a specific deployed contract.
func NewConstantProductPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*ConstantProductPoolFilterer, error) {
	contract, err := bindConstantProductPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ConstantProductPoolFilterer{contract: contract}, nil
}

// bindConstantProductPool binds a generic wrapper to an already deployed contract.
func bindConstantProductPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ConstantProductPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ConstantProductPool *ConstantProductPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ConstantProductPool.Contract.ConstantProductPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ConstantProductPool *ConstantProductPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.ConstantProductPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ConstantProductPool *ConstantProductPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.ConstantProductPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ConstantProductPool *ConstantProductPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ConstantProductPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ConstantProductPool *ConstantProductPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ConstantProductPool *ConstantProductPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.contract.Transact(opts, method, params...)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address from, address spender) view returns(uint256)
func (_ConstantProductPool *ConstantProductPoolCaller) Allowance(opts *bind.CallOpts, from common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "allowance", from, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address from, address spender) view returns(uint256)
func (_ConstantProductPool *ConstantProductPoolSession) Allowance(from common.Address, spender common.Address) (*big.Int, error) {
	return _ConstantProductPool.Contract.Allowance(&_ConstantProductPool.CallOpts, from, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address from, address spender) view returns(uint256)
func (_ConstantProductPool *ConstantProductPoolCallerSession) Allowance(from common.Address, spender common.Address) (*big.Int, error) {
	return _ConstantProductPool.Contract.Allowance(&_ConstantProductPool.CallOpts, from, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address addr) view returns(uint256)
func (_ConstantProductPool *ConstantProductPoolCaller) BalanceOf(opts *bind.CallOpts, addr common.Address) (*big.Int, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "balanceOf", addr)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address addr) view returns(uint256)
func (_ConstantProductPool *ConstantProductPoolSession) BalanceOf(addr common.Address) (*big.Int, error) {
	return _ConstantProductPool.Contract.BalanceOf(&_ConstantProductPool.CallOpts, addr)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address addr) view returns(uint256)
func (_ConstantProductPool *ConstantProductPoolCallerSession) BalanceOf(addr common.Address) (*big.Int, error) {
	return _ConstantProductPool.Contract.BalanceOf(&_ConstantProductPool.CallOpts, addr)
}

// BribeRates is a free data retrieval call binding the contract method 0x9acaa0f4.
//
// Solidity: function bribeRates(address gauge) view returns(uint256[])
func (_ConstantProductPool *ConstantProductPoolCaller) BribeRates(opts *bind.CallOpts, gauge common.Address) ([]*big.Int, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "bribeRates", gauge)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// BribeRates is a free data retrieval call binding the contract method 0x9acaa0f4.
//
// Solidity: function bribeRates(address gauge) view returns(uint256[])
func (_ConstantProductPool *ConstantProductPoolSession) BribeRates(gauge common.Address) ([]*big.Int, error) {
	return _ConstantProductPool.Contract.BribeRates(&_ConstantProductPool.CallOpts, gauge)
}

// BribeRates is a free data retrieval call binding the contract method 0x9acaa0f4.
//
// Solidity: function bribeRates(address gauge) view returns(uint256[])
func (_ConstantProductPool *ConstantProductPoolCallerSession) BribeRates(gauge common.Address) ([]*big.Int, error) {
	return _ConstantProductPool.Contract.BribeRates(&_ConstantProductPool.CallOpts, gauge)
}

// BribeTokens is a free data retrieval call binding the contract method 0xce98f8aa.
//
// Solidity: function bribeTokens(address gauge) view returns(bytes32[])
func (_ConstantProductPool *ConstantProductPoolCaller) BribeTokens(opts *bind.CallOpts, gauge common.Address) ([][32]byte, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "bribeTokens", gauge)

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// BribeTokens is a free data retrieval call binding the contract method 0xce98f8aa.
//
// Solidity: function bribeTokens(address gauge) view returns(bytes32[])
func (_ConstantProductPool *ConstantProductPoolSession) BribeTokens(gauge common.Address) ([][32]byte, error) {
	return _ConstantProductPool.Contract.BribeTokens(&_ConstantProductPool.CallOpts, gauge)
}

// BribeTokens is a free data retrieval call binding the contract method 0xce98f8aa.
//
// Solidity: function bribeTokens(address gauge) view returns(bytes32[])
func (_ConstantProductPool *ConstantProductPoolCallerSession) BribeTokens(gauge common.Address) ([][32]byte, error) {
	return _ConstantProductPool.Contract.BribeTokens(&_ConstantProductPool.CallOpts, gauge)
}

// DecayRate is a free data retrieval call binding the contract method 0xa9c1f2f1.
//
// Solidity: function decayRate() view returns(uint32)
func (_ConstantProductPool *ConstantProductPoolCaller) DecayRate(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "decayRate")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// DecayRate is a free data retrieval call binding the contract method 0xa9c1f2f1.
//
// Solidity: function decayRate() view returns(uint32)
func (_ConstantProductPool *ConstantProductPoolSession) DecayRate() (uint32, error) {
	return _ConstantProductPool.Contract.DecayRate(&_ConstantProductPool.CallOpts)
}

// DecayRate is a free data retrieval call binding the contract method 0xa9c1f2f1.
//
// Solidity: function decayRate() view returns(uint32)
func (_ConstantProductPool *ConstantProductPoolCallerSession) DecayRate() (uint32, error) {
	return _ConstantProductPool.Contract.DecayRate(&_ConstantProductPool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_ConstantProductPool *ConstantProductPoolCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_ConstantProductPool *ConstantProductPoolSession) Decimals() (uint8, error) {
	return _ConstantProductPool.Contract.Decimals(&_ConstantProductPool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_ConstantProductPool *ConstantProductPoolCallerSession) Decimals() (uint8, error) {
	return _ConstantProductPool.Contract.Decimals(&_ConstantProductPool.CallOpts)
}

// EmissionShare is a free data retrieval call binding the contract method 0x282b4c86.
//
// Solidity: function emissionShare(address user) view returns(uint256)
func (_ConstantProductPool *ConstantProductPoolCaller) EmissionShare(opts *bind.CallOpts, user common.Address) (*big.Int, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "emissionShare", user)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// EmissionShare is a free data retrieval call binding the contract method 0x282b4c86.
//
// Solidity: function emissionShare(address user) view returns(uint256)
func (_ConstantProductPool *ConstantProductPoolSession) EmissionShare(user common.Address) (*big.Int, error) {
	return _ConstantProductPool.Contract.EmissionShare(&_ConstantProductPool.CallOpts, user)
}

// EmissionShare is a free data retrieval call binding the contract method 0x282b4c86.
//
// Solidity: function emissionShare(address user) view returns(uint256)
func (_ConstantProductPool *ConstantProductPoolCallerSession) EmissionShare(user common.Address) (*big.Int, error) {
	return _ConstantProductPool.Contract.EmissionShare(&_ConstantProductPool.CallOpts, user)
}

// Fee1e9 is a free data retrieval call binding the contract method 0x48313a81.
//
// Solidity: function fee1e9() view returns(uint32)
func (_ConstantProductPool *ConstantProductPoolCaller) Fee1e9(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "fee1e9")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// Fee1e9 is a free data retrieval call binding the contract method 0x48313a81.
//
// Solidity: function fee1e9() view returns(uint32)
func (_ConstantProductPool *ConstantProductPoolSession) Fee1e9() (uint32, error) {
	return _ConstantProductPool.Contract.Fee1e9(&_ConstantProductPool.CallOpts)
}

// Fee1e9 is a free data retrieval call binding the contract method 0x48313a81.
//
// Solidity: function fee1e9() view returns(uint32)
func (_ConstantProductPool *ConstantProductPoolCallerSession) Fee1e9() (uint32, error) {
	return _ConstantProductPool.Contract.Fee1e9(&_ConstantProductPool.CallOpts)
}

// FeeMultiplier is a free data retrieval call binding the contract method 0xe5a70ef7.
//
// Solidity: function feeMultiplier() view returns(uint128)
func (_ConstantProductPool *ConstantProductPoolCaller) FeeMultiplier(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "feeMultiplier")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FeeMultiplier is a free data retrieval call binding the contract method 0xe5a70ef7.
//
// Solidity: function feeMultiplier() view returns(uint128)
func (_ConstantProductPool *ConstantProductPoolSession) FeeMultiplier() (*big.Int, error) {
	return _ConstantProductPool.Contract.FeeMultiplier(&_ConstantProductPool.CallOpts)
}

// FeeMultiplier is a free data retrieval call binding the contract method 0xe5a70ef7.
//
// Solidity: function feeMultiplier() view returns(uint128)
func (_ConstantProductPool *ConstantProductPoolCallerSession) FeeMultiplier() (*big.Int, error) {
	return _ConstantProductPool.Contract.FeeMultiplier(&_ConstantProductPool.CallOpts)
}

// LastWithdrawTimestamp is a free data retrieval call binding the contract method 0x9c77ac51.
//
// Solidity: function lastWithdrawTimestamp() view returns(uint32)
func (_ConstantProductPool *ConstantProductPoolCaller) LastWithdrawTimestamp(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "lastWithdrawTimestamp")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// LastWithdrawTimestamp is a free data retrieval call binding the contract method 0x9c77ac51.
//
// Solidity: function lastWithdrawTimestamp() view returns(uint32)
func (_ConstantProductPool *ConstantProductPoolSession) LastWithdrawTimestamp() (uint32, error) {
	return _ConstantProductPool.Contract.LastWithdrawTimestamp(&_ConstantProductPool.CallOpts)
}

// LastWithdrawTimestamp is a free data retrieval call binding the contract method 0x9c77ac51.
//
// Solidity: function lastWithdrawTimestamp() view returns(uint32)
func (_ConstantProductPool *ConstantProductPoolCallerSession) LastWithdrawTimestamp() (uint32, error) {
	return _ConstantProductPool.Contract.LastWithdrawTimestamp(&_ConstantProductPool.CallOpts)
}

// ListedTokens is a free data retrieval call binding the contract method 0x4a3d6bda.
//
// Solidity: function listedTokens() view returns(bytes32[])
func (_ConstantProductPool *ConstantProductPoolCaller) ListedTokens(opts *bind.CallOpts) ([][32]byte, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "listedTokens")

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// ListedTokens is a free data retrieval call binding the contract method 0x4a3d6bda.
//
// Solidity: function listedTokens() view returns(bytes32[])
func (_ConstantProductPool *ConstantProductPoolSession) ListedTokens() ([][32]byte, error) {
	return _ConstantProductPool.Contract.ListedTokens(&_ConstantProductPool.CallOpts)
}

// ListedTokens is a free data retrieval call binding the contract method 0x4a3d6bda.
//
// Solidity: function listedTokens() view returns(bytes32[])
func (_ConstantProductPool *ConstantProductPoolCallerSession) ListedTokens() ([][32]byte, error) {
	return _ConstantProductPool.Contract.ListedTokens(&_ConstantProductPool.CallOpts)
}

// LpTokens is a free data retrieval call binding the contract method 0x34c0b46b.
//
// Solidity: function lpTokens() view returns(bytes32[] ret)
func (_ConstantProductPool *ConstantProductPoolCaller) LpTokens(opts *bind.CallOpts) ([][32]byte, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "lpTokens")

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// LpTokens is a free data retrieval call binding the contract method 0x34c0b46b.
//
// Solidity: function lpTokens() view returns(bytes32[] ret)
func (_ConstantProductPool *ConstantProductPoolSession) LpTokens() ([][32]byte, error) {
	return _ConstantProductPool.Contract.LpTokens(&_ConstantProductPool.CallOpts)
}

// LpTokens is a free data retrieval call binding the contract method 0x34c0b46b.
//
// Solidity: function lpTokens() view returns(bytes32[] ret)
func (_ConstantProductPool *ConstantProductPoolCallerSession) LpTokens() ([][32]byte, error) {
	return _ConstantProductPool.Contract.LpTokens(&_ConstantProductPool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_ConstantProductPool *ConstantProductPoolCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_ConstantProductPool *ConstantProductPoolSession) Name() (string, error) {
	return _ConstantProductPool.Contract.Name(&_ConstantProductPool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_ConstantProductPool *ConstantProductPoolCallerSession) Name() (string, error) {
	return _ConstantProductPool.Contract.Name(&_ConstantProductPool.CallOpts)
}

// NaturalBribes is a free data retrieval call binding the contract method 0xff7bd55b.
//
// Solidity: function naturalBribes() view returns(bytes32[])
func (_ConstantProductPool *ConstantProductPoolCaller) NaturalBribes(opts *bind.CallOpts) ([][32]byte, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "naturalBribes")

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// NaturalBribes is a free data retrieval call binding the contract method 0xff7bd55b.
//
// Solidity: function naturalBribes() view returns(bytes32[])
func (_ConstantProductPool *ConstantProductPoolSession) NaturalBribes() ([][32]byte, error) {
	return _ConstantProductPool.Contract.NaturalBribes(&_ConstantProductPool.CallOpts)
}

// NaturalBribes is a free data retrieval call binding the contract method 0xff7bd55b.
//
// Solidity: function naturalBribes() view returns(bytes32[])
func (_ConstantProductPool *ConstantProductPoolCallerSession) NaturalBribes() ([][32]byte, error) {
	return _ConstantProductPool.Contract.NaturalBribes(&_ConstantProductPool.CallOpts)
}

// PoolBalances is a free data retrieval call binding the contract method 0x412330bc.
//
// Solidity: function poolBalances() view returns(uint256[])
func (_ConstantProductPool *ConstantProductPoolCaller) PoolBalances(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "poolBalances")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// PoolBalances is a free data retrieval call binding the contract method 0x412330bc.
//
// Solidity: function poolBalances() view returns(uint256[])
func (_ConstantProductPool *ConstantProductPoolSession) PoolBalances() ([]*big.Int, error) {
	return _ConstantProductPool.Contract.PoolBalances(&_ConstantProductPool.CallOpts)
}

// PoolBalances is a free data retrieval call binding the contract method 0x412330bc.
//
// Solidity: function poolBalances() view returns(uint256[])
func (_ConstantProductPool *ConstantProductPoolCallerSession) PoolBalances() ([]*big.Int, error) {
	return _ConstantProductPool.Contract.PoolBalances(&_ConstantProductPool.CallOpts)
}

// PoolParams is a free data retrieval call binding the contract method 0x19706b38.
//
// Solidity: function poolParams() view returns(bytes)
func (_ConstantProductPool *ConstantProductPoolCaller) PoolParams(opts *bind.CallOpts) ([]byte, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "poolParams")

	if err != nil {
		return *new([]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)

	return out0, err

}

// PoolParams is a free data retrieval call binding the contract method 0x19706b38.
//
// Solidity: function poolParams() view returns(bytes)
func (_ConstantProductPool *ConstantProductPoolSession) PoolParams() ([]byte, error) {
	return _ConstantProductPool.Contract.PoolParams(&_ConstantProductPool.CallOpts)
}

// PoolParams is a free data retrieval call binding the contract method 0x19706b38.
//
// Solidity: function poolParams() view returns(bytes)
func (_ConstantProductPool *ConstantProductPoolCallerSession) PoolParams() ([]byte, error) {
	return _ConstantProductPool.Contract.PoolParams(&_ConstantProductPool.CallOpts)
}

// RelevantTokens is a free data retrieval call binding the contract method 0x38706d1f.
//
// Solidity: function relevantTokens() view returns(bytes32[])
func (_ConstantProductPool *ConstantProductPoolCaller) RelevantTokens(opts *bind.CallOpts) ([][32]byte, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "relevantTokens")

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// RelevantTokens is a free data retrieval call binding the contract method 0x38706d1f.
//
// Solidity: function relevantTokens() view returns(bytes32[])
func (_ConstantProductPool *ConstantProductPoolSession) RelevantTokens() ([][32]byte, error) {
	return _ConstantProductPool.Contract.RelevantTokens(&_ConstantProductPool.CallOpts)
}

// RelevantTokens is a free data retrieval call binding the contract method 0x38706d1f.
//
// Solidity: function relevantTokens() view returns(bytes32[])
func (_ConstantProductPool *ConstantProductPoolCallerSession) RelevantTokens() ([][32]byte, error) {
	return _ConstantProductPool.Contract.RelevantTokens(&_ConstantProductPool.CallOpts)
}

// Stake is a free data retrieval call binding the contract method 0x3a4b66f1.
//
// Solidity: function stake() view returns(bytes32)
func (_ConstantProductPool *ConstantProductPoolCaller) Stake(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "stake")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// Stake is a free data retrieval call binding the contract method 0x3a4b66f1.
//
// Solidity: function stake() view returns(bytes32)
func (_ConstantProductPool *ConstantProductPoolSession) Stake() ([32]byte, error) {
	return _ConstantProductPool.Contract.Stake(&_ConstantProductPool.CallOpts)
}

// Stake is a free data retrieval call binding the contract method 0x3a4b66f1.
//
// Solidity: function stake() view returns(bytes32)
func (_ConstantProductPool *ConstantProductPoolCallerSession) Stake() ([32]byte, error) {
	return _ConstantProductPool.Contract.Stake(&_ConstantProductPool.CallOpts)
}

// StakeableTokens is a free data retrieval call binding the contract method 0x165cad8d.
//
// Solidity: function stakeableTokens() view returns(bytes32[])
func (_ConstantProductPool *ConstantProductPoolCaller) StakeableTokens(opts *bind.CallOpts) ([][32]byte, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "stakeableTokens")

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// StakeableTokens is a free data retrieval call binding the contract method 0x165cad8d.
//
// Solidity: function stakeableTokens() view returns(bytes32[])
func (_ConstantProductPool *ConstantProductPoolSession) StakeableTokens() ([][32]byte, error) {
	return _ConstantProductPool.Contract.StakeableTokens(&_ConstantProductPool.CallOpts)
}

// StakeableTokens is a free data retrieval call binding the contract method 0x165cad8d.
//
// Solidity: function stakeableTokens() view returns(bytes32[])
func (_ConstantProductPool *ConstantProductPoolCallerSession) StakeableTokens() ([][32]byte, error) {
	return _ConstantProductPool.Contract.StakeableTokens(&_ConstantProductPool.CallOpts)
}

// StakedTokens is a free data retrieval call binding the contract method 0xa5b39cfb.
//
// Solidity: function stakedTokens(address user) view returns(uint256[])
func (_ConstantProductPool *ConstantProductPoolCaller) StakedTokens(opts *bind.CallOpts, user common.Address) ([]*big.Int, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "stakedTokens", user)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// StakedTokens is a free data retrieval call binding the contract method 0xa5b39cfb.
//
// Solidity: function stakedTokens(address user) view returns(uint256[])
func (_ConstantProductPool *ConstantProductPoolSession) StakedTokens(user common.Address) ([]*big.Int, error) {
	return _ConstantProductPool.Contract.StakedTokens(&_ConstantProductPool.CallOpts, user)
}

// StakedTokens is a free data retrieval call binding the contract method 0xa5b39cfb.
//
// Solidity: function stakedTokens(address user) view returns(uint256[])
func (_ConstantProductPool *ConstantProductPoolCallerSession) StakedTokens(user common.Address) ([]*big.Int, error) {
	return _ConstantProductPool.Contract.StakedTokens(&_ConstantProductPool.CallOpts, user)
}

// StakedTokens0 is a free data retrieval call binding the contract method 0xcb629009.
//
// Solidity: function stakedTokens() view returns(uint256[])
func (_ConstantProductPool *ConstantProductPoolCaller) StakedTokens0(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "stakedTokens0")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// StakedTokens0 is a free data retrieval call binding the contract method 0xcb629009.
//
// Solidity: function stakedTokens() view returns(uint256[])
func (_ConstantProductPool *ConstantProductPoolSession) StakedTokens0() ([]*big.Int, error) {
	return _ConstantProductPool.Contract.StakedTokens0(&_ConstantProductPool.CallOpts)
}

// StakedTokens0 is a free data retrieval call binding the contract method 0xcb629009.
//
// Solidity: function stakedTokens() view returns(uint256[])
func (_ConstantProductPool *ConstantProductPoolCallerSession) StakedTokens0() ([]*big.Int, error) {
	return _ConstantProductPool.Contract.StakedTokens0(&_ConstantProductPool.CallOpts)
}

// SwapType is a free data retrieval call binding the contract method 0xf38a02d0.
//
// Solidity: function swapType() view returns(string)
func (_ConstantProductPool *ConstantProductPoolCaller) SwapType(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "swapType")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// SwapType is a free data retrieval call binding the contract method 0xf38a02d0.
//
// Solidity: function swapType() view returns(string)
func (_ConstantProductPool *ConstantProductPoolSession) SwapType() (string, error) {
	return _ConstantProductPool.Contract.SwapType(&_ConstantProductPool.CallOpts)
}

// SwapType is a free data retrieval call binding the contract method 0xf38a02d0.
//
// Solidity: function swapType() view returns(string)
func (_ConstantProductPool *ConstantProductPoolCallerSession) SwapType() (string, error) {
	return _ConstantProductPool.Contract.SwapType(&_ConstantProductPool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_ConstantProductPool *ConstantProductPoolCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_ConstantProductPool *ConstantProductPoolSession) Symbol() (string, error) {
	return _ConstantProductPool.Contract.Symbol(&_ConstantProductPool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_ConstantProductPool *ConstantProductPoolCallerSession) Symbol() (string, error) {
	return _ConstantProductPool.Contract.Symbol(&_ConstantProductPool.CallOpts)
}

// TokenWeights is a free data retrieval call binding the contract method 0xf032cb2a.
//
// Solidity: function tokenWeights() view returns(uint256[])
func (_ConstantProductPool *ConstantProductPoolCaller) TokenWeights(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "tokenWeights")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// TokenWeights is a free data retrieval call binding the contract method 0xf032cb2a.
//
// Solidity: function tokenWeights() view returns(uint256[])
func (_ConstantProductPool *ConstantProductPoolSession) TokenWeights() ([]*big.Int, error) {
	return _ConstantProductPool.Contract.TokenWeights(&_ConstantProductPool.CallOpts)
}

// TokenWeights is a free data retrieval call binding the contract method 0xf032cb2a.
//
// Solidity: function tokenWeights() view returns(uint256[])
func (_ConstantProductPool *ConstantProductPoolCallerSession) TokenWeights() ([]*big.Int, error) {
	return _ConstantProductPool.Contract.TokenWeights(&_ConstantProductPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_ConstantProductPool *ConstantProductPoolCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_ConstantProductPool *ConstantProductPoolSession) TotalSupply() (*big.Int, error) {
	return _ConstantProductPool.Contract.TotalSupply(&_ConstantProductPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_ConstantProductPool *ConstantProductPoolCallerSession) TotalSupply() (*big.Int, error) {
	return _ConstantProductPool.Contract.TotalSupply(&_ConstantProductPool.CallOpts)
}

// UnderlyingTokens is a free data retrieval call binding the contract method 0x0b1150de.
//
// Solidity: function underlyingTokens(bytes32 tok) view returns(bytes32[])
func (_ConstantProductPool *ConstantProductPoolCaller) UnderlyingTokens(opts *bind.CallOpts, tok [32]byte) ([][32]byte, error) {
	var out []interface{}
	err := _ConstantProductPool.contract.Call(opts, &out, "underlyingTokens", tok)

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// UnderlyingTokens is a free data retrieval call binding the contract method 0x0b1150de.
//
// Solidity: function underlyingTokens(bytes32 tok) view returns(bytes32[])
func (_ConstantProductPool *ConstantProductPoolSession) UnderlyingTokens(tok [32]byte) ([][32]byte, error) {
	return _ConstantProductPool.Contract.UnderlyingTokens(&_ConstantProductPool.CallOpts, tok)
}

// UnderlyingTokens is a free data retrieval call binding the contract method 0x0b1150de.
//
// Solidity: function underlyingTokens(bytes32 tok) view returns(bytes32[])
func (_ConstantProductPool *ConstantProductPoolCallerSession) UnderlyingTokens(tok [32]byte) ([][32]byte, error) {
	return _ConstantProductPool.Contract.UnderlyingTokens(&_ConstantProductPool.CallOpts, tok)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_ConstantProductPool *ConstantProductPoolTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_ConstantProductPool *ConstantProductPoolSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.Approve(&_ConstantProductPool.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_ConstantProductPool *ConstantProductPoolTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.Approve(&_ConstantProductPool.TransactOpts, spender, amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address _spender, uint256 _subtractedValue) returns(bool)
func (_ConstantProductPool *ConstantProductPoolTransactor) DecreaseAllowance(opts *bind.TransactOpts, _spender common.Address, _subtractedValue *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.contract.Transact(opts, "decreaseAllowance", _spender, _subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address _spender, uint256 _subtractedValue) returns(bool)
func (_ConstantProductPool *ConstantProductPoolSession) DecreaseAllowance(_spender common.Address, _subtractedValue *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.DecreaseAllowance(&_ConstantProductPool.TransactOpts, _spender, _subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address _spender, uint256 _subtractedValue) returns(bool)
func (_ConstantProductPool *ConstantProductPoolTransactorSession) DecreaseAllowance(_spender common.Address, _subtractedValue *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.DecreaseAllowance(&_ConstantProductPool.TransactOpts, _spender, _subtractedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address _spender, uint256 _addedValue) returns(bool)
func (_ConstantProductPool *ConstantProductPoolTransactor) IncreaseAllowance(opts *bind.TransactOpts, _spender common.Address, _addedValue *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.contract.Transact(opts, "increaseAllowance", _spender, _addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address _spender, uint256 _addedValue) returns(bool)
func (_ConstantProductPool *ConstantProductPoolSession) IncreaseAllowance(_spender common.Address, _addedValue *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.IncreaseAllowance(&_ConstantProductPool.TransactOpts, _spender, _addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address _spender, uint256 _addedValue) returns(bool)
func (_ConstantProductPool *ConstantProductPoolTransactorSession) IncreaseAllowance(_spender common.Address, _addedValue *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.IncreaseAllowance(&_ConstantProductPool.TransactOpts, _spender, _addedValue)
}

// NotifyBurn is a paid mutator transaction binding the contract method 0x580f3ffd.
//
// Solidity: function notifyBurn(uint128 m) returns()
func (_ConstantProductPool *ConstantProductPoolTransactor) NotifyBurn(opts *bind.TransactOpts, m *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.contract.Transact(opts, "notifyBurn", m)
}

// NotifyBurn is a paid mutator transaction binding the contract method 0x580f3ffd.
//
// Solidity: function notifyBurn(uint128 m) returns()
func (_ConstantProductPool *ConstantProductPoolSession) NotifyBurn(m *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.NotifyBurn(&_ConstantProductPool.TransactOpts, m)
}

// NotifyBurn is a paid mutator transaction binding the contract method 0x580f3ffd.
//
// Solidity: function notifyBurn(uint128 m) returns()
func (_ConstantProductPool *ConstantProductPoolTransactorSession) NotifyBurn(m *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.NotifyBurn(&_ConstantProductPool.TransactOpts, m)
}

// NotifyMint is a paid mutator transaction binding the contract method 0xe8ef761c.
//
// Solidity: function notifyMint(uint128 m) returns()
func (_ConstantProductPool *ConstantProductPoolTransactor) NotifyMint(opts *bind.TransactOpts, m *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.contract.Transact(opts, "notifyMint", m)
}

// NotifyMint is a paid mutator transaction binding the contract method 0xe8ef761c.
//
// Solidity: function notifyMint(uint128 m) returns()
func (_ConstantProductPool *ConstantProductPoolSession) NotifyMint(m *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.NotifyMint(&_ConstantProductPool.TransactOpts, m)
}

// NotifyMint is a paid mutator transaction binding the contract method 0xe8ef761c.
//
// Solidity: function notifyMint(uint128 m) returns()
func (_ConstantProductPool *ConstantProductPoolTransactorSession) NotifyMint(m *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.NotifyMint(&_ConstantProductPool.TransactOpts, m)
}

// NotifyWithdraw is a paid mutator transaction binding the contract method 0x1f8d04dc.
//
// Solidity: function notifyWithdraw(uint128 m) returns()
func (_ConstantProductPool *ConstantProductPoolTransactor) NotifyWithdraw(opts *bind.TransactOpts, m *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.contract.Transact(opts, "notifyWithdraw", m)
}

// NotifyWithdraw is a paid mutator transaction binding the contract method 0x1f8d04dc.
//
// Solidity: function notifyWithdraw(uint128 m) returns()
func (_ConstantProductPool *ConstantProductPoolSession) NotifyWithdraw(m *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.NotifyWithdraw(&_ConstantProductPool.TransactOpts, m)
}

// NotifyWithdraw is a paid mutator transaction binding the contract method 0x1f8d04dc.
//
// Solidity: function notifyWithdraw(uint128 m) returns()
func (_ConstantProductPool *ConstantProductPoolTransactorSession) NotifyWithdraw(m *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.NotifyWithdraw(&_ConstantProductPool.TransactOpts, m)
}

// SetFeeToZero is a paid mutator transaction binding the contract method 0x6b35b93d.
//
// Solidity: function setFeeToZero() returns()
func (_ConstantProductPool *ConstantProductPoolTransactor) SetFeeToZero(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ConstantProductPool.contract.Transact(opts, "setFeeToZero")
}

// SetFeeToZero is a paid mutator transaction binding the contract method 0x6b35b93d.
//
// Solidity: function setFeeToZero() returns()
func (_ConstantProductPool *ConstantProductPoolSession) SetFeeToZero() (*types.Transaction, error) {
	return _ConstantProductPool.Contract.SetFeeToZero(&_ConstantProductPool.TransactOpts)
}

// SetFeeToZero is a paid mutator transaction binding the contract method 0x6b35b93d.
//
// Solidity: function setFeeToZero() returns()
func (_ConstantProductPool *ConstantProductPoolTransactorSession) SetFeeToZero() (*types.Transaction, error) {
	return _ConstantProductPool.Contract.SetFeeToZero(&_ConstantProductPool.TransactOpts)
}

// SetParam is a paid mutator transaction binding the contract method 0x36f2fa68.
//
// Solidity: function setParam(uint256 fee1e9_, uint256 decayRate_) returns()
func (_ConstantProductPool *ConstantProductPoolTransactor) SetParam(opts *bind.TransactOpts, fee1e9_ *big.Int, decayRate_ *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.contract.Transact(opts, "setParam", fee1e9_, decayRate_)
}

// SetParam is a paid mutator transaction binding the contract method 0x36f2fa68.
//
// Solidity: function setParam(uint256 fee1e9_, uint256 decayRate_) returns()
func (_ConstantProductPool *ConstantProductPoolSession) SetParam(fee1e9_ *big.Int, decayRate_ *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.SetParam(&_ConstantProductPool.TransactOpts, fee1e9_, decayRate_)
}

// SetParam is a paid mutator transaction binding the contract method 0x36f2fa68.
//
// Solidity: function setParam(uint256 fee1e9_, uint256 decayRate_) returns()
func (_ConstantProductPool *ConstantProductPoolTransactorSession) SetParam(fee1e9_ *big.Int, decayRate_ *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.SetParam(&_ConstantProductPool.TransactOpts, fee1e9_, decayRate_)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_ConstantProductPool *ConstantProductPoolTransactor) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.contract.Transact(opts, "transfer", to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_ConstantProductPool *ConstantProductPoolSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.Transfer(&_ConstantProductPool.TransactOpts, to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_ConstantProductPool *ConstantProductPoolTransactorSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.Transfer(&_ConstantProductPool.TransactOpts, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_ConstantProductPool *ConstantProductPoolTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.contract.Transact(opts, "transferFrom", from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_ConstantProductPool *ConstantProductPoolSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.TransferFrom(&_ConstantProductPool.TransactOpts, from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_ConstantProductPool *ConstantProductPoolTransactorSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.TransferFrom(&_ConstantProductPool.TransactOpts, from, to, amount)
}

// VelocoreBribe is a paid mutator transaction binding the contract method 0x376fc5bf.
//
// Solidity: function velocore__bribe(address gauge, uint256 elapsed) returns(bytes32[] bribeTokens, int128[] deltaGauge, int128[] deltaPool, int128[] deltaExternal)
func (_ConstantProductPool *ConstantProductPoolTransactor) VelocoreBribe(opts *bind.TransactOpts, gauge common.Address, elapsed *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.contract.Transact(opts, "velocore__bribe", gauge, elapsed)
}

// VelocoreBribe is a paid mutator transaction binding the contract method 0x376fc5bf.
//
// Solidity: function velocore__bribe(address gauge, uint256 elapsed) returns(bytes32[] bribeTokens, int128[] deltaGauge, int128[] deltaPool, int128[] deltaExternal)
func (_ConstantProductPool *ConstantProductPoolSession) VelocoreBribe(gauge common.Address, elapsed *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.VelocoreBribe(&_ConstantProductPool.TransactOpts, gauge, elapsed)
}

// VelocoreBribe is a paid mutator transaction binding the contract method 0x376fc5bf.
//
// Solidity: function velocore__bribe(address gauge, uint256 elapsed) returns(bytes32[] bribeTokens, int128[] deltaGauge, int128[] deltaPool, int128[] deltaExternal)
func (_ConstantProductPool *ConstantProductPoolTransactorSession) VelocoreBribe(gauge common.Address, elapsed *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.VelocoreBribe(&_ConstantProductPool.TransactOpts, gauge, elapsed)
}

// VelocoreEmission is a paid mutator transaction binding the contract method 0x781c3800.
//
// Solidity: function velocore__emission(uint256 newEmissions) returns()
func (_ConstantProductPool *ConstantProductPoolTransactor) VelocoreEmission(opts *bind.TransactOpts, newEmissions *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.contract.Transact(opts, "velocore__emission", newEmissions)
}

// VelocoreEmission is a paid mutator transaction binding the contract method 0x781c3800.
//
// Solidity: function velocore__emission(uint256 newEmissions) returns()
func (_ConstantProductPool *ConstantProductPoolSession) VelocoreEmission(newEmissions *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.VelocoreEmission(&_ConstantProductPool.TransactOpts, newEmissions)
}

// VelocoreEmission is a paid mutator transaction binding the contract method 0x781c3800.
//
// Solidity: function velocore__emission(uint256 newEmissions) returns()
func (_ConstantProductPool *ConstantProductPoolTransactorSession) VelocoreEmission(newEmissions *big.Int) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.VelocoreEmission(&_ConstantProductPool.TransactOpts, newEmissions)
}

// VelocoreExecute is a paid mutator transaction binding the contract method 0xec378808.
//
// Solidity: function velocore__execute(address , bytes32[] tokens, int128[] r, bytes data) returns(int128[], int128[])
func (_ConstantProductPool *ConstantProductPoolTransactor) VelocoreExecute(opts *bind.TransactOpts, arg0 common.Address, tokens [][32]byte, r []*big.Int, data []byte) (*types.Transaction, error) {
	return _ConstantProductPool.contract.Transact(opts, "velocore__execute", arg0, tokens, r, data)
}

// VelocoreExecute is a paid mutator transaction binding the contract method 0xec378808.
//
// Solidity: function velocore__execute(address , bytes32[] tokens, int128[] r, bytes data) returns(int128[], int128[])
func (_ConstantProductPool *ConstantProductPoolSession) VelocoreExecute(arg0 common.Address, tokens [][32]byte, r []*big.Int, data []byte) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.VelocoreExecute(&_ConstantProductPool.TransactOpts, arg0, tokens, r, data)
}

// VelocoreExecute is a paid mutator transaction binding the contract method 0xec378808.
//
// Solidity: function velocore__execute(address , bytes32[] tokens, int128[] r, bytes data) returns(int128[], int128[])
func (_ConstantProductPool *ConstantProductPoolTransactorSession) VelocoreExecute(arg0 common.Address, tokens [][32]byte, r []*big.Int, data []byte) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.VelocoreExecute(&_ConstantProductPool.TransactOpts, arg0, tokens, r, data)
}

// VelocoreGauge is a paid mutator transaction binding the contract method 0x20e5fe3e.
//
// Solidity: function velocore__gauge(address user, bytes32[] tokens, int128[] amounts, bytes ) returns(int128[] deltaGauge, int128[] deltaPool)
func (_ConstantProductPool *ConstantProductPoolTransactor) VelocoreGauge(opts *bind.TransactOpts, user common.Address, tokens [][32]byte, amounts []*big.Int, arg3 []byte) (*types.Transaction, error) {
	return _ConstantProductPool.contract.Transact(opts, "velocore__gauge", user, tokens, amounts, arg3)
}

// VelocoreGauge is a paid mutator transaction binding the contract method 0x20e5fe3e.
//
// Solidity: function velocore__gauge(address user, bytes32[] tokens, int128[] amounts, bytes ) returns(int128[] deltaGauge, int128[] deltaPool)
func (_ConstantProductPool *ConstantProductPoolSession) VelocoreGauge(user common.Address, tokens [][32]byte, amounts []*big.Int, arg3 []byte) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.VelocoreGauge(&_ConstantProductPool.TransactOpts, user, tokens, amounts, arg3)
}

// VelocoreGauge is a paid mutator transaction binding the contract method 0x20e5fe3e.
//
// Solidity: function velocore__gauge(address user, bytes32[] tokens, int128[] amounts, bytes ) returns(int128[] deltaGauge, int128[] deltaPool)
func (_ConstantProductPool *ConstantProductPoolTransactorSession) VelocoreGauge(user common.Address, tokens [][32]byte, amounts []*big.Int, arg3 []byte) (*types.Transaction, error) {
	return _ConstantProductPool.Contract.VelocoreGauge(&_ConstantProductPool.TransactOpts, user, tokens, amounts, arg3)
}

// ConstantProductPoolApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the ConstantProductPool contract.
type ConstantProductPoolApprovalIterator struct {
	Event *ConstantProductPoolApproval // Event containing the contract specifics and raw log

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
func (it *ConstantProductPoolApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConstantProductPoolApproval)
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
		it.Event = new(ConstantProductPoolApproval)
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
func (it *ConstantProductPoolApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConstantProductPoolApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConstantProductPoolApproval represents a Approval event raised by the ConstantProductPool contract.
type ConstantProductPoolApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_ConstantProductPool *ConstantProductPoolFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*ConstantProductPoolApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _ConstantProductPool.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &ConstantProductPoolApprovalIterator{contract: _ConstantProductPool.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_ConstantProductPool *ConstantProductPoolFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *ConstantProductPoolApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _ConstantProductPool.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConstantProductPoolApproval)
				if err := _ConstantProductPool.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_ConstantProductPool *ConstantProductPoolFilterer) ParseApproval(log types.Log) (*ConstantProductPoolApproval, error) {
	event := new(ConstantProductPoolApproval)
	if err := _ConstantProductPool.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConstantProductPoolDecayChangedIterator is returned from FilterDecayChanged and is used to iterate over the raw logs and unpacked data for DecayChanged events raised by the ConstantProductPool contract.
type ConstantProductPoolDecayChangedIterator struct {
	Event *ConstantProductPoolDecayChanged // Event containing the contract specifics and raw log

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
func (it *ConstantProductPoolDecayChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConstantProductPoolDecayChanged)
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
		it.Event = new(ConstantProductPoolDecayChanged)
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
func (it *ConstantProductPoolDecayChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConstantProductPoolDecayChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConstantProductPoolDecayChanged represents a DecayChanged event raised by the ConstantProductPool contract.
type ConstantProductPoolDecayChanged struct {
	Decay *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterDecayChanged is a free log retrieval operation binding the contract event 0x78e0b45656b8fb6065c79a36aeaf92fbf473dc06966bb96e5fe995247e887503.
//
// Solidity: event DecayChanged(uint256 decay)
func (_ConstantProductPool *ConstantProductPoolFilterer) FilterDecayChanged(opts *bind.FilterOpts) (*ConstantProductPoolDecayChangedIterator, error) {

	logs, sub, err := _ConstantProductPool.contract.FilterLogs(opts, "DecayChanged")
	if err != nil {
		return nil, err
	}
	return &ConstantProductPoolDecayChangedIterator{contract: _ConstantProductPool.contract, event: "DecayChanged", logs: logs, sub: sub}, nil
}

// WatchDecayChanged is a free log subscription operation binding the contract event 0x78e0b45656b8fb6065c79a36aeaf92fbf473dc06966bb96e5fe995247e887503.
//
// Solidity: event DecayChanged(uint256 decay)
func (_ConstantProductPool *ConstantProductPoolFilterer) WatchDecayChanged(opts *bind.WatchOpts, sink chan<- *ConstantProductPoolDecayChanged) (event.Subscription, error) {

	logs, sub, err := _ConstantProductPool.contract.WatchLogs(opts, "DecayChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConstantProductPoolDecayChanged)
				if err := _ConstantProductPool.contract.UnpackLog(event, "DecayChanged", log); err != nil {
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

// ParseDecayChanged is a log parse operation binding the contract event 0x78e0b45656b8fb6065c79a36aeaf92fbf473dc06966bb96e5fe995247e887503.
//
// Solidity: event DecayChanged(uint256 decay)
func (_ConstantProductPool *ConstantProductPoolFilterer) ParseDecayChanged(log types.Log) (*ConstantProductPoolDecayChanged, error) {
	event := new(ConstantProductPoolDecayChanged)
	if err := _ConstantProductPool.contract.UnpackLog(event, "DecayChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConstantProductPoolFeeChangedIterator is returned from FilterFeeChanged and is used to iterate over the raw logs and unpacked data for FeeChanged events raised by the ConstantProductPool contract.
type ConstantProductPoolFeeChangedIterator struct {
	Event *ConstantProductPoolFeeChanged // Event containing the contract specifics and raw log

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
func (it *ConstantProductPoolFeeChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConstantProductPoolFeeChanged)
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
		it.Event = new(ConstantProductPoolFeeChanged)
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
func (it *ConstantProductPoolFeeChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConstantProductPoolFeeChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConstantProductPoolFeeChanged represents a FeeChanged event raised by the ConstantProductPool contract.
type ConstantProductPoolFeeChanged struct {
	Fee1e18 *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterFeeChanged is a free log retrieval operation binding the contract event 0x6bbc57480a46553fa4d156ce702beef5f3ad66303b0ed1a5d4cb44966c6584c3.
//
// Solidity: event FeeChanged(uint256 fee1e18)
func (_ConstantProductPool *ConstantProductPoolFilterer) FilterFeeChanged(opts *bind.FilterOpts) (*ConstantProductPoolFeeChangedIterator, error) {

	logs, sub, err := _ConstantProductPool.contract.FilterLogs(opts, "FeeChanged")
	if err != nil {
		return nil, err
	}
	return &ConstantProductPoolFeeChangedIterator{contract: _ConstantProductPool.contract, event: "FeeChanged", logs: logs, sub: sub}, nil
}

// WatchFeeChanged is a free log subscription operation binding the contract event 0x6bbc57480a46553fa4d156ce702beef5f3ad66303b0ed1a5d4cb44966c6584c3.
//
// Solidity: event FeeChanged(uint256 fee1e18)
func (_ConstantProductPool *ConstantProductPoolFilterer) WatchFeeChanged(opts *bind.WatchOpts, sink chan<- *ConstantProductPoolFeeChanged) (event.Subscription, error) {

	logs, sub, err := _ConstantProductPool.contract.WatchLogs(opts, "FeeChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConstantProductPoolFeeChanged)
				if err := _ConstantProductPool.contract.UnpackLog(event, "FeeChanged", log); err != nil {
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

// ParseFeeChanged is a log parse operation binding the contract event 0x6bbc57480a46553fa4d156ce702beef5f3ad66303b0ed1a5d4cb44966c6584c3.
//
// Solidity: event FeeChanged(uint256 fee1e18)
func (_ConstantProductPool *ConstantProductPoolFilterer) ParseFeeChanged(log types.Log) (*ConstantProductPoolFeeChanged, error) {
	event := new(ConstantProductPoolFeeChanged)
	if err := _ConstantProductPool.contract.UnpackLog(event, "FeeChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConstantProductPoolTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the ConstantProductPool contract.
type ConstantProductPoolTransferIterator struct {
	Event *ConstantProductPoolTransfer // Event containing the contract specifics and raw log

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
func (it *ConstantProductPoolTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConstantProductPoolTransfer)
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
		it.Event = new(ConstantProductPoolTransfer)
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
func (it *ConstantProductPoolTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConstantProductPoolTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConstantProductPoolTransfer represents a Transfer event raised by the ConstantProductPool contract.
type ConstantProductPoolTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_ConstantProductPool *ConstantProductPoolFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*ConstantProductPoolTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _ConstantProductPool.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &ConstantProductPoolTransferIterator{contract: _ConstantProductPool.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_ConstantProductPool *ConstantProductPoolFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *ConstantProductPoolTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _ConstantProductPool.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConstantProductPoolTransfer)
				if err := _ConstantProductPool.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_ConstantProductPool *ConstantProductPoolFilterer) ParseTransfer(log types.Log) (*ConstantProductPoolTransfer, error) {
	event := new(ConstantProductPoolTransfer)
	if err := _ConstantProductPool.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
