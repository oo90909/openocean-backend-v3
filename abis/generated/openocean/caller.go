// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package openocean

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

// IOpenOceanCallerCallDescription is an auto generated low-level Go binding around an user-defined struct.
type IOpenOceanCallerCallDescription struct {
	Target   *big.Int
	GasLimit *big.Int
	Value    *big.Int
	Data     []byte
}

// OpenOceanCallerMetaData contains all meta data concerning the OpenOceanCaller contract.
var OpenOceanCallerMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"amount0Delta\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"amount1Delta\",\"type\":\"int256\"},{\"internalType\":\"bytes\",\"name\":\"callback\",\"type\":\"bytes\"}],\"name\":\"algebraSwapCallback\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"daiAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"psm\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"gemDecimals\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"name\":\"buyGemByDaiAmount\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"}],\"name\":\"dmmSwap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"pool\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"fraxSwap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"zeroForOne\",\"type\":\"bool\"},{\"internalType\":\"int128\",\"name\":\"amount\",\"type\":\"int128\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"path\",\"type\":\"bytes\"}],\"name\":\"izumiSwap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"zeroForOne\",\"type\":\"bool\"},{\"internalType\":\"int256\",\"name\":\"amount\",\"type\":\"int256\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"path\",\"type\":\"bytes\"}],\"name\":\"kyberElasticSwap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"zeroForOne\",\"type\":\"bool\"},{\"internalType\":\"int256\",\"name\":\"amount\",\"type\":\"int256\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"path\",\"type\":\"bytes\"}],\"name\":\"maverickV1Swap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"distribution\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"target\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"gasLimit\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"internalType\":\"structIOpenOceanCaller.CallDescription[]\",\"name\":\"descs\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amountBiases\",\"type\":\"uint256[]\"}],\"name\":\"multiDistributionCall\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"amount0Delta\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"amount1Delta\",\"type\":\"int256\"},{\"internalType\":\"bytes\",\"name\":\"callback\",\"type\":\"bytes\"}],\"name\":\"pancakeV3SwapCallback\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"safeApprove\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"addresspayable\",\"name\":\"target\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"safeTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"distribution\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"target\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"gasLimit\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"internalType\":\"structIOpenOceanCaller.CallDescription\",\"name\":\"desc\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"amountBias\",\"type\":\"uint256\"}],\"name\":\"singleDistributionCall\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"pool\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"solidlySwap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountToPay\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"callback\",\"type\":\"bytes\"}],\"name\":\"swapCallback\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"deltaQty0\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"deltaQty1\",\"type\":\"int256\"},{\"internalType\":\"bytes\",\"name\":\"callback\",\"type\":\"bytes\"}],\"name\":\"swapCallback\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"y\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swapX2YCallback\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"y\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swapY2XCallback\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"pool\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"uniswapV2Swap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"zeroForOne\",\"type\":\"bool\"},{\"internalType\":\"int256\",\"name\":\"amount\",\"type\":\"int256\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"path\",\"type\":\"bytes\"}],\"name\":\"uniswapV3Swap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"amount0Delta\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"amount1Delta\",\"type\":\"int256\"},{\"internalType\":\"bytes\",\"name\":\"callback\",\"type\":\"bytes\"}],\"name\":\"uniswapV3SwapCallback\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"target\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"gasLimit\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"internalType\":\"structIOpenOceanCaller.CallDescription\",\"name\":\"desc\",\"type\":\"tuple\"}],\"name\":\"makeCall\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"target\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"gasLimit\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"internalType\":\"structIOpenOceanCaller.CallDescription[]\",\"name\":\"desc\",\"type\":\"tuple[]\"}],\"name\":\"makeCalls\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"addresspayable\",\"name\":\"collector\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountWithRatio\",\"type\":\"uint256\"}],\"name\":\"collectSlippage\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// OpenOceanCallerABI is the input ABI used to generate the binding from.
// Deprecated: Use OpenOceanCallerMetaData.ABI instead.
var OpenOceanCallerABI = OpenOceanCallerMetaData.ABI

// OpenOceanCaller is an auto generated Go binding around an Ethereum contract.
type OpenOceanCaller struct {
	OpenOceanCallerCaller     // Read-only binding to the contract
	OpenOceanCallerTransactor // Write-only binding to the contract
	OpenOceanCallerFilterer   // Log filterer for contract events
}

// OpenOceanCallerCaller is an auto generated read-only Go binding around an Ethereum contract.
type OpenOceanCallerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OpenOceanCallerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type OpenOceanCallerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OpenOceanCallerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type OpenOceanCallerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OpenOceanCallerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type OpenOceanCallerSession struct {
	Contract     *OpenOceanCaller  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// OpenOceanCallerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type OpenOceanCallerCallerSession struct {
	Contract *OpenOceanCallerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// OpenOceanCallerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type OpenOceanCallerTransactorSession struct {
	Contract     *OpenOceanCallerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// OpenOceanCallerRaw is an auto generated low-level Go binding around an Ethereum contract.
type OpenOceanCallerRaw struct {
	Contract *OpenOceanCaller // Generic contract binding to access the raw methods on
}

// OpenOceanCallerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type OpenOceanCallerCallerRaw struct {
	Contract *OpenOceanCallerCaller // Generic read-only contract binding to access the raw methods on
}

// OpenOceanCallerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type OpenOceanCallerTransactorRaw struct {
	Contract *OpenOceanCallerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewOpenOceanCaller creates a new instance of OpenOceanCaller, bound to a specific deployed contract.
func NewOpenOceanCaller(address common.Address, backend bind.ContractBackend) (*OpenOceanCaller, error) {
	contract, err := bindOpenOceanCaller(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &OpenOceanCaller{OpenOceanCallerCaller: OpenOceanCallerCaller{contract: contract}, OpenOceanCallerTransactor: OpenOceanCallerTransactor{contract: contract}, OpenOceanCallerFilterer: OpenOceanCallerFilterer{contract: contract}}, nil
}

// NewOpenOceanCallerCaller creates a new read-only instance of OpenOceanCaller, bound to a specific deployed contract.
func NewOpenOceanCallerCaller(address common.Address, caller bind.ContractCaller) (*OpenOceanCallerCaller, error) {
	contract, err := bindOpenOceanCaller(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &OpenOceanCallerCaller{contract: contract}, nil
}

// NewOpenOceanCallerTransactor creates a new write-only instance of OpenOceanCaller, bound to a specific deployed contract.
func NewOpenOceanCallerTransactor(address common.Address, transactor bind.ContractTransactor) (*OpenOceanCallerTransactor, error) {
	contract, err := bindOpenOceanCaller(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &OpenOceanCallerTransactor{contract: contract}, nil
}

// NewOpenOceanCallerFilterer creates a new log filterer instance of OpenOceanCaller, bound to a specific deployed contract.
func NewOpenOceanCallerFilterer(address common.Address, filterer bind.ContractFilterer) (*OpenOceanCallerFilterer, error) {
	contract, err := bindOpenOceanCaller(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &OpenOceanCallerFilterer{contract: contract}, nil
}

// bindOpenOceanCaller binds a generic wrapper to an already deployed contract.
func bindOpenOceanCaller(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := OpenOceanCallerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_OpenOceanCaller *OpenOceanCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _OpenOceanCaller.Contract.OpenOceanCallerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_OpenOceanCaller *OpenOceanCallerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.OpenOceanCallerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_OpenOceanCaller *OpenOceanCallerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.OpenOceanCallerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_OpenOceanCaller *OpenOceanCallerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _OpenOceanCaller.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_OpenOceanCaller *OpenOceanCallerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_OpenOceanCaller *OpenOceanCallerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.contract.Transact(opts, method, params...)
}

// AlgebraSwapCallback is a paid mutator transaction binding the contract method 0x2c8958f6.
//
// Solidity: function algebraSwapCallback(int256 amount0Delta, int256 amount1Delta, bytes callback) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) AlgebraSwapCallback(opts *bind.TransactOpts, amount0Delta *big.Int, amount1Delta *big.Int, callback []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "algebraSwapCallback", amount0Delta, amount1Delta, callback)
}

// AlgebraSwapCallback is a paid mutator transaction binding the contract method 0x2c8958f6.
//
// Solidity: function algebraSwapCallback(int256 amount0Delta, int256 amount1Delta, bytes callback) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) AlgebraSwapCallback(amount0Delta *big.Int, amount1Delta *big.Int, callback []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.AlgebraSwapCallback(&_OpenOceanCaller.TransactOpts, amount0Delta, amount1Delta, callback)
}

// AlgebraSwapCallback is a paid mutator transaction binding the contract method 0x2c8958f6.
//
// Solidity: function algebraSwapCallback(int256 amount0Delta, int256 amount1Delta, bytes callback) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) AlgebraSwapCallback(amount0Delta *big.Int, amount1Delta *big.Int, callback []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.AlgebraSwapCallback(&_OpenOceanCaller.TransactOpts, amount0Delta, amount1Delta, callback)
}

// BuyGemByDaiAmount is a paid mutator transaction binding the contract method 0x981f3a60.
//
// Solidity: function buyGemByDaiAmount(address usr, uint256 daiAmount, address psm, uint256 gemDecimals, uint256 fee) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) BuyGemByDaiAmount(opts *bind.TransactOpts, usr common.Address, daiAmount *big.Int, psm common.Address, gemDecimals *big.Int, fee *big.Int) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "buyGemByDaiAmount", usr, daiAmount, psm, gemDecimals, fee)
}

// BuyGemByDaiAmount is a paid mutator transaction binding the contract method 0x981f3a60.
//
// Solidity: function buyGemByDaiAmount(address usr, uint256 daiAmount, address psm, uint256 gemDecimals, uint256 fee) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) BuyGemByDaiAmount(usr common.Address, daiAmount *big.Int, psm common.Address, gemDecimals *big.Int, fee *big.Int) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.BuyGemByDaiAmount(&_OpenOceanCaller.TransactOpts, usr, daiAmount, psm, gemDecimals, fee)
}

// BuyGemByDaiAmount is a paid mutator transaction binding the contract method 0x981f3a60.
//
// Solidity: function buyGemByDaiAmount(address usr, uint256 daiAmount, address psm, uint256 gemDecimals, uint256 fee) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) BuyGemByDaiAmount(usr common.Address, daiAmount *big.Int, psm common.Address, gemDecimals *big.Int, fee *big.Int) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.BuyGemByDaiAmount(&_OpenOceanCaller.TransactOpts, usr, daiAmount, psm, gemDecimals, fee)
}

// CollectSlippage is a paid mutator transaction binding the contract method 0x8a6a1e85.
//
// Solidity: function collectSlippage(address token, address collector, uint256 amountWithRatio) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) CollectSlippage(opts *bind.TransactOpts, token common.Address, collector common.Address, amountWithRatio *big.Int) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "collectSlippage", token, collector, amountWithRatio)
}

// CollectSlippage is a paid mutator transaction binding the contract method 0x8a6a1e85.
//
// Solidity: function collectSlippage(address token, address collector, uint256 amountWithRatio) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) CollectSlippage(token common.Address, collector common.Address, amountWithRatio *big.Int) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.CollectSlippage(&_OpenOceanCaller.TransactOpts, token, collector, amountWithRatio)
}

// CollectSlippage is a paid mutator transaction binding the contract method 0x8a6a1e85.
//
// Solidity: function collectSlippage(address token, address collector, uint256 amountWithRatio) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) CollectSlippage(token common.Address, collector common.Address, amountWithRatio *big.Int) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.CollectSlippage(&_OpenOceanCaller.TransactOpts, token, collector, amountWithRatio)
}

// DmmSwap is a paid mutator transaction binding the contract method 0xaa37e8aa.
//
// Solidity: function dmmSwap(address pool, address from, address to, address target) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) DmmSwap(opts *bind.TransactOpts, pool common.Address, from common.Address, to common.Address, target common.Address) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "dmmSwap", pool, from, to, target)
}

// DmmSwap is a paid mutator transaction binding the contract method 0xaa37e8aa.
//
// Solidity: function dmmSwap(address pool, address from, address to, address target) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) DmmSwap(pool common.Address, from common.Address, to common.Address, target common.Address) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.DmmSwap(&_OpenOceanCaller.TransactOpts, pool, from, to, target)
}

// DmmSwap is a paid mutator transaction binding the contract method 0xaa37e8aa.
//
// Solidity: function dmmSwap(address pool, address from, address to, address target) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) DmmSwap(pool common.Address, from common.Address, to common.Address, target common.Address) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.DmmSwap(&_OpenOceanCaller.TransactOpts, pool, from, to, target)
}

// FraxSwap is a paid mutator transaction binding the contract method 0xbbf717e0.
//
// Solidity: function fraxSwap(uint256 pool, address srcToken, address receiver) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) FraxSwap(opts *bind.TransactOpts, pool *big.Int, srcToken common.Address, receiver common.Address) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "fraxSwap", pool, srcToken, receiver)
}

// FraxSwap is a paid mutator transaction binding the contract method 0xbbf717e0.
//
// Solidity: function fraxSwap(uint256 pool, address srcToken, address receiver) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) FraxSwap(pool *big.Int, srcToken common.Address, receiver common.Address) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.FraxSwap(&_OpenOceanCaller.TransactOpts, pool, srcToken, receiver)
}

// FraxSwap is a paid mutator transaction binding the contract method 0xbbf717e0.
//
// Solidity: function fraxSwap(uint256 pool, address srcToken, address receiver) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) FraxSwap(pool *big.Int, srcToken common.Address, receiver common.Address) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.FraxSwap(&_OpenOceanCaller.TransactOpts, pool, srcToken, receiver)
}

// IzumiSwap is a paid mutator transaction binding the contract method 0x57618804.
//
// Solidity: function izumiSwap(address pool, bool zeroForOne, int128 amount, address recipient, bytes path) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) IzumiSwap(opts *bind.TransactOpts, pool common.Address, zeroForOne bool, amount *big.Int, recipient common.Address, path []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "izumiSwap", pool, zeroForOne, amount, recipient, path)
}

// IzumiSwap is a paid mutator transaction binding the contract method 0x57618804.
//
// Solidity: function izumiSwap(address pool, bool zeroForOne, int128 amount, address recipient, bytes path) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) IzumiSwap(pool common.Address, zeroForOne bool, amount *big.Int, recipient common.Address, path []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.IzumiSwap(&_OpenOceanCaller.TransactOpts, pool, zeroForOne, amount, recipient, path)
}

// IzumiSwap is a paid mutator transaction binding the contract method 0x57618804.
//
// Solidity: function izumiSwap(address pool, bool zeroForOne, int128 amount, address recipient, bytes path) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) IzumiSwap(pool common.Address, zeroForOne bool, amount *big.Int, recipient common.Address, path []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.IzumiSwap(&_OpenOceanCaller.TransactOpts, pool, zeroForOne, amount, recipient, path)
}

// KyberElasticSwap is a paid mutator transaction binding the contract method 0xaeba9ec1.
//
// Solidity: function kyberElasticSwap(address pool, bool zeroForOne, int256 amount, address recipient, bytes path) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) KyberElasticSwap(opts *bind.TransactOpts, pool common.Address, zeroForOne bool, amount *big.Int, recipient common.Address, path []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "kyberElasticSwap", pool, zeroForOne, amount, recipient, path)
}

// KyberElasticSwap is a paid mutator transaction binding the contract method 0xaeba9ec1.
//
// Solidity: function kyberElasticSwap(address pool, bool zeroForOne, int256 amount, address recipient, bytes path) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) KyberElasticSwap(pool common.Address, zeroForOne bool, amount *big.Int, recipient common.Address, path []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.KyberElasticSwap(&_OpenOceanCaller.TransactOpts, pool, zeroForOne, amount, recipient, path)
}

// KyberElasticSwap is a paid mutator transaction binding the contract method 0xaeba9ec1.
//
// Solidity: function kyberElasticSwap(address pool, bool zeroForOne, int256 amount, address recipient, bytes path) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) KyberElasticSwap(pool common.Address, zeroForOne bool, amount *big.Int, recipient common.Address, path []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.KyberElasticSwap(&_OpenOceanCaller.TransactOpts, pool, zeroForOne, amount, recipient, path)
}

// MakeCall is a paid mutator transaction binding the contract method 0x0c7e1209.
//
// Solidity: function makeCall((uint256,uint256,uint256,bytes) desc) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) MakeCall(opts *bind.TransactOpts, desc IOpenOceanCallerCallDescription) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "makeCall", desc)
}

// MakeCall is a paid mutator transaction binding the contract method 0x0c7e1209.
//
// Solidity: function makeCall((uint256,uint256,uint256,bytes) desc) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) MakeCall(desc IOpenOceanCallerCallDescription) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.MakeCall(&_OpenOceanCaller.TransactOpts, desc)
}

// MakeCall is a paid mutator transaction binding the contract method 0x0c7e1209.
//
// Solidity: function makeCall((uint256,uint256,uint256,bytes) desc) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) MakeCall(desc IOpenOceanCallerCallDescription) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.MakeCall(&_OpenOceanCaller.TransactOpts, desc)
}

// MakeCalls is a paid mutator transaction binding the contract method 0xa8920d2b.
//
// Solidity: function makeCalls((uint256,uint256,uint256,bytes)[] desc) payable returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) MakeCalls(opts *bind.TransactOpts, desc []IOpenOceanCallerCallDescription) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "makeCalls", desc)
}

// MakeCalls is a paid mutator transaction binding the contract method 0xa8920d2b.
//
// Solidity: function makeCalls((uint256,uint256,uint256,bytes)[] desc) payable returns()
func (_OpenOceanCaller *OpenOceanCallerSession) MakeCalls(desc []IOpenOceanCallerCallDescription) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.MakeCalls(&_OpenOceanCaller.TransactOpts, desc)
}

// MakeCalls is a paid mutator transaction binding the contract method 0xa8920d2b.
//
// Solidity: function makeCalls((uint256,uint256,uint256,bytes)[] desc) payable returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) MakeCalls(desc []IOpenOceanCallerCallDescription) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.MakeCalls(&_OpenOceanCaller.TransactOpts, desc)
}

// MaverickV1Swap is a paid mutator transaction binding the contract method 0x5c6913d7.
//
// Solidity: function maverickV1Swap(address pool, bool zeroForOne, int256 amount, address recipient, bytes path) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) MaverickV1Swap(opts *bind.TransactOpts, pool common.Address, zeroForOne bool, amount *big.Int, recipient common.Address, path []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "maverickV1Swap", pool, zeroForOne, amount, recipient, path)
}

// MaverickV1Swap is a paid mutator transaction binding the contract method 0x5c6913d7.
//
// Solidity: function maverickV1Swap(address pool, bool zeroForOne, int256 amount, address recipient, bytes path) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) MaverickV1Swap(pool common.Address, zeroForOne bool, amount *big.Int, recipient common.Address, path []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.MaverickV1Swap(&_OpenOceanCaller.TransactOpts, pool, zeroForOne, amount, recipient, path)
}

// MaverickV1Swap is a paid mutator transaction binding the contract method 0x5c6913d7.
//
// Solidity: function maverickV1Swap(address pool, bool zeroForOne, int256 amount, address recipient, bytes path) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) MaverickV1Swap(pool common.Address, zeroForOne bool, amount *big.Int, recipient common.Address, path []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.MaverickV1Swap(&_OpenOceanCaller.TransactOpts, pool, zeroForOne, amount, recipient, path)
}

// MultiDistributionCall is a paid mutator transaction binding the contract method 0x51a74316.
//
// Solidity: function multiDistributionCall(address token, uint256 distribution, (uint256,uint256,uint256,bytes)[] descs, uint256[] amountBiases) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) MultiDistributionCall(opts *bind.TransactOpts, token common.Address, distribution *big.Int, descs []IOpenOceanCallerCallDescription, amountBiases []*big.Int) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "multiDistributionCall", token, distribution, descs, amountBiases)
}

// MultiDistributionCall is a paid mutator transaction binding the contract method 0x51a74316.
//
// Solidity: function multiDistributionCall(address token, uint256 distribution, (uint256,uint256,uint256,bytes)[] descs, uint256[] amountBiases) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) MultiDistributionCall(token common.Address, distribution *big.Int, descs []IOpenOceanCallerCallDescription, amountBiases []*big.Int) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.MultiDistributionCall(&_OpenOceanCaller.TransactOpts, token, distribution, descs, amountBiases)
}

// MultiDistributionCall is a paid mutator transaction binding the contract method 0x51a74316.
//
// Solidity: function multiDistributionCall(address token, uint256 distribution, (uint256,uint256,uint256,bytes)[] descs, uint256[] amountBiases) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) MultiDistributionCall(token common.Address, distribution *big.Int, descs []IOpenOceanCallerCallDescription, amountBiases []*big.Int) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.MultiDistributionCall(&_OpenOceanCaller.TransactOpts, token, distribution, descs, amountBiases)
}

// PancakeV3SwapCallback is a paid mutator transaction binding the contract method 0x23a69e75.
//
// Solidity: function pancakeV3SwapCallback(int256 amount0Delta, int256 amount1Delta, bytes callback) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) PancakeV3SwapCallback(opts *bind.TransactOpts, amount0Delta *big.Int, amount1Delta *big.Int, callback []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "pancakeV3SwapCallback", amount0Delta, amount1Delta, callback)
}

// PancakeV3SwapCallback is a paid mutator transaction binding the contract method 0x23a69e75.
//
// Solidity: function pancakeV3SwapCallback(int256 amount0Delta, int256 amount1Delta, bytes callback) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) PancakeV3SwapCallback(amount0Delta *big.Int, amount1Delta *big.Int, callback []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.PancakeV3SwapCallback(&_OpenOceanCaller.TransactOpts, amount0Delta, amount1Delta, callback)
}

// PancakeV3SwapCallback is a paid mutator transaction binding the contract method 0x23a69e75.
//
// Solidity: function pancakeV3SwapCallback(int256 amount0Delta, int256 amount1Delta, bytes callback) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) PancakeV3SwapCallback(amount0Delta *big.Int, amount1Delta *big.Int, callback []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.PancakeV3SwapCallback(&_OpenOceanCaller.TransactOpts, amount0Delta, amount1Delta, callback)
}

// SafeApprove is a paid mutator transaction binding the contract method 0xeb5625d9.
//
// Solidity: function safeApprove(address token, address spender, uint256 amount) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) SafeApprove(opts *bind.TransactOpts, token common.Address, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "safeApprove", token, spender, amount)
}

// SafeApprove is a paid mutator transaction binding the contract method 0xeb5625d9.
//
// Solidity: function safeApprove(address token, address spender, uint256 amount) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) SafeApprove(token common.Address, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.SafeApprove(&_OpenOceanCaller.TransactOpts, token, spender, amount)
}

// SafeApprove is a paid mutator transaction binding the contract method 0xeb5625d9.
//
// Solidity: function safeApprove(address token, address spender, uint256 amount) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) SafeApprove(token common.Address, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.SafeApprove(&_OpenOceanCaller.TransactOpts, token, spender, amount)
}

// SafeTransfer is a paid mutator transaction binding the contract method 0xd1660f99.
//
// Solidity: function safeTransfer(address token, address target, uint256 amount) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) SafeTransfer(opts *bind.TransactOpts, token common.Address, target common.Address, amount *big.Int) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "safeTransfer", token, target, amount)
}

// SafeTransfer is a paid mutator transaction binding the contract method 0xd1660f99.
//
// Solidity: function safeTransfer(address token, address target, uint256 amount) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) SafeTransfer(token common.Address, target common.Address, amount *big.Int) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.SafeTransfer(&_OpenOceanCaller.TransactOpts, token, target, amount)
}

// SafeTransfer is a paid mutator transaction binding the contract method 0xd1660f99.
//
// Solidity: function safeTransfer(address token, address target, uint256 amount) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) SafeTransfer(token common.Address, target common.Address, amount *big.Int) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.SafeTransfer(&_OpenOceanCaller.TransactOpts, token, target, amount)
}

// SingleDistributionCall is a paid mutator transaction binding the contract method 0x9f865422.
//
// Solidity: function singleDistributionCall(address token, uint256 distribution, (uint256,uint256,uint256,bytes) desc, uint256 amountBias) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) SingleDistributionCall(opts *bind.TransactOpts, token common.Address, distribution *big.Int, desc IOpenOceanCallerCallDescription, amountBias *big.Int) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "singleDistributionCall", token, distribution, desc, amountBias)
}

// SingleDistributionCall is a paid mutator transaction binding the contract method 0x9f865422.
//
// Solidity: function singleDistributionCall(address token, uint256 distribution, (uint256,uint256,uint256,bytes) desc, uint256 amountBias) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) SingleDistributionCall(token common.Address, distribution *big.Int, desc IOpenOceanCallerCallDescription, amountBias *big.Int) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.SingleDistributionCall(&_OpenOceanCaller.TransactOpts, token, distribution, desc, amountBias)
}

// SingleDistributionCall is a paid mutator transaction binding the contract method 0x9f865422.
//
// Solidity: function singleDistributionCall(address token, uint256 distribution, (uint256,uint256,uint256,bytes) desc, uint256 amountBias) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) SingleDistributionCall(token common.Address, distribution *big.Int, desc IOpenOceanCallerCallDescription, amountBias *big.Int) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.SingleDistributionCall(&_OpenOceanCaller.TransactOpts, token, distribution, desc, amountBias)
}

// SolidlySwap is a paid mutator transaction binding the contract method 0x3afe5f00.
//
// Solidity: function solidlySwap(uint256 pool, address srcToken, address receiver) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) SolidlySwap(opts *bind.TransactOpts, pool *big.Int, srcToken common.Address, receiver common.Address) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "solidlySwap", pool, srcToken, receiver)
}

// SolidlySwap is a paid mutator transaction binding the contract method 0x3afe5f00.
//
// Solidity: function solidlySwap(uint256 pool, address srcToken, address receiver) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) SolidlySwap(pool *big.Int, srcToken common.Address, receiver common.Address) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.SolidlySwap(&_OpenOceanCaller.TransactOpts, pool, srcToken, receiver)
}

// SolidlySwap is a paid mutator transaction binding the contract method 0x3afe5f00.
//
// Solidity: function solidlySwap(uint256 pool, address srcToken, address receiver) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) SolidlySwap(pool *big.Int, srcToken common.Address, receiver common.Address) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.SolidlySwap(&_OpenOceanCaller.TransactOpts, pool, srcToken, receiver)
}

// SwapCallback is a paid mutator transaction binding the contract method 0x923b8a2a.
//
// Solidity: function swapCallback(uint256 amountToPay, uint256 amountOut, bytes callback) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) SwapCallback(opts *bind.TransactOpts, amountToPay *big.Int, amountOut *big.Int, callback []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "swapCallback", amountToPay, amountOut, callback)
}

// SwapCallback is a paid mutator transaction binding the contract method 0x923b8a2a.
//
// Solidity: function swapCallback(uint256 amountToPay, uint256 amountOut, bytes callback) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) SwapCallback(amountToPay *big.Int, amountOut *big.Int, callback []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.SwapCallback(&_OpenOceanCaller.TransactOpts, amountToPay, amountOut, callback)
}

// SwapCallback is a paid mutator transaction binding the contract method 0x923b8a2a.
//
// Solidity: function swapCallback(uint256 amountToPay, uint256 amountOut, bytes callback) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) SwapCallback(amountToPay *big.Int, amountOut *big.Int, callback []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.SwapCallback(&_OpenOceanCaller.TransactOpts, amountToPay, amountOut, callback)
}

// SwapCallback0 is a paid mutator transaction binding the contract method 0xfa483e72.
//
// Solidity: function swapCallback(int256 deltaQty0, int256 deltaQty1, bytes callback) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) SwapCallback0(opts *bind.TransactOpts, deltaQty0 *big.Int, deltaQty1 *big.Int, callback []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "swapCallback0", deltaQty0, deltaQty1, callback)
}

// SwapCallback0 is a paid mutator transaction binding the contract method 0xfa483e72.
//
// Solidity: function swapCallback(int256 deltaQty0, int256 deltaQty1, bytes callback) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) SwapCallback0(deltaQty0 *big.Int, deltaQty1 *big.Int, callback []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.SwapCallback0(&_OpenOceanCaller.TransactOpts, deltaQty0, deltaQty1, callback)
}

// SwapCallback0 is a paid mutator transaction binding the contract method 0xfa483e72.
//
// Solidity: function swapCallback(int256 deltaQty0, int256 deltaQty1, bytes callback) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) SwapCallback0(deltaQty0 *big.Int, deltaQty1 *big.Int, callback []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.SwapCallback0(&_OpenOceanCaller.TransactOpts, deltaQty0, deltaQty1, callback)
}

// SwapX2YCallback is a paid mutator transaction binding the contract method 0x18780684.
//
// Solidity: function swapX2YCallback(uint256 x, uint256 y, bytes data) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) SwapX2YCallback(opts *bind.TransactOpts, x *big.Int, y *big.Int, data []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "swapX2YCallback", x, y, data)
}

// SwapX2YCallback is a paid mutator transaction binding the contract method 0x18780684.
//
// Solidity: function swapX2YCallback(uint256 x, uint256 y, bytes data) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) SwapX2YCallback(x *big.Int, y *big.Int, data []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.SwapX2YCallback(&_OpenOceanCaller.TransactOpts, x, y, data)
}

// SwapX2YCallback is a paid mutator transaction binding the contract method 0x18780684.
//
// Solidity: function swapX2YCallback(uint256 x, uint256 y, bytes data) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) SwapX2YCallback(x *big.Int, y *big.Int, data []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.SwapX2YCallback(&_OpenOceanCaller.TransactOpts, x, y, data)
}

// SwapY2XCallback is a paid mutator transaction binding the contract method 0xd3e1c284.
//
// Solidity: function swapY2XCallback(uint256 x, uint256 y, bytes data) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) SwapY2XCallback(opts *bind.TransactOpts, x *big.Int, y *big.Int, data []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "swapY2XCallback", x, y, data)
}

// SwapY2XCallback is a paid mutator transaction binding the contract method 0xd3e1c284.
//
// Solidity: function swapY2XCallback(uint256 x, uint256 y, bytes data) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) SwapY2XCallback(x *big.Int, y *big.Int, data []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.SwapY2XCallback(&_OpenOceanCaller.TransactOpts, x, y, data)
}

// SwapY2XCallback is a paid mutator transaction binding the contract method 0xd3e1c284.
//
// Solidity: function swapY2XCallback(uint256 x, uint256 y, bytes data) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) SwapY2XCallback(x *big.Int, y *big.Int, data []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.SwapY2XCallback(&_OpenOceanCaller.TransactOpts, x, y, data)
}

// UniswapV2Swap is a paid mutator transaction binding the contract method 0xcac460ee.
//
// Solidity: function uniswapV2Swap(uint256 pool, address srcToken, address receiver) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) UniswapV2Swap(opts *bind.TransactOpts, pool *big.Int, srcToken common.Address, receiver common.Address) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "uniswapV2Swap", pool, srcToken, receiver)
}

// UniswapV2Swap is a paid mutator transaction binding the contract method 0xcac460ee.
//
// Solidity: function uniswapV2Swap(uint256 pool, address srcToken, address receiver) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) UniswapV2Swap(pool *big.Int, srcToken common.Address, receiver common.Address) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.UniswapV2Swap(&_OpenOceanCaller.TransactOpts, pool, srcToken, receiver)
}

// UniswapV2Swap is a paid mutator transaction binding the contract method 0xcac460ee.
//
// Solidity: function uniswapV2Swap(uint256 pool, address srcToken, address receiver) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) UniswapV2Swap(pool *big.Int, srcToken common.Address, receiver common.Address) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.UniswapV2Swap(&_OpenOceanCaller.TransactOpts, pool, srcToken, receiver)
}

// UniswapV3Swap is a paid mutator transaction binding the contract method 0xe5b07cdb.
//
// Solidity: function uniswapV3Swap(address pool, bool zeroForOne, int256 amount, address recipient, bytes path) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) UniswapV3Swap(opts *bind.TransactOpts, pool common.Address, zeroForOne bool, amount *big.Int, recipient common.Address, path []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "uniswapV3Swap", pool, zeroForOne, amount, recipient, path)
}

// UniswapV3Swap is a paid mutator transaction binding the contract method 0xe5b07cdb.
//
// Solidity: function uniswapV3Swap(address pool, bool zeroForOne, int256 amount, address recipient, bytes path) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) UniswapV3Swap(pool common.Address, zeroForOne bool, amount *big.Int, recipient common.Address, path []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.UniswapV3Swap(&_OpenOceanCaller.TransactOpts, pool, zeroForOne, amount, recipient, path)
}

// UniswapV3Swap is a paid mutator transaction binding the contract method 0xe5b07cdb.
//
// Solidity: function uniswapV3Swap(address pool, bool zeroForOne, int256 amount, address recipient, bytes path) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) UniswapV3Swap(pool common.Address, zeroForOne bool, amount *big.Int, recipient common.Address, path []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.UniswapV3Swap(&_OpenOceanCaller.TransactOpts, pool, zeroForOne, amount, recipient, path)
}

// UniswapV3SwapCallback is a paid mutator transaction binding the contract method 0xfa461e33.
//
// Solidity: function uniswapV3SwapCallback(int256 amount0Delta, int256 amount1Delta, bytes callback) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) UniswapV3SwapCallback(opts *bind.TransactOpts, amount0Delta *big.Int, amount1Delta *big.Int, callback []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.Transact(opts, "uniswapV3SwapCallback", amount0Delta, amount1Delta, callback)
}

// UniswapV3SwapCallback is a paid mutator transaction binding the contract method 0xfa461e33.
//
// Solidity: function uniswapV3SwapCallback(int256 amount0Delta, int256 amount1Delta, bytes callback) returns()
func (_OpenOceanCaller *OpenOceanCallerSession) UniswapV3SwapCallback(amount0Delta *big.Int, amount1Delta *big.Int, callback []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.UniswapV3SwapCallback(&_OpenOceanCaller.TransactOpts, amount0Delta, amount1Delta, callback)
}

// UniswapV3SwapCallback is a paid mutator transaction binding the contract method 0xfa461e33.
//
// Solidity: function uniswapV3SwapCallback(int256 amount0Delta, int256 amount1Delta, bytes callback) returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) UniswapV3SwapCallback(amount0Delta *big.Int, amount1Delta *big.Int, callback []byte) (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.UniswapV3SwapCallback(&_OpenOceanCaller.TransactOpts, amount0Delta, amount1Delta, callback)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_OpenOceanCaller *OpenOceanCallerTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OpenOceanCaller.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_OpenOceanCaller *OpenOceanCallerSession) Receive() (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.Receive(&_OpenOceanCaller.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_OpenOceanCaller *OpenOceanCallerTransactorSession) Receive() (*types.Transaction, error) {
	return _OpenOceanCaller.Contract.Receive(&_OpenOceanCaller.TransactOpts)
}
