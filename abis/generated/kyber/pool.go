// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package kyber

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

// KyberSwapPoolMetaData contains all meta data concerning the KyberSwapPool contract.
var KyberSwapPoolMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"stateMutability\":\"nonpayable\",\"inputs\":[]},{\"type\":\"event\",\"name\":\"Approval\",\"inputs\":[{\"type\":\"address\",\"name\":\"owner\",\"internalType\":\"address\",\"indexed\":true},{\"type\":\"address\",\"name\":\"spender\",\"internalType\":\"address\",\"indexed\":true},{\"type\":\"uint256\",\"name\":\"value\",\"internalType\":\"uint256\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Burn\",\"inputs\":[{\"type\":\"address\",\"name\":\"sender\",\"internalType\":\"address\",\"indexed\":true},{\"type\":\"uint256\",\"name\":\"amount0\",\"internalType\":\"uint256\",\"indexed\":false},{\"type\":\"uint256\",\"name\":\"amount1\",\"internalType\":\"uint256\",\"indexed\":false},{\"type\":\"address\",\"name\":\"to\",\"internalType\":\"address\",\"indexed\":true}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Mint\",\"inputs\":[{\"type\":\"address\",\"name\":\"sender\",\"internalType\":\"address\",\"indexed\":true},{\"type\":\"uint256\",\"name\":\"amount0\",\"internalType\":\"uint256\",\"indexed\":false},{\"type\":\"uint256\",\"name\":\"amount1\",\"internalType\":\"uint256\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Swap\",\"inputs\":[{\"type\":\"address\",\"name\":\"sender\",\"internalType\":\"address\",\"indexed\":true},{\"type\":\"uint256\",\"name\":\"amount0In\",\"internalType\":\"uint256\",\"indexed\":false},{\"type\":\"uint256\",\"name\":\"amount1In\",\"internalType\":\"uint256\",\"indexed\":false},{\"type\":\"uint256\",\"name\":\"amount0Out\",\"internalType\":\"uint256\",\"indexed\":false},{\"type\":\"uint256\",\"name\":\"amount1Out\",\"internalType\":\"uint256\",\"indexed\":false},{\"type\":\"address\",\"name\":\"to\",\"internalType\":\"address\",\"indexed\":true},{\"type\":\"uint256\",\"name\":\"feeInPrecision\",\"internalType\":\"uint256\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Sync\",\"inputs\":[{\"type\":\"uint256\",\"name\":\"vReserve0\",\"internalType\":\"uint256\",\"indexed\":false},{\"type\":\"uint256\",\"name\":\"vReserve1\",\"internalType\":\"uint256\",\"indexed\":false},{\"type\":\"uint256\",\"name\":\"reserve0\",\"internalType\":\"uint256\",\"indexed\":false},{\"type\":\"uint256\",\"name\":\"reserve1\",\"internalType\":\"uint256\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Transfer\",\"inputs\":[{\"type\":\"address\",\"name\":\"from\",\"internalType\":\"address\",\"indexed\":true},{\"type\":\"address\",\"name\":\"to\",\"internalType\":\"address\",\"indexed\":true},{\"type\":\"uint256\",\"name\":\"value\",\"internalType\":\"uint256\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"UpdateEMA\",\"inputs\":[{\"type\":\"uint256\",\"name\":\"shortEMA\",\"internalType\":\"uint256\",\"indexed\":false},{\"type\":\"uint256\",\"name\":\"longEMA\",\"internalType\":\"uint256\",\"indexed\":false},{\"type\":\"uint128\",\"name\":\"lastBlockVolume\",\"internalType\":\"uint128\",\"indexed\":false},{\"type\":\"uint256\",\"name\":\"skipBlock\",\"internalType\":\"uint256\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"uint256\",\"name\":\"\",\"internalType\":\"uint256\"}],\"name\":\"MINIMUM_LIQUIDITY\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"bytes32\",\"name\":\"\",\"internalType\":\"bytes32\"}],\"name\":\"PERMIT_TYPEHASH\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"uint256\",\"name\":\"\",\"internalType\":\"uint256\"}],\"name\":\"allowance\",\"inputs\":[{\"type\":\"address\",\"name\":\"owner\",\"internalType\":\"address\"},{\"type\":\"address\",\"name\":\"spender\",\"internalType\":\"address\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"uint32\",\"name\":\"\",\"internalType\":\"uint32\"}],\"name\":\"ampBps\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"outputs\":[{\"type\":\"bool\",\"name\":\"\",\"internalType\":\"bool\"}],\"name\":\"approve\",\"inputs\":[{\"type\":\"address\",\"name\":\"spender\",\"internalType\":\"address\"},{\"type\":\"uint256\",\"name\":\"amount\",\"internalType\":\"uint256\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"uint256\",\"name\":\"\",\"internalType\":\"uint256\"}],\"name\":\"balanceOf\",\"inputs\":[{\"type\":\"address\",\"name\":\"account\",\"internalType\":\"address\"}]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"outputs\":[{\"type\":\"uint256\",\"name\":\"amount0\",\"internalType\":\"uint256\"},{\"type\":\"uint256\",\"name\":\"amount1\",\"internalType\":\"uint256\"}],\"name\":\"burn\",\"inputs\":[{\"type\":\"address\",\"name\":\"to\",\"internalType\":\"address\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"uint8\",\"name\":\"\",\"internalType\":\"uint8\"}],\"name\":\"decimals\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"outputs\":[{\"type\":\"bool\",\"name\":\"\",\"internalType\":\"bool\"}],\"name\":\"decreaseAllowance\",\"inputs\":[{\"type\":\"address\",\"name\":\"spender\",\"internalType\":\"address\"},{\"type\":\"uint256\",\"name\":\"subtractedValue\",\"internalType\":\"uint256\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"bytes32\",\"name\":\"\",\"internalType\":\"bytes32\"}],\"name\":\"domainSeparator\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"address\",\"name\":\"\",\"internalType\":\"contractIDMMFactory\"}],\"name\":\"factory\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"uint112\",\"name\":\"_reserve0\",\"internalType\":\"uint112\"},{\"type\":\"uint112\",\"name\":\"_reserve1\",\"internalType\":\"uint112\"}],\"name\":\"getReserves\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"uint112\",\"name\":\"_reserve0\",\"internalType\":\"uint112\"},{\"type\":\"uint112\",\"name\":\"_reserve1\",\"internalType\":\"uint112\"},{\"type\":\"uint112\",\"name\":\"_vReserve0\",\"internalType\":\"uint112\"},{\"type\":\"uint112\",\"name\":\"_vReserve1\",\"internalType\":\"uint112\"},{\"type\":\"uint256\",\"name\":\"feeInPrecision\",\"internalType\":\"uint256\"}],\"name\":\"getTradeInfo\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"uint128\",\"name\":\"_shortEMA\",\"internalType\":\"uint128\"},{\"type\":\"uint128\",\"name\":\"_longEMA\",\"internalType\":\"uint128\"},{\"type\":\"uint128\",\"name\":\"_currentBlockVolume\",\"internalType\":\"uint128\"},{\"type\":\"uint128\",\"name\":\"_lastTradeBlock\",\"internalType\":\"uint128\"}],\"name\":\"getVolumeTrendData\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"outputs\":[{\"type\":\"bool\",\"name\":\"\",\"internalType\":\"bool\"}],\"name\":\"increaseAllowance\",\"inputs\":[{\"type\":\"address\",\"name\":\"spender\",\"internalType\":\"address\"},{\"type\":\"uint256\",\"name\":\"addedValue\",\"internalType\":\"uint256\"}]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"outputs\":[],\"name\":\"initialize\",\"inputs\":[{\"type\":\"address\",\"name\":\"_token0\",\"internalType\":\"contractIERC20\"},{\"type\":\"address\",\"name\":\"_token1\",\"internalType\":\"contractIERC20\"},{\"type\":\"uint32\",\"name\":\"_ampBps\",\"internalType\":\"uint32\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"uint256\",\"name\":\"\",\"internalType\":\"uint256\"}],\"name\":\"kLast\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"outputs\":[{\"type\":\"uint256\",\"name\":\"liquidity\",\"internalType\":\"uint256\"}],\"name\":\"mint\",\"inputs\":[{\"type\":\"address\",\"name\":\"to\",\"internalType\":\"address\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"string\",\"name\":\"\",\"internalType\":\"string\"}],\"name\":\"name\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"uint256\",\"name\":\"\",\"internalType\":\"uint256\"}],\"name\":\"nonces\",\"inputs\":[{\"type\":\"address\",\"name\":\"\",\"internalType\":\"address\"}]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"outputs\":[],\"name\":\"permit\",\"inputs\":[{\"type\":\"address\",\"name\":\"owner\",\"internalType\":\"address\"},{\"type\":\"address\",\"name\":\"spender\",\"internalType\":\"address\"},{\"type\":\"uint256\",\"name\":\"value\",\"internalType\":\"uint256\"},{\"type\":\"uint256\",\"name\":\"deadline\",\"internalType\":\"uint256\"},{\"type\":\"uint8\",\"name\":\"v\",\"internalType\":\"uint8\"},{\"type\":\"bytes32\",\"name\":\"r\",\"internalType\":\"bytes32\"},{\"type\":\"bytes32\",\"name\":\"s\",\"internalType\":\"bytes32\"}]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"outputs\":[],\"name\":\"skim\",\"inputs\":[{\"type\":\"address\",\"name\":\"to\",\"internalType\":\"address\"}]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"outputs\":[],\"name\":\"swap\",\"inputs\":[{\"type\":\"uint256\",\"name\":\"amount0Out\",\"internalType\":\"uint256\"},{\"type\":\"uint256\",\"name\":\"amount1Out\",\"internalType\":\"uint256\"},{\"type\":\"address\",\"name\":\"to\",\"internalType\":\"address\"},{\"type\":\"bytes\",\"name\":\"callbackData\",\"internalType\":\"bytes\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"string\",\"name\":\"\",\"internalType\":\"string\"}],\"name\":\"symbol\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"outputs\":[],\"name\":\"sync\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"address\",\"name\":\"\",\"internalType\":\"contractIERC20\"}],\"name\":\"token0\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"address\",\"name\":\"\",\"internalType\":\"contractIERC20\"}],\"name\":\"token1\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"uint256\",\"name\":\"\",\"internalType\":\"uint256\"}],\"name\":\"totalSupply\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"outputs\":[{\"type\":\"bool\",\"name\":\"\",\"internalType\":\"bool\"}],\"name\":\"transfer\",\"inputs\":[{\"type\":\"address\",\"name\":\"recipient\",\"internalType\":\"address\"},{\"type\":\"uint256\",\"name\":\"amount\",\"internalType\":\"uint256\"}]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"outputs\":[{\"type\":\"bool\",\"name\":\"\",\"internalType\":\"bool\"}],\"name\":\"transferFrom\",\"inputs\":[{\"type\":\"address\",\"name\":\"sender\",\"internalType\":\"address\"},{\"type\":\"address\",\"name\":\"recipient\",\"internalType\":\"address\"},{\"type\":\"uint256\",\"name\":\"amount\",\"internalType\":\"uint256\"}]}]",
}

// KyberSwapPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use KyberSwapPoolMetaData.ABI instead.
var KyberSwapPoolABI = KyberSwapPoolMetaData.ABI

// KyberSwapPool is an auto generated Go binding around an Ethereum contract.
type KyberSwapPool struct {
	KyberSwapPoolCaller     // Read-only binding to the contract
	KyberSwapPoolTransactor // Write-only binding to the contract
	KyberSwapPoolFilterer   // Log filterer for contract events
}

// KyberSwapPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type KyberSwapPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// KyberSwapPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type KyberSwapPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// KyberSwapPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type KyberSwapPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// KyberSwapPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type KyberSwapPoolSession struct {
	Contract     *KyberSwapPool    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// KyberSwapPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type KyberSwapPoolCallerSession struct {
	Contract *KyberSwapPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// KyberSwapPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type KyberSwapPoolTransactorSession struct {
	Contract     *KyberSwapPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// KyberSwapPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type KyberSwapPoolRaw struct {
	Contract *KyberSwapPool // Generic contract binding to access the raw methods on
}

// KyberSwapPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type KyberSwapPoolCallerRaw struct {
	Contract *KyberSwapPoolCaller // Generic read-only contract binding to access the raw methods on
}

// KyberSwapPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type KyberSwapPoolTransactorRaw struct {
	Contract *KyberSwapPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewKyberSwapPool creates a new instance of KyberSwapPool, bound to a specific deployed contract.
func NewKyberSwapPool(address common.Address, backend bind.ContractBackend) (*KyberSwapPool, error) {
	contract, err := bindKyberSwapPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &KyberSwapPool{KyberSwapPoolCaller: KyberSwapPoolCaller{contract: contract}, KyberSwapPoolTransactor: KyberSwapPoolTransactor{contract: contract}, KyberSwapPoolFilterer: KyberSwapPoolFilterer{contract: contract}}, nil
}

// NewKyberSwapPoolCaller creates a new read-only instance of KyberSwapPool, bound to a specific deployed contract.
func NewKyberSwapPoolCaller(address common.Address, caller bind.ContractCaller) (*KyberSwapPoolCaller, error) {
	contract, err := bindKyberSwapPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &KyberSwapPoolCaller{contract: contract}, nil
}

// NewKyberSwapPoolTransactor creates a new write-only instance of KyberSwapPool, bound to a specific deployed contract.
func NewKyberSwapPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*KyberSwapPoolTransactor, error) {
	contract, err := bindKyberSwapPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &KyberSwapPoolTransactor{contract: contract}, nil
}

// NewKyberSwapPoolFilterer creates a new log filterer instance of KyberSwapPool, bound to a specific deployed contract.
func NewKyberSwapPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*KyberSwapPoolFilterer, error) {
	contract, err := bindKyberSwapPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &KyberSwapPoolFilterer{contract: contract}, nil
}

// bindKyberSwapPool binds a generic wrapper to an already deployed contract.
func bindKyberSwapPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := KyberSwapPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_KyberSwapPool *KyberSwapPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _KyberSwapPool.Contract.KyberSwapPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_KyberSwapPool *KyberSwapPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.KyberSwapPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_KyberSwapPool *KyberSwapPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.KyberSwapPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_KyberSwapPool *KyberSwapPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _KyberSwapPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_KyberSwapPool *KyberSwapPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_KyberSwapPool *KyberSwapPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.contract.Transact(opts, method, params...)
}

// MINIMUMLIQUIDITY is a free data retrieval call binding the contract method 0xba9a7a56.
//
// Solidity: function MINIMUM_LIQUIDITY() view returns(uint256)
func (_KyberSwapPool *KyberSwapPoolCaller) MINIMUMLIQUIDITY(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _KyberSwapPool.contract.Call(opts, &out, "MINIMUM_LIQUIDITY")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MINIMUMLIQUIDITY is a free data retrieval call binding the contract method 0xba9a7a56.
//
// Solidity: function MINIMUM_LIQUIDITY() view returns(uint256)
func (_KyberSwapPool *KyberSwapPoolSession) MINIMUMLIQUIDITY() (*big.Int, error) {
	return _KyberSwapPool.Contract.MINIMUMLIQUIDITY(&_KyberSwapPool.CallOpts)
}

// MINIMUMLIQUIDITY is a free data retrieval call binding the contract method 0xba9a7a56.
//
// Solidity: function MINIMUM_LIQUIDITY() view returns(uint256)
func (_KyberSwapPool *KyberSwapPoolCallerSession) MINIMUMLIQUIDITY() (*big.Int, error) {
	return _KyberSwapPool.Contract.MINIMUMLIQUIDITY(&_KyberSwapPool.CallOpts)
}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_KyberSwapPool *KyberSwapPoolCaller) PERMITTYPEHASH(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _KyberSwapPool.contract.Call(opts, &out, "PERMIT_TYPEHASH")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_KyberSwapPool *KyberSwapPoolSession) PERMITTYPEHASH() ([32]byte, error) {
	return _KyberSwapPool.Contract.PERMITTYPEHASH(&_KyberSwapPool.CallOpts)
}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_KyberSwapPool *KyberSwapPoolCallerSession) PERMITTYPEHASH() ([32]byte, error) {
	return _KyberSwapPool.Contract.PERMITTYPEHASH(&_KyberSwapPool.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_KyberSwapPool *KyberSwapPoolCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _KyberSwapPool.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_KyberSwapPool *KyberSwapPoolSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _KyberSwapPool.Contract.Allowance(&_KyberSwapPool.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_KyberSwapPool *KyberSwapPoolCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _KyberSwapPool.Contract.Allowance(&_KyberSwapPool.CallOpts, owner, spender)
}

// AmpBps is a free data retrieval call binding the contract method 0x49386b16.
//
// Solidity: function ampBps() view returns(uint32)
func (_KyberSwapPool *KyberSwapPoolCaller) AmpBps(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _KyberSwapPool.contract.Call(opts, &out, "ampBps")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// AmpBps is a free data retrieval call binding the contract method 0x49386b16.
//
// Solidity: function ampBps() view returns(uint32)
func (_KyberSwapPool *KyberSwapPoolSession) AmpBps() (uint32, error) {
	return _KyberSwapPool.Contract.AmpBps(&_KyberSwapPool.CallOpts)
}

// AmpBps is a free data retrieval call binding the contract method 0x49386b16.
//
// Solidity: function ampBps() view returns(uint32)
func (_KyberSwapPool *KyberSwapPoolCallerSession) AmpBps() (uint32, error) {
	return _KyberSwapPool.Contract.AmpBps(&_KyberSwapPool.CallOpts)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_KyberSwapPool *KyberSwapPoolCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _KyberSwapPool.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_KyberSwapPool *KyberSwapPoolSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _KyberSwapPool.Contract.BalanceOf(&_KyberSwapPool.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_KyberSwapPool *KyberSwapPoolCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _KyberSwapPool.Contract.BalanceOf(&_KyberSwapPool.CallOpts, account)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_KyberSwapPool *KyberSwapPoolCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _KyberSwapPool.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_KyberSwapPool *KyberSwapPoolSession) Decimals() (uint8, error) {
	return _KyberSwapPool.Contract.Decimals(&_KyberSwapPool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_KyberSwapPool *KyberSwapPoolCallerSession) Decimals() (uint8, error) {
	return _KyberSwapPool.Contract.Decimals(&_KyberSwapPool.CallOpts)
}

// DomainSeparator is a free data retrieval call binding the contract method 0xf698da25.
//
// Solidity: function domainSeparator() view returns(bytes32)
func (_KyberSwapPool *KyberSwapPoolCaller) DomainSeparator(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _KyberSwapPool.contract.Call(opts, &out, "domainSeparator")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DomainSeparator is a free data retrieval call binding the contract method 0xf698da25.
//
// Solidity: function domainSeparator() view returns(bytes32)
func (_KyberSwapPool *KyberSwapPoolSession) DomainSeparator() ([32]byte, error) {
	return _KyberSwapPool.Contract.DomainSeparator(&_KyberSwapPool.CallOpts)
}

// DomainSeparator is a free data retrieval call binding the contract method 0xf698da25.
//
// Solidity: function domainSeparator() view returns(bytes32)
func (_KyberSwapPool *KyberSwapPoolCallerSession) DomainSeparator() ([32]byte, error) {
	return _KyberSwapPool.Contract.DomainSeparator(&_KyberSwapPool.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_KyberSwapPool *KyberSwapPoolCaller) Factory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _KyberSwapPool.contract.Call(opts, &out, "factory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_KyberSwapPool *KyberSwapPoolSession) Factory() (common.Address, error) {
	return _KyberSwapPool.Contract.Factory(&_KyberSwapPool.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_KyberSwapPool *KyberSwapPoolCallerSession) Factory() (common.Address, error) {
	return _KyberSwapPool.Contract.Factory(&_KyberSwapPool.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint112 _reserve0, uint112 _reserve1)
func (_KyberSwapPool *KyberSwapPoolCaller) GetReserves(opts *bind.CallOpts) (struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
}, error) {
	var out []interface{}
	err := _KyberSwapPool.contract.Call(opts, &out, "getReserves")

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
// Solidity: function getReserves() view returns(uint112 _reserve0, uint112 _reserve1)
func (_KyberSwapPool *KyberSwapPoolSession) GetReserves() (struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
}, error) {
	return _KyberSwapPool.Contract.GetReserves(&_KyberSwapPool.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint112 _reserve0, uint112 _reserve1)
func (_KyberSwapPool *KyberSwapPoolCallerSession) GetReserves() (struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
}, error) {
	return _KyberSwapPool.Contract.GetReserves(&_KyberSwapPool.CallOpts)
}

// GetTradeInfo is a free data retrieval call binding the contract method 0xd6694027.
//
// Solidity: function getTradeInfo() view returns(uint112 _reserve0, uint112 _reserve1, uint112 _vReserve0, uint112 _vReserve1, uint256 feeInPrecision)
func (_KyberSwapPool *KyberSwapPoolCaller) GetTradeInfo(opts *bind.CallOpts) (struct {
	Reserve0       *big.Int
	Reserve1       *big.Int
	VReserve0      *big.Int
	VReserve1      *big.Int
	FeeInPrecision *big.Int
}, error) {
	var out []interface{}
	err := _KyberSwapPool.contract.Call(opts, &out, "getTradeInfo")

	outstruct := new(struct {
		Reserve0       *big.Int
		Reserve1       *big.Int
		VReserve0      *big.Int
		VReserve1      *big.Int
		FeeInPrecision *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Reserve0 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Reserve1 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.VReserve0 = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.VReserve1 = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.FeeInPrecision = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetTradeInfo is a free data retrieval call binding the contract method 0xd6694027.
//
// Solidity: function getTradeInfo() view returns(uint112 _reserve0, uint112 _reserve1, uint112 _vReserve0, uint112 _vReserve1, uint256 feeInPrecision)
func (_KyberSwapPool *KyberSwapPoolSession) GetTradeInfo() (struct {
	Reserve0       *big.Int
	Reserve1       *big.Int
	VReserve0      *big.Int
	VReserve1      *big.Int
	FeeInPrecision *big.Int
}, error) {
	return _KyberSwapPool.Contract.GetTradeInfo(&_KyberSwapPool.CallOpts)
}

// GetTradeInfo is a free data retrieval call binding the contract method 0xd6694027.
//
// Solidity: function getTradeInfo() view returns(uint112 _reserve0, uint112 _reserve1, uint112 _vReserve0, uint112 _vReserve1, uint256 feeInPrecision)
func (_KyberSwapPool *KyberSwapPoolCallerSession) GetTradeInfo() (struct {
	Reserve0       *big.Int
	Reserve1       *big.Int
	VReserve0      *big.Int
	VReserve1      *big.Int
	FeeInPrecision *big.Int
}, error) {
	return _KyberSwapPool.Contract.GetTradeInfo(&_KyberSwapPool.CallOpts)
}

// GetVolumeTrendData is a free data retrieval call binding the contract method 0x0d94d50b.
//
// Solidity: function getVolumeTrendData() view returns(uint128 _shortEMA, uint128 _longEMA, uint128 _currentBlockVolume, uint128 _lastTradeBlock)
func (_KyberSwapPool *KyberSwapPoolCaller) GetVolumeTrendData(opts *bind.CallOpts) (struct {
	ShortEMA           *big.Int
	LongEMA            *big.Int
	CurrentBlockVolume *big.Int
	LastTradeBlock     *big.Int
}, error) {
	var out []interface{}
	err := _KyberSwapPool.contract.Call(opts, &out, "getVolumeTrendData")

	outstruct := new(struct {
		ShortEMA           *big.Int
		LongEMA            *big.Int
		CurrentBlockVolume *big.Int
		LastTradeBlock     *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ShortEMA = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.LongEMA = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.CurrentBlockVolume = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.LastTradeBlock = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetVolumeTrendData is a free data retrieval call binding the contract method 0x0d94d50b.
//
// Solidity: function getVolumeTrendData() view returns(uint128 _shortEMA, uint128 _longEMA, uint128 _currentBlockVolume, uint128 _lastTradeBlock)
func (_KyberSwapPool *KyberSwapPoolSession) GetVolumeTrendData() (struct {
	ShortEMA           *big.Int
	LongEMA            *big.Int
	CurrentBlockVolume *big.Int
	LastTradeBlock     *big.Int
}, error) {
	return _KyberSwapPool.Contract.GetVolumeTrendData(&_KyberSwapPool.CallOpts)
}

// GetVolumeTrendData is a free data retrieval call binding the contract method 0x0d94d50b.
//
// Solidity: function getVolumeTrendData() view returns(uint128 _shortEMA, uint128 _longEMA, uint128 _currentBlockVolume, uint128 _lastTradeBlock)
func (_KyberSwapPool *KyberSwapPoolCallerSession) GetVolumeTrendData() (struct {
	ShortEMA           *big.Int
	LongEMA            *big.Int
	CurrentBlockVolume *big.Int
	LastTradeBlock     *big.Int
}, error) {
	return _KyberSwapPool.Contract.GetVolumeTrendData(&_KyberSwapPool.CallOpts)
}

// KLast is a free data retrieval call binding the contract method 0x7464fc3d.
//
// Solidity: function kLast() view returns(uint256)
func (_KyberSwapPool *KyberSwapPoolCaller) KLast(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _KyberSwapPool.contract.Call(opts, &out, "kLast")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// KLast is a free data retrieval call binding the contract method 0x7464fc3d.
//
// Solidity: function kLast() view returns(uint256)
func (_KyberSwapPool *KyberSwapPoolSession) KLast() (*big.Int, error) {
	return _KyberSwapPool.Contract.KLast(&_KyberSwapPool.CallOpts)
}

// KLast is a free data retrieval call binding the contract method 0x7464fc3d.
//
// Solidity: function kLast() view returns(uint256)
func (_KyberSwapPool *KyberSwapPoolCallerSession) KLast() (*big.Int, error) {
	return _KyberSwapPool.Contract.KLast(&_KyberSwapPool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_KyberSwapPool *KyberSwapPoolCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _KyberSwapPool.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_KyberSwapPool *KyberSwapPoolSession) Name() (string, error) {
	return _KyberSwapPool.Contract.Name(&_KyberSwapPool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_KyberSwapPool *KyberSwapPoolCallerSession) Name() (string, error) {
	return _KyberSwapPool.Contract.Name(&_KyberSwapPool.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_KyberSwapPool *KyberSwapPoolCaller) Nonces(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _KyberSwapPool.contract.Call(opts, &out, "nonces", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_KyberSwapPool *KyberSwapPoolSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _KyberSwapPool.Contract.Nonces(&_KyberSwapPool.CallOpts, arg0)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_KyberSwapPool *KyberSwapPoolCallerSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _KyberSwapPool.Contract.Nonces(&_KyberSwapPool.CallOpts, arg0)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_KyberSwapPool *KyberSwapPoolCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _KyberSwapPool.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_KyberSwapPool *KyberSwapPoolSession) Symbol() (string, error) {
	return _KyberSwapPool.Contract.Symbol(&_KyberSwapPool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_KyberSwapPool *KyberSwapPoolCallerSession) Symbol() (string, error) {
	return _KyberSwapPool.Contract.Symbol(&_KyberSwapPool.CallOpts)
}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_KyberSwapPool *KyberSwapPoolCaller) Token0(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _KyberSwapPool.contract.Call(opts, &out, "token0")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_KyberSwapPool *KyberSwapPoolSession) Token0() (common.Address, error) {
	return _KyberSwapPool.Contract.Token0(&_KyberSwapPool.CallOpts)
}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_KyberSwapPool *KyberSwapPoolCallerSession) Token0() (common.Address, error) {
	return _KyberSwapPool.Contract.Token0(&_KyberSwapPool.CallOpts)
}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_KyberSwapPool *KyberSwapPoolCaller) Token1(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _KyberSwapPool.contract.Call(opts, &out, "token1")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_KyberSwapPool *KyberSwapPoolSession) Token1() (common.Address, error) {
	return _KyberSwapPool.Contract.Token1(&_KyberSwapPool.CallOpts)
}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_KyberSwapPool *KyberSwapPoolCallerSession) Token1() (common.Address, error) {
	return _KyberSwapPool.Contract.Token1(&_KyberSwapPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_KyberSwapPool *KyberSwapPoolCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _KyberSwapPool.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_KyberSwapPool *KyberSwapPoolSession) TotalSupply() (*big.Int, error) {
	return _KyberSwapPool.Contract.TotalSupply(&_KyberSwapPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_KyberSwapPool *KyberSwapPoolCallerSession) TotalSupply() (*big.Int, error) {
	return _KyberSwapPool.Contract.TotalSupply(&_KyberSwapPool.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_KyberSwapPool *KyberSwapPoolTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _KyberSwapPool.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_KyberSwapPool *KyberSwapPoolSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.Approve(&_KyberSwapPool.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_KyberSwapPool *KyberSwapPoolTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.Approve(&_KyberSwapPool.TransactOpts, spender, amount)
}

// Burn is a paid mutator transaction binding the contract method 0x89afcb44.
//
// Solidity: function burn(address to) returns(uint256 amount0, uint256 amount1)
func (_KyberSwapPool *KyberSwapPoolTransactor) Burn(opts *bind.TransactOpts, to common.Address) (*types.Transaction, error) {
	return _KyberSwapPool.contract.Transact(opts, "burn", to)
}

// Burn is a paid mutator transaction binding the contract method 0x89afcb44.
//
// Solidity: function burn(address to) returns(uint256 amount0, uint256 amount1)
func (_KyberSwapPool *KyberSwapPoolSession) Burn(to common.Address) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.Burn(&_KyberSwapPool.TransactOpts, to)
}

// Burn is a paid mutator transaction binding the contract method 0x89afcb44.
//
// Solidity: function burn(address to) returns(uint256 amount0, uint256 amount1)
func (_KyberSwapPool *KyberSwapPoolTransactorSession) Burn(to common.Address) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.Burn(&_KyberSwapPool.TransactOpts, to)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_KyberSwapPool *KyberSwapPoolTransactor) DecreaseAllowance(opts *bind.TransactOpts, spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _KyberSwapPool.contract.Transact(opts, "decreaseAllowance", spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_KyberSwapPool *KyberSwapPoolSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.DecreaseAllowance(&_KyberSwapPool.TransactOpts, spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_KyberSwapPool *KyberSwapPoolTransactorSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.DecreaseAllowance(&_KyberSwapPool.TransactOpts, spender, subtractedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_KyberSwapPool *KyberSwapPoolTransactor) IncreaseAllowance(opts *bind.TransactOpts, spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _KyberSwapPool.contract.Transact(opts, "increaseAllowance", spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_KyberSwapPool *KyberSwapPoolSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.IncreaseAllowance(&_KyberSwapPool.TransactOpts, spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_KyberSwapPool *KyberSwapPoolTransactorSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.IncreaseAllowance(&_KyberSwapPool.TransactOpts, spender, addedValue)
}

// Initialize is a paid mutator transaction binding the contract method 0x6ecf2b22.
//
// Solidity: function initialize(address _token0, address _token1, uint32 _ampBps) returns()
func (_KyberSwapPool *KyberSwapPoolTransactor) Initialize(opts *bind.TransactOpts, _token0 common.Address, _token1 common.Address, _ampBps uint32) (*types.Transaction, error) {
	return _KyberSwapPool.contract.Transact(opts, "initialize", _token0, _token1, _ampBps)
}

// Initialize is a paid mutator transaction binding the contract method 0x6ecf2b22.
//
// Solidity: function initialize(address _token0, address _token1, uint32 _ampBps) returns()
func (_KyberSwapPool *KyberSwapPoolSession) Initialize(_token0 common.Address, _token1 common.Address, _ampBps uint32) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.Initialize(&_KyberSwapPool.TransactOpts, _token0, _token1, _ampBps)
}

// Initialize is a paid mutator transaction binding the contract method 0x6ecf2b22.
//
// Solidity: function initialize(address _token0, address _token1, uint32 _ampBps) returns()
func (_KyberSwapPool *KyberSwapPoolTransactorSession) Initialize(_token0 common.Address, _token1 common.Address, _ampBps uint32) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.Initialize(&_KyberSwapPool.TransactOpts, _token0, _token1, _ampBps)
}

// Mint is a paid mutator transaction binding the contract method 0x6a627842.
//
// Solidity: function mint(address to) returns(uint256 liquidity)
func (_KyberSwapPool *KyberSwapPoolTransactor) Mint(opts *bind.TransactOpts, to common.Address) (*types.Transaction, error) {
	return _KyberSwapPool.contract.Transact(opts, "mint", to)
}

// Mint is a paid mutator transaction binding the contract method 0x6a627842.
//
// Solidity: function mint(address to) returns(uint256 liquidity)
func (_KyberSwapPool *KyberSwapPoolSession) Mint(to common.Address) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.Mint(&_KyberSwapPool.TransactOpts, to)
}

// Mint is a paid mutator transaction binding the contract method 0x6a627842.
//
// Solidity: function mint(address to) returns(uint256 liquidity)
func (_KyberSwapPool *KyberSwapPoolTransactorSession) Mint(to common.Address) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.Mint(&_KyberSwapPool.TransactOpts, to)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_KyberSwapPool *KyberSwapPoolTransactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _KyberSwapPool.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_KyberSwapPool *KyberSwapPoolSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.Permit(&_KyberSwapPool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_KyberSwapPool *KyberSwapPoolTransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.Permit(&_KyberSwapPool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Skim is a paid mutator transaction binding the contract method 0xbc25cf77.
//
// Solidity: function skim(address to) returns()
func (_KyberSwapPool *KyberSwapPoolTransactor) Skim(opts *bind.TransactOpts, to common.Address) (*types.Transaction, error) {
	return _KyberSwapPool.contract.Transact(opts, "skim", to)
}

// Skim is a paid mutator transaction binding the contract method 0xbc25cf77.
//
// Solidity: function skim(address to) returns()
func (_KyberSwapPool *KyberSwapPoolSession) Skim(to common.Address) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.Skim(&_KyberSwapPool.TransactOpts, to)
}

// Skim is a paid mutator transaction binding the contract method 0xbc25cf77.
//
// Solidity: function skim(address to) returns()
func (_KyberSwapPool *KyberSwapPoolTransactorSession) Skim(to common.Address) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.Skim(&_KyberSwapPool.TransactOpts, to)
}

// Swap is a paid mutator transaction binding the contract method 0x022c0d9f.
//
// Solidity: function swap(uint256 amount0Out, uint256 amount1Out, address to, bytes callbackData) returns()
func (_KyberSwapPool *KyberSwapPoolTransactor) Swap(opts *bind.TransactOpts, amount0Out *big.Int, amount1Out *big.Int, to common.Address, callbackData []byte) (*types.Transaction, error) {
	return _KyberSwapPool.contract.Transact(opts, "swap", amount0Out, amount1Out, to, callbackData)
}

// Swap is a paid mutator transaction binding the contract method 0x022c0d9f.
//
// Solidity: function swap(uint256 amount0Out, uint256 amount1Out, address to, bytes callbackData) returns()
func (_KyberSwapPool *KyberSwapPoolSession) Swap(amount0Out *big.Int, amount1Out *big.Int, to common.Address, callbackData []byte) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.Swap(&_KyberSwapPool.TransactOpts, amount0Out, amount1Out, to, callbackData)
}

// Swap is a paid mutator transaction binding the contract method 0x022c0d9f.
//
// Solidity: function swap(uint256 amount0Out, uint256 amount1Out, address to, bytes callbackData) returns()
func (_KyberSwapPool *KyberSwapPoolTransactorSession) Swap(amount0Out *big.Int, amount1Out *big.Int, to common.Address, callbackData []byte) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.Swap(&_KyberSwapPool.TransactOpts, amount0Out, amount1Out, to, callbackData)
}

// Sync is a paid mutator transaction binding the contract method 0xfff6cae9.
//
// Solidity: function sync() returns()
func (_KyberSwapPool *KyberSwapPoolTransactor) Sync(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _KyberSwapPool.contract.Transact(opts, "sync")
}

// Sync is a paid mutator transaction binding the contract method 0xfff6cae9.
//
// Solidity: function sync() returns()
func (_KyberSwapPool *KyberSwapPoolSession) Sync() (*types.Transaction, error) {
	return _KyberSwapPool.Contract.Sync(&_KyberSwapPool.TransactOpts)
}

// Sync is a paid mutator transaction binding the contract method 0xfff6cae9.
//
// Solidity: function sync() returns()
func (_KyberSwapPool *KyberSwapPoolTransactorSession) Sync() (*types.Transaction, error) {
	return _KyberSwapPool.Contract.Sync(&_KyberSwapPool.TransactOpts)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_KyberSwapPool *KyberSwapPoolTransactor) Transfer(opts *bind.TransactOpts, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _KyberSwapPool.contract.Transact(opts, "transfer", recipient, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_KyberSwapPool *KyberSwapPoolSession) Transfer(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.Transfer(&_KyberSwapPool.TransactOpts, recipient, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_KyberSwapPool *KyberSwapPoolTransactorSession) Transfer(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.Transfer(&_KyberSwapPool.TransactOpts, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_KyberSwapPool *KyberSwapPoolTransactor) TransferFrom(opts *bind.TransactOpts, sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _KyberSwapPool.contract.Transact(opts, "transferFrom", sender, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_KyberSwapPool *KyberSwapPoolSession) TransferFrom(sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.TransferFrom(&_KyberSwapPool.TransactOpts, sender, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_KyberSwapPool *KyberSwapPoolTransactorSession) TransferFrom(sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _KyberSwapPool.Contract.TransferFrom(&_KyberSwapPool.TransactOpts, sender, recipient, amount)
}

// KyberSwapPoolApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the KyberSwapPool contract.
type KyberSwapPoolApprovalIterator struct {
	Event *KyberSwapPoolApproval // Event containing the contract specifics and raw log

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
func (it *KyberSwapPoolApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberSwapPoolApproval)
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
		it.Event = new(KyberSwapPoolApproval)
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
func (it *KyberSwapPoolApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberSwapPoolApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberSwapPoolApproval represents a Approval event raised by the KyberSwapPool contract.
type KyberSwapPoolApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_KyberSwapPool *KyberSwapPoolFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*KyberSwapPoolApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _KyberSwapPool.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &KyberSwapPoolApprovalIterator{contract: _KyberSwapPool.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_KyberSwapPool *KyberSwapPoolFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *KyberSwapPoolApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _KyberSwapPool.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberSwapPoolApproval)
				if err := _KyberSwapPool.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_KyberSwapPool *KyberSwapPoolFilterer) ParseApproval(log types.Log) (*KyberSwapPoolApproval, error) {
	event := new(KyberSwapPoolApproval)
	if err := _KyberSwapPool.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberSwapPoolBurnIterator is returned from FilterBurn and is used to iterate over the raw logs and unpacked data for Burn events raised by the KyberSwapPool contract.
type KyberSwapPoolBurnIterator struct {
	Event *KyberSwapPoolBurn // Event containing the contract specifics and raw log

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
func (it *KyberSwapPoolBurnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberSwapPoolBurn)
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
		it.Event = new(KyberSwapPoolBurn)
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
func (it *KyberSwapPoolBurnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberSwapPoolBurnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberSwapPoolBurn represents a Burn event raised by the KyberSwapPool contract.
type KyberSwapPoolBurn struct {
	Sender  common.Address
	Amount0 *big.Int
	Amount1 *big.Int
	To      common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterBurn is a free log retrieval operation binding the contract event 0xdccd412f0b1252819cb1fd330b93224ca42612892bb3f4f789976e6d81936496.
//
// Solidity: event Burn(address indexed sender, uint256 amount0, uint256 amount1, address indexed to)
func (_KyberSwapPool *KyberSwapPoolFilterer) FilterBurn(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*KyberSwapPoolBurnIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _KyberSwapPool.contract.FilterLogs(opts, "Burn", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &KyberSwapPoolBurnIterator{contract: _KyberSwapPool.contract, event: "Burn", logs: logs, sub: sub}, nil
}

// WatchBurn is a free log subscription operation binding the contract event 0xdccd412f0b1252819cb1fd330b93224ca42612892bb3f4f789976e6d81936496.
//
// Solidity: event Burn(address indexed sender, uint256 amount0, uint256 amount1, address indexed to)
func (_KyberSwapPool *KyberSwapPoolFilterer) WatchBurn(opts *bind.WatchOpts, sink chan<- *KyberSwapPoolBurn, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _KyberSwapPool.contract.WatchLogs(opts, "Burn", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberSwapPoolBurn)
				if err := _KyberSwapPool.contract.UnpackLog(event, "Burn", log); err != nil {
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
// Solidity: event Burn(address indexed sender, uint256 amount0, uint256 amount1, address indexed to)
func (_KyberSwapPool *KyberSwapPoolFilterer) ParseBurn(log types.Log) (*KyberSwapPoolBurn, error) {
	event := new(KyberSwapPoolBurn)
	if err := _KyberSwapPool.contract.UnpackLog(event, "Burn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberSwapPoolMintIterator is returned from FilterMint and is used to iterate over the raw logs and unpacked data for Mint events raised by the KyberSwapPool contract.
type KyberSwapPoolMintIterator struct {
	Event *KyberSwapPoolMint // Event containing the contract specifics and raw log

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
func (it *KyberSwapPoolMintIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberSwapPoolMint)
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
		it.Event = new(KyberSwapPoolMint)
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
func (it *KyberSwapPoolMintIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberSwapPoolMintIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberSwapPoolMint represents a Mint event raised by the KyberSwapPool contract.
type KyberSwapPoolMint struct {
	Sender  common.Address
	Amount0 *big.Int
	Amount1 *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterMint is a free log retrieval operation binding the contract event 0x4c209b5fc8ad50758f13e2e1088ba56a560dff690a1c6fef26394f4c03821c4f.
//
// Solidity: event Mint(address indexed sender, uint256 amount0, uint256 amount1)
func (_KyberSwapPool *KyberSwapPoolFilterer) FilterMint(opts *bind.FilterOpts, sender []common.Address) (*KyberSwapPoolMintIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _KyberSwapPool.contract.FilterLogs(opts, "Mint", senderRule)
	if err != nil {
		return nil, err
	}
	return &KyberSwapPoolMintIterator{contract: _KyberSwapPool.contract, event: "Mint", logs: logs, sub: sub}, nil
}

// WatchMint is a free log subscription operation binding the contract event 0x4c209b5fc8ad50758f13e2e1088ba56a560dff690a1c6fef26394f4c03821c4f.
//
// Solidity: event Mint(address indexed sender, uint256 amount0, uint256 amount1)
func (_KyberSwapPool *KyberSwapPoolFilterer) WatchMint(opts *bind.WatchOpts, sink chan<- *KyberSwapPoolMint, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _KyberSwapPool.contract.WatchLogs(opts, "Mint", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberSwapPoolMint)
				if err := _KyberSwapPool.contract.UnpackLog(event, "Mint", log); err != nil {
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

// ParseMint is a log parse operation binding the contract event 0x4c209b5fc8ad50758f13e2e1088ba56a560dff690a1c6fef26394f4c03821c4f.
//
// Solidity: event Mint(address indexed sender, uint256 amount0, uint256 amount1)
func (_KyberSwapPool *KyberSwapPoolFilterer) ParseMint(log types.Log) (*KyberSwapPoolMint, error) {
	event := new(KyberSwapPoolMint)
	if err := _KyberSwapPool.contract.UnpackLog(event, "Mint", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberSwapPoolSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the KyberSwapPool contract.
type KyberSwapPoolSwapIterator struct {
	Event *KyberSwapPoolSwap // Event containing the contract specifics and raw log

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
func (it *KyberSwapPoolSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberSwapPoolSwap)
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
		it.Event = new(KyberSwapPoolSwap)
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
func (it *KyberSwapPoolSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberSwapPoolSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberSwapPoolSwap represents a Swap event raised by the KyberSwapPool contract.
type KyberSwapPoolSwap struct {
	Sender         common.Address
	Amount0In      *big.Int
	Amount1In      *big.Int
	Amount0Out     *big.Int
	Amount1Out     *big.Int
	To             common.Address
	FeeInPrecision *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0x606ecd02b3e3b4778f8e97b2e03351de14224efaa5fa64e62200afc9395c2499.
//
// Solidity: event Swap(address indexed sender, uint256 amount0In, uint256 amount1In, uint256 amount0Out, uint256 amount1Out, address indexed to, uint256 feeInPrecision)
func (_KyberSwapPool *KyberSwapPoolFilterer) FilterSwap(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*KyberSwapPoolSwapIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _KyberSwapPool.contract.FilterLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &KyberSwapPoolSwapIterator{contract: _KyberSwapPool.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0x606ecd02b3e3b4778f8e97b2e03351de14224efaa5fa64e62200afc9395c2499.
//
// Solidity: event Swap(address indexed sender, uint256 amount0In, uint256 amount1In, uint256 amount0Out, uint256 amount1Out, address indexed to, uint256 feeInPrecision)
func (_KyberSwapPool *KyberSwapPoolFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *KyberSwapPoolSwap, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _KyberSwapPool.contract.WatchLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberSwapPoolSwap)
				if err := _KyberSwapPool.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0x606ecd02b3e3b4778f8e97b2e03351de14224efaa5fa64e62200afc9395c2499.
//
// Solidity: event Swap(address indexed sender, uint256 amount0In, uint256 amount1In, uint256 amount0Out, uint256 amount1Out, address indexed to, uint256 feeInPrecision)
func (_KyberSwapPool *KyberSwapPoolFilterer) ParseSwap(log types.Log) (*KyberSwapPoolSwap, error) {
	event := new(KyberSwapPoolSwap)
	if err := _KyberSwapPool.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberSwapPoolSyncIterator is returned from FilterSync and is used to iterate over the raw logs and unpacked data for Sync events raised by the KyberSwapPool contract.
type KyberSwapPoolSyncIterator struct {
	Event *KyberSwapPoolSync // Event containing the contract specifics and raw log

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
func (it *KyberSwapPoolSyncIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberSwapPoolSync)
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
		it.Event = new(KyberSwapPoolSync)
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
func (it *KyberSwapPoolSyncIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberSwapPoolSyncIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberSwapPoolSync represents a Sync event raised by the KyberSwapPool contract.
type KyberSwapPoolSync struct {
	VReserve0 *big.Int
	VReserve1 *big.Int
	Reserve0  *big.Int
	Reserve1  *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterSync is a free log retrieval operation binding the contract event 0x2f9d55abfefdfd4c3a83e00a1b419b3c2fe4b83100c559f0e2213e57f6e0bba9.
//
// Solidity: event Sync(uint256 vReserve0, uint256 vReserve1, uint256 reserve0, uint256 reserve1)
func (_KyberSwapPool *KyberSwapPoolFilterer) FilterSync(opts *bind.FilterOpts) (*KyberSwapPoolSyncIterator, error) {

	logs, sub, err := _KyberSwapPool.contract.FilterLogs(opts, "Sync")
	if err != nil {
		return nil, err
	}
	return &KyberSwapPoolSyncIterator{contract: _KyberSwapPool.contract, event: "Sync", logs: logs, sub: sub}, nil
}

// WatchSync is a free log subscription operation binding the contract event 0x2f9d55abfefdfd4c3a83e00a1b419b3c2fe4b83100c559f0e2213e57f6e0bba9.
//
// Solidity: event Sync(uint256 vReserve0, uint256 vReserve1, uint256 reserve0, uint256 reserve1)
func (_KyberSwapPool *KyberSwapPoolFilterer) WatchSync(opts *bind.WatchOpts, sink chan<- *KyberSwapPoolSync) (event.Subscription, error) {

	logs, sub, err := _KyberSwapPool.contract.WatchLogs(opts, "Sync")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberSwapPoolSync)
				if err := _KyberSwapPool.contract.UnpackLog(event, "Sync", log); err != nil {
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

// ParseSync is a log parse operation binding the contract event 0x2f9d55abfefdfd4c3a83e00a1b419b3c2fe4b83100c559f0e2213e57f6e0bba9.
//
// Solidity: event Sync(uint256 vReserve0, uint256 vReserve1, uint256 reserve0, uint256 reserve1)
func (_KyberSwapPool *KyberSwapPoolFilterer) ParseSync(log types.Log) (*KyberSwapPoolSync, error) {
	event := new(KyberSwapPoolSync)
	if err := _KyberSwapPool.contract.UnpackLog(event, "Sync", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberSwapPoolTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the KyberSwapPool contract.
type KyberSwapPoolTransferIterator struct {
	Event *KyberSwapPoolTransfer // Event containing the contract specifics and raw log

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
func (it *KyberSwapPoolTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberSwapPoolTransfer)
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
		it.Event = new(KyberSwapPoolTransfer)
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
func (it *KyberSwapPoolTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberSwapPoolTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberSwapPoolTransfer represents a Transfer event raised by the KyberSwapPool contract.
type KyberSwapPoolTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_KyberSwapPool *KyberSwapPoolFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*KyberSwapPoolTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _KyberSwapPool.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &KyberSwapPoolTransferIterator{contract: _KyberSwapPool.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_KyberSwapPool *KyberSwapPoolFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *KyberSwapPoolTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _KyberSwapPool.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberSwapPoolTransfer)
				if err := _KyberSwapPool.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_KyberSwapPool *KyberSwapPoolFilterer) ParseTransfer(log types.Log) (*KyberSwapPoolTransfer, error) {
	event := new(KyberSwapPoolTransfer)
	if err := _KyberSwapPool.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberSwapPoolUpdateEMAIterator is returned from FilterUpdateEMA and is used to iterate over the raw logs and unpacked data for UpdateEMA events raised by the KyberSwapPool contract.
type KyberSwapPoolUpdateEMAIterator struct {
	Event *KyberSwapPoolUpdateEMA // Event containing the contract specifics and raw log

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
func (it *KyberSwapPoolUpdateEMAIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberSwapPoolUpdateEMA)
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
		it.Event = new(KyberSwapPoolUpdateEMA)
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
func (it *KyberSwapPoolUpdateEMAIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberSwapPoolUpdateEMAIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberSwapPoolUpdateEMA represents a UpdateEMA event raised by the KyberSwapPool contract.
type KyberSwapPoolUpdateEMA struct {
	ShortEMA        *big.Int
	LongEMA         *big.Int
	LastBlockVolume *big.Int
	SkipBlock       *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterUpdateEMA is a free log retrieval operation binding the contract event 0x96e2c334d3c0fa98c8b728ee84471864ffe5b28e05f46e52f8a469d0ab3a8b8b.
//
// Solidity: event UpdateEMA(uint256 shortEMA, uint256 longEMA, uint128 lastBlockVolume, uint256 skipBlock)
func (_KyberSwapPool *KyberSwapPoolFilterer) FilterUpdateEMA(opts *bind.FilterOpts) (*KyberSwapPoolUpdateEMAIterator, error) {

	logs, sub, err := _KyberSwapPool.contract.FilterLogs(opts, "UpdateEMA")
	if err != nil {
		return nil, err
	}
	return &KyberSwapPoolUpdateEMAIterator{contract: _KyberSwapPool.contract, event: "UpdateEMA", logs: logs, sub: sub}, nil
}

// WatchUpdateEMA is a free log subscription operation binding the contract event 0x96e2c334d3c0fa98c8b728ee84471864ffe5b28e05f46e52f8a469d0ab3a8b8b.
//
// Solidity: event UpdateEMA(uint256 shortEMA, uint256 longEMA, uint128 lastBlockVolume, uint256 skipBlock)
func (_KyberSwapPool *KyberSwapPoolFilterer) WatchUpdateEMA(opts *bind.WatchOpts, sink chan<- *KyberSwapPoolUpdateEMA) (event.Subscription, error) {

	logs, sub, err := _KyberSwapPool.contract.WatchLogs(opts, "UpdateEMA")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberSwapPoolUpdateEMA)
				if err := _KyberSwapPool.contract.UnpackLog(event, "UpdateEMA", log); err != nil {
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

// ParseUpdateEMA is a log parse operation binding the contract event 0x96e2c334d3c0fa98c8b728ee84471864ffe5b28e05f46e52f8a469d0ab3a8b8b.
//
// Solidity: event UpdateEMA(uint256 shortEMA, uint256 longEMA, uint128 lastBlockVolume, uint256 skipBlock)
func (_KyberSwapPool *KyberSwapPoolFilterer) ParseUpdateEMA(log types.Log) (*KyberSwapPoolUpdateEMA, error) {
	event := new(KyberSwapPoolUpdateEMA)
	if err := _KyberSwapPool.contract.UnpackLog(event, "UpdateEMA", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
