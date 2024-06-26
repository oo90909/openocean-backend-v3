// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package algebra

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

// AlgebraQuoterMetaData contains all meta data concerning the AlgebraQuoter contract.
var AlgebraQuoterMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_WNativeToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_poolDeployer\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"WNativeToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"amount0Delta\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"amount1Delta\",\"type\":\"int256\"},{\"internalType\":\"bytes\",\"name\":\"path\",\"type\":\"bytes\"}],\"name\":\"algebraSwapCallback\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"factory\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolDeployer\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"path\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"}],\"name\":\"quoteExactInput\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint16[]\",\"name\":\"fees\",\"type\":\"uint16[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint160\",\"name\":\"limitSqrtPrice\",\"type\":\"uint160\"}],\"name\":\"quoteExactInputSingle\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint16\",\"name\":\"fee\",\"type\":\"uint16\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"path\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"name\":\"quoteExactOutput\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint16[]\",\"name\":\"fees\",\"type\":\"uint16[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint160\",\"name\":\"limitSqrtPrice\",\"type\":\"uint160\"}],\"name\":\"quoteExactOutputSingle\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint16\",\"name\":\"fee\",\"type\":\"uint16\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// AlgebraQuoterABI is the input ABI used to generate the binding from.
// Deprecated: Use AlgebraQuoterMetaData.ABI instead.
var AlgebraQuoterABI = AlgebraQuoterMetaData.ABI

// AlgebraQuoter is an auto generated Go binding around an Ethereum contract.
type AlgebraQuoter struct {
	AlgebraQuoterCaller     // Read-only binding to the contract
	AlgebraQuoterTransactor // Write-only binding to the contract
	AlgebraQuoterFilterer   // Log filterer for contract events
}

// AlgebraQuoterCaller is an auto generated read-only Go binding around an Ethereum contract.
type AlgebraQuoterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AlgebraQuoterTransactor is an auto generated write-only Go binding around an Ethereum contract.
type AlgebraQuoterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AlgebraQuoterFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AlgebraQuoterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AlgebraQuoterSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AlgebraQuoterSession struct {
	Contract     *AlgebraQuoter    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// AlgebraQuoterCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AlgebraQuoterCallerSession struct {
	Contract *AlgebraQuoterCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// AlgebraQuoterTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AlgebraQuoterTransactorSession struct {
	Contract     *AlgebraQuoterTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// AlgebraQuoterRaw is an auto generated low-level Go binding around an Ethereum contract.
type AlgebraQuoterRaw struct {
	Contract *AlgebraQuoter // Generic contract binding to access the raw methods on
}

// AlgebraQuoterCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AlgebraQuoterCallerRaw struct {
	Contract *AlgebraQuoterCaller // Generic read-only contract binding to access the raw methods on
}

// AlgebraQuoterTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AlgebraQuoterTransactorRaw struct {
	Contract *AlgebraQuoterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewAlgebraQuoter creates a new instance of AlgebraQuoter, bound to a specific deployed contract.
func NewAlgebraQuoter(address common.Address, backend bind.ContractBackend) (*AlgebraQuoter, error) {
	contract, err := bindAlgebraQuoter(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &AlgebraQuoter{AlgebraQuoterCaller: AlgebraQuoterCaller{contract: contract}, AlgebraQuoterTransactor: AlgebraQuoterTransactor{contract: contract}, AlgebraQuoterFilterer: AlgebraQuoterFilterer{contract: contract}}, nil
}

// NewAlgebraQuoterCaller creates a new read-only instance of AlgebraQuoter, bound to a specific deployed contract.
func NewAlgebraQuoterCaller(address common.Address, caller bind.ContractCaller) (*AlgebraQuoterCaller, error) {
	contract, err := bindAlgebraQuoter(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AlgebraQuoterCaller{contract: contract}, nil
}

// NewAlgebraQuoterTransactor creates a new write-only instance of AlgebraQuoter, bound to a specific deployed contract.
func NewAlgebraQuoterTransactor(address common.Address, transactor bind.ContractTransactor) (*AlgebraQuoterTransactor, error) {
	contract, err := bindAlgebraQuoter(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AlgebraQuoterTransactor{contract: contract}, nil
}

// NewAlgebraQuoterFilterer creates a new log filterer instance of AlgebraQuoter, bound to a specific deployed contract.
func NewAlgebraQuoterFilterer(address common.Address, filterer bind.ContractFilterer) (*AlgebraQuoterFilterer, error) {
	contract, err := bindAlgebraQuoter(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AlgebraQuoterFilterer{contract: contract}, nil
}

// bindAlgebraQuoter binds a generic wrapper to an already deployed contract.
func bindAlgebraQuoter(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AlgebraQuoterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AlgebraQuoter *AlgebraQuoterRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AlgebraQuoter.Contract.AlgebraQuoterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AlgebraQuoter *AlgebraQuoterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AlgebraQuoter.Contract.AlgebraQuoterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AlgebraQuoter *AlgebraQuoterRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AlgebraQuoter.Contract.AlgebraQuoterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AlgebraQuoter *AlgebraQuoterCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AlgebraQuoter.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AlgebraQuoter *AlgebraQuoterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AlgebraQuoter.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AlgebraQuoter *AlgebraQuoterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AlgebraQuoter.Contract.contract.Transact(opts, method, params...)
}

// WNativeToken is a free data retrieval call binding the contract method 0x8af3ac85.
//
// Solidity: function WNativeToken() view returns(address)
func (_AlgebraQuoter *AlgebraQuoterCaller) WNativeToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AlgebraQuoter.contract.Call(opts, &out, "WNativeToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WNativeToken is a free data retrieval call binding the contract method 0x8af3ac85.
//
// Solidity: function WNativeToken() view returns(address)
func (_AlgebraQuoter *AlgebraQuoterSession) WNativeToken() (common.Address, error) {
	return _AlgebraQuoter.Contract.WNativeToken(&_AlgebraQuoter.CallOpts)
}

// WNativeToken is a free data retrieval call binding the contract method 0x8af3ac85.
//
// Solidity: function WNativeToken() view returns(address)
func (_AlgebraQuoter *AlgebraQuoterCallerSession) WNativeToken() (common.Address, error) {
	return _AlgebraQuoter.Contract.WNativeToken(&_AlgebraQuoter.CallOpts)
}

// AlgebraSwapCallback is a free data retrieval call binding the contract method 0x2c8958f6.
//
// Solidity: function algebraSwapCallback(int256 amount0Delta, int256 amount1Delta, bytes path) view returns()
func (_AlgebraQuoter *AlgebraQuoterCaller) AlgebraSwapCallback(opts *bind.CallOpts, amount0Delta *big.Int, amount1Delta *big.Int, path []byte) error {
	var out []interface{}
	err := _AlgebraQuoter.contract.Call(opts, &out, "algebraSwapCallback", amount0Delta, amount1Delta, path)

	if err != nil {
		return err
	}

	return err

}

// AlgebraSwapCallback is a free data retrieval call binding the contract method 0x2c8958f6.
//
// Solidity: function algebraSwapCallback(int256 amount0Delta, int256 amount1Delta, bytes path) view returns()
func (_AlgebraQuoter *AlgebraQuoterSession) AlgebraSwapCallback(amount0Delta *big.Int, amount1Delta *big.Int, path []byte) error {
	return _AlgebraQuoter.Contract.AlgebraSwapCallback(&_AlgebraQuoter.CallOpts, amount0Delta, amount1Delta, path)
}

// AlgebraSwapCallback is a free data retrieval call binding the contract method 0x2c8958f6.
//
// Solidity: function algebraSwapCallback(int256 amount0Delta, int256 amount1Delta, bytes path) view returns()
func (_AlgebraQuoter *AlgebraQuoterCallerSession) AlgebraSwapCallback(amount0Delta *big.Int, amount1Delta *big.Int, path []byte) error {
	return _AlgebraQuoter.Contract.AlgebraSwapCallback(&_AlgebraQuoter.CallOpts, amount0Delta, amount1Delta, path)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_AlgebraQuoter *AlgebraQuoterCaller) Factory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AlgebraQuoter.contract.Call(opts, &out, "factory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_AlgebraQuoter *AlgebraQuoterSession) Factory() (common.Address, error) {
	return _AlgebraQuoter.Contract.Factory(&_AlgebraQuoter.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_AlgebraQuoter *AlgebraQuoterCallerSession) Factory() (common.Address, error) {
	return _AlgebraQuoter.Contract.Factory(&_AlgebraQuoter.CallOpts)
}

// PoolDeployer is a free data retrieval call binding the contract method 0x3119049a.
//
// Solidity: function poolDeployer() view returns(address)
func (_AlgebraQuoter *AlgebraQuoterCaller) PoolDeployer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AlgebraQuoter.contract.Call(opts, &out, "poolDeployer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PoolDeployer is a free data retrieval call binding the contract method 0x3119049a.
//
// Solidity: function poolDeployer() view returns(address)
func (_AlgebraQuoter *AlgebraQuoterSession) PoolDeployer() (common.Address, error) {
	return _AlgebraQuoter.Contract.PoolDeployer(&_AlgebraQuoter.CallOpts)
}

// PoolDeployer is a free data retrieval call binding the contract method 0x3119049a.
//
// Solidity: function poolDeployer() view returns(address)
func (_AlgebraQuoter *AlgebraQuoterCallerSession) PoolDeployer() (common.Address, error) {
	return _AlgebraQuoter.Contract.PoolDeployer(&_AlgebraQuoter.CallOpts)
}

// QuoteExactInput is a paid mutator transaction binding the contract method 0xcdca1753.
//
// Solidity: function quoteExactInput(bytes path, uint256 amountIn) returns(uint256 amountOut, uint16[] fees)
func (_AlgebraQuoter *AlgebraQuoterTransactor) QuoteExactInput(opts *bind.TransactOpts, path []byte, amountIn *big.Int) (*types.Transaction, error) {
	return _AlgebraQuoter.contract.Transact(opts, "quoteExactInput", path, amountIn)
}

// QuoteExactInput is a paid mutator transaction binding the contract method 0xcdca1753.
//
// Solidity: function quoteExactInput(bytes path, uint256 amountIn) returns(uint256 amountOut, uint16[] fees)
func (_AlgebraQuoter *AlgebraQuoterSession) QuoteExactInput(path []byte, amountIn *big.Int) (*types.Transaction, error) {
	return _AlgebraQuoter.Contract.QuoteExactInput(&_AlgebraQuoter.TransactOpts, path, amountIn)
}

// QuoteExactInput is a paid mutator transaction binding the contract method 0xcdca1753.
//
// Solidity: function quoteExactInput(bytes path, uint256 amountIn) returns(uint256 amountOut, uint16[] fees)
func (_AlgebraQuoter *AlgebraQuoterTransactorSession) QuoteExactInput(path []byte, amountIn *big.Int) (*types.Transaction, error) {
	return _AlgebraQuoter.Contract.QuoteExactInput(&_AlgebraQuoter.TransactOpts, path, amountIn)
}

// QuoteExactInputSingle is a paid mutator transaction binding the contract method 0x2d9ebd1d.
//
// Solidity: function quoteExactInputSingle(address tokenIn, address tokenOut, uint256 amountIn, uint160 limitSqrtPrice) returns(uint256 amountOut, uint16 fee)
func (_AlgebraQuoter *AlgebraQuoterTransactor) QuoteExactInputSingle(opts *bind.TransactOpts, tokenIn common.Address, tokenOut common.Address, amountIn *big.Int, limitSqrtPrice *big.Int) (*types.Transaction, error) {
	return _AlgebraQuoter.contract.Transact(opts, "quoteExactInputSingle", tokenIn, tokenOut, amountIn, limitSqrtPrice)
}

// QuoteExactInputSingle is a paid mutator transaction binding the contract method 0x2d9ebd1d.
//
// Solidity: function quoteExactInputSingle(address tokenIn, address tokenOut, uint256 amountIn, uint160 limitSqrtPrice) returns(uint256 amountOut, uint16 fee)
func (_AlgebraQuoter *AlgebraQuoterSession) QuoteExactInputSingle(tokenIn common.Address, tokenOut common.Address, amountIn *big.Int, limitSqrtPrice *big.Int) (*types.Transaction, error) {
	return _AlgebraQuoter.Contract.QuoteExactInputSingle(&_AlgebraQuoter.TransactOpts, tokenIn, tokenOut, amountIn, limitSqrtPrice)
}

// QuoteExactInputSingle is a paid mutator transaction binding the contract method 0x2d9ebd1d.
//
// Solidity: function quoteExactInputSingle(address tokenIn, address tokenOut, uint256 amountIn, uint160 limitSqrtPrice) returns(uint256 amountOut, uint16 fee)
func (_AlgebraQuoter *AlgebraQuoterTransactorSession) QuoteExactInputSingle(tokenIn common.Address, tokenOut common.Address, amountIn *big.Int, limitSqrtPrice *big.Int) (*types.Transaction, error) {
	return _AlgebraQuoter.Contract.QuoteExactInputSingle(&_AlgebraQuoter.TransactOpts, tokenIn, tokenOut, amountIn, limitSqrtPrice)
}

// QuoteExactOutput is a paid mutator transaction binding the contract method 0x2f80bb1d.
//
// Solidity: function quoteExactOutput(bytes path, uint256 amountOut) returns(uint256 amountIn, uint16[] fees)
func (_AlgebraQuoter *AlgebraQuoterTransactor) QuoteExactOutput(opts *bind.TransactOpts, path []byte, amountOut *big.Int) (*types.Transaction, error) {
	return _AlgebraQuoter.contract.Transact(opts, "quoteExactOutput", path, amountOut)
}

// QuoteExactOutput is a paid mutator transaction binding the contract method 0x2f80bb1d.
//
// Solidity: function quoteExactOutput(bytes path, uint256 amountOut) returns(uint256 amountIn, uint16[] fees)
func (_AlgebraQuoter *AlgebraQuoterSession) QuoteExactOutput(path []byte, amountOut *big.Int) (*types.Transaction, error) {
	return _AlgebraQuoter.Contract.QuoteExactOutput(&_AlgebraQuoter.TransactOpts, path, amountOut)
}

// QuoteExactOutput is a paid mutator transaction binding the contract method 0x2f80bb1d.
//
// Solidity: function quoteExactOutput(bytes path, uint256 amountOut) returns(uint256 amountIn, uint16[] fees)
func (_AlgebraQuoter *AlgebraQuoterTransactorSession) QuoteExactOutput(path []byte, amountOut *big.Int) (*types.Transaction, error) {
	return _AlgebraQuoter.Contract.QuoteExactOutput(&_AlgebraQuoter.TransactOpts, path, amountOut)
}

// QuoteExactOutputSingle is a paid mutator transaction binding the contract method 0x9e73c81d.
//
// Solidity: function quoteExactOutputSingle(address tokenIn, address tokenOut, uint256 amountOut, uint160 limitSqrtPrice) returns(uint256 amountIn, uint16 fee)
func (_AlgebraQuoter *AlgebraQuoterTransactor) QuoteExactOutputSingle(opts *bind.TransactOpts, tokenIn common.Address, tokenOut common.Address, amountOut *big.Int, limitSqrtPrice *big.Int) (*types.Transaction, error) {
	return _AlgebraQuoter.contract.Transact(opts, "quoteExactOutputSingle", tokenIn, tokenOut, amountOut, limitSqrtPrice)
}

// QuoteExactOutputSingle is a paid mutator transaction binding the contract method 0x9e73c81d.
//
// Solidity: function quoteExactOutputSingle(address tokenIn, address tokenOut, uint256 amountOut, uint160 limitSqrtPrice) returns(uint256 amountIn, uint16 fee)
func (_AlgebraQuoter *AlgebraQuoterSession) QuoteExactOutputSingle(tokenIn common.Address, tokenOut common.Address, amountOut *big.Int, limitSqrtPrice *big.Int) (*types.Transaction, error) {
	return _AlgebraQuoter.Contract.QuoteExactOutputSingle(&_AlgebraQuoter.TransactOpts, tokenIn, tokenOut, amountOut, limitSqrtPrice)
}

// QuoteExactOutputSingle is a paid mutator transaction binding the contract method 0x9e73c81d.
//
// Solidity: function quoteExactOutputSingle(address tokenIn, address tokenOut, uint256 amountOut, uint160 limitSqrtPrice) returns(uint256 amountIn, uint16 fee)
func (_AlgebraQuoter *AlgebraQuoterTransactorSession) QuoteExactOutputSingle(tokenIn common.Address, tokenOut common.Address, amountOut *big.Int, limitSqrtPrice *big.Int) (*types.Transaction, error) {
	return _AlgebraQuoter.Contract.QuoteExactOutputSingle(&_AlgebraQuoter.TransactOpts, tokenIn, tokenOut, amountOut, limitSqrtPrice)
}
