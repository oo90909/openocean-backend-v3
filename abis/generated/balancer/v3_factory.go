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

// BalancerV3FactoryMetaData contains all meta data concerning the BalancerV3Factory contract.
var BalancerV3FactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIVault\",\"name\":\"vault\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"pauseWindowDuration\",\"type\":\"uint32\"},{\"internalType\":\"string\",\"name\":\"factoryVersion\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"poolVersion\",\"type\":\"string\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"CodeDeploymentFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Create2EmptyBytecode\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Create2FailedDeployment\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"Create2InsufficientBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Disabled\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"IndexOutOfBounds\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PoolPauseWindowDurationOverflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SenderNotAllowed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"StandardPoolWithCreator\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SupportsOnlyTwoTokens\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"FactoryDisabled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"PoolCreated\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"disable\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"selector\",\"type\":\"bytes4\"}],\"name\":\"getActionId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAuthorizer\",\"outputs\":[{\"internalType\":\"contractIAuthorizer\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCreationCode\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCreationCodeContracts\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"contractA\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"contractB\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getDefaultPoolHooksContract\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"constructorArgs\",\"type\":\"bytes\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"}],\"name\":\"getDeploymentAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNewPoolPauseWindowEndTime\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getOriginalPauseWindowEndTime\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPauseWindowDuration\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPoolCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPoolVersion\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPools\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"start\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"count\",\"type\":\"uint256\"}],\"name\":\"getPoolsInRange\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"pools\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVault\",\"outputs\":[{\"internalType\":\"contractIVault\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"isDisabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"isPoolFromFactory\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// BalancerV3FactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use BalancerV3FactoryMetaData.ABI instead.
var BalancerV3FactoryABI = BalancerV3FactoryMetaData.ABI

// BalancerV3Factory is an auto generated Go binding around an Ethereum contract.
type BalancerV3Factory struct {
	BalancerV3FactoryCaller     // Read-only binding to the contract
	BalancerV3FactoryTransactor // Write-only binding to the contract
	BalancerV3FactoryFilterer   // Log filterer for contract events
}

// BalancerV3FactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type BalancerV3FactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV3FactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BalancerV3FactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV3FactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BalancerV3FactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV3FactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BalancerV3FactorySession struct {
	Contract     *BalancerV3Factory // Generic contract binding to set the session for
	CallOpts     bind.CallOpts      // Call options to use throughout this session
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// BalancerV3FactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BalancerV3FactoryCallerSession struct {
	Contract *BalancerV3FactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts            // Call options to use throughout this session
}

// BalancerV3FactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BalancerV3FactoryTransactorSession struct {
	Contract     *BalancerV3FactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts            // Transaction auth options to use throughout this session
}

// BalancerV3FactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type BalancerV3FactoryRaw struct {
	Contract *BalancerV3Factory // Generic contract binding to access the raw methods on
}

// BalancerV3FactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BalancerV3FactoryCallerRaw struct {
	Contract *BalancerV3FactoryCaller // Generic read-only contract binding to access the raw methods on
}

// BalancerV3FactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BalancerV3FactoryTransactorRaw struct {
	Contract *BalancerV3FactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBalancerV3Factory creates a new instance of BalancerV3Factory, bound to a specific deployed contract.
func NewBalancerV3Factory(address common.Address, backend bind.ContractBackend) (*BalancerV3Factory, error) {
	contract, err := bindBalancerV3Factory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &BalancerV3Factory{BalancerV3FactoryCaller: BalancerV3FactoryCaller{contract: contract}, BalancerV3FactoryTransactor: BalancerV3FactoryTransactor{contract: contract}, BalancerV3FactoryFilterer: BalancerV3FactoryFilterer{contract: contract}}, nil
}

// NewBalancerV3FactoryCaller creates a new read-only instance of BalancerV3Factory, bound to a specific deployed contract.
func NewBalancerV3FactoryCaller(address common.Address, caller bind.ContractCaller) (*BalancerV3FactoryCaller, error) {
	contract, err := bindBalancerV3Factory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV3FactoryCaller{contract: contract}, nil
}

// NewBalancerV3FactoryTransactor creates a new write-only instance of BalancerV3Factory, bound to a specific deployed contract.
func NewBalancerV3FactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*BalancerV3FactoryTransactor, error) {
	contract, err := bindBalancerV3Factory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV3FactoryTransactor{contract: contract}, nil
}

// NewBalancerV3FactoryFilterer creates a new log filterer instance of BalancerV3Factory, bound to a specific deployed contract.
func NewBalancerV3FactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*BalancerV3FactoryFilterer, error) {
	contract, err := bindBalancerV3Factory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BalancerV3FactoryFilterer{contract: contract}, nil
}

// bindBalancerV3Factory binds a generic wrapper to an already deployed contract.
func bindBalancerV3Factory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BalancerV3FactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV3Factory *BalancerV3FactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV3Factory.Contract.BalancerV3FactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV3Factory *BalancerV3FactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV3Factory.Contract.BalancerV3FactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV3Factory *BalancerV3FactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV3Factory.Contract.BalancerV3FactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV3Factory *BalancerV3FactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV3Factory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV3Factory *BalancerV3FactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV3Factory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV3Factory *BalancerV3FactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV3Factory.Contract.contract.Transact(opts, method, params...)
}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV3Factory *BalancerV3FactoryCaller) GetActionId(opts *bind.CallOpts, selector [4]byte) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV3Factory.contract.Call(opts, &out, "getActionId", selector)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV3Factory *BalancerV3FactorySession) GetActionId(selector [4]byte) ([32]byte, error) {
	return _BalancerV3Factory.Contract.GetActionId(&_BalancerV3Factory.CallOpts, selector)
}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV3Factory *BalancerV3FactoryCallerSession) GetActionId(selector [4]byte) ([32]byte, error) {
	return _BalancerV3Factory.Contract.GetActionId(&_BalancerV3Factory.CallOpts, selector)
}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV3Factory *BalancerV3FactoryCaller) GetAuthorizer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV3Factory.contract.Call(opts, &out, "getAuthorizer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV3Factory *BalancerV3FactorySession) GetAuthorizer() (common.Address, error) {
	return _BalancerV3Factory.Contract.GetAuthorizer(&_BalancerV3Factory.CallOpts)
}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV3Factory *BalancerV3FactoryCallerSession) GetAuthorizer() (common.Address, error) {
	return _BalancerV3Factory.Contract.GetAuthorizer(&_BalancerV3Factory.CallOpts)
}

// GetCreationCode is a free data retrieval call binding the contract method 0x00c194db.
//
// Solidity: function getCreationCode() view returns(bytes)
func (_BalancerV3Factory *BalancerV3FactoryCaller) GetCreationCode(opts *bind.CallOpts) ([]byte, error) {
	var out []interface{}
	err := _BalancerV3Factory.contract.Call(opts, &out, "getCreationCode")

	if err != nil {
		return *new([]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)

	return out0, err

}

// GetCreationCode is a free data retrieval call binding the contract method 0x00c194db.
//
// Solidity: function getCreationCode() view returns(bytes)
func (_BalancerV3Factory *BalancerV3FactorySession) GetCreationCode() ([]byte, error) {
	return _BalancerV3Factory.Contract.GetCreationCode(&_BalancerV3Factory.CallOpts)
}

// GetCreationCode is a free data retrieval call binding the contract method 0x00c194db.
//
// Solidity: function getCreationCode() view returns(bytes)
func (_BalancerV3Factory *BalancerV3FactoryCallerSession) GetCreationCode() ([]byte, error) {
	return _BalancerV3Factory.Contract.GetCreationCode(&_BalancerV3Factory.CallOpts)
}

// GetCreationCodeContracts is a free data retrieval call binding the contract method 0x174481fa.
//
// Solidity: function getCreationCodeContracts() view returns(address contractA, address contractB)
func (_BalancerV3Factory *BalancerV3FactoryCaller) GetCreationCodeContracts(opts *bind.CallOpts) (struct {
	ContractA common.Address
	ContractB common.Address
}, error) {
	var out []interface{}
	err := _BalancerV3Factory.contract.Call(opts, &out, "getCreationCodeContracts")

	outstruct := new(struct {
		ContractA common.Address
		ContractB common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ContractA = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.ContractB = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// GetCreationCodeContracts is a free data retrieval call binding the contract method 0x174481fa.
//
// Solidity: function getCreationCodeContracts() view returns(address contractA, address contractB)
func (_BalancerV3Factory *BalancerV3FactorySession) GetCreationCodeContracts() (struct {
	ContractA common.Address
	ContractB common.Address
}, error) {
	return _BalancerV3Factory.Contract.GetCreationCodeContracts(&_BalancerV3Factory.CallOpts)
}

// GetCreationCodeContracts is a free data retrieval call binding the contract method 0x174481fa.
//
// Solidity: function getCreationCodeContracts() view returns(address contractA, address contractB)
func (_BalancerV3Factory *BalancerV3FactoryCallerSession) GetCreationCodeContracts() (struct {
	ContractA common.Address
	ContractB common.Address
}, error) {
	return _BalancerV3Factory.Contract.GetCreationCodeContracts(&_BalancerV3Factory.CallOpts)
}

// GetDefaultPoolHooksContract is a free data retrieval call binding the contract method 0xec888061.
//
// Solidity: function getDefaultPoolHooksContract() pure returns(address)
func (_BalancerV3Factory *BalancerV3FactoryCaller) GetDefaultPoolHooksContract(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV3Factory.contract.Call(opts, &out, "getDefaultPoolHooksContract")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetDefaultPoolHooksContract is a free data retrieval call binding the contract method 0xec888061.
//
// Solidity: function getDefaultPoolHooksContract() pure returns(address)
func (_BalancerV3Factory *BalancerV3FactorySession) GetDefaultPoolHooksContract() (common.Address, error) {
	return _BalancerV3Factory.Contract.GetDefaultPoolHooksContract(&_BalancerV3Factory.CallOpts)
}

// GetDefaultPoolHooksContract is a free data retrieval call binding the contract method 0xec888061.
//
// Solidity: function getDefaultPoolHooksContract() pure returns(address)
func (_BalancerV3Factory *BalancerV3FactoryCallerSession) GetDefaultPoolHooksContract() (common.Address, error) {
	return _BalancerV3Factory.Contract.GetDefaultPoolHooksContract(&_BalancerV3Factory.CallOpts)
}

// GetDeploymentAddress is a free data retrieval call binding the contract method 0x44f6fec7.
//
// Solidity: function getDeploymentAddress(bytes constructorArgs, bytes32 salt) view returns(address)
func (_BalancerV3Factory *BalancerV3FactoryCaller) GetDeploymentAddress(opts *bind.CallOpts, constructorArgs []byte, salt [32]byte) (common.Address, error) {
	var out []interface{}
	err := _BalancerV3Factory.contract.Call(opts, &out, "getDeploymentAddress", constructorArgs, salt)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetDeploymentAddress is a free data retrieval call binding the contract method 0x44f6fec7.
//
// Solidity: function getDeploymentAddress(bytes constructorArgs, bytes32 salt) view returns(address)
func (_BalancerV3Factory *BalancerV3FactorySession) GetDeploymentAddress(constructorArgs []byte, salt [32]byte) (common.Address, error) {
	return _BalancerV3Factory.Contract.GetDeploymentAddress(&_BalancerV3Factory.CallOpts, constructorArgs, salt)
}

// GetDeploymentAddress is a free data retrieval call binding the contract method 0x44f6fec7.
//
// Solidity: function getDeploymentAddress(bytes constructorArgs, bytes32 salt) view returns(address)
func (_BalancerV3Factory *BalancerV3FactoryCallerSession) GetDeploymentAddress(constructorArgs []byte, salt [32]byte) (common.Address, error) {
	return _BalancerV3Factory.Contract.GetDeploymentAddress(&_BalancerV3Factory.CallOpts, constructorArgs, salt)
}

// GetNewPoolPauseWindowEndTime is a free data retrieval call binding the contract method 0xdb035ebc.
//
// Solidity: function getNewPoolPauseWindowEndTime() view returns(uint32)
func (_BalancerV3Factory *BalancerV3FactoryCaller) GetNewPoolPauseWindowEndTime(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _BalancerV3Factory.contract.Call(opts, &out, "getNewPoolPauseWindowEndTime")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// GetNewPoolPauseWindowEndTime is a free data retrieval call binding the contract method 0xdb035ebc.
//
// Solidity: function getNewPoolPauseWindowEndTime() view returns(uint32)
func (_BalancerV3Factory *BalancerV3FactorySession) GetNewPoolPauseWindowEndTime() (uint32, error) {
	return _BalancerV3Factory.Contract.GetNewPoolPauseWindowEndTime(&_BalancerV3Factory.CallOpts)
}

// GetNewPoolPauseWindowEndTime is a free data retrieval call binding the contract method 0xdb035ebc.
//
// Solidity: function getNewPoolPauseWindowEndTime() view returns(uint32)
func (_BalancerV3Factory *BalancerV3FactoryCallerSession) GetNewPoolPauseWindowEndTime() (uint32, error) {
	return _BalancerV3Factory.Contract.GetNewPoolPauseWindowEndTime(&_BalancerV3Factory.CallOpts)
}

// GetOriginalPauseWindowEndTime is a free data retrieval call binding the contract method 0xe9d56e19.
//
// Solidity: function getOriginalPauseWindowEndTime() view returns(uint32)
func (_BalancerV3Factory *BalancerV3FactoryCaller) GetOriginalPauseWindowEndTime(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _BalancerV3Factory.contract.Call(opts, &out, "getOriginalPauseWindowEndTime")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// GetOriginalPauseWindowEndTime is a free data retrieval call binding the contract method 0xe9d56e19.
//
// Solidity: function getOriginalPauseWindowEndTime() view returns(uint32)
func (_BalancerV3Factory *BalancerV3FactorySession) GetOriginalPauseWindowEndTime() (uint32, error) {
	return _BalancerV3Factory.Contract.GetOriginalPauseWindowEndTime(&_BalancerV3Factory.CallOpts)
}

// GetOriginalPauseWindowEndTime is a free data retrieval call binding the contract method 0xe9d56e19.
//
// Solidity: function getOriginalPauseWindowEndTime() view returns(uint32)
func (_BalancerV3Factory *BalancerV3FactoryCallerSession) GetOriginalPauseWindowEndTime() (uint32, error) {
	return _BalancerV3Factory.Contract.GetOriginalPauseWindowEndTime(&_BalancerV3Factory.CallOpts)
}

// GetPauseWindowDuration is a free data retrieval call binding the contract method 0x78da80cb.
//
// Solidity: function getPauseWindowDuration() view returns(uint32)
func (_BalancerV3Factory *BalancerV3FactoryCaller) GetPauseWindowDuration(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _BalancerV3Factory.contract.Call(opts, &out, "getPauseWindowDuration")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// GetPauseWindowDuration is a free data retrieval call binding the contract method 0x78da80cb.
//
// Solidity: function getPauseWindowDuration() view returns(uint32)
func (_BalancerV3Factory *BalancerV3FactorySession) GetPauseWindowDuration() (uint32, error) {
	return _BalancerV3Factory.Contract.GetPauseWindowDuration(&_BalancerV3Factory.CallOpts)
}

// GetPauseWindowDuration is a free data retrieval call binding the contract method 0x78da80cb.
//
// Solidity: function getPauseWindowDuration() view returns(uint32)
func (_BalancerV3Factory *BalancerV3FactoryCallerSession) GetPauseWindowDuration() (uint32, error) {
	return _BalancerV3Factory.Contract.GetPauseWindowDuration(&_BalancerV3Factory.CallOpts)
}

// GetPoolCount is a free data retrieval call binding the contract method 0x8eec5d70.
//
// Solidity: function getPoolCount() view returns(uint256)
func (_BalancerV3Factory *BalancerV3FactoryCaller) GetPoolCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV3Factory.contract.Call(opts, &out, "getPoolCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPoolCount is a free data retrieval call binding the contract method 0x8eec5d70.
//
// Solidity: function getPoolCount() view returns(uint256)
func (_BalancerV3Factory *BalancerV3FactorySession) GetPoolCount() (*big.Int, error) {
	return _BalancerV3Factory.Contract.GetPoolCount(&_BalancerV3Factory.CallOpts)
}

// GetPoolCount is a free data retrieval call binding the contract method 0x8eec5d70.
//
// Solidity: function getPoolCount() view returns(uint256)
func (_BalancerV3Factory *BalancerV3FactoryCallerSession) GetPoolCount() (*big.Int, error) {
	return _BalancerV3Factory.Contract.GetPoolCount(&_BalancerV3Factory.CallOpts)
}

// GetPoolVersion is a free data retrieval call binding the contract method 0x3f819b6f.
//
// Solidity: function getPoolVersion() view returns(string)
func (_BalancerV3Factory *BalancerV3FactoryCaller) GetPoolVersion(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _BalancerV3Factory.contract.Call(opts, &out, "getPoolVersion")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// GetPoolVersion is a free data retrieval call binding the contract method 0x3f819b6f.
//
// Solidity: function getPoolVersion() view returns(string)
func (_BalancerV3Factory *BalancerV3FactorySession) GetPoolVersion() (string, error) {
	return _BalancerV3Factory.Contract.GetPoolVersion(&_BalancerV3Factory.CallOpts)
}

// GetPoolVersion is a free data retrieval call binding the contract method 0x3f819b6f.
//
// Solidity: function getPoolVersion() view returns(string)
func (_BalancerV3Factory *BalancerV3FactoryCallerSession) GetPoolVersion() (string, error) {
	return _BalancerV3Factory.Contract.GetPoolVersion(&_BalancerV3Factory.CallOpts)
}

// GetPools is a free data retrieval call binding the contract method 0x673a2a1f.
//
// Solidity: function getPools() view returns(address[])
func (_BalancerV3Factory *BalancerV3FactoryCaller) GetPools(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _BalancerV3Factory.contract.Call(opts, &out, "getPools")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetPools is a free data retrieval call binding the contract method 0x673a2a1f.
//
// Solidity: function getPools() view returns(address[])
func (_BalancerV3Factory *BalancerV3FactorySession) GetPools() ([]common.Address, error) {
	return _BalancerV3Factory.Contract.GetPools(&_BalancerV3Factory.CallOpts)
}

// GetPools is a free data retrieval call binding the contract method 0x673a2a1f.
//
// Solidity: function getPools() view returns(address[])
func (_BalancerV3Factory *BalancerV3FactoryCallerSession) GetPools() ([]common.Address, error) {
	return _BalancerV3Factory.Contract.GetPools(&_BalancerV3Factory.CallOpts)
}

// GetPoolsInRange is a free data retrieval call binding the contract method 0x53a72f7e.
//
// Solidity: function getPoolsInRange(uint256 start, uint256 count) view returns(address[] pools)
func (_BalancerV3Factory *BalancerV3FactoryCaller) GetPoolsInRange(opts *bind.CallOpts, start *big.Int, count *big.Int) ([]common.Address, error) {
	var out []interface{}
	err := _BalancerV3Factory.contract.Call(opts, &out, "getPoolsInRange", start, count)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetPoolsInRange is a free data retrieval call binding the contract method 0x53a72f7e.
//
// Solidity: function getPoolsInRange(uint256 start, uint256 count) view returns(address[] pools)
func (_BalancerV3Factory *BalancerV3FactorySession) GetPoolsInRange(start *big.Int, count *big.Int) ([]common.Address, error) {
	return _BalancerV3Factory.Contract.GetPoolsInRange(&_BalancerV3Factory.CallOpts, start, count)
}

// GetPoolsInRange is a free data retrieval call binding the contract method 0x53a72f7e.
//
// Solidity: function getPoolsInRange(uint256 start, uint256 count) view returns(address[] pools)
func (_BalancerV3Factory *BalancerV3FactoryCallerSession) GetPoolsInRange(start *big.Int, count *big.Int) ([]common.Address, error) {
	return _BalancerV3Factory.Contract.GetPoolsInRange(&_BalancerV3Factory.CallOpts, start, count)
}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV3Factory *BalancerV3FactoryCaller) GetVault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV3Factory.contract.Call(opts, &out, "getVault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV3Factory *BalancerV3FactorySession) GetVault() (common.Address, error) {
	return _BalancerV3Factory.Contract.GetVault(&_BalancerV3Factory.CallOpts)
}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV3Factory *BalancerV3FactoryCallerSession) GetVault() (common.Address, error) {
	return _BalancerV3Factory.Contract.GetVault(&_BalancerV3Factory.CallOpts)
}

// IsDisabled is a free data retrieval call binding the contract method 0x6c57f5a9.
//
// Solidity: function isDisabled() view returns(bool)
func (_BalancerV3Factory *BalancerV3FactoryCaller) IsDisabled(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _BalancerV3Factory.contract.Call(opts, &out, "isDisabled")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsDisabled is a free data retrieval call binding the contract method 0x6c57f5a9.
//
// Solidity: function isDisabled() view returns(bool)
func (_BalancerV3Factory *BalancerV3FactorySession) IsDisabled() (bool, error) {
	return _BalancerV3Factory.Contract.IsDisabled(&_BalancerV3Factory.CallOpts)
}

// IsDisabled is a free data retrieval call binding the contract method 0x6c57f5a9.
//
// Solidity: function isDisabled() view returns(bool)
func (_BalancerV3Factory *BalancerV3FactoryCallerSession) IsDisabled() (bool, error) {
	return _BalancerV3Factory.Contract.IsDisabled(&_BalancerV3Factory.CallOpts)
}

// IsPoolFromFactory is a free data retrieval call binding the contract method 0x6634b753.
//
// Solidity: function isPoolFromFactory(address pool) view returns(bool)
func (_BalancerV3Factory *BalancerV3FactoryCaller) IsPoolFromFactory(opts *bind.CallOpts, pool common.Address) (bool, error) {
	var out []interface{}
	err := _BalancerV3Factory.contract.Call(opts, &out, "isPoolFromFactory", pool)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPoolFromFactory is a free data retrieval call binding the contract method 0x6634b753.
//
// Solidity: function isPoolFromFactory(address pool) view returns(bool)
func (_BalancerV3Factory *BalancerV3FactorySession) IsPoolFromFactory(pool common.Address) (bool, error) {
	return _BalancerV3Factory.Contract.IsPoolFromFactory(&_BalancerV3Factory.CallOpts, pool)
}

// IsPoolFromFactory is a free data retrieval call binding the contract method 0x6634b753.
//
// Solidity: function isPoolFromFactory(address pool) view returns(bool)
func (_BalancerV3Factory *BalancerV3FactoryCallerSession) IsPoolFromFactory(pool common.Address) (bool, error) {
	return _BalancerV3Factory.Contract.IsPoolFromFactory(&_BalancerV3Factory.CallOpts, pool)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_BalancerV3Factory *BalancerV3FactoryCaller) Version(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _BalancerV3Factory.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_BalancerV3Factory *BalancerV3FactorySession) Version() (string, error) {
	return _BalancerV3Factory.Contract.Version(&_BalancerV3Factory.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_BalancerV3Factory *BalancerV3FactoryCallerSession) Version() (string, error) {
	return _BalancerV3Factory.Contract.Version(&_BalancerV3Factory.CallOpts)
}

// Disable is a paid mutator transaction binding the contract method 0x2f2770db.
//
// Solidity: function disable() returns()
func (_BalancerV3Factory *BalancerV3FactoryTransactor) Disable(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV3Factory.contract.Transact(opts, "disable")
}

// Disable is a paid mutator transaction binding the contract method 0x2f2770db.
//
// Solidity: function disable() returns()
func (_BalancerV3Factory *BalancerV3FactorySession) Disable() (*types.Transaction, error) {
	return _BalancerV3Factory.Contract.Disable(&_BalancerV3Factory.TransactOpts)
}

// Disable is a paid mutator transaction binding the contract method 0x2f2770db.
//
// Solidity: function disable() returns()
func (_BalancerV3Factory *BalancerV3FactoryTransactorSession) Disable() (*types.Transaction, error) {
	return _BalancerV3Factory.Contract.Disable(&_BalancerV3Factory.TransactOpts)
}

// BalancerV3FactoryFactoryDisabledIterator is returned from FilterFactoryDisabled and is used to iterate over the raw logs and unpacked data for FactoryDisabled events raised by the BalancerV3Factory contract.
type BalancerV3FactoryFactoryDisabledIterator struct {
	Event *BalancerV3FactoryFactoryDisabled // Event containing the contract specifics and raw log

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
func (it *BalancerV3FactoryFactoryDisabledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3FactoryFactoryDisabled)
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
		it.Event = new(BalancerV3FactoryFactoryDisabled)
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
func (it *BalancerV3FactoryFactoryDisabledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3FactoryFactoryDisabledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3FactoryFactoryDisabled represents a FactoryDisabled event raised by the BalancerV3Factory contract.
type BalancerV3FactoryFactoryDisabled struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterFactoryDisabled is a free log retrieval operation binding the contract event 0x432acbfd662dbb5d8b378384a67159b47ca9d0f1b79f97cf64cf8585fa362d50.
//
// Solidity: event FactoryDisabled()
func (_BalancerV3Factory *BalancerV3FactoryFilterer) FilterFactoryDisabled(opts *bind.FilterOpts) (*BalancerV3FactoryFactoryDisabledIterator, error) {

	logs, sub, err := _BalancerV3Factory.contract.FilterLogs(opts, "FactoryDisabled")
	if err != nil {
		return nil, err
	}
	return &BalancerV3FactoryFactoryDisabledIterator{contract: _BalancerV3Factory.contract, event: "FactoryDisabled", logs: logs, sub: sub}, nil
}

// WatchFactoryDisabled is a free log subscription operation binding the contract event 0x432acbfd662dbb5d8b378384a67159b47ca9d0f1b79f97cf64cf8585fa362d50.
//
// Solidity: event FactoryDisabled()
func (_BalancerV3Factory *BalancerV3FactoryFilterer) WatchFactoryDisabled(opts *bind.WatchOpts, sink chan<- *BalancerV3FactoryFactoryDisabled) (event.Subscription, error) {

	logs, sub, err := _BalancerV3Factory.contract.WatchLogs(opts, "FactoryDisabled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3FactoryFactoryDisabled)
				if err := _BalancerV3Factory.contract.UnpackLog(event, "FactoryDisabled", log); err != nil {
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

// ParseFactoryDisabled is a log parse operation binding the contract event 0x432acbfd662dbb5d8b378384a67159b47ca9d0f1b79f97cf64cf8585fa362d50.
//
// Solidity: event FactoryDisabled()
func (_BalancerV3Factory *BalancerV3FactoryFilterer) ParseFactoryDisabled(log types.Log) (*BalancerV3FactoryFactoryDisabled, error) {
	event := new(BalancerV3FactoryFactoryDisabled)
	if err := _BalancerV3Factory.contract.UnpackLog(event, "FactoryDisabled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3FactoryPoolCreatedIterator is returned from FilterPoolCreated and is used to iterate over the raw logs and unpacked data for PoolCreated events raised by the BalancerV3Factory contract.
type BalancerV3FactoryPoolCreatedIterator struct {
	Event *BalancerV3FactoryPoolCreated // Event containing the contract specifics and raw log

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
func (it *BalancerV3FactoryPoolCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3FactoryPoolCreated)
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
		it.Event = new(BalancerV3FactoryPoolCreated)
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
func (it *BalancerV3FactoryPoolCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3FactoryPoolCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3FactoryPoolCreated represents a PoolCreated event raised by the BalancerV3Factory contract.
type BalancerV3FactoryPoolCreated struct {
	Pool common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterPoolCreated is a free log retrieval operation binding the contract event 0x83a48fbcfc991335314e74d0496aab6a1987e992ddc85dddbcc4d6dd6ef2e9fc.
//
// Solidity: event PoolCreated(address indexed pool)
func (_BalancerV3Factory *BalancerV3FactoryFilterer) FilterPoolCreated(opts *bind.FilterOpts, pool []common.Address) (*BalancerV3FactoryPoolCreatedIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _BalancerV3Factory.contract.FilterLogs(opts, "PoolCreated", poolRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3FactoryPoolCreatedIterator{contract: _BalancerV3Factory.contract, event: "PoolCreated", logs: logs, sub: sub}, nil
}

// WatchPoolCreated is a free log subscription operation binding the contract event 0x83a48fbcfc991335314e74d0496aab6a1987e992ddc85dddbcc4d6dd6ef2e9fc.
//
// Solidity: event PoolCreated(address indexed pool)
func (_BalancerV3Factory *BalancerV3FactoryFilterer) WatchPoolCreated(opts *bind.WatchOpts, sink chan<- *BalancerV3FactoryPoolCreated, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _BalancerV3Factory.contract.WatchLogs(opts, "PoolCreated", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3FactoryPoolCreated)
				if err := _BalancerV3Factory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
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

// ParsePoolCreated is a log parse operation binding the contract event 0x83a48fbcfc991335314e74d0496aab6a1987e992ddc85dddbcc4d6dd6ef2e9fc.
//
// Solidity: event PoolCreated(address indexed pool)
func (_BalancerV3Factory *BalancerV3FactoryFilterer) ParsePoolCreated(log types.Log) (*BalancerV3FactoryPoolCreated, error) {
	event := new(BalancerV3FactoryPoolCreated)
	if err := _BalancerV3Factory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
