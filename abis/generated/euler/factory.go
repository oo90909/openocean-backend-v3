// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package euler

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

// EulerSwapFactoryMetaData contains all meta data concerning the EulerSwapFactory contract.
var EulerSwapFactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"evc\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"evkFactory_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"eulerSwapImpl_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"feeOwner_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"feeRecipientSetter_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"ControllerDisabled\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EVC_InvalidAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"E_DeploymentFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidFee\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidProtocolFee\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidQuery\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidVaultImplementation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotAuthorized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OldOperatorStillInstalled\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OperatorNotInstalled\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"RecipientSetAlready\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SliceOutOfBounds\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Unauthorized\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset1\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"eulerAccount\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"PoolDeployed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset1\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"eulerAccount\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"PoolUninstalled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"protocolFeeRecipient\",\"type\":\"address\"}],\"name\":\"ProtocolFeeRecipientSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"protocolFee\",\"type\":\"uint256\"}],\"name\":\"ProtocolFeeSet\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"EVC\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_PROTOCOL_FEE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MIN_PROTOCOL_FEE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"deploymentTimestamp\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"enableProtocolFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"eulerSwapImpl\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"evkFactory\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"eulerAccount\",\"type\":\"address\"}],\"name\":\"poolByEulerAccount\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pools\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"asset1\",\"type\":\"address\"}],\"name\":\"poolsByPair\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"asset1\",\"type\":\"address\"}],\"name\":\"poolsByPairLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"asset1\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"start\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"end\",\"type\":\"uint256\"}],\"name\":\"poolsByPairSlice\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolsLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"start\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"end\",\"type\":\"uint256\"}],\"name\":\"poolsSlice\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"protocolFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"protocolFeeRecipient\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"recipientSetter\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newFee\",\"type\":\"uint256\"}],\"name\":\"setProtocolFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newRecipient\",\"type\":\"address\"}],\"name\":\"setProtocolFeeRecipient\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"uninstallPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// EulerSwapFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use EulerSwapFactoryMetaData.ABI instead.
var EulerSwapFactoryABI = EulerSwapFactoryMetaData.ABI

// EulerSwapFactory is an auto generated Go binding around an Ethereum contract.
type EulerSwapFactory struct {
	EulerSwapFactoryCaller     // Read-only binding to the contract
	EulerSwapFactoryTransactor // Write-only binding to the contract
	EulerSwapFactoryFilterer   // Log filterer for contract events
}

// EulerSwapFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type EulerSwapFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EulerSwapFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type EulerSwapFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EulerSwapFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type EulerSwapFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EulerSwapFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type EulerSwapFactorySession struct {
	Contract     *EulerSwapFactory // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// EulerSwapFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type EulerSwapFactoryCallerSession struct {
	Contract *EulerSwapFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts           // Call options to use throughout this session
}

// EulerSwapFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type EulerSwapFactoryTransactorSession struct {
	Contract     *EulerSwapFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts           // Transaction auth options to use throughout this session
}

// EulerSwapFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type EulerSwapFactoryRaw struct {
	Contract *EulerSwapFactory // Generic contract binding to access the raw methods on
}

// EulerSwapFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type EulerSwapFactoryCallerRaw struct {
	Contract *EulerSwapFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// EulerSwapFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type EulerSwapFactoryTransactorRaw struct {
	Contract *EulerSwapFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewEulerSwapFactory creates a new instance of EulerSwapFactory, bound to a specific deployed contract.
func NewEulerSwapFactory(address common.Address, backend bind.ContractBackend) (*EulerSwapFactory, error) {
	contract, err := bindEulerSwapFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &EulerSwapFactory{EulerSwapFactoryCaller: EulerSwapFactoryCaller{contract: contract}, EulerSwapFactoryTransactor: EulerSwapFactoryTransactor{contract: contract}, EulerSwapFactoryFilterer: EulerSwapFactoryFilterer{contract: contract}}, nil
}

// NewEulerSwapFactoryCaller creates a new read-only instance of EulerSwapFactory, bound to a specific deployed contract.
func NewEulerSwapFactoryCaller(address common.Address, caller bind.ContractCaller) (*EulerSwapFactoryCaller, error) {
	contract, err := bindEulerSwapFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &EulerSwapFactoryCaller{contract: contract}, nil
}

// NewEulerSwapFactoryTransactor creates a new write-only instance of EulerSwapFactory, bound to a specific deployed contract.
func NewEulerSwapFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*EulerSwapFactoryTransactor, error) {
	contract, err := bindEulerSwapFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &EulerSwapFactoryTransactor{contract: contract}, nil
}

// NewEulerSwapFactoryFilterer creates a new log filterer instance of EulerSwapFactory, bound to a specific deployed contract.
func NewEulerSwapFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*EulerSwapFactoryFilterer, error) {
	contract, err := bindEulerSwapFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &EulerSwapFactoryFilterer{contract: contract}, nil
}

// bindEulerSwapFactory binds a generic wrapper to an already deployed contract.
func bindEulerSwapFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := EulerSwapFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EulerSwapFactory *EulerSwapFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _EulerSwapFactory.Contract.EulerSwapFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EulerSwapFactory *EulerSwapFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EulerSwapFactory.Contract.EulerSwapFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EulerSwapFactory *EulerSwapFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _EulerSwapFactory.Contract.EulerSwapFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EulerSwapFactory *EulerSwapFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _EulerSwapFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EulerSwapFactory *EulerSwapFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EulerSwapFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EulerSwapFactory *EulerSwapFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _EulerSwapFactory.Contract.contract.Transact(opts, method, params...)
}

// EVC is a free data retrieval call binding the contract method 0xa70354a1.
//
// Solidity: function EVC() view returns(address)
func (_EulerSwapFactory *EulerSwapFactoryCaller) EVC(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EulerSwapFactory.contract.Call(opts, &out, "EVC")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// EVC is a free data retrieval call binding the contract method 0xa70354a1.
//
// Solidity: function EVC() view returns(address)
func (_EulerSwapFactory *EulerSwapFactorySession) EVC() (common.Address, error) {
	return _EulerSwapFactory.Contract.EVC(&_EulerSwapFactory.CallOpts)
}

// EVC is a free data retrieval call binding the contract method 0xa70354a1.
//
// Solidity: function EVC() view returns(address)
func (_EulerSwapFactory *EulerSwapFactoryCallerSession) EVC() (common.Address, error) {
	return _EulerSwapFactory.Contract.EVC(&_EulerSwapFactory.CallOpts)
}

// MAXPROTOCOLFEE is a free data retrieval call binding the contract method 0xb8ca3b83.
//
// Solidity: function MAX_PROTOCOL_FEE() view returns(uint256)
func (_EulerSwapFactory *EulerSwapFactoryCaller) MAXPROTOCOLFEE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _EulerSwapFactory.contract.Call(opts, &out, "MAX_PROTOCOL_FEE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXPROTOCOLFEE is a free data retrieval call binding the contract method 0xb8ca3b83.
//
// Solidity: function MAX_PROTOCOL_FEE() view returns(uint256)
func (_EulerSwapFactory *EulerSwapFactorySession) MAXPROTOCOLFEE() (*big.Int, error) {
	return _EulerSwapFactory.Contract.MAXPROTOCOLFEE(&_EulerSwapFactory.CallOpts)
}

// MAXPROTOCOLFEE is a free data retrieval call binding the contract method 0xb8ca3b83.
//
// Solidity: function MAX_PROTOCOL_FEE() view returns(uint256)
func (_EulerSwapFactory *EulerSwapFactoryCallerSession) MAXPROTOCOLFEE() (*big.Int, error) {
	return _EulerSwapFactory.Contract.MAXPROTOCOLFEE(&_EulerSwapFactory.CallOpts)
}

// MINPROTOCOLFEE is a free data retrieval call binding the contract method 0x44f59066.
//
// Solidity: function MIN_PROTOCOL_FEE() view returns(uint256)
func (_EulerSwapFactory *EulerSwapFactoryCaller) MINPROTOCOLFEE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _EulerSwapFactory.contract.Call(opts, &out, "MIN_PROTOCOL_FEE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MINPROTOCOLFEE is a free data retrieval call binding the contract method 0x44f59066.
//
// Solidity: function MIN_PROTOCOL_FEE() view returns(uint256)
func (_EulerSwapFactory *EulerSwapFactorySession) MINPROTOCOLFEE() (*big.Int, error) {
	return _EulerSwapFactory.Contract.MINPROTOCOLFEE(&_EulerSwapFactory.CallOpts)
}

// MINPROTOCOLFEE is a free data retrieval call binding the contract method 0x44f59066.
//
// Solidity: function MIN_PROTOCOL_FEE() view returns(uint256)
func (_EulerSwapFactory *EulerSwapFactoryCallerSession) MINPROTOCOLFEE() (*big.Int, error) {
	return _EulerSwapFactory.Contract.MINPROTOCOLFEE(&_EulerSwapFactory.CallOpts)
}

// DeploymentTimestamp is a free data retrieval call binding the contract method 0xbfc12c05.
//
// Solidity: function deploymentTimestamp() view returns(uint256)
func (_EulerSwapFactory *EulerSwapFactoryCaller) DeploymentTimestamp(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _EulerSwapFactory.contract.Call(opts, &out, "deploymentTimestamp")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DeploymentTimestamp is a free data retrieval call binding the contract method 0xbfc12c05.
//
// Solidity: function deploymentTimestamp() view returns(uint256)
func (_EulerSwapFactory *EulerSwapFactorySession) DeploymentTimestamp() (*big.Int, error) {
	return _EulerSwapFactory.Contract.DeploymentTimestamp(&_EulerSwapFactory.CallOpts)
}

// DeploymentTimestamp is a free data retrieval call binding the contract method 0xbfc12c05.
//
// Solidity: function deploymentTimestamp() view returns(uint256)
func (_EulerSwapFactory *EulerSwapFactoryCallerSession) DeploymentTimestamp() (*big.Int, error) {
	return _EulerSwapFactory.Contract.DeploymentTimestamp(&_EulerSwapFactory.CallOpts)
}

// EulerSwapImpl is a free data retrieval call binding the contract method 0xdbecb208.
//
// Solidity: function eulerSwapImpl() view returns(address)
func (_EulerSwapFactory *EulerSwapFactoryCaller) EulerSwapImpl(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EulerSwapFactory.contract.Call(opts, &out, "eulerSwapImpl")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// EulerSwapImpl is a free data retrieval call binding the contract method 0xdbecb208.
//
// Solidity: function eulerSwapImpl() view returns(address)
func (_EulerSwapFactory *EulerSwapFactorySession) EulerSwapImpl() (common.Address, error) {
	return _EulerSwapFactory.Contract.EulerSwapImpl(&_EulerSwapFactory.CallOpts)
}

// EulerSwapImpl is a free data retrieval call binding the contract method 0xdbecb208.
//
// Solidity: function eulerSwapImpl() view returns(address)
func (_EulerSwapFactory *EulerSwapFactoryCallerSession) EulerSwapImpl() (common.Address, error) {
	return _EulerSwapFactory.Contract.EulerSwapImpl(&_EulerSwapFactory.CallOpts)
}

// EvkFactory is a free data retrieval call binding the contract method 0xa8b83c02.
//
// Solidity: function evkFactory() view returns(address)
func (_EulerSwapFactory *EulerSwapFactoryCaller) EvkFactory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EulerSwapFactory.contract.Call(opts, &out, "evkFactory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// EvkFactory is a free data retrieval call binding the contract method 0xa8b83c02.
//
// Solidity: function evkFactory() view returns(address)
func (_EulerSwapFactory *EulerSwapFactorySession) EvkFactory() (common.Address, error) {
	return _EulerSwapFactory.Contract.EvkFactory(&_EulerSwapFactory.CallOpts)
}

// EvkFactory is a free data retrieval call binding the contract method 0xa8b83c02.
//
// Solidity: function evkFactory() view returns(address)
func (_EulerSwapFactory *EulerSwapFactoryCallerSession) EvkFactory() (common.Address, error) {
	return _EulerSwapFactory.Contract.EvkFactory(&_EulerSwapFactory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_EulerSwapFactory *EulerSwapFactoryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EulerSwapFactory.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_EulerSwapFactory *EulerSwapFactorySession) Owner() (common.Address, error) {
	return _EulerSwapFactory.Contract.Owner(&_EulerSwapFactory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_EulerSwapFactory *EulerSwapFactoryCallerSession) Owner() (common.Address, error) {
	return _EulerSwapFactory.Contract.Owner(&_EulerSwapFactory.CallOpts)
}

// PoolByEulerAccount is a free data retrieval call binding the contract method 0xff51c193.
//
// Solidity: function poolByEulerAccount(address eulerAccount) view returns(address)
func (_EulerSwapFactory *EulerSwapFactoryCaller) PoolByEulerAccount(opts *bind.CallOpts, eulerAccount common.Address) (common.Address, error) {
	var out []interface{}
	err := _EulerSwapFactory.contract.Call(opts, &out, "poolByEulerAccount", eulerAccount)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PoolByEulerAccount is a free data retrieval call binding the contract method 0xff51c193.
//
// Solidity: function poolByEulerAccount(address eulerAccount) view returns(address)
func (_EulerSwapFactory *EulerSwapFactorySession) PoolByEulerAccount(eulerAccount common.Address) (common.Address, error) {
	return _EulerSwapFactory.Contract.PoolByEulerAccount(&_EulerSwapFactory.CallOpts, eulerAccount)
}

// PoolByEulerAccount is a free data retrieval call binding the contract method 0xff51c193.
//
// Solidity: function poolByEulerAccount(address eulerAccount) view returns(address)
func (_EulerSwapFactory *EulerSwapFactoryCallerSession) PoolByEulerAccount(eulerAccount common.Address) (common.Address, error) {
	return _EulerSwapFactory.Contract.PoolByEulerAccount(&_EulerSwapFactory.CallOpts, eulerAccount)
}

// Pools is a free data retrieval call binding the contract method 0xc5c51dca.
//
// Solidity: function pools() view returns(address[])
func (_EulerSwapFactory *EulerSwapFactoryCaller) Pools(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _EulerSwapFactory.contract.Call(opts, &out, "pools")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// Pools is a free data retrieval call binding the contract method 0xc5c51dca.
//
// Solidity: function pools() view returns(address[])
func (_EulerSwapFactory *EulerSwapFactorySession) Pools() ([]common.Address, error) {
	return _EulerSwapFactory.Contract.Pools(&_EulerSwapFactory.CallOpts)
}

// Pools is a free data retrieval call binding the contract method 0xc5c51dca.
//
// Solidity: function pools() view returns(address[])
func (_EulerSwapFactory *EulerSwapFactoryCallerSession) Pools() ([]common.Address, error) {
	return _EulerSwapFactory.Contract.Pools(&_EulerSwapFactory.CallOpts)
}

// PoolsByPair is a free data retrieval call binding the contract method 0x4b4409cb.
//
// Solidity: function poolsByPair(address asset0, address asset1) view returns(address[])
func (_EulerSwapFactory *EulerSwapFactoryCaller) PoolsByPair(opts *bind.CallOpts, asset0 common.Address, asset1 common.Address) ([]common.Address, error) {
	var out []interface{}
	err := _EulerSwapFactory.contract.Call(opts, &out, "poolsByPair", asset0, asset1)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// PoolsByPair is a free data retrieval call binding the contract method 0x4b4409cb.
//
// Solidity: function poolsByPair(address asset0, address asset1) view returns(address[])
func (_EulerSwapFactory *EulerSwapFactorySession) PoolsByPair(asset0 common.Address, asset1 common.Address) ([]common.Address, error) {
	return _EulerSwapFactory.Contract.PoolsByPair(&_EulerSwapFactory.CallOpts, asset0, asset1)
}

// PoolsByPair is a free data retrieval call binding the contract method 0x4b4409cb.
//
// Solidity: function poolsByPair(address asset0, address asset1) view returns(address[])
func (_EulerSwapFactory *EulerSwapFactoryCallerSession) PoolsByPair(asset0 common.Address, asset1 common.Address) ([]common.Address, error) {
	return _EulerSwapFactory.Contract.PoolsByPair(&_EulerSwapFactory.CallOpts, asset0, asset1)
}

// PoolsByPairLength is a free data retrieval call binding the contract method 0xd1279f09.
//
// Solidity: function poolsByPairLength(address asset0, address asset1) view returns(uint256)
func (_EulerSwapFactory *EulerSwapFactoryCaller) PoolsByPairLength(opts *bind.CallOpts, asset0 common.Address, asset1 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _EulerSwapFactory.contract.Call(opts, &out, "poolsByPairLength", asset0, asset1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PoolsByPairLength is a free data retrieval call binding the contract method 0xd1279f09.
//
// Solidity: function poolsByPairLength(address asset0, address asset1) view returns(uint256)
func (_EulerSwapFactory *EulerSwapFactorySession) PoolsByPairLength(asset0 common.Address, asset1 common.Address) (*big.Int, error) {
	return _EulerSwapFactory.Contract.PoolsByPairLength(&_EulerSwapFactory.CallOpts, asset0, asset1)
}

// PoolsByPairLength is a free data retrieval call binding the contract method 0xd1279f09.
//
// Solidity: function poolsByPairLength(address asset0, address asset1) view returns(uint256)
func (_EulerSwapFactory *EulerSwapFactoryCallerSession) PoolsByPairLength(asset0 common.Address, asset1 common.Address) (*big.Int, error) {
	return _EulerSwapFactory.Contract.PoolsByPairLength(&_EulerSwapFactory.CallOpts, asset0, asset1)
}

// PoolsByPairSlice is a free data retrieval call binding the contract method 0xf1675fc6.
//
// Solidity: function poolsByPairSlice(address asset0, address asset1, uint256 start, uint256 end) view returns(address[])
func (_EulerSwapFactory *EulerSwapFactoryCaller) PoolsByPairSlice(opts *bind.CallOpts, asset0 common.Address, asset1 common.Address, start *big.Int, end *big.Int) ([]common.Address, error) {
	var out []interface{}
	err := _EulerSwapFactory.contract.Call(opts, &out, "poolsByPairSlice", asset0, asset1, start, end)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// PoolsByPairSlice is a free data retrieval call binding the contract method 0xf1675fc6.
//
// Solidity: function poolsByPairSlice(address asset0, address asset1, uint256 start, uint256 end) view returns(address[])
func (_EulerSwapFactory *EulerSwapFactorySession) PoolsByPairSlice(asset0 common.Address, asset1 common.Address, start *big.Int, end *big.Int) ([]common.Address, error) {
	return _EulerSwapFactory.Contract.PoolsByPairSlice(&_EulerSwapFactory.CallOpts, asset0, asset1, start, end)
}

// PoolsByPairSlice is a free data retrieval call binding the contract method 0xf1675fc6.
//
// Solidity: function poolsByPairSlice(address asset0, address asset1, uint256 start, uint256 end) view returns(address[])
func (_EulerSwapFactory *EulerSwapFactoryCallerSession) PoolsByPairSlice(asset0 common.Address, asset1 common.Address, start *big.Int, end *big.Int) ([]common.Address, error) {
	return _EulerSwapFactory.Contract.PoolsByPairSlice(&_EulerSwapFactory.CallOpts, asset0, asset1, start, end)
}

// PoolsLength is a free data retrieval call binding the contract method 0x2716ae66.
//
// Solidity: function poolsLength() view returns(uint256)
func (_EulerSwapFactory *EulerSwapFactoryCaller) PoolsLength(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _EulerSwapFactory.contract.Call(opts, &out, "poolsLength")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PoolsLength is a free data retrieval call binding the contract method 0x2716ae66.
//
// Solidity: function poolsLength() view returns(uint256)
func (_EulerSwapFactory *EulerSwapFactorySession) PoolsLength() (*big.Int, error) {
	return _EulerSwapFactory.Contract.PoolsLength(&_EulerSwapFactory.CallOpts)
}

// PoolsLength is a free data retrieval call binding the contract method 0x2716ae66.
//
// Solidity: function poolsLength() view returns(uint256)
func (_EulerSwapFactory *EulerSwapFactoryCallerSession) PoolsLength() (*big.Int, error) {
	return _EulerSwapFactory.Contract.PoolsLength(&_EulerSwapFactory.CallOpts)
}

// PoolsSlice is a free data retrieval call binding the contract method 0x041d1ad0.
//
// Solidity: function poolsSlice(uint256 start, uint256 end) view returns(address[])
func (_EulerSwapFactory *EulerSwapFactoryCaller) PoolsSlice(opts *bind.CallOpts, start *big.Int, end *big.Int) ([]common.Address, error) {
	var out []interface{}
	err := _EulerSwapFactory.contract.Call(opts, &out, "poolsSlice", start, end)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// PoolsSlice is a free data retrieval call binding the contract method 0x041d1ad0.
//
// Solidity: function poolsSlice(uint256 start, uint256 end) view returns(address[])
func (_EulerSwapFactory *EulerSwapFactorySession) PoolsSlice(start *big.Int, end *big.Int) ([]common.Address, error) {
	return _EulerSwapFactory.Contract.PoolsSlice(&_EulerSwapFactory.CallOpts, start, end)
}

// PoolsSlice is a free data retrieval call binding the contract method 0x041d1ad0.
//
// Solidity: function poolsSlice(uint256 start, uint256 end) view returns(address[])
func (_EulerSwapFactory *EulerSwapFactoryCallerSession) PoolsSlice(start *big.Int, end *big.Int) ([]common.Address, error) {
	return _EulerSwapFactory.Contract.PoolsSlice(&_EulerSwapFactory.CallOpts, start, end)
}

// ProtocolFee is a free data retrieval call binding the contract method 0xb0e21e8a.
//
// Solidity: function protocolFee() view returns(uint256)
func (_EulerSwapFactory *EulerSwapFactoryCaller) ProtocolFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _EulerSwapFactory.contract.Call(opts, &out, "protocolFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ProtocolFee is a free data retrieval call binding the contract method 0xb0e21e8a.
//
// Solidity: function protocolFee() view returns(uint256)
func (_EulerSwapFactory *EulerSwapFactorySession) ProtocolFee() (*big.Int, error) {
	return _EulerSwapFactory.Contract.ProtocolFee(&_EulerSwapFactory.CallOpts)
}

// ProtocolFee is a free data retrieval call binding the contract method 0xb0e21e8a.
//
// Solidity: function protocolFee() view returns(uint256)
func (_EulerSwapFactory *EulerSwapFactoryCallerSession) ProtocolFee() (*big.Int, error) {
	return _EulerSwapFactory.Contract.ProtocolFee(&_EulerSwapFactory.CallOpts)
}

// ProtocolFeeRecipient is a free data retrieval call binding the contract method 0x64df049e.
//
// Solidity: function protocolFeeRecipient() view returns(address)
func (_EulerSwapFactory *EulerSwapFactoryCaller) ProtocolFeeRecipient(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EulerSwapFactory.contract.Call(opts, &out, "protocolFeeRecipient")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ProtocolFeeRecipient is a free data retrieval call binding the contract method 0x64df049e.
//
// Solidity: function protocolFeeRecipient() view returns(address)
func (_EulerSwapFactory *EulerSwapFactorySession) ProtocolFeeRecipient() (common.Address, error) {
	return _EulerSwapFactory.Contract.ProtocolFeeRecipient(&_EulerSwapFactory.CallOpts)
}

// ProtocolFeeRecipient is a free data retrieval call binding the contract method 0x64df049e.
//
// Solidity: function protocolFeeRecipient() view returns(address)
func (_EulerSwapFactory *EulerSwapFactoryCallerSession) ProtocolFeeRecipient() (common.Address, error) {
	return _EulerSwapFactory.Contract.ProtocolFeeRecipient(&_EulerSwapFactory.CallOpts)
}

// RecipientSetter is a free data retrieval call binding the contract method 0x67e4f8f2.
//
// Solidity: function recipientSetter() view returns(address)
func (_EulerSwapFactory *EulerSwapFactoryCaller) RecipientSetter(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EulerSwapFactory.contract.Call(opts, &out, "recipientSetter")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// RecipientSetter is a free data retrieval call binding the contract method 0x67e4f8f2.
//
// Solidity: function recipientSetter() view returns(address)
func (_EulerSwapFactory *EulerSwapFactorySession) RecipientSetter() (common.Address, error) {
	return _EulerSwapFactory.Contract.RecipientSetter(&_EulerSwapFactory.CallOpts)
}

// RecipientSetter is a free data retrieval call binding the contract method 0x67e4f8f2.
//
// Solidity: function recipientSetter() view returns(address)
func (_EulerSwapFactory *EulerSwapFactoryCallerSession) RecipientSetter() (common.Address, error) {
	return _EulerSwapFactory.Contract.RecipientSetter(&_EulerSwapFactory.CallOpts)
}

// EnableProtocolFee is a paid mutator transaction binding the contract method 0xbc9abfa0.
//
// Solidity: function enableProtocolFee() returns()
func (_EulerSwapFactory *EulerSwapFactoryTransactor) EnableProtocolFee(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EulerSwapFactory.contract.Transact(opts, "enableProtocolFee")
}

// EnableProtocolFee is a paid mutator transaction binding the contract method 0xbc9abfa0.
//
// Solidity: function enableProtocolFee() returns()
func (_EulerSwapFactory *EulerSwapFactorySession) EnableProtocolFee() (*types.Transaction, error) {
	return _EulerSwapFactory.Contract.EnableProtocolFee(&_EulerSwapFactory.TransactOpts)
}

// EnableProtocolFee is a paid mutator transaction binding the contract method 0xbc9abfa0.
//
// Solidity: function enableProtocolFee() returns()
func (_EulerSwapFactory *EulerSwapFactoryTransactorSession) EnableProtocolFee() (*types.Transaction, error) {
	return _EulerSwapFactory.Contract.EnableProtocolFee(&_EulerSwapFactory.TransactOpts)
}

// SetProtocolFee is a paid mutator transaction binding the contract method 0x787dce3d.
//
// Solidity: function setProtocolFee(uint256 newFee) returns()
func (_EulerSwapFactory *EulerSwapFactoryTransactor) SetProtocolFee(opts *bind.TransactOpts, newFee *big.Int) (*types.Transaction, error) {
	return _EulerSwapFactory.contract.Transact(opts, "setProtocolFee", newFee)
}

// SetProtocolFee is a paid mutator transaction binding the contract method 0x787dce3d.
//
// Solidity: function setProtocolFee(uint256 newFee) returns()
func (_EulerSwapFactory *EulerSwapFactorySession) SetProtocolFee(newFee *big.Int) (*types.Transaction, error) {
	return _EulerSwapFactory.Contract.SetProtocolFee(&_EulerSwapFactory.TransactOpts, newFee)
}

// SetProtocolFee is a paid mutator transaction binding the contract method 0x787dce3d.
//
// Solidity: function setProtocolFee(uint256 newFee) returns()
func (_EulerSwapFactory *EulerSwapFactoryTransactorSession) SetProtocolFee(newFee *big.Int) (*types.Transaction, error) {
	return _EulerSwapFactory.Contract.SetProtocolFee(&_EulerSwapFactory.TransactOpts, newFee)
}

// SetProtocolFeeRecipient is a paid mutator transaction binding the contract method 0xe521cb92.
//
// Solidity: function setProtocolFeeRecipient(address newRecipient) returns()
func (_EulerSwapFactory *EulerSwapFactoryTransactor) SetProtocolFeeRecipient(opts *bind.TransactOpts, newRecipient common.Address) (*types.Transaction, error) {
	return _EulerSwapFactory.contract.Transact(opts, "setProtocolFeeRecipient", newRecipient)
}

// SetProtocolFeeRecipient is a paid mutator transaction binding the contract method 0xe521cb92.
//
// Solidity: function setProtocolFeeRecipient(address newRecipient) returns()
func (_EulerSwapFactory *EulerSwapFactorySession) SetProtocolFeeRecipient(newRecipient common.Address) (*types.Transaction, error) {
	return _EulerSwapFactory.Contract.SetProtocolFeeRecipient(&_EulerSwapFactory.TransactOpts, newRecipient)
}

// SetProtocolFeeRecipient is a paid mutator transaction binding the contract method 0xe521cb92.
//
// Solidity: function setProtocolFeeRecipient(address newRecipient) returns()
func (_EulerSwapFactory *EulerSwapFactoryTransactorSession) SetProtocolFeeRecipient(newRecipient common.Address) (*types.Transaction, error) {
	return _EulerSwapFactory.Contract.SetProtocolFeeRecipient(&_EulerSwapFactory.TransactOpts, newRecipient)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_EulerSwapFactory *EulerSwapFactoryTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _EulerSwapFactory.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_EulerSwapFactory *EulerSwapFactorySession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _EulerSwapFactory.Contract.TransferOwnership(&_EulerSwapFactory.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_EulerSwapFactory *EulerSwapFactoryTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _EulerSwapFactory.Contract.TransferOwnership(&_EulerSwapFactory.TransactOpts, newOwner)
}

// UninstallPool is a paid mutator transaction binding the contract method 0xf75b102d.
//
// Solidity: function uninstallPool() returns()
func (_EulerSwapFactory *EulerSwapFactoryTransactor) UninstallPool(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EulerSwapFactory.contract.Transact(opts, "uninstallPool")
}

// UninstallPool is a paid mutator transaction binding the contract method 0xf75b102d.
//
// Solidity: function uninstallPool() returns()
func (_EulerSwapFactory *EulerSwapFactorySession) UninstallPool() (*types.Transaction, error) {
	return _EulerSwapFactory.Contract.UninstallPool(&_EulerSwapFactory.TransactOpts)
}

// UninstallPool is a paid mutator transaction binding the contract method 0xf75b102d.
//
// Solidity: function uninstallPool() returns()
func (_EulerSwapFactory *EulerSwapFactoryTransactorSession) UninstallPool() (*types.Transaction, error) {
	return _EulerSwapFactory.Contract.UninstallPool(&_EulerSwapFactory.TransactOpts)
}

// EulerSwapFactoryOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the EulerSwapFactory contract.
type EulerSwapFactoryOwnershipTransferredIterator struct {
	Event *EulerSwapFactoryOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *EulerSwapFactoryOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EulerSwapFactoryOwnershipTransferred)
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
		it.Event = new(EulerSwapFactoryOwnershipTransferred)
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
func (it *EulerSwapFactoryOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EulerSwapFactoryOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EulerSwapFactoryOwnershipTransferred represents a OwnershipTransferred event raised by the EulerSwapFactory contract.
type EulerSwapFactoryOwnershipTransferred struct {
	User     common.Address
	NewOwner common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed user, address indexed newOwner)
func (_EulerSwapFactory *EulerSwapFactoryFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, user []common.Address, newOwner []common.Address) (*EulerSwapFactoryOwnershipTransferredIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _EulerSwapFactory.contract.FilterLogs(opts, "OwnershipTransferred", userRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &EulerSwapFactoryOwnershipTransferredIterator{contract: _EulerSwapFactory.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed user, address indexed newOwner)
func (_EulerSwapFactory *EulerSwapFactoryFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *EulerSwapFactoryOwnershipTransferred, user []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _EulerSwapFactory.contract.WatchLogs(opts, "OwnershipTransferred", userRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EulerSwapFactoryOwnershipTransferred)
				if err := _EulerSwapFactory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
// Solidity: event OwnershipTransferred(address indexed user, address indexed newOwner)
func (_EulerSwapFactory *EulerSwapFactoryFilterer) ParseOwnershipTransferred(log types.Log) (*EulerSwapFactoryOwnershipTransferred, error) {
	event := new(EulerSwapFactoryOwnershipTransferred)
	if err := _EulerSwapFactory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EulerSwapFactoryPoolDeployedIterator is returned from FilterPoolDeployed and is used to iterate over the raw logs and unpacked data for PoolDeployed events raised by the EulerSwapFactory contract.
type EulerSwapFactoryPoolDeployedIterator struct {
	Event *EulerSwapFactoryPoolDeployed // Event containing the contract specifics and raw log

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
func (it *EulerSwapFactoryPoolDeployedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EulerSwapFactoryPoolDeployed)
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
		it.Event = new(EulerSwapFactoryPoolDeployed)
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
func (it *EulerSwapFactoryPoolDeployedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EulerSwapFactoryPoolDeployedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EulerSwapFactoryPoolDeployed represents a PoolDeployed event raised by the EulerSwapFactory contract.
type EulerSwapFactoryPoolDeployed struct {
	Asset0       common.Address
	Asset1       common.Address
	EulerAccount common.Address
	Pool         common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterPoolDeployed is a free log retrieval operation binding the contract event 0x5f7560a5797edc6f72421362defa094d690eb9f7ced3cc5a5c13383502e4fcc5.
//
// Solidity: event PoolDeployed(address indexed asset0, address indexed asset1, address indexed eulerAccount, address pool)
func (_EulerSwapFactory *EulerSwapFactoryFilterer) FilterPoolDeployed(opts *bind.FilterOpts, asset0 []common.Address, asset1 []common.Address, eulerAccount []common.Address) (*EulerSwapFactoryPoolDeployedIterator, error) {

	var asset0Rule []interface{}
	for _, asset0Item := range asset0 {
		asset0Rule = append(asset0Rule, asset0Item)
	}
	var asset1Rule []interface{}
	for _, asset1Item := range asset1 {
		asset1Rule = append(asset1Rule, asset1Item)
	}
	var eulerAccountRule []interface{}
	for _, eulerAccountItem := range eulerAccount {
		eulerAccountRule = append(eulerAccountRule, eulerAccountItem)
	}

	logs, sub, err := _EulerSwapFactory.contract.FilterLogs(opts, "PoolDeployed", asset0Rule, asset1Rule, eulerAccountRule)
	if err != nil {
		return nil, err
	}
	return &EulerSwapFactoryPoolDeployedIterator{contract: _EulerSwapFactory.contract, event: "PoolDeployed", logs: logs, sub: sub}, nil
}

// WatchPoolDeployed is a free log subscription operation binding the contract event 0x5f7560a5797edc6f72421362defa094d690eb9f7ced3cc5a5c13383502e4fcc5.
//
// Solidity: event PoolDeployed(address indexed asset0, address indexed asset1, address indexed eulerAccount, address pool)
func (_EulerSwapFactory *EulerSwapFactoryFilterer) WatchPoolDeployed(opts *bind.WatchOpts, sink chan<- *EulerSwapFactoryPoolDeployed, asset0 []common.Address, asset1 []common.Address, eulerAccount []common.Address) (event.Subscription, error) {

	var asset0Rule []interface{}
	for _, asset0Item := range asset0 {
		asset0Rule = append(asset0Rule, asset0Item)
	}
	var asset1Rule []interface{}
	for _, asset1Item := range asset1 {
		asset1Rule = append(asset1Rule, asset1Item)
	}
	var eulerAccountRule []interface{}
	for _, eulerAccountItem := range eulerAccount {
		eulerAccountRule = append(eulerAccountRule, eulerAccountItem)
	}

	logs, sub, err := _EulerSwapFactory.contract.WatchLogs(opts, "PoolDeployed", asset0Rule, asset1Rule, eulerAccountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EulerSwapFactoryPoolDeployed)
				if err := _EulerSwapFactory.contract.UnpackLog(event, "PoolDeployed", log); err != nil {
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

// ParsePoolDeployed is a log parse operation binding the contract event 0x5f7560a5797edc6f72421362defa094d690eb9f7ced3cc5a5c13383502e4fcc5.
//
// Solidity: event PoolDeployed(address indexed asset0, address indexed asset1, address indexed eulerAccount, address pool)
func (_EulerSwapFactory *EulerSwapFactoryFilterer) ParsePoolDeployed(log types.Log) (*EulerSwapFactoryPoolDeployed, error) {
	event := new(EulerSwapFactoryPoolDeployed)
	if err := _EulerSwapFactory.contract.UnpackLog(event, "PoolDeployed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EulerSwapFactoryPoolUninstalledIterator is returned from FilterPoolUninstalled and is used to iterate over the raw logs and unpacked data for PoolUninstalled events raised by the EulerSwapFactory contract.
type EulerSwapFactoryPoolUninstalledIterator struct {
	Event *EulerSwapFactoryPoolUninstalled // Event containing the contract specifics and raw log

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
func (it *EulerSwapFactoryPoolUninstalledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EulerSwapFactoryPoolUninstalled)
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
		it.Event = new(EulerSwapFactoryPoolUninstalled)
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
func (it *EulerSwapFactoryPoolUninstalledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EulerSwapFactoryPoolUninstalledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EulerSwapFactoryPoolUninstalled represents a PoolUninstalled event raised by the EulerSwapFactory contract.
type EulerSwapFactoryPoolUninstalled struct {
	Asset0       common.Address
	Asset1       common.Address
	EulerAccount common.Address
	Pool         common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterPoolUninstalled is a free log retrieval operation binding the contract event 0x2ffc311844ee95e765c323de68c702b660e7c87b11291797aacf64b5a492b80e.
//
// Solidity: event PoolUninstalled(address indexed asset0, address indexed asset1, address indexed eulerAccount, address pool)
func (_EulerSwapFactory *EulerSwapFactoryFilterer) FilterPoolUninstalled(opts *bind.FilterOpts, asset0 []common.Address, asset1 []common.Address, eulerAccount []common.Address) (*EulerSwapFactoryPoolUninstalledIterator, error) {

	var asset0Rule []interface{}
	for _, asset0Item := range asset0 {
		asset0Rule = append(asset0Rule, asset0Item)
	}
	var asset1Rule []interface{}
	for _, asset1Item := range asset1 {
		asset1Rule = append(asset1Rule, asset1Item)
	}
	var eulerAccountRule []interface{}
	for _, eulerAccountItem := range eulerAccount {
		eulerAccountRule = append(eulerAccountRule, eulerAccountItem)
	}

	logs, sub, err := _EulerSwapFactory.contract.FilterLogs(opts, "PoolUninstalled", asset0Rule, asset1Rule, eulerAccountRule)
	if err != nil {
		return nil, err
	}
	return &EulerSwapFactoryPoolUninstalledIterator{contract: _EulerSwapFactory.contract, event: "PoolUninstalled", logs: logs, sub: sub}, nil
}

// WatchPoolUninstalled is a free log subscription operation binding the contract event 0x2ffc311844ee95e765c323de68c702b660e7c87b11291797aacf64b5a492b80e.
//
// Solidity: event PoolUninstalled(address indexed asset0, address indexed asset1, address indexed eulerAccount, address pool)
func (_EulerSwapFactory *EulerSwapFactoryFilterer) WatchPoolUninstalled(opts *bind.WatchOpts, sink chan<- *EulerSwapFactoryPoolUninstalled, asset0 []common.Address, asset1 []common.Address, eulerAccount []common.Address) (event.Subscription, error) {

	var asset0Rule []interface{}
	for _, asset0Item := range asset0 {
		asset0Rule = append(asset0Rule, asset0Item)
	}
	var asset1Rule []interface{}
	for _, asset1Item := range asset1 {
		asset1Rule = append(asset1Rule, asset1Item)
	}
	var eulerAccountRule []interface{}
	for _, eulerAccountItem := range eulerAccount {
		eulerAccountRule = append(eulerAccountRule, eulerAccountItem)
	}

	logs, sub, err := _EulerSwapFactory.contract.WatchLogs(opts, "PoolUninstalled", asset0Rule, asset1Rule, eulerAccountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EulerSwapFactoryPoolUninstalled)
				if err := _EulerSwapFactory.contract.UnpackLog(event, "PoolUninstalled", log); err != nil {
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

// ParsePoolUninstalled is a log parse operation binding the contract event 0x2ffc311844ee95e765c323de68c702b660e7c87b11291797aacf64b5a492b80e.
//
// Solidity: event PoolUninstalled(address indexed asset0, address indexed asset1, address indexed eulerAccount, address pool)
func (_EulerSwapFactory *EulerSwapFactoryFilterer) ParsePoolUninstalled(log types.Log) (*EulerSwapFactoryPoolUninstalled, error) {
	event := new(EulerSwapFactoryPoolUninstalled)
	if err := _EulerSwapFactory.contract.UnpackLog(event, "PoolUninstalled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EulerSwapFactoryProtocolFeeRecipientSetIterator is returned from FilterProtocolFeeRecipientSet and is used to iterate over the raw logs and unpacked data for ProtocolFeeRecipientSet events raised by the EulerSwapFactory contract.
type EulerSwapFactoryProtocolFeeRecipientSetIterator struct {
	Event *EulerSwapFactoryProtocolFeeRecipientSet // Event containing the contract specifics and raw log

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
func (it *EulerSwapFactoryProtocolFeeRecipientSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EulerSwapFactoryProtocolFeeRecipientSet)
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
		it.Event = new(EulerSwapFactoryProtocolFeeRecipientSet)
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
func (it *EulerSwapFactoryProtocolFeeRecipientSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EulerSwapFactoryProtocolFeeRecipientSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EulerSwapFactoryProtocolFeeRecipientSet represents a ProtocolFeeRecipientSet event raised by the EulerSwapFactory contract.
type EulerSwapFactoryProtocolFeeRecipientSet struct {
	ProtocolFeeRecipient common.Address
	Raw                  types.Log // Blockchain specific contextual infos
}

// FilterProtocolFeeRecipientSet is a free log retrieval operation binding the contract event 0x5034c7ac62cd0031ddf2f1dcde2858132dd886d61032c9b2d4a99f0490e80ee4.
//
// Solidity: event ProtocolFeeRecipientSet(address protocolFeeRecipient)
func (_EulerSwapFactory *EulerSwapFactoryFilterer) FilterProtocolFeeRecipientSet(opts *bind.FilterOpts) (*EulerSwapFactoryProtocolFeeRecipientSetIterator, error) {

	logs, sub, err := _EulerSwapFactory.contract.FilterLogs(opts, "ProtocolFeeRecipientSet")
	if err != nil {
		return nil, err
	}
	return &EulerSwapFactoryProtocolFeeRecipientSetIterator{contract: _EulerSwapFactory.contract, event: "ProtocolFeeRecipientSet", logs: logs, sub: sub}, nil
}

// WatchProtocolFeeRecipientSet is a free log subscription operation binding the contract event 0x5034c7ac62cd0031ddf2f1dcde2858132dd886d61032c9b2d4a99f0490e80ee4.
//
// Solidity: event ProtocolFeeRecipientSet(address protocolFeeRecipient)
func (_EulerSwapFactory *EulerSwapFactoryFilterer) WatchProtocolFeeRecipientSet(opts *bind.WatchOpts, sink chan<- *EulerSwapFactoryProtocolFeeRecipientSet) (event.Subscription, error) {

	logs, sub, err := _EulerSwapFactory.contract.WatchLogs(opts, "ProtocolFeeRecipientSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EulerSwapFactoryProtocolFeeRecipientSet)
				if err := _EulerSwapFactory.contract.UnpackLog(event, "ProtocolFeeRecipientSet", log); err != nil {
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

// ParseProtocolFeeRecipientSet is a log parse operation binding the contract event 0x5034c7ac62cd0031ddf2f1dcde2858132dd886d61032c9b2d4a99f0490e80ee4.
//
// Solidity: event ProtocolFeeRecipientSet(address protocolFeeRecipient)
func (_EulerSwapFactory *EulerSwapFactoryFilterer) ParseProtocolFeeRecipientSet(log types.Log) (*EulerSwapFactoryProtocolFeeRecipientSet, error) {
	event := new(EulerSwapFactoryProtocolFeeRecipientSet)
	if err := _EulerSwapFactory.contract.UnpackLog(event, "ProtocolFeeRecipientSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EulerSwapFactoryProtocolFeeSetIterator is returned from FilterProtocolFeeSet and is used to iterate over the raw logs and unpacked data for ProtocolFeeSet events raised by the EulerSwapFactory contract.
type EulerSwapFactoryProtocolFeeSetIterator struct {
	Event *EulerSwapFactoryProtocolFeeSet // Event containing the contract specifics and raw log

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
func (it *EulerSwapFactoryProtocolFeeSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EulerSwapFactoryProtocolFeeSet)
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
		it.Event = new(EulerSwapFactoryProtocolFeeSet)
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
func (it *EulerSwapFactoryProtocolFeeSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EulerSwapFactoryProtocolFeeSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EulerSwapFactoryProtocolFeeSet represents a ProtocolFeeSet event raised by the EulerSwapFactory contract.
type EulerSwapFactoryProtocolFeeSet struct {
	ProtocolFee *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterProtocolFeeSet is a free log retrieval operation binding the contract event 0xdb5aafdb29539329e37d4e3ee869bc4031941fd55a5dfc92824fbe34b204e30d.
//
// Solidity: event ProtocolFeeSet(uint256 protocolFee)
func (_EulerSwapFactory *EulerSwapFactoryFilterer) FilterProtocolFeeSet(opts *bind.FilterOpts) (*EulerSwapFactoryProtocolFeeSetIterator, error) {

	logs, sub, err := _EulerSwapFactory.contract.FilterLogs(opts, "ProtocolFeeSet")
	if err != nil {
		return nil, err
	}
	return &EulerSwapFactoryProtocolFeeSetIterator{contract: _EulerSwapFactory.contract, event: "ProtocolFeeSet", logs: logs, sub: sub}, nil
}

// WatchProtocolFeeSet is a free log subscription operation binding the contract event 0xdb5aafdb29539329e37d4e3ee869bc4031941fd55a5dfc92824fbe34b204e30d.
//
// Solidity: event ProtocolFeeSet(uint256 protocolFee)
func (_EulerSwapFactory *EulerSwapFactoryFilterer) WatchProtocolFeeSet(opts *bind.WatchOpts, sink chan<- *EulerSwapFactoryProtocolFeeSet) (event.Subscription, error) {

	logs, sub, err := _EulerSwapFactory.contract.WatchLogs(opts, "ProtocolFeeSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EulerSwapFactoryProtocolFeeSet)
				if err := _EulerSwapFactory.contract.UnpackLog(event, "ProtocolFeeSet", log); err != nil {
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

// ParseProtocolFeeSet is a log parse operation binding the contract event 0xdb5aafdb29539329e37d4e3ee869bc4031941fd55a5dfc92824fbe34b204e30d.
//
// Solidity: event ProtocolFeeSet(uint256 protocolFee)
func (_EulerSwapFactory *EulerSwapFactoryFilterer) ParseProtocolFeeSet(log types.Log) (*EulerSwapFactoryProtocolFeeSet, error) {
	event := new(EulerSwapFactoryProtocolFeeSet)
	if err := _EulerSwapFactory.contract.UnpackLog(event, "ProtocolFeeSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
