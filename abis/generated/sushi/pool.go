// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package sushi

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

// IPoolTokenAmount is an auto generated low-level Go binding around an user-defined struct.
type IPoolTokenAmount struct {
	Token  common.Address
	Amount *big.Int
}

// TridentPoolMetaData contains all meta data concerning the TridentPool contract.
var TridentPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"_deployData\",\"type\":\"bytes\"},{\"internalType\":\"contractIMasterDeployer\",\"name\":\"_masterDeployer\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"IdenticalAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientAmountIn\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientLiquidityMinted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAmounts\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidInputToken\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidOutputToken\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSwapFee\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Overflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PoolUninitialized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAddress\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"}],\"name\":\"Burn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"}],\"name\":\"Mint\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reserve0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reserve1\",\"type\":\"uint256\"}],\"name\":\"Sync\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PERMIT_TYPEHASH\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"barFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"barFeeTo\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"bento\",\"outputs\":[{\"internalType\":\"contractIBentoBoxMinimal\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"burn\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"internalType\":\"structIPool.TokenAmount[]\",\"name\":\"withdrawnAmounts\",\"type\":\"tuple[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"burnSingle\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"flashSwap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"getAmountIn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"finalAmountIn\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"getAmountOut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"finalAmountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAssets\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"assets\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNativeReserves\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_nativeReserve0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_nativeReserve1\",\"type\":\"uint256\"},{\"internalType\":\"uint32\",\"name\":\"_blockTimestampLast\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getReserves\",\"outputs\":[{\"internalType\":\"uint112\",\"name\":\"_reserve0\",\"type\":\"uint112\"},{\"internalType\":\"uint112\",\"name\":\"_reserve1\",\"type\":\"uint112\"},{\"internalType\":\"uint32\",\"name\":\"_blockTimestampLast\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getReserves\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_reserve0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_reserve1\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"kLast\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"masterDeployer\",\"outputs\":[{\"internalType\":\"contractIMasterDeployer\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolIdentifier\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"price0CumulativeLast\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"price1CumulativeLast\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"swapFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token0\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token1\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"updateBarFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// TridentPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use TridentPoolMetaData.ABI instead.
var TridentPoolABI = TridentPoolMetaData.ABI

// TridentPool is an auto generated Go binding around an Ethereum contract.
type TridentPool struct {
	TridentPoolCaller     // Read-only binding to the contract
	TridentPoolTransactor // Write-only binding to the contract
	TridentPoolFilterer   // Log filterer for contract events
}

// TridentPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type TridentPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TridentPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type TridentPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TridentPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type TridentPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TridentPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type TridentPoolSession struct {
	Contract     *TridentPool      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// TridentPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type TridentPoolCallerSession struct {
	Contract *TridentPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// TridentPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type TridentPoolTransactorSession struct {
	Contract     *TridentPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// TridentPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type TridentPoolRaw struct {
	Contract *TridentPool // Generic contract binding to access the raw methods on
}

// TridentPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type TridentPoolCallerRaw struct {
	Contract *TridentPoolCaller // Generic read-only contract binding to access the raw methods on
}

// TridentPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type TridentPoolTransactorRaw struct {
	Contract *TridentPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewTridentPool creates a new instance of TridentPool, bound to a specific deployed contract.
func NewTridentPool(address common.Address, backend bind.ContractBackend) (*TridentPool, error) {
	contract, err := bindTridentPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &TridentPool{TridentPoolCaller: TridentPoolCaller{contract: contract}, TridentPoolTransactor: TridentPoolTransactor{contract: contract}, TridentPoolFilterer: TridentPoolFilterer{contract: contract}}, nil
}

// NewTridentPoolCaller creates a new read-only instance of TridentPool, bound to a specific deployed contract.
func NewTridentPoolCaller(address common.Address, caller bind.ContractCaller) (*TridentPoolCaller, error) {
	contract, err := bindTridentPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &TridentPoolCaller{contract: contract}, nil
}

// NewTridentPoolTransactor creates a new write-only instance of TridentPool, bound to a specific deployed contract.
func NewTridentPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*TridentPoolTransactor, error) {
	contract, err := bindTridentPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &TridentPoolTransactor{contract: contract}, nil
}

// NewTridentPoolFilterer creates a new log filterer instance of TridentPool, bound to a specific deployed contract.
func NewTridentPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*TridentPoolFilterer, error) {
	contract, err := bindTridentPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &TridentPoolFilterer{contract: contract}, nil
}

// bindTridentPool binds a generic wrapper to an already deployed contract.
func bindTridentPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := TridentPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TridentPool *TridentPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TridentPool.Contract.TridentPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TridentPool *TridentPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TridentPool.Contract.TridentPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TridentPool *TridentPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TridentPool.Contract.TridentPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TridentPool *TridentPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TridentPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TridentPool *TridentPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TridentPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TridentPool *TridentPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TridentPool.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_TridentPool *TridentPoolCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_TridentPool *TridentPoolSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _TridentPool.Contract.DOMAINSEPARATOR(&_TridentPool.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_TridentPool *TridentPoolCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _TridentPool.Contract.DOMAINSEPARATOR(&_TridentPool.CallOpts)
}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_TridentPool *TridentPoolCaller) PERMITTYPEHASH(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "PERMIT_TYPEHASH")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_TridentPool *TridentPoolSession) PERMITTYPEHASH() ([32]byte, error) {
	return _TridentPool.Contract.PERMITTYPEHASH(&_TridentPool.CallOpts)
}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_TridentPool *TridentPoolCallerSession) PERMITTYPEHASH() ([32]byte, error) {
	return _TridentPool.Contract.PERMITTYPEHASH(&_TridentPool.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_TridentPool *TridentPoolCaller) Allowance(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "allowance", arg0, arg1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_TridentPool *TridentPoolSession) Allowance(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _TridentPool.Contract.Allowance(&_TridentPool.CallOpts, arg0, arg1)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_TridentPool *TridentPoolCallerSession) Allowance(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _TridentPool.Contract.Allowance(&_TridentPool.CallOpts, arg0, arg1)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_TridentPool *TridentPoolCaller) BalanceOf(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "balanceOf", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_TridentPool *TridentPoolSession) BalanceOf(arg0 common.Address) (*big.Int, error) {
	return _TridentPool.Contract.BalanceOf(&_TridentPool.CallOpts, arg0)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_TridentPool *TridentPoolCallerSession) BalanceOf(arg0 common.Address) (*big.Int, error) {
	return _TridentPool.Contract.BalanceOf(&_TridentPool.CallOpts, arg0)
}

// BarFee is a free data retrieval call binding the contract method 0xc14ad802.
//
// Solidity: function barFee() view returns(uint256)
func (_TridentPool *TridentPoolCaller) BarFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "barFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BarFee is a free data retrieval call binding the contract method 0xc14ad802.
//
// Solidity: function barFee() view returns(uint256)
func (_TridentPool *TridentPoolSession) BarFee() (*big.Int, error) {
	return _TridentPool.Contract.BarFee(&_TridentPool.CallOpts)
}

// BarFee is a free data retrieval call binding the contract method 0xc14ad802.
//
// Solidity: function barFee() view returns(uint256)
func (_TridentPool *TridentPoolCallerSession) BarFee() (*big.Int, error) {
	return _TridentPool.Contract.BarFee(&_TridentPool.CallOpts)
}

// BarFeeTo is a free data retrieval call binding the contract method 0x0c0a0cd2.
//
// Solidity: function barFeeTo() view returns(address)
func (_TridentPool *TridentPoolCaller) BarFeeTo(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "barFeeTo")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BarFeeTo is a free data retrieval call binding the contract method 0x0c0a0cd2.
//
// Solidity: function barFeeTo() view returns(address)
func (_TridentPool *TridentPoolSession) BarFeeTo() (common.Address, error) {
	return _TridentPool.Contract.BarFeeTo(&_TridentPool.CallOpts)
}

// BarFeeTo is a free data retrieval call binding the contract method 0x0c0a0cd2.
//
// Solidity: function barFeeTo() view returns(address)
func (_TridentPool *TridentPoolCallerSession) BarFeeTo() (common.Address, error) {
	return _TridentPool.Contract.BarFeeTo(&_TridentPool.CallOpts)
}

// Bento is a free data retrieval call binding the contract method 0x4da31827.
//
// Solidity: function bento() view returns(address)
func (_TridentPool *TridentPoolCaller) Bento(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "bento")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Bento is a free data retrieval call binding the contract method 0x4da31827.
//
// Solidity: function bento() view returns(address)
func (_TridentPool *TridentPoolSession) Bento() (common.Address, error) {
	return _TridentPool.Contract.Bento(&_TridentPool.CallOpts)
}

// Bento is a free data retrieval call binding the contract method 0x4da31827.
//
// Solidity: function bento() view returns(address)
func (_TridentPool *TridentPoolCallerSession) Bento() (common.Address, error) {
	return _TridentPool.Contract.Bento(&_TridentPool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_TridentPool *TridentPoolCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_TridentPool *TridentPoolSession) Decimals() (uint8, error) {
	return _TridentPool.Contract.Decimals(&_TridentPool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_TridentPool *TridentPoolCallerSession) Decimals() (uint8, error) {
	return _TridentPool.Contract.Decimals(&_TridentPool.CallOpts)
}

// GetAmountIn is a free data retrieval call binding the contract method 0x499a3c50.
//
// Solidity: function getAmountIn(bytes data) view returns(uint256 finalAmountIn)
func (_TridentPool *TridentPoolCaller) GetAmountIn(opts *bind.CallOpts, data []byte) (*big.Int, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "getAmountIn", data)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAmountIn is a free data retrieval call binding the contract method 0x499a3c50.
//
// Solidity: function getAmountIn(bytes data) view returns(uint256 finalAmountIn)
func (_TridentPool *TridentPoolSession) GetAmountIn(data []byte) (*big.Int, error) {
	return _TridentPool.Contract.GetAmountIn(&_TridentPool.CallOpts, data)
}

// GetAmountIn is a free data retrieval call binding the contract method 0x499a3c50.
//
// Solidity: function getAmountIn(bytes data) view returns(uint256 finalAmountIn)
func (_TridentPool *TridentPoolCallerSession) GetAmountIn(data []byte) (*big.Int, error) {
	return _TridentPool.Contract.GetAmountIn(&_TridentPool.CallOpts, data)
}

// GetAmountOut is a free data retrieval call binding the contract method 0xa8f1f52e.
//
// Solidity: function getAmountOut(bytes data) view returns(uint256 finalAmountOut)
func (_TridentPool *TridentPoolCaller) GetAmountOut(opts *bind.CallOpts, data []byte) (*big.Int, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "getAmountOut", data)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAmountOut is a free data retrieval call binding the contract method 0xa8f1f52e.
//
// Solidity: function getAmountOut(bytes data) view returns(uint256 finalAmountOut)
func (_TridentPool *TridentPoolSession) GetAmountOut(data []byte) (*big.Int, error) {
	return _TridentPool.Contract.GetAmountOut(&_TridentPool.CallOpts, data)
}

// GetAmountOut is a free data retrieval call binding the contract method 0xa8f1f52e.
//
// Solidity: function getAmountOut(bytes data) view returns(uint256 finalAmountOut)
func (_TridentPool *TridentPoolCallerSession) GetAmountOut(data []byte) (*big.Int, error) {
	return _TridentPool.Contract.GetAmountOut(&_TridentPool.CallOpts, data)
}

// GetAssets is a free data retrieval call binding the contract method 0x67e4ac2c.
//
// Solidity: function getAssets() view returns(address[] assets)
func (_TridentPool *TridentPoolCaller) GetAssets(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "getAssets")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetAssets is a free data retrieval call binding the contract method 0x67e4ac2c.
//
// Solidity: function getAssets() view returns(address[] assets)
func (_TridentPool *TridentPoolSession) GetAssets() ([]common.Address, error) {
	return _TridentPool.Contract.GetAssets(&_TridentPool.CallOpts)
}

// GetAssets is a free data retrieval call binding the contract method 0x67e4ac2c.
//
// Solidity: function getAssets() view returns(address[] assets)
func (_TridentPool *TridentPoolCallerSession) GetAssets() ([]common.Address, error) {
	return _TridentPool.Contract.GetAssets(&_TridentPool.CallOpts)
}

// GetNativeReserves is a free data retrieval call binding the contract method 0x65dfc767.
//
// Solidity: function getNativeReserves() view returns(uint256 _nativeReserve0, uint256 _nativeReserve1, uint32 _blockTimestampLast)
func (_TridentPool *TridentPoolCaller) GetNativeReserves(opts *bind.CallOpts) (struct {
	NativeReserve0     *big.Int
	NativeReserve1     *big.Int
	BlockTimestampLast uint32
}, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "getNativeReserves")

	outstruct := new(struct {
		NativeReserve0     *big.Int
		NativeReserve1     *big.Int
		BlockTimestampLast uint32
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.NativeReserve0 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.NativeReserve1 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.BlockTimestampLast = *abi.ConvertType(out[2], new(uint32)).(*uint32)

	return *outstruct, err

}

// GetNativeReserves is a free data retrieval call binding the contract method 0x65dfc767.
//
// Solidity: function getNativeReserves() view returns(uint256 _nativeReserve0, uint256 _nativeReserve1, uint32 _blockTimestampLast)
func (_TridentPool *TridentPoolSession) GetNativeReserves() (struct {
	NativeReserve0     *big.Int
	NativeReserve1     *big.Int
	BlockTimestampLast uint32
}, error) {
	return _TridentPool.Contract.GetNativeReserves(&_TridentPool.CallOpts)
}

// GetNativeReserves is a free data retrieval call binding the contract method 0x65dfc767.
//
// Solidity: function getNativeReserves() view returns(uint256 _nativeReserve0, uint256 _nativeReserve1, uint32 _blockTimestampLast)
func (_TridentPool *TridentPoolCallerSession) GetNativeReserves() (struct {
	NativeReserve0     *big.Int
	NativeReserve1     *big.Int
	BlockTimestampLast uint32
}, error) {
	return _TridentPool.Contract.GetNativeReserves(&_TridentPool.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint112 _reserve0, uint112 _reserve1, uint32 _blockTimestampLast)
func (_TridentPool *TridentPoolCaller) GetReserves(opts *bind.CallOpts) (struct {
	Reserve0           *big.Int
	Reserve1           *big.Int
	BlockTimestampLast uint32
}, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "getReserves")

	outstruct := new(struct {
		Reserve0           *big.Int
		Reserve1           *big.Int
		BlockTimestampLast uint32
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Reserve0 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Reserve1 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.BlockTimestampLast = *abi.ConvertType(out[2], new(uint32)).(*uint32)

	return *outstruct, err

}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint112 _reserve0, uint112 _reserve1, uint32 _blockTimestampLast)
func (_TridentPool *TridentPoolSession) GetReserves() (struct {
	Reserve0           *big.Int
	Reserve1           *big.Int
	BlockTimestampLast uint32
}, error) {
	return _TridentPool.Contract.GetReserves(&_TridentPool.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint112 _reserve0, uint112 _reserve1, uint32 _blockTimestampLast)
func (_TridentPool *TridentPoolCallerSession) GetReserves() (struct {
	Reserve0           *big.Int
	Reserve1           *big.Int
	BlockTimestampLast uint32
}, error) {
	return _TridentPool.Contract.GetReserves(&_TridentPool.CallOpts)
}

// GetReserves0 is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256 _reserve0, uint256 _reserve1)
func (_TridentPool *TridentPoolCaller) GetReserves0(opts *bind.CallOpts) (struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
}, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "getReserves0")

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

// GetReserves0 is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256 _reserve0, uint256 _reserve1)
func (_TridentPool *TridentPoolSession) GetReserves0() (struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
}, error) {
	return _TridentPool.Contract.GetReserves0(&_TridentPool.CallOpts)
}

// GetReserves0 is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256 _reserve0, uint256 _reserve1)
func (_TridentPool *TridentPoolCallerSession) GetReserves0() (struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
}, error) {
	return _TridentPool.Contract.GetReserves0(&_TridentPool.CallOpts)
}

// KLast is a free data retrieval call binding the contract method 0x7464fc3d.
//
// Solidity: function kLast() view returns(uint256)
func (_TridentPool *TridentPoolCaller) KLast(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "kLast")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// KLast is a free data retrieval call binding the contract method 0x7464fc3d.
//
// Solidity: function kLast() view returns(uint256)
func (_TridentPool *TridentPoolSession) KLast() (*big.Int, error) {
	return _TridentPool.Contract.KLast(&_TridentPool.CallOpts)
}

// KLast is a free data retrieval call binding the contract method 0x7464fc3d.
//
// Solidity: function kLast() view returns(uint256)
func (_TridentPool *TridentPoolCallerSession) KLast() (*big.Int, error) {
	return _TridentPool.Contract.KLast(&_TridentPool.CallOpts)
}

// MasterDeployer is a free data retrieval call binding the contract method 0xcf58879a.
//
// Solidity: function masterDeployer() view returns(address)
func (_TridentPool *TridentPoolCaller) MasterDeployer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "masterDeployer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MasterDeployer is a free data retrieval call binding the contract method 0xcf58879a.
//
// Solidity: function masterDeployer() view returns(address)
func (_TridentPool *TridentPoolSession) MasterDeployer() (common.Address, error) {
	return _TridentPool.Contract.MasterDeployer(&_TridentPool.CallOpts)
}

// MasterDeployer is a free data retrieval call binding the contract method 0xcf58879a.
//
// Solidity: function masterDeployer() view returns(address)
func (_TridentPool *TridentPoolCallerSession) MasterDeployer() (common.Address, error) {
	return _TridentPool.Contract.MasterDeployer(&_TridentPool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_TridentPool *TridentPoolCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_TridentPool *TridentPoolSession) Name() (string, error) {
	return _TridentPool.Contract.Name(&_TridentPool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_TridentPool *TridentPoolCallerSession) Name() (string, error) {
	return _TridentPool.Contract.Name(&_TridentPool.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_TridentPool *TridentPoolCaller) Nonces(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "nonces", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_TridentPool *TridentPoolSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _TridentPool.Contract.Nonces(&_TridentPool.CallOpts, arg0)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_TridentPool *TridentPoolCallerSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _TridentPool.Contract.Nonces(&_TridentPool.CallOpts, arg0)
}

// PoolIdentifier is a free data retrieval call binding the contract method 0xa69840a8.
//
// Solidity: function poolIdentifier() view returns(bytes32)
func (_TridentPool *TridentPoolCaller) PoolIdentifier(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "poolIdentifier")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PoolIdentifier is a free data retrieval call binding the contract method 0xa69840a8.
//
// Solidity: function poolIdentifier() view returns(bytes32)
func (_TridentPool *TridentPoolSession) PoolIdentifier() ([32]byte, error) {
	return _TridentPool.Contract.PoolIdentifier(&_TridentPool.CallOpts)
}

// PoolIdentifier is a free data retrieval call binding the contract method 0xa69840a8.
//
// Solidity: function poolIdentifier() view returns(bytes32)
func (_TridentPool *TridentPoolCallerSession) PoolIdentifier() ([32]byte, error) {
	return _TridentPool.Contract.PoolIdentifier(&_TridentPool.CallOpts)
}

// Price0CumulativeLast is a free data retrieval call binding the contract method 0x5909c0d5.
//
// Solidity: function price0CumulativeLast() view returns(uint256)
func (_TridentPool *TridentPoolCaller) Price0CumulativeLast(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "price0CumulativeLast")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Price0CumulativeLast is a free data retrieval call binding the contract method 0x5909c0d5.
//
// Solidity: function price0CumulativeLast() view returns(uint256)
func (_TridentPool *TridentPoolSession) Price0CumulativeLast() (*big.Int, error) {
	return _TridentPool.Contract.Price0CumulativeLast(&_TridentPool.CallOpts)
}

// Price0CumulativeLast is a free data retrieval call binding the contract method 0x5909c0d5.
//
// Solidity: function price0CumulativeLast() view returns(uint256)
func (_TridentPool *TridentPoolCallerSession) Price0CumulativeLast() (*big.Int, error) {
	return _TridentPool.Contract.Price0CumulativeLast(&_TridentPool.CallOpts)
}

// Price1CumulativeLast is a free data retrieval call binding the contract method 0x5a3d5493.
//
// Solidity: function price1CumulativeLast() view returns(uint256)
func (_TridentPool *TridentPoolCaller) Price1CumulativeLast(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "price1CumulativeLast")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Price1CumulativeLast is a free data retrieval call binding the contract method 0x5a3d5493.
//
// Solidity: function price1CumulativeLast() view returns(uint256)
func (_TridentPool *TridentPoolSession) Price1CumulativeLast() (*big.Int, error) {
	return _TridentPool.Contract.Price1CumulativeLast(&_TridentPool.CallOpts)
}

// Price1CumulativeLast is a free data retrieval call binding the contract method 0x5a3d5493.
//
// Solidity: function price1CumulativeLast() view returns(uint256)
func (_TridentPool *TridentPoolCallerSession) Price1CumulativeLast() (*big.Int, error) {
	return _TridentPool.Contract.Price1CumulativeLast(&_TridentPool.CallOpts)
}

// SwapFee is a free data retrieval call binding the contract method 0x54cf2aeb.
//
// Solidity: function swapFee() view returns(uint256)
func (_TridentPool *TridentPoolCaller) SwapFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "swapFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SwapFee is a free data retrieval call binding the contract method 0x54cf2aeb.
//
// Solidity: function swapFee() view returns(uint256)
func (_TridentPool *TridentPoolSession) SwapFee() (*big.Int, error) {
	return _TridentPool.Contract.SwapFee(&_TridentPool.CallOpts)
}

// SwapFee is a free data retrieval call binding the contract method 0x54cf2aeb.
//
// Solidity: function swapFee() view returns(uint256)
func (_TridentPool *TridentPoolCallerSession) SwapFee() (*big.Int, error) {
	return _TridentPool.Contract.SwapFee(&_TridentPool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_TridentPool *TridentPoolCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_TridentPool *TridentPoolSession) Symbol() (string, error) {
	return _TridentPool.Contract.Symbol(&_TridentPool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_TridentPool *TridentPoolCallerSession) Symbol() (string, error) {
	return _TridentPool.Contract.Symbol(&_TridentPool.CallOpts)
}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_TridentPool *TridentPoolCaller) Token0(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "token0")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_TridentPool *TridentPoolSession) Token0() (common.Address, error) {
	return _TridentPool.Contract.Token0(&_TridentPool.CallOpts)
}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_TridentPool *TridentPoolCallerSession) Token0() (common.Address, error) {
	return _TridentPool.Contract.Token0(&_TridentPool.CallOpts)
}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_TridentPool *TridentPoolCaller) Token1(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "token1")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_TridentPool *TridentPoolSession) Token1() (common.Address, error) {
	return _TridentPool.Contract.Token1(&_TridentPool.CallOpts)
}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_TridentPool *TridentPoolCallerSession) Token1() (common.Address, error) {
	return _TridentPool.Contract.Token1(&_TridentPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_TridentPool *TridentPoolCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TridentPool.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_TridentPool *TridentPoolSession) TotalSupply() (*big.Int, error) {
	return _TridentPool.Contract.TotalSupply(&_TridentPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_TridentPool *TridentPoolCallerSession) TotalSupply() (*big.Int, error) {
	return _TridentPool.Contract.TotalSupply(&_TridentPool.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_TridentPool *TridentPoolTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _TridentPool.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_TridentPool *TridentPoolSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _TridentPool.Contract.Approve(&_TridentPool.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_TridentPool *TridentPoolTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _TridentPool.Contract.Approve(&_TridentPool.TransactOpts, spender, amount)
}

// Burn is a paid mutator transaction binding the contract method 0x2a07b6c7.
//
// Solidity: function burn(bytes data) returns((address,uint256)[] withdrawnAmounts)
func (_TridentPool *TridentPoolTransactor) Burn(opts *bind.TransactOpts, data []byte) (*types.Transaction, error) {
	return _TridentPool.contract.Transact(opts, "burn", data)
}

// Burn is a paid mutator transaction binding the contract method 0x2a07b6c7.
//
// Solidity: function burn(bytes data) returns((address,uint256)[] withdrawnAmounts)
func (_TridentPool *TridentPoolSession) Burn(data []byte) (*types.Transaction, error) {
	return _TridentPool.Contract.Burn(&_TridentPool.TransactOpts, data)
}

// Burn is a paid mutator transaction binding the contract method 0x2a07b6c7.
//
// Solidity: function burn(bytes data) returns((address,uint256)[] withdrawnAmounts)
func (_TridentPool *TridentPoolTransactorSession) Burn(data []byte) (*types.Transaction, error) {
	return _TridentPool.Contract.Burn(&_TridentPool.TransactOpts, data)
}

// BurnSingle is a paid mutator transaction binding the contract method 0xaf8c09bf.
//
// Solidity: function burnSingle(bytes data) returns(uint256 amountOut)
func (_TridentPool *TridentPoolTransactor) BurnSingle(opts *bind.TransactOpts, data []byte) (*types.Transaction, error) {
	return _TridentPool.contract.Transact(opts, "burnSingle", data)
}

// BurnSingle is a paid mutator transaction binding the contract method 0xaf8c09bf.
//
// Solidity: function burnSingle(bytes data) returns(uint256 amountOut)
func (_TridentPool *TridentPoolSession) BurnSingle(data []byte) (*types.Transaction, error) {
	return _TridentPool.Contract.BurnSingle(&_TridentPool.TransactOpts, data)
}

// BurnSingle is a paid mutator transaction binding the contract method 0xaf8c09bf.
//
// Solidity: function burnSingle(bytes data) returns(uint256 amountOut)
func (_TridentPool *TridentPoolTransactorSession) BurnSingle(data []byte) (*types.Transaction, error) {
	return _TridentPool.Contract.BurnSingle(&_TridentPool.TransactOpts, data)
}

// FlashSwap is a paid mutator transaction binding the contract method 0x053da1c8.
//
// Solidity: function flashSwap(bytes data) returns(uint256 amountOut)
func (_TridentPool *TridentPoolTransactor) FlashSwap(opts *bind.TransactOpts, data []byte) (*types.Transaction, error) {
	return _TridentPool.contract.Transact(opts, "flashSwap", data)
}

// FlashSwap is a paid mutator transaction binding the contract method 0x053da1c8.
//
// Solidity: function flashSwap(bytes data) returns(uint256 amountOut)
func (_TridentPool *TridentPoolSession) FlashSwap(data []byte) (*types.Transaction, error) {
	return _TridentPool.Contract.FlashSwap(&_TridentPool.TransactOpts, data)
}

// FlashSwap is a paid mutator transaction binding the contract method 0x053da1c8.
//
// Solidity: function flashSwap(bytes data) returns(uint256 amountOut)
func (_TridentPool *TridentPoolTransactorSession) FlashSwap(data []byte) (*types.Transaction, error) {
	return _TridentPool.Contract.FlashSwap(&_TridentPool.TransactOpts, data)
}

// Mint is a paid mutator transaction binding the contract method 0x7ba0e2e7.
//
// Solidity: function mint(bytes data) returns(uint256 liquidity)
func (_TridentPool *TridentPoolTransactor) Mint(opts *bind.TransactOpts, data []byte) (*types.Transaction, error) {
	return _TridentPool.contract.Transact(opts, "mint", data)
}

// Mint is a paid mutator transaction binding the contract method 0x7ba0e2e7.
//
// Solidity: function mint(bytes data) returns(uint256 liquidity)
func (_TridentPool *TridentPoolSession) Mint(data []byte) (*types.Transaction, error) {
	return _TridentPool.Contract.Mint(&_TridentPool.TransactOpts, data)
}

// Mint is a paid mutator transaction binding the contract method 0x7ba0e2e7.
//
// Solidity: function mint(bytes data) returns(uint256 liquidity)
func (_TridentPool *TridentPoolTransactorSession) Mint(data []byte) (*types.Transaction, error) {
	return _TridentPool.Contract.Mint(&_TridentPool.TransactOpts, data)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_TridentPool *TridentPoolTransactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _TridentPool.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_TridentPool *TridentPoolSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _TridentPool.Contract.Permit(&_TridentPool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_TridentPool *TridentPoolTransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _TridentPool.Contract.Permit(&_TridentPool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Swap is a paid mutator transaction binding the contract method 0x627dd56a.
//
// Solidity: function swap(bytes data) returns(uint256 amountOut)
func (_TridentPool *TridentPoolTransactor) Swap(opts *bind.TransactOpts, data []byte) (*types.Transaction, error) {
	return _TridentPool.contract.Transact(opts, "swap", data)
}

// Swap is a paid mutator transaction binding the contract method 0x627dd56a.
//
// Solidity: function swap(bytes data) returns(uint256 amountOut)
func (_TridentPool *TridentPoolSession) Swap(data []byte) (*types.Transaction, error) {
	return _TridentPool.Contract.Swap(&_TridentPool.TransactOpts, data)
}

// Swap is a paid mutator transaction binding the contract method 0x627dd56a.
//
// Solidity: function swap(bytes data) returns(uint256 amountOut)
func (_TridentPool *TridentPoolTransactorSession) Swap(data []byte) (*types.Transaction, error) {
	return _TridentPool.Contract.Swap(&_TridentPool.TransactOpts, data)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_TridentPool *TridentPoolTransactor) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _TridentPool.contract.Transact(opts, "transfer", to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_TridentPool *TridentPoolSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _TridentPool.Contract.Transfer(&_TridentPool.TransactOpts, to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_TridentPool *TridentPoolTransactorSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _TridentPool.Contract.Transfer(&_TridentPool.TransactOpts, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_TridentPool *TridentPoolTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _TridentPool.contract.Transact(opts, "transferFrom", from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_TridentPool *TridentPoolSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _TridentPool.Contract.TransferFrom(&_TridentPool.TransactOpts, from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_TridentPool *TridentPoolTransactorSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _TridentPool.Contract.TransferFrom(&_TridentPool.TransactOpts, from, to, amount)
}

// UpdateBarFee is a paid mutator transaction binding the contract method 0x92bc3219.
//
// Solidity: function updateBarFee() returns()
func (_TridentPool *TridentPoolTransactor) UpdateBarFee(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TridentPool.contract.Transact(opts, "updateBarFee")
}

// UpdateBarFee is a paid mutator transaction binding the contract method 0x92bc3219.
//
// Solidity: function updateBarFee() returns()
func (_TridentPool *TridentPoolSession) UpdateBarFee() (*types.Transaction, error) {
	return _TridentPool.Contract.UpdateBarFee(&_TridentPool.TransactOpts)
}

// UpdateBarFee is a paid mutator transaction binding the contract method 0x92bc3219.
//
// Solidity: function updateBarFee() returns()
func (_TridentPool *TridentPoolTransactorSession) UpdateBarFee() (*types.Transaction, error) {
	return _TridentPool.Contract.UpdateBarFee(&_TridentPool.TransactOpts)
}

// TridentPoolApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the TridentPool contract.
type TridentPoolApprovalIterator struct {
	Event *TridentPoolApproval // Event containing the contract specifics and raw log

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
func (it *TridentPoolApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TridentPoolApproval)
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
		it.Event = new(TridentPoolApproval)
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
func (it *TridentPoolApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TridentPoolApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TridentPoolApproval represents a Approval event raised by the TridentPool contract.
type TridentPoolApproval struct {
	Owner   common.Address
	Spender common.Address
	Amount  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_TridentPool *TridentPoolFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*TridentPoolApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _TridentPool.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &TridentPoolApprovalIterator{contract: _TridentPool.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_TridentPool *TridentPoolFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *TridentPoolApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _TridentPool.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TridentPoolApproval)
				if err := _TridentPool.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_TridentPool *TridentPoolFilterer) ParseApproval(log types.Log) (*TridentPoolApproval, error) {
	event := new(TridentPoolApproval)
	if err := _TridentPool.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TridentPoolBurnIterator is returned from FilterBurn and is used to iterate over the raw logs and unpacked data for Burn events raised by the TridentPool contract.
type TridentPoolBurnIterator struct {
	Event *TridentPoolBurn // Event containing the contract specifics and raw log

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
func (it *TridentPoolBurnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TridentPoolBurn)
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
		it.Event = new(TridentPoolBurn)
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
func (it *TridentPoolBurnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TridentPoolBurnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TridentPoolBurn represents a Burn event raised by the TridentPool contract.
type TridentPoolBurn struct {
	Sender    common.Address
	Amount0   *big.Int
	Amount1   *big.Int
	Recipient common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterBurn is a free log retrieval operation binding the contract event 0xdccd412f0b1252819cb1fd330b93224ca42612892bb3f4f789976e6d81936496.
//
// Solidity: event Burn(address indexed sender, uint256 amount0, uint256 amount1, address indexed recipient)
func (_TridentPool *TridentPoolFilterer) FilterBurn(opts *bind.FilterOpts, sender []common.Address, recipient []common.Address) (*TridentPoolBurnIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _TridentPool.contract.FilterLogs(opts, "Burn", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return &TridentPoolBurnIterator{contract: _TridentPool.contract, event: "Burn", logs: logs, sub: sub}, nil
}

// WatchBurn is a free log subscription operation binding the contract event 0xdccd412f0b1252819cb1fd330b93224ca42612892bb3f4f789976e6d81936496.
//
// Solidity: event Burn(address indexed sender, uint256 amount0, uint256 amount1, address indexed recipient)
func (_TridentPool *TridentPoolFilterer) WatchBurn(opts *bind.WatchOpts, sink chan<- *TridentPoolBurn, sender []common.Address, recipient []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _TridentPool.contract.WatchLogs(opts, "Burn", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TridentPoolBurn)
				if err := _TridentPool.contract.UnpackLog(event, "Burn", log); err != nil {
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

// ParseBurn is a log parse operation binding the contract event 0xdccd412f0b1252819cb1fd330b93224ca42612892bb3f4f789976e6d81936496.
//
// Solidity: event Burn(address indexed sender, uint256 amount0, uint256 amount1, address indexed recipient)
func (_TridentPool *TridentPoolFilterer) ParseBurn(log types.Log) (*TridentPoolBurn, error) {
	event := new(TridentPoolBurn)
	if err := _TridentPool.contract.UnpackLog(event, "Burn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TridentPoolMintIterator is returned from FilterMint and is used to iterate over the raw logs and unpacked data for Mint events raised by the TridentPool contract.
type TridentPoolMintIterator struct {
	Event *TridentPoolMint // Event containing the contract specifics and raw log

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
func (it *TridentPoolMintIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TridentPoolMint)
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
		it.Event = new(TridentPoolMint)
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
func (it *TridentPoolMintIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TridentPoolMintIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TridentPoolMint represents a Mint event raised by the TridentPool contract.
type TridentPoolMint struct {
	Sender    common.Address
	Amount0   *big.Int
	Amount1   *big.Int
	Recipient common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterMint is a free log retrieval operation binding the contract event 0xdbba30eb0402b389513e87f51f4db2db80bed454384ec6925a24097c3548a02a.
//
// Solidity: event Mint(address indexed sender, uint256 amount0, uint256 amount1, address indexed recipient)
func (_TridentPool *TridentPoolFilterer) FilterMint(opts *bind.FilterOpts, sender []common.Address, recipient []common.Address) (*TridentPoolMintIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _TridentPool.contract.FilterLogs(opts, "Mint", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return &TridentPoolMintIterator{contract: _TridentPool.contract, event: "Mint", logs: logs, sub: sub}, nil
}

// WatchMint is a free log subscription operation binding the contract event 0xdbba30eb0402b389513e87f51f4db2db80bed454384ec6925a24097c3548a02a.
//
// Solidity: event Mint(address indexed sender, uint256 amount0, uint256 amount1, address indexed recipient)
func (_TridentPool *TridentPoolFilterer) WatchMint(opts *bind.WatchOpts, sink chan<- *TridentPoolMint, sender []common.Address, recipient []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _TridentPool.contract.WatchLogs(opts, "Mint", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TridentPoolMint)
				if err := _TridentPool.contract.UnpackLog(event, "Mint", log); err != nil {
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

// ParseMint is a log parse operation binding the contract event 0xdbba30eb0402b389513e87f51f4db2db80bed454384ec6925a24097c3548a02a.
//
// Solidity: event Mint(address indexed sender, uint256 amount0, uint256 amount1, address indexed recipient)
func (_TridentPool *TridentPoolFilterer) ParseMint(log types.Log) (*TridentPoolMint, error) {
	event := new(TridentPoolMint)
	if err := _TridentPool.contract.UnpackLog(event, "Mint", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TridentPoolSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the TridentPool contract.
type TridentPoolSwapIterator struct {
	Event *TridentPoolSwap // Event containing the contract specifics and raw log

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
func (it *TridentPoolSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TridentPoolSwap)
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
		it.Event = new(TridentPoolSwap)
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
func (it *TridentPoolSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TridentPoolSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TridentPoolSwap represents a Swap event raised by the TridentPool contract.
type TridentPoolSwap struct {
	Recipient common.Address
	TokenIn   common.Address
	TokenOut  common.Address
	AmountIn  *big.Int
	AmountOut *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0xcd3829a3813dc3cdd188fd3d01dcf3268c16be2fdd2dd21d0665418816e46062.
//
// Solidity: event Swap(address indexed recipient, address indexed tokenIn, address indexed tokenOut, uint256 amountIn, uint256 amountOut)
func (_TridentPool *TridentPoolFilterer) FilterSwap(opts *bind.FilterOpts, recipient []common.Address, tokenIn []common.Address, tokenOut []common.Address) (*TridentPoolSwapIterator, error) {

	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var tokenInRule []interface{}
	for _, tokenInItem := range tokenIn {
		tokenInRule = append(tokenInRule, tokenInItem)
	}
	var tokenOutRule []interface{}
	for _, tokenOutItem := range tokenOut {
		tokenOutRule = append(tokenOutRule, tokenOutItem)
	}

	logs, sub, err := _TridentPool.contract.FilterLogs(opts, "Swap", recipientRule, tokenInRule, tokenOutRule)
	if err != nil {
		return nil, err
	}
	return &TridentPoolSwapIterator{contract: _TridentPool.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0xcd3829a3813dc3cdd188fd3d01dcf3268c16be2fdd2dd21d0665418816e46062.
//
// Solidity: event Swap(address indexed recipient, address indexed tokenIn, address indexed tokenOut, uint256 amountIn, uint256 amountOut)
func (_TridentPool *TridentPoolFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *TridentPoolSwap, recipient []common.Address, tokenIn []common.Address, tokenOut []common.Address) (event.Subscription, error) {

	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var tokenInRule []interface{}
	for _, tokenInItem := range tokenIn {
		tokenInRule = append(tokenInRule, tokenInItem)
	}
	var tokenOutRule []interface{}
	for _, tokenOutItem := range tokenOut {
		tokenOutRule = append(tokenOutRule, tokenOutItem)
	}

	logs, sub, err := _TridentPool.contract.WatchLogs(opts, "Swap", recipientRule, tokenInRule, tokenOutRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TridentPoolSwap)
				if err := _TridentPool.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0xcd3829a3813dc3cdd188fd3d01dcf3268c16be2fdd2dd21d0665418816e46062.
//
// Solidity: event Swap(address indexed recipient, address indexed tokenIn, address indexed tokenOut, uint256 amountIn, uint256 amountOut)
func (_TridentPool *TridentPoolFilterer) ParseSwap(log types.Log) (*TridentPoolSwap, error) {
	event := new(TridentPoolSwap)
	if err := _TridentPool.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TridentPoolSyncIterator is returned from FilterSync and is used to iterate over the raw logs and unpacked data for Sync events raised by the TridentPool contract.
type TridentPoolSyncIterator struct {
	Event *TridentPoolSync // Event containing the contract specifics and raw log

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
func (it *TridentPoolSyncIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TridentPoolSync)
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
		it.Event = new(TridentPoolSync)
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
func (it *TridentPoolSyncIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TridentPoolSyncIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TridentPoolSync represents a Sync event raised by the TridentPool contract.
type TridentPoolSync struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSync is a free log retrieval operation binding the contract event 0xcf2aa50876cdfbb541206f89af0ee78d44a2abf8d328e37fa4917f982149848a.
//
// Solidity: event Sync(uint256 reserve0, uint256 reserve1)
func (_TridentPool *TridentPoolFilterer) FilterSync(opts *bind.FilterOpts) (*TridentPoolSyncIterator, error) {

	logs, sub, err := _TridentPool.contract.FilterLogs(opts, "Sync")
	if err != nil {
		return nil, err
	}
	return &TridentPoolSyncIterator{contract: _TridentPool.contract, event: "Sync", logs: logs, sub: sub}, nil
}

// WatchSync is a free log subscription operation binding the contract event 0xcf2aa50876cdfbb541206f89af0ee78d44a2abf8d328e37fa4917f982149848a.
//
// Solidity: event Sync(uint256 reserve0, uint256 reserve1)
func (_TridentPool *TridentPoolFilterer) WatchSync(opts *bind.WatchOpts, sink chan<- *TridentPoolSync) (event.Subscription, error) {

	logs, sub, err := _TridentPool.contract.WatchLogs(opts, "Sync")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TridentPoolSync)
				if err := _TridentPool.contract.UnpackLog(event, "Sync", log); err != nil {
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

// ParseSync is a log parse operation binding the contract event 0xcf2aa50876cdfbb541206f89af0ee78d44a2abf8d328e37fa4917f982149848a.
//
// Solidity: event Sync(uint256 reserve0, uint256 reserve1)
func (_TridentPool *TridentPoolFilterer) ParseSync(log types.Log) (*TridentPoolSync, error) {
	event := new(TridentPoolSync)
	if err := _TridentPool.contract.UnpackLog(event, "Sync", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TridentPoolTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the TridentPool contract.
type TridentPoolTransferIterator struct {
	Event *TridentPoolTransfer // Event containing the contract specifics and raw log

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
func (it *TridentPoolTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TridentPoolTransfer)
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
		it.Event = new(TridentPoolTransfer)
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
func (it *TridentPoolTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TridentPoolTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TridentPoolTransfer represents a Transfer event raised by the TridentPool contract.
type TridentPoolTransfer struct {
	From   common.Address
	To     common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_TridentPool *TridentPoolFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*TridentPoolTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _TridentPool.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &TridentPoolTransferIterator{contract: _TridentPool.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_TridentPool *TridentPoolFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *TridentPoolTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _TridentPool.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TridentPoolTransfer)
				if err := _TridentPool.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_TridentPool *TridentPoolFilterer) ParseTransfer(log types.Log) (*TridentPoolTransfer, error) {
	event := new(TridentPoolTransfer)
	if err := _TridentPool.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
