// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package balancer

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

// BalancerV2Gyro3PoolMetaData contains all meta data concerning the BalancerV2Gyro3Pool contract.
var BalancerV2Gyro3PoolMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"capManager\",\"type\":\"address\"}],\"name\":\"CapManagerUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldPauseManager\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newPauseManager\",\"type\":\"address\"}],\"name\":\"PauseManagerChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"PausedLocally\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"}],\"name\":\"PausedStateChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"}],\"name\":\"SwapFeePercentageChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"UnpausedLocally\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"capManager\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_pauseManager\",\"type\":\"address\"}],\"name\":\"changePauseManager\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"selector\",\"type\":\"bytes4\"}],\"name\":\"getActionId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAuthorizer\",\"outputs\":[{\"internalType\":\"contractIAuthorizer\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getInvariant\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"invariant\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLastInvariant\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNormalizedWeights\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPausedState\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"pauseWindowEndTime\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"bufferPeriodEndTime\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPoolId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRoot3Alpha\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getScalingFactors\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSwapFeePercentage\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVault\",\"outputs\":[{\"internalType\":\"contractIVault\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"gyroConfig\",\"outputs\":[{\"internalType\":\"contractIGyroConfig\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"onExitPool\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"onJoinPool\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pauseManager\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"queryExit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"queryJoin\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"poolConfig\",\"type\":\"bytes\"}],\"name\":\"setAssetManagerPoolConfig\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_capManager\",\"type\":\"address\"}],\"name\":\"setCapManager\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"}],\"name\":\"setPaused\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"}],\"name\":\"setSwapFeePercentage\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// BalancerV2Gyro3PoolABI is the input ABI used to generate the binding from.
// Deprecated: Use BalancerV2Gyro3PoolMetaData.ABI instead.
var BalancerV2Gyro3PoolABI = BalancerV2Gyro3PoolMetaData.ABI

// BalancerV2Gyro3Pool is an auto generated Go binding around an Ethereum contract.
type BalancerV2Gyro3Pool struct {
	BalancerV2Gyro3PoolCaller     // Read-only binding to the contract
	BalancerV2Gyro3PoolTransactor // Write-only binding to the contract
	BalancerV2Gyro3PoolFilterer   // Log filterer for contract events
}

// BalancerV2Gyro3PoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type BalancerV2Gyro3PoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV2Gyro3PoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BalancerV2Gyro3PoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV2Gyro3PoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BalancerV2Gyro3PoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV2Gyro3PoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BalancerV2Gyro3PoolSession struct {
	Contract     *BalancerV2Gyro3Pool // Generic contract binding to set the session for
	CallOpts     bind.CallOpts        // Call options to use throughout this session
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// BalancerV2Gyro3PoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BalancerV2Gyro3PoolCallerSession struct {
	Contract *BalancerV2Gyro3PoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts              // Call options to use throughout this session
}

// BalancerV2Gyro3PoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BalancerV2Gyro3PoolTransactorSession struct {
	Contract     *BalancerV2Gyro3PoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts              // Transaction auth options to use throughout this session
}

// BalancerV2Gyro3PoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type BalancerV2Gyro3PoolRaw struct {
	Contract *BalancerV2Gyro3Pool // Generic contract binding to access the raw methods on
}

// BalancerV2Gyro3PoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BalancerV2Gyro3PoolCallerRaw struct {
	Contract *BalancerV2Gyro3PoolCaller // Generic read-only contract binding to access the raw methods on
}

// BalancerV2Gyro3PoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BalancerV2Gyro3PoolTransactorRaw struct {
	Contract *BalancerV2Gyro3PoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBalancerV2Gyro3Pool creates a new instance of BalancerV2Gyro3Pool, bound to a specific deployed contract.
func NewBalancerV2Gyro3Pool(address common.Address, backend bind.ContractBackend) (*BalancerV2Gyro3Pool, error) {
	contract, err := bindBalancerV2Gyro3Pool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro3Pool{BalancerV2Gyro3PoolCaller: BalancerV2Gyro3PoolCaller{contract: contract}, BalancerV2Gyro3PoolTransactor: BalancerV2Gyro3PoolTransactor{contract: contract}, BalancerV2Gyro3PoolFilterer: BalancerV2Gyro3PoolFilterer{contract: contract}}, nil
}

// NewBalancerV2Gyro3PoolCaller creates a new read-only instance of BalancerV2Gyro3Pool, bound to a specific deployed contract.
func NewBalancerV2Gyro3PoolCaller(address common.Address, caller bind.ContractCaller) (*BalancerV2Gyro3PoolCaller, error) {
	contract, err := bindBalancerV2Gyro3Pool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro3PoolCaller{contract: contract}, nil
}

// NewBalancerV2Gyro3PoolTransactor creates a new write-only instance of BalancerV2Gyro3Pool, bound to a specific deployed contract.
func NewBalancerV2Gyro3PoolTransactor(address common.Address, transactor bind.ContractTransactor) (*BalancerV2Gyro3PoolTransactor, error) {
	contract, err := bindBalancerV2Gyro3Pool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro3PoolTransactor{contract: contract}, nil
}

// NewBalancerV2Gyro3PoolFilterer creates a new log filterer instance of BalancerV2Gyro3Pool, bound to a specific deployed contract.
func NewBalancerV2Gyro3PoolFilterer(address common.Address, filterer bind.ContractFilterer) (*BalancerV2Gyro3PoolFilterer, error) {
	contract, err := bindBalancerV2Gyro3Pool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro3PoolFilterer{contract: contract}, nil
}

// bindBalancerV2Gyro3Pool binds a generic wrapper to an already deployed contract.
func bindBalancerV2Gyro3Pool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BalancerV2Gyro3PoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV2Gyro3Pool.Contract.BalancerV2Gyro3PoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.BalancerV2Gyro3PoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.BalancerV2Gyro3PoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV2Gyro3Pool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _BalancerV2Gyro3Pool.Contract.DOMAINSEPARATOR(&_BalancerV2Gyro3Pool.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _BalancerV2Gyro3Pool.Contract.DOMAINSEPARATOR(&_BalancerV2Gyro3Pool.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.Allowance(&_BalancerV2Gyro3Pool.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.Allowance(&_BalancerV2Gyro3Pool.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.BalanceOf(&_BalancerV2Gyro3Pool.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.BalanceOf(&_BalancerV2Gyro3Pool.CallOpts, account)
}

// CapManager is a free data retrieval call binding the contract method 0x6d785a87.
//
// Solidity: function capManager() view returns(address)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) CapManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "capManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// CapManager is a free data retrieval call binding the contract method 0x6d785a87.
//
// Solidity: function capManager() view returns(address)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) CapManager() (common.Address, error) {
	return _BalancerV2Gyro3Pool.Contract.CapManager(&_BalancerV2Gyro3Pool.CallOpts)
}

// CapManager is a free data retrieval call binding the contract method 0x6d785a87.
//
// Solidity: function capManager() view returns(address)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) CapManager() (common.Address, error) {
	return _BalancerV2Gyro3Pool.Contract.CapManager(&_BalancerV2Gyro3Pool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) Decimals() (uint8, error) {
	return _BalancerV2Gyro3Pool.Contract.Decimals(&_BalancerV2Gyro3Pool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) Decimals() (uint8, error) {
	return _BalancerV2Gyro3Pool.Contract.Decimals(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) GetActionId(opts *bind.CallOpts, selector [4]byte) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "getActionId", selector)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) GetActionId(selector [4]byte) ([32]byte, error) {
	return _BalancerV2Gyro3Pool.Contract.GetActionId(&_BalancerV2Gyro3Pool.CallOpts, selector)
}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) GetActionId(selector [4]byte) ([32]byte, error) {
	return _BalancerV2Gyro3Pool.Contract.GetActionId(&_BalancerV2Gyro3Pool.CallOpts, selector)
}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) GetAuthorizer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "getAuthorizer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) GetAuthorizer() (common.Address, error) {
	return _BalancerV2Gyro3Pool.Contract.GetAuthorizer(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) GetAuthorizer() (common.Address, error) {
	return _BalancerV2Gyro3Pool.Contract.GetAuthorizer(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetInvariant is a free data retrieval call binding the contract method 0xc0ff1a15.
//
// Solidity: function getInvariant() view returns(uint256 invariant)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) GetInvariant(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "getInvariant")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetInvariant is a free data retrieval call binding the contract method 0xc0ff1a15.
//
// Solidity: function getInvariant() view returns(uint256 invariant)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) GetInvariant() (*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.GetInvariant(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetInvariant is a free data retrieval call binding the contract method 0xc0ff1a15.
//
// Solidity: function getInvariant() view returns(uint256 invariant)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) GetInvariant() (*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.GetInvariant(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetLastInvariant is a free data retrieval call binding the contract method 0x9b02cdde.
//
// Solidity: function getLastInvariant() view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) GetLastInvariant(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "getLastInvariant")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLastInvariant is a free data retrieval call binding the contract method 0x9b02cdde.
//
// Solidity: function getLastInvariant() view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) GetLastInvariant() (*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.GetLastInvariant(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetLastInvariant is a free data retrieval call binding the contract method 0x9b02cdde.
//
// Solidity: function getLastInvariant() view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) GetLastInvariant() (*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.GetLastInvariant(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetNormalizedWeights is a free data retrieval call binding the contract method 0xf89f27ed.
//
// Solidity: function getNormalizedWeights() view returns(uint256[])
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) GetNormalizedWeights(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "getNormalizedWeights")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetNormalizedWeights is a free data retrieval call binding the contract method 0xf89f27ed.
//
// Solidity: function getNormalizedWeights() view returns(uint256[])
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) GetNormalizedWeights() ([]*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.GetNormalizedWeights(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetNormalizedWeights is a free data retrieval call binding the contract method 0xf89f27ed.
//
// Solidity: function getNormalizedWeights() view returns(uint256[])
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) GetNormalizedWeights() ([]*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.GetNormalizedWeights(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) GetOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "getOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) GetOwner() (common.Address, error) {
	return _BalancerV2Gyro3Pool.Contract.GetOwner(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) GetOwner() (common.Address, error) {
	return _BalancerV2Gyro3Pool.Contract.GetOwner(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetPausedState is a free data retrieval call binding the contract method 0x1c0de051.
//
// Solidity: function getPausedState() view returns(bool paused, uint256 pauseWindowEndTime, uint256 bufferPeriodEndTime)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) GetPausedState(opts *bind.CallOpts) (struct {
	Paused              bool
	PauseWindowEndTime  *big.Int
	BufferPeriodEndTime *big.Int
}, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "getPausedState")

	outstruct := new(struct {
		Paused              bool
		PauseWindowEndTime  *big.Int
		BufferPeriodEndTime *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Paused = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.PauseWindowEndTime = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.BufferPeriodEndTime = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetPausedState is a free data retrieval call binding the contract method 0x1c0de051.
//
// Solidity: function getPausedState() view returns(bool paused, uint256 pauseWindowEndTime, uint256 bufferPeriodEndTime)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) GetPausedState() (struct {
	Paused              bool
	PauseWindowEndTime  *big.Int
	BufferPeriodEndTime *big.Int
}, error) {
	return _BalancerV2Gyro3Pool.Contract.GetPausedState(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetPausedState is a free data retrieval call binding the contract method 0x1c0de051.
//
// Solidity: function getPausedState() view returns(bool paused, uint256 pauseWindowEndTime, uint256 bufferPeriodEndTime)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) GetPausedState() (struct {
	Paused              bool
	PauseWindowEndTime  *big.Int
	BufferPeriodEndTime *big.Int
}, error) {
	return _BalancerV2Gyro3Pool.Contract.GetPausedState(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetPoolId is a free data retrieval call binding the contract method 0x38fff2d0.
//
// Solidity: function getPoolId() view returns(bytes32)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) GetPoolId(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "getPoolId")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetPoolId is a free data retrieval call binding the contract method 0x38fff2d0.
//
// Solidity: function getPoolId() view returns(bytes32)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) GetPoolId() ([32]byte, error) {
	return _BalancerV2Gyro3Pool.Contract.GetPoolId(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetPoolId is a free data retrieval call binding the contract method 0x38fff2d0.
//
// Solidity: function getPoolId() view returns(bytes32)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) GetPoolId() ([32]byte, error) {
	return _BalancerV2Gyro3Pool.Contract.GetPoolId(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) GetRate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "getRate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) GetRate() (*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.GetRate(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) GetRate() (*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.GetRate(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetRoot3Alpha is a free data retrieval call binding the contract method 0xd60ca603.
//
// Solidity: function getRoot3Alpha() view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) GetRoot3Alpha(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "getRoot3Alpha")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRoot3Alpha is a free data retrieval call binding the contract method 0xd60ca603.
//
// Solidity: function getRoot3Alpha() view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) GetRoot3Alpha() (*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.GetRoot3Alpha(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetRoot3Alpha is a free data retrieval call binding the contract method 0xd60ca603.
//
// Solidity: function getRoot3Alpha() view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) GetRoot3Alpha() (*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.GetRoot3Alpha(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetScalingFactors is a free data retrieval call binding the contract method 0x1dd746ea.
//
// Solidity: function getScalingFactors() view returns(uint256[])
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) GetScalingFactors(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "getScalingFactors")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetScalingFactors is a free data retrieval call binding the contract method 0x1dd746ea.
//
// Solidity: function getScalingFactors() view returns(uint256[])
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) GetScalingFactors() ([]*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.GetScalingFactors(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetScalingFactors is a free data retrieval call binding the contract method 0x1dd746ea.
//
// Solidity: function getScalingFactors() view returns(uint256[])
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) GetScalingFactors() ([]*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.GetScalingFactors(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetSwapFeePercentage is a free data retrieval call binding the contract method 0x55c67628.
//
// Solidity: function getSwapFeePercentage() view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) GetSwapFeePercentage(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "getSwapFeePercentage")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetSwapFeePercentage is a free data retrieval call binding the contract method 0x55c67628.
//
// Solidity: function getSwapFeePercentage() view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) GetSwapFeePercentage() (*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.GetSwapFeePercentage(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetSwapFeePercentage is a free data retrieval call binding the contract method 0x55c67628.
//
// Solidity: function getSwapFeePercentage() view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) GetSwapFeePercentage() (*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.GetSwapFeePercentage(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) GetVault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "getVault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) GetVault() (common.Address, error) {
	return _BalancerV2Gyro3Pool.Contract.GetVault(&_BalancerV2Gyro3Pool.CallOpts)
}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) GetVault() (common.Address, error) {
	return _BalancerV2Gyro3Pool.Contract.GetVault(&_BalancerV2Gyro3Pool.CallOpts)
}

// GyroConfig is a free data retrieval call binding the contract method 0x44bbdb55.
//
// Solidity: function gyroConfig() view returns(address)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) GyroConfig(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "gyroConfig")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GyroConfig is a free data retrieval call binding the contract method 0x44bbdb55.
//
// Solidity: function gyroConfig() view returns(address)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) GyroConfig() (common.Address, error) {
	return _BalancerV2Gyro3Pool.Contract.GyroConfig(&_BalancerV2Gyro3Pool.CallOpts)
}

// GyroConfig is a free data retrieval call binding the contract method 0x44bbdb55.
//
// Solidity: function gyroConfig() view returns(address)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) GyroConfig() (common.Address, error) {
	return _BalancerV2Gyro3Pool.Contract.GyroConfig(&_BalancerV2Gyro3Pool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) Name() (string, error) {
	return _BalancerV2Gyro3Pool.Contract.Name(&_BalancerV2Gyro3Pool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) Name() (string, error) {
	return _BalancerV2Gyro3Pool.Contract.Name(&_BalancerV2Gyro3Pool.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) Nonces(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "nonces", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) Nonces(owner common.Address) (*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.Nonces(&_BalancerV2Gyro3Pool.CallOpts, owner)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) Nonces(owner common.Address) (*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.Nonces(&_BalancerV2Gyro3Pool.CallOpts, owner)
}

// PauseManager is a free data retrieval call binding the contract method 0xabd13afe.
//
// Solidity: function pauseManager() view returns(address)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) PauseManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "pauseManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PauseManager is a free data retrieval call binding the contract method 0xabd13afe.
//
// Solidity: function pauseManager() view returns(address)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) PauseManager() (common.Address, error) {
	return _BalancerV2Gyro3Pool.Contract.PauseManager(&_BalancerV2Gyro3Pool.CallOpts)
}

// PauseManager is a free data retrieval call binding the contract method 0xabd13afe.
//
// Solidity: function pauseManager() view returns(address)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) PauseManager() (common.Address, error) {
	return _BalancerV2Gyro3Pool.Contract.PauseManager(&_BalancerV2Gyro3Pool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) Symbol() (string, error) {
	return _BalancerV2Gyro3Pool.Contract.Symbol(&_BalancerV2Gyro3Pool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) Symbol() (string, error) {
	return _BalancerV2Gyro3Pool.Contract.Symbol(&_BalancerV2Gyro3Pool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro3Pool.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) TotalSupply() (*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.TotalSupply(&_BalancerV2Gyro3Pool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolCallerSession) TotalSupply() (*big.Int, error) {
	return _BalancerV2Gyro3Pool.Contract.TotalSupply(&_BalancerV2Gyro3Pool.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.Approve(&_BalancerV2Gyro3Pool.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.Approve(&_BalancerV2Gyro3Pool.TransactOpts, spender, amount)
}

// ChangePauseManager is a paid mutator transaction binding the contract method 0x8002df18.
//
// Solidity: function changePauseManager(address _pauseManager) returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactor) ChangePauseManager(opts *bind.TransactOpts, _pauseManager common.Address) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.contract.Transact(opts, "changePauseManager", _pauseManager)
}

// ChangePauseManager is a paid mutator transaction binding the contract method 0x8002df18.
//
// Solidity: function changePauseManager(address _pauseManager) returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) ChangePauseManager(_pauseManager common.Address) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.ChangePauseManager(&_BalancerV2Gyro3Pool.TransactOpts, _pauseManager)
}

// ChangePauseManager is a paid mutator transaction binding the contract method 0x8002df18.
//
// Solidity: function changePauseManager(address _pauseManager) returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactorSession) ChangePauseManager(_pauseManager common.Address) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.ChangePauseManager(&_BalancerV2Gyro3Pool.TransactOpts, _pauseManager)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 amount) returns(bool)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactor) DecreaseAllowance(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.contract.Transact(opts, "decreaseAllowance", spender, amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 amount) returns(bool)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) DecreaseAllowance(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.DecreaseAllowance(&_BalancerV2Gyro3Pool.TransactOpts, spender, amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 amount) returns(bool)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactorSession) DecreaseAllowance(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.DecreaseAllowance(&_BalancerV2Gyro3Pool.TransactOpts, spender, amount)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactor) IncreaseAllowance(opts *bind.TransactOpts, spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.contract.Transact(opts, "increaseAllowance", spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.IncreaseAllowance(&_BalancerV2Gyro3Pool.TransactOpts, spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactorSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.IncreaseAllowance(&_BalancerV2Gyro3Pool.TransactOpts, spender, addedValue)
}

// OnExitPool is a paid mutator transaction binding the contract method 0x74f3b009.
//
// Solidity: function onExitPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[], uint256[])
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactor) OnExitPool(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.contract.Transact(opts, "onExitPool", poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnExitPool is a paid mutator transaction binding the contract method 0x74f3b009.
//
// Solidity: function onExitPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[], uint256[])
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) OnExitPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.OnExitPool(&_BalancerV2Gyro3Pool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnExitPool is a paid mutator transaction binding the contract method 0x74f3b009.
//
// Solidity: function onExitPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[], uint256[])
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactorSession) OnExitPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.OnExitPool(&_BalancerV2Gyro3Pool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnJoinPool is a paid mutator transaction binding the contract method 0xd5c096c4.
//
// Solidity: function onJoinPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[], uint256[])
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactor) OnJoinPool(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.contract.Transact(opts, "onJoinPool", poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnJoinPool is a paid mutator transaction binding the contract method 0xd5c096c4.
//
// Solidity: function onJoinPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[], uint256[])
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) OnJoinPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.OnJoinPool(&_BalancerV2Gyro3Pool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnJoinPool is a paid mutator transaction binding the contract method 0xd5c096c4.
//
// Solidity: function onJoinPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[], uint256[])
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactorSession) OnJoinPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.OnJoinPool(&_BalancerV2Gyro3Pool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) Pause() (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.Pause(&_BalancerV2Gyro3Pool.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactorSession) Pause() (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.Pause(&_BalancerV2Gyro3Pool.TransactOpts)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.Permit(&_BalancerV2Gyro3Pool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.Permit(&_BalancerV2Gyro3Pool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// QueryExit is a paid mutator transaction binding the contract method 0x6028bfd4.
//
// Solidity: function queryExit(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptIn, uint256[] amountsOut)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactor) QueryExit(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.contract.Transact(opts, "queryExit", poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryExit is a paid mutator transaction binding the contract method 0x6028bfd4.
//
// Solidity: function queryExit(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptIn, uint256[] amountsOut)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) QueryExit(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.QueryExit(&_BalancerV2Gyro3Pool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryExit is a paid mutator transaction binding the contract method 0x6028bfd4.
//
// Solidity: function queryExit(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptIn, uint256[] amountsOut)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactorSession) QueryExit(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.QueryExit(&_BalancerV2Gyro3Pool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryJoin is a paid mutator transaction binding the contract method 0x87ec6817.
//
// Solidity: function queryJoin(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptOut, uint256[] amountsIn)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactor) QueryJoin(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.contract.Transact(opts, "queryJoin", poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryJoin is a paid mutator transaction binding the contract method 0x87ec6817.
//
// Solidity: function queryJoin(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptOut, uint256[] amountsIn)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) QueryJoin(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.QueryJoin(&_BalancerV2Gyro3Pool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryJoin is a paid mutator transaction binding the contract method 0x87ec6817.
//
// Solidity: function queryJoin(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptOut, uint256[] amountsIn)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactorSession) QueryJoin(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.QueryJoin(&_BalancerV2Gyro3Pool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// SetAssetManagerPoolConfig is a paid mutator transaction binding the contract method 0x50dd6ed9.
//
// Solidity: function setAssetManagerPoolConfig(address token, bytes poolConfig) returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactor) SetAssetManagerPoolConfig(opts *bind.TransactOpts, token common.Address, poolConfig []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.contract.Transact(opts, "setAssetManagerPoolConfig", token, poolConfig)
}

// SetAssetManagerPoolConfig is a paid mutator transaction binding the contract method 0x50dd6ed9.
//
// Solidity: function setAssetManagerPoolConfig(address token, bytes poolConfig) returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) SetAssetManagerPoolConfig(token common.Address, poolConfig []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.SetAssetManagerPoolConfig(&_BalancerV2Gyro3Pool.TransactOpts, token, poolConfig)
}

// SetAssetManagerPoolConfig is a paid mutator transaction binding the contract method 0x50dd6ed9.
//
// Solidity: function setAssetManagerPoolConfig(address token, bytes poolConfig) returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactorSession) SetAssetManagerPoolConfig(token common.Address, poolConfig []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.SetAssetManagerPoolConfig(&_BalancerV2Gyro3Pool.TransactOpts, token, poolConfig)
}

// SetCapManager is a paid mutator transaction binding the contract method 0x0e608b30.
//
// Solidity: function setCapManager(address _capManager) returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactor) SetCapManager(opts *bind.TransactOpts, _capManager common.Address) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.contract.Transact(opts, "setCapManager", _capManager)
}

// SetCapManager is a paid mutator transaction binding the contract method 0x0e608b30.
//
// Solidity: function setCapManager(address _capManager) returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) SetCapManager(_capManager common.Address) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.SetCapManager(&_BalancerV2Gyro3Pool.TransactOpts, _capManager)
}

// SetCapManager is a paid mutator transaction binding the contract method 0x0e608b30.
//
// Solidity: function setCapManager(address _capManager) returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactorSession) SetCapManager(_capManager common.Address) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.SetCapManager(&_BalancerV2Gyro3Pool.TransactOpts, _capManager)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool paused) returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactor) SetPaused(opts *bind.TransactOpts, paused bool) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.contract.Transact(opts, "setPaused", paused)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool paused) returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) SetPaused(paused bool) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.SetPaused(&_BalancerV2Gyro3Pool.TransactOpts, paused)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool paused) returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactorSession) SetPaused(paused bool) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.SetPaused(&_BalancerV2Gyro3Pool.TransactOpts, paused)
}

// SetSwapFeePercentage is a paid mutator transaction binding the contract method 0x38e9922e.
//
// Solidity: function setSwapFeePercentage(uint256 swapFeePercentage) returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactor) SetSwapFeePercentage(opts *bind.TransactOpts, swapFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.contract.Transact(opts, "setSwapFeePercentage", swapFeePercentage)
}

// SetSwapFeePercentage is a paid mutator transaction binding the contract method 0x38e9922e.
//
// Solidity: function setSwapFeePercentage(uint256 swapFeePercentage) returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) SetSwapFeePercentage(swapFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.SetSwapFeePercentage(&_BalancerV2Gyro3Pool.TransactOpts, swapFeePercentage)
}

// SetSwapFeePercentage is a paid mutator transaction binding the contract method 0x38e9922e.
//
// Solidity: function setSwapFeePercentage(uint256 swapFeePercentage) returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactorSession) SetSwapFeePercentage(swapFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.SetSwapFeePercentage(&_BalancerV2Gyro3Pool.TransactOpts, swapFeePercentage)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactor) Transfer(opts *bind.TransactOpts, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.contract.Transact(opts, "transfer", recipient, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) Transfer(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.Transfer(&_BalancerV2Gyro3Pool.TransactOpts, recipient, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactorSession) Transfer(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.Transfer(&_BalancerV2Gyro3Pool.TransactOpts, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactor) TransferFrom(opts *bind.TransactOpts, sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.contract.Transact(opts, "transferFrom", sender, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) TransferFrom(sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.TransferFrom(&_BalancerV2Gyro3Pool.TransactOpts, sender, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactorSession) TransferFrom(sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.TransferFrom(&_BalancerV2Gyro3Pool.TransactOpts, sender, recipient, amount)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolSession) Unpause() (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.Unpause(&_BalancerV2Gyro3Pool.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolTransactorSession) Unpause() (*types.Transaction, error) {
	return _BalancerV2Gyro3Pool.Contract.Unpause(&_BalancerV2Gyro3Pool.TransactOpts)
}

// BalancerV2Gyro3PoolApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the BalancerV2Gyro3Pool contract.
type BalancerV2Gyro3PoolApprovalIterator struct {
	Event *BalancerV2Gyro3PoolApproval // Event containing the contract specifics and raw log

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
func (it *BalancerV2Gyro3PoolApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2Gyro3PoolApproval)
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
		it.Event = new(BalancerV2Gyro3PoolApproval)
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
func (it *BalancerV2Gyro3PoolApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2Gyro3PoolApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2Gyro3PoolApproval represents a Approval event raised by the BalancerV2Gyro3Pool contract.
type BalancerV2Gyro3PoolApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*BalancerV2Gyro3PoolApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _BalancerV2Gyro3Pool.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro3PoolApprovalIterator{contract: _BalancerV2Gyro3Pool.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *BalancerV2Gyro3PoolApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _BalancerV2Gyro3Pool.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2Gyro3PoolApproval)
				if err := _BalancerV2Gyro3Pool.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) ParseApproval(log types.Log) (*BalancerV2Gyro3PoolApproval, error) {
	event := new(BalancerV2Gyro3PoolApproval)
	if err := _BalancerV2Gyro3Pool.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2Gyro3PoolCapManagerUpdatedIterator is returned from FilterCapManagerUpdated and is used to iterate over the raw logs and unpacked data for CapManagerUpdated events raised by the BalancerV2Gyro3Pool contract.
type BalancerV2Gyro3PoolCapManagerUpdatedIterator struct {
	Event *BalancerV2Gyro3PoolCapManagerUpdated // Event containing the contract specifics and raw log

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
func (it *BalancerV2Gyro3PoolCapManagerUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2Gyro3PoolCapManagerUpdated)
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
		it.Event = new(BalancerV2Gyro3PoolCapManagerUpdated)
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
func (it *BalancerV2Gyro3PoolCapManagerUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2Gyro3PoolCapManagerUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2Gyro3PoolCapManagerUpdated represents a CapManagerUpdated event raised by the BalancerV2Gyro3Pool contract.
type BalancerV2Gyro3PoolCapManagerUpdated struct {
	CapManager common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterCapManagerUpdated is a free log retrieval operation binding the contract event 0xb8fd9afc34c38fcd13b9a3b7646482eb1fddcefb40af2c70609972816eba3208.
//
// Solidity: event CapManagerUpdated(address capManager)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) FilterCapManagerUpdated(opts *bind.FilterOpts) (*BalancerV2Gyro3PoolCapManagerUpdatedIterator, error) {

	logs, sub, err := _BalancerV2Gyro3Pool.contract.FilterLogs(opts, "CapManagerUpdated")
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro3PoolCapManagerUpdatedIterator{contract: _BalancerV2Gyro3Pool.contract, event: "CapManagerUpdated", logs: logs, sub: sub}, nil
}

// WatchCapManagerUpdated is a free log subscription operation binding the contract event 0xb8fd9afc34c38fcd13b9a3b7646482eb1fddcefb40af2c70609972816eba3208.
//
// Solidity: event CapManagerUpdated(address capManager)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) WatchCapManagerUpdated(opts *bind.WatchOpts, sink chan<- *BalancerV2Gyro3PoolCapManagerUpdated) (event.Subscription, error) {

	logs, sub, err := _BalancerV2Gyro3Pool.contract.WatchLogs(opts, "CapManagerUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2Gyro3PoolCapManagerUpdated)
				if err := _BalancerV2Gyro3Pool.contract.UnpackLog(event, "CapManagerUpdated", log); err != nil {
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

// ParseCapManagerUpdated is a log parse operation binding the contract event 0xb8fd9afc34c38fcd13b9a3b7646482eb1fddcefb40af2c70609972816eba3208.
//
// Solidity: event CapManagerUpdated(address capManager)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) ParseCapManagerUpdated(log types.Log) (*BalancerV2Gyro3PoolCapManagerUpdated, error) {
	event := new(BalancerV2Gyro3PoolCapManagerUpdated)
	if err := _BalancerV2Gyro3Pool.contract.UnpackLog(event, "CapManagerUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2Gyro3PoolPauseManagerChangedIterator is returned from FilterPauseManagerChanged and is used to iterate over the raw logs and unpacked data for PauseManagerChanged events raised by the BalancerV2Gyro3Pool contract.
type BalancerV2Gyro3PoolPauseManagerChangedIterator struct {
	Event *BalancerV2Gyro3PoolPauseManagerChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV2Gyro3PoolPauseManagerChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2Gyro3PoolPauseManagerChanged)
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
		it.Event = new(BalancerV2Gyro3PoolPauseManagerChanged)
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
func (it *BalancerV2Gyro3PoolPauseManagerChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2Gyro3PoolPauseManagerChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2Gyro3PoolPauseManagerChanged represents a PauseManagerChanged event raised by the BalancerV2Gyro3Pool contract.
type BalancerV2Gyro3PoolPauseManagerChanged struct {
	OldPauseManager common.Address
	NewPauseManager common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterPauseManagerChanged is a free log retrieval operation binding the contract event 0x1ffccd1fa96f4fb3415df8048a0fd107344e262d2d246c85105e2a3f8f3e8198.
//
// Solidity: event PauseManagerChanged(address oldPauseManager, address newPauseManager)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) FilterPauseManagerChanged(opts *bind.FilterOpts) (*BalancerV2Gyro3PoolPauseManagerChangedIterator, error) {

	logs, sub, err := _BalancerV2Gyro3Pool.contract.FilterLogs(opts, "PauseManagerChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro3PoolPauseManagerChangedIterator{contract: _BalancerV2Gyro3Pool.contract, event: "PauseManagerChanged", logs: logs, sub: sub}, nil
}

// WatchPauseManagerChanged is a free log subscription operation binding the contract event 0x1ffccd1fa96f4fb3415df8048a0fd107344e262d2d246c85105e2a3f8f3e8198.
//
// Solidity: event PauseManagerChanged(address oldPauseManager, address newPauseManager)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) WatchPauseManagerChanged(opts *bind.WatchOpts, sink chan<- *BalancerV2Gyro3PoolPauseManagerChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV2Gyro3Pool.contract.WatchLogs(opts, "PauseManagerChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2Gyro3PoolPauseManagerChanged)
				if err := _BalancerV2Gyro3Pool.contract.UnpackLog(event, "PauseManagerChanged", log); err != nil {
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

// ParsePauseManagerChanged is a log parse operation binding the contract event 0x1ffccd1fa96f4fb3415df8048a0fd107344e262d2d246c85105e2a3f8f3e8198.
//
// Solidity: event PauseManagerChanged(address oldPauseManager, address newPauseManager)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) ParsePauseManagerChanged(log types.Log) (*BalancerV2Gyro3PoolPauseManagerChanged, error) {
	event := new(BalancerV2Gyro3PoolPauseManagerChanged)
	if err := _BalancerV2Gyro3Pool.contract.UnpackLog(event, "PauseManagerChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2Gyro3PoolPausedLocallyIterator is returned from FilterPausedLocally and is used to iterate over the raw logs and unpacked data for PausedLocally events raised by the BalancerV2Gyro3Pool contract.
type BalancerV2Gyro3PoolPausedLocallyIterator struct {
	Event *BalancerV2Gyro3PoolPausedLocally // Event containing the contract specifics and raw log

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
func (it *BalancerV2Gyro3PoolPausedLocallyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2Gyro3PoolPausedLocally)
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
		it.Event = new(BalancerV2Gyro3PoolPausedLocally)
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
func (it *BalancerV2Gyro3PoolPausedLocallyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2Gyro3PoolPausedLocallyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2Gyro3PoolPausedLocally represents a PausedLocally event raised by the BalancerV2Gyro3Pool contract.
type BalancerV2Gyro3PoolPausedLocally struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterPausedLocally is a free log retrieval operation binding the contract event 0x681eace576127d0553b224436a09801fb47d042942cbff59d7d4ff04d8fa03d7.
//
// Solidity: event PausedLocally()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) FilterPausedLocally(opts *bind.FilterOpts) (*BalancerV2Gyro3PoolPausedLocallyIterator, error) {

	logs, sub, err := _BalancerV2Gyro3Pool.contract.FilterLogs(opts, "PausedLocally")
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro3PoolPausedLocallyIterator{contract: _BalancerV2Gyro3Pool.contract, event: "PausedLocally", logs: logs, sub: sub}, nil
}

// WatchPausedLocally is a free log subscription operation binding the contract event 0x681eace576127d0553b224436a09801fb47d042942cbff59d7d4ff04d8fa03d7.
//
// Solidity: event PausedLocally()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) WatchPausedLocally(opts *bind.WatchOpts, sink chan<- *BalancerV2Gyro3PoolPausedLocally) (event.Subscription, error) {

	logs, sub, err := _BalancerV2Gyro3Pool.contract.WatchLogs(opts, "PausedLocally")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2Gyro3PoolPausedLocally)
				if err := _BalancerV2Gyro3Pool.contract.UnpackLog(event, "PausedLocally", log); err != nil {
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

// ParsePausedLocally is a log parse operation binding the contract event 0x681eace576127d0553b224436a09801fb47d042942cbff59d7d4ff04d8fa03d7.
//
// Solidity: event PausedLocally()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) ParsePausedLocally(log types.Log) (*BalancerV2Gyro3PoolPausedLocally, error) {
	event := new(BalancerV2Gyro3PoolPausedLocally)
	if err := _BalancerV2Gyro3Pool.contract.UnpackLog(event, "PausedLocally", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2Gyro3PoolPausedStateChangedIterator is returned from FilterPausedStateChanged and is used to iterate over the raw logs and unpacked data for PausedStateChanged events raised by the BalancerV2Gyro3Pool contract.
type BalancerV2Gyro3PoolPausedStateChangedIterator struct {
	Event *BalancerV2Gyro3PoolPausedStateChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV2Gyro3PoolPausedStateChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2Gyro3PoolPausedStateChanged)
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
		it.Event = new(BalancerV2Gyro3PoolPausedStateChanged)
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
func (it *BalancerV2Gyro3PoolPausedStateChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2Gyro3PoolPausedStateChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2Gyro3PoolPausedStateChanged represents a PausedStateChanged event raised by the BalancerV2Gyro3Pool contract.
type BalancerV2Gyro3PoolPausedStateChanged struct {
	Paused bool
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPausedStateChanged is a free log retrieval operation binding the contract event 0x9e3a5e37224532dea67b89face185703738a228a6e8a23dee546960180d3be64.
//
// Solidity: event PausedStateChanged(bool paused)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) FilterPausedStateChanged(opts *bind.FilterOpts) (*BalancerV2Gyro3PoolPausedStateChangedIterator, error) {

	logs, sub, err := _BalancerV2Gyro3Pool.contract.FilterLogs(opts, "PausedStateChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro3PoolPausedStateChangedIterator{contract: _BalancerV2Gyro3Pool.contract, event: "PausedStateChanged", logs: logs, sub: sub}, nil
}

// WatchPausedStateChanged is a free log subscription operation binding the contract event 0x9e3a5e37224532dea67b89face185703738a228a6e8a23dee546960180d3be64.
//
// Solidity: event PausedStateChanged(bool paused)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) WatchPausedStateChanged(opts *bind.WatchOpts, sink chan<- *BalancerV2Gyro3PoolPausedStateChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV2Gyro3Pool.contract.WatchLogs(opts, "PausedStateChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2Gyro3PoolPausedStateChanged)
				if err := _BalancerV2Gyro3Pool.contract.UnpackLog(event, "PausedStateChanged", log); err != nil {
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

// ParsePausedStateChanged is a log parse operation binding the contract event 0x9e3a5e37224532dea67b89face185703738a228a6e8a23dee546960180d3be64.
//
// Solidity: event PausedStateChanged(bool paused)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) ParsePausedStateChanged(log types.Log) (*BalancerV2Gyro3PoolPausedStateChanged, error) {
	event := new(BalancerV2Gyro3PoolPausedStateChanged)
	if err := _BalancerV2Gyro3Pool.contract.UnpackLog(event, "PausedStateChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2Gyro3PoolSwapFeePercentageChangedIterator is returned from FilterSwapFeePercentageChanged and is used to iterate over the raw logs and unpacked data for SwapFeePercentageChanged events raised by the BalancerV2Gyro3Pool contract.
type BalancerV2Gyro3PoolSwapFeePercentageChangedIterator struct {
	Event *BalancerV2Gyro3PoolSwapFeePercentageChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV2Gyro3PoolSwapFeePercentageChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2Gyro3PoolSwapFeePercentageChanged)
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
		it.Event = new(BalancerV2Gyro3PoolSwapFeePercentageChanged)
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
func (it *BalancerV2Gyro3PoolSwapFeePercentageChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2Gyro3PoolSwapFeePercentageChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2Gyro3PoolSwapFeePercentageChanged represents a SwapFeePercentageChanged event raised by the BalancerV2Gyro3Pool contract.
type BalancerV2Gyro3PoolSwapFeePercentageChanged struct {
	SwapFeePercentage *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterSwapFeePercentageChanged is a free log retrieval operation binding the contract event 0xa9ba3ffe0b6c366b81232caab38605a0699ad5398d6cce76f91ee809e322dafc.
//
// Solidity: event SwapFeePercentageChanged(uint256 swapFeePercentage)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) FilterSwapFeePercentageChanged(opts *bind.FilterOpts) (*BalancerV2Gyro3PoolSwapFeePercentageChangedIterator, error) {

	logs, sub, err := _BalancerV2Gyro3Pool.contract.FilterLogs(opts, "SwapFeePercentageChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro3PoolSwapFeePercentageChangedIterator{contract: _BalancerV2Gyro3Pool.contract, event: "SwapFeePercentageChanged", logs: logs, sub: sub}, nil
}

// WatchSwapFeePercentageChanged is a free log subscription operation binding the contract event 0xa9ba3ffe0b6c366b81232caab38605a0699ad5398d6cce76f91ee809e322dafc.
//
// Solidity: event SwapFeePercentageChanged(uint256 swapFeePercentage)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) WatchSwapFeePercentageChanged(opts *bind.WatchOpts, sink chan<- *BalancerV2Gyro3PoolSwapFeePercentageChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV2Gyro3Pool.contract.WatchLogs(opts, "SwapFeePercentageChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2Gyro3PoolSwapFeePercentageChanged)
				if err := _BalancerV2Gyro3Pool.contract.UnpackLog(event, "SwapFeePercentageChanged", log); err != nil {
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

// ParseSwapFeePercentageChanged is a log parse operation binding the contract event 0xa9ba3ffe0b6c366b81232caab38605a0699ad5398d6cce76f91ee809e322dafc.
//
// Solidity: event SwapFeePercentageChanged(uint256 swapFeePercentage)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) ParseSwapFeePercentageChanged(log types.Log) (*BalancerV2Gyro3PoolSwapFeePercentageChanged, error) {
	event := new(BalancerV2Gyro3PoolSwapFeePercentageChanged)
	if err := _BalancerV2Gyro3Pool.contract.UnpackLog(event, "SwapFeePercentageChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2Gyro3PoolTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the BalancerV2Gyro3Pool contract.
type BalancerV2Gyro3PoolTransferIterator struct {
	Event *BalancerV2Gyro3PoolTransfer // Event containing the contract specifics and raw log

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
func (it *BalancerV2Gyro3PoolTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2Gyro3PoolTransfer)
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
		it.Event = new(BalancerV2Gyro3PoolTransfer)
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
func (it *BalancerV2Gyro3PoolTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2Gyro3PoolTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2Gyro3PoolTransfer represents a Transfer event raised by the BalancerV2Gyro3Pool contract.
type BalancerV2Gyro3PoolTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*BalancerV2Gyro3PoolTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BalancerV2Gyro3Pool.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro3PoolTransferIterator{contract: _BalancerV2Gyro3Pool.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *BalancerV2Gyro3PoolTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BalancerV2Gyro3Pool.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2Gyro3PoolTransfer)
				if err := _BalancerV2Gyro3Pool.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) ParseTransfer(log types.Log) (*BalancerV2Gyro3PoolTransfer, error) {
	event := new(BalancerV2Gyro3PoolTransfer)
	if err := _BalancerV2Gyro3Pool.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2Gyro3PoolUnpausedLocallyIterator is returned from FilterUnpausedLocally and is used to iterate over the raw logs and unpacked data for UnpausedLocally events raised by the BalancerV2Gyro3Pool contract.
type BalancerV2Gyro3PoolUnpausedLocallyIterator struct {
	Event *BalancerV2Gyro3PoolUnpausedLocally // Event containing the contract specifics and raw log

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
func (it *BalancerV2Gyro3PoolUnpausedLocallyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2Gyro3PoolUnpausedLocally)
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
		it.Event = new(BalancerV2Gyro3PoolUnpausedLocally)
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
func (it *BalancerV2Gyro3PoolUnpausedLocallyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2Gyro3PoolUnpausedLocallyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2Gyro3PoolUnpausedLocally represents a UnpausedLocally event raised by the BalancerV2Gyro3Pool contract.
type BalancerV2Gyro3PoolUnpausedLocally struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterUnpausedLocally is a free log retrieval operation binding the contract event 0x215385c8bfc731925ec8068d7baa50f6b6f34417cc7804f7273dc2c0b3db2790.
//
// Solidity: event UnpausedLocally()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) FilterUnpausedLocally(opts *bind.FilterOpts) (*BalancerV2Gyro3PoolUnpausedLocallyIterator, error) {

	logs, sub, err := _BalancerV2Gyro3Pool.contract.FilterLogs(opts, "UnpausedLocally")
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro3PoolUnpausedLocallyIterator{contract: _BalancerV2Gyro3Pool.contract, event: "UnpausedLocally", logs: logs, sub: sub}, nil
}

// WatchUnpausedLocally is a free log subscription operation binding the contract event 0x215385c8bfc731925ec8068d7baa50f6b6f34417cc7804f7273dc2c0b3db2790.
//
// Solidity: event UnpausedLocally()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) WatchUnpausedLocally(opts *bind.WatchOpts, sink chan<- *BalancerV2Gyro3PoolUnpausedLocally) (event.Subscription, error) {

	logs, sub, err := _BalancerV2Gyro3Pool.contract.WatchLogs(opts, "UnpausedLocally")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2Gyro3PoolUnpausedLocally)
				if err := _BalancerV2Gyro3Pool.contract.UnpackLog(event, "UnpausedLocally", log); err != nil {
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

// ParseUnpausedLocally is a log parse operation binding the contract event 0x215385c8bfc731925ec8068d7baa50f6b6f34417cc7804f7273dc2c0b3db2790.
//
// Solidity: event UnpausedLocally()
func (_BalancerV2Gyro3Pool *BalancerV2Gyro3PoolFilterer) ParseUnpausedLocally(log types.Log) (*BalancerV2Gyro3PoolUnpausedLocally, error) {
	event := new(BalancerV2Gyro3PoolUnpausedLocally)
	if err := _BalancerV2Gyro3Pool.contract.UnpackLog(event, "UnpausedLocally", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
