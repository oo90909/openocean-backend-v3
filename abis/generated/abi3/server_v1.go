// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package abi3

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

// Abi3ServerV1MetaData contains all meta data concerning the Abi3ServerV1 contract.
var Abi3ServerV1MetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_accessControlRegistry\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"_adminRoleDescription\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_manager\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"dataFeedId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"dapiName\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"SetDapiName\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"beaconSetId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"int224\",\"name\":\"value\",\"type\":\"int224\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"timestamp\",\"type\":\"uint32\"}],\"name\":\"UpdatedBeaconSetWithBeacons\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"beaconId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"int224\",\"name\":\"value\",\"type\":\"int224\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"timestamp\",\"type\":\"uint32\"}],\"name\":\"UpdatedBeaconWithSignedData\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"beaconSetId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"proxy\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"updateId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"int224\",\"name\":\"value\",\"type\":\"int224\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"timestamp\",\"type\":\"uint32\"}],\"name\":\"UpdatedOevProxyBeaconSetWithSignedData\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"beaconId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"proxy\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"updateId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"int224\",\"name\":\"value\",\"type\":\"int224\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"timestamp\",\"type\":\"uint32\"}],\"name\":\"UpdatedOevProxyBeaconWithSignedData\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oevProxy\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oevBeneficiary\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Withdrew\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DAPI_NAME_SETTER_ROLE_DESCRIPTION\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"accessControlRegistry\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"adminRole\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"adminRoleDescription\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"containsBytecode\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"dapiNameHashToDataFeedId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"dapiNameSetterRole\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"dapiName\",\"type\":\"bytes32\"}],\"name\":\"dapiNameToDataFeedId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"dataFeedId\",\"type\":\"bytes32\"}],\"name\":\"dataFeeds\",\"outputs\":[{\"internalType\":\"int224\",\"name\":\"value\",\"type\":\"int224\"},{\"internalType\":\"uint32\",\"name\":\"timestamp\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"getBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getBlockBasefee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getBlockNumber\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getBlockTimestamp\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getChainId\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"manager\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes[]\",\"name\":\"data\",\"type\":\"bytes[]\"}],\"name\":\"multicall\",\"outputs\":[{\"internalType\":\"bytes[]\",\"name\":\"returndata\",\"type\":\"bytes[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"oevProxyToBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"proxy\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"dataFeedId\",\"type\":\"bytes32\"}],\"name\":\"oevProxyToIdToDataFeed\",\"outputs\":[{\"internalType\":\"int224\",\"name\":\"value\",\"type\":\"int224\"},{\"internalType\":\"uint32\",\"name\":\"timestamp\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"dapiNameHash\",\"type\":\"bytes32\"}],\"name\":\"readDataFeedWithDapiNameHash\",\"outputs\":[{\"internalType\":\"int224\",\"name\":\"value\",\"type\":\"int224\"},{\"internalType\":\"uint32\",\"name\":\"timestamp\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"dapiNameHash\",\"type\":\"bytes32\"}],\"name\":\"readDataFeedWithDapiNameHashAsOevProxy\",\"outputs\":[{\"internalType\":\"int224\",\"name\":\"value\",\"type\":\"int224\"},{\"internalType\":\"uint32\",\"name\":\"timestamp\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"dataFeedId\",\"type\":\"bytes32\"}],\"name\":\"readDataFeedWithId\",\"outputs\":[{\"internalType\":\"int224\",\"name\":\"value\",\"type\":\"int224\"},{\"internalType\":\"uint32\",\"name\":\"timestamp\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"dataFeedId\",\"type\":\"bytes32\"}],\"name\":\"readDataFeedWithIdAsOevProxy\",\"outputs\":[{\"internalType\":\"int224\",\"name\":\"value\",\"type\":\"int224\"},{\"internalType\":\"uint32\",\"name\":\"timestamp\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"dapiName\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"dataFeedId\",\"type\":\"bytes32\"}],\"name\":\"setDapiName\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes[]\",\"name\":\"data\",\"type\":\"bytes[]\"}],\"name\":\"tryMulticall\",\"outputs\":[{\"internalType\":\"bool[]\",\"name\":\"successes\",\"type\":\"bool[]\"},{\"internalType\":\"bytes[]\",\"name\":\"returndata\",\"type\":\"bytes[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"beaconIds\",\"type\":\"bytes32[]\"}],\"name\":\"updateBeaconSetWithBeacons\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"beaconSetId\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"airnode\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"templateId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"}],\"name\":\"updateBeaconWithSignedData\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"beaconId\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"oevProxy\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"dataFeedId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"updateId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"},{\"internalType\":\"bytes[]\",\"name\":\"packedOevUpdateSignatures\",\"type\":\"bytes[]\"}],\"name\":\"updateOevProxyDataFeedWithSignedData\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"oevProxy\",\"type\":\"address\"}],\"name\":\"withdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// Abi3ServerV1ABI is the input ABI used to generate the binding from.
// Deprecated: Use Abi3ServerV1MetaData.ABI instead.
var Abi3ServerV1ABI = Abi3ServerV1MetaData.ABI

// Abi3ServerV1 is an auto generated Go binding around an Ethereum contract.
type Abi3ServerV1 struct {
	Abi3ServerV1Caller     // Read-only binding to the contract
	Abi3ServerV1Transactor // Write-only binding to the contract
	Abi3ServerV1Filterer   // Log filterer for contract events
}

// Abi3ServerV1Caller is an auto generated read-only Go binding around an Ethereum contract.
type Abi3ServerV1Caller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// Abi3ServerV1Transactor is an auto generated write-only Go binding around an Ethereum contract.
type Abi3ServerV1Transactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// Abi3ServerV1Filterer is an auto generated log filtering Go binding around an Ethereum contract events.
type Abi3ServerV1Filterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// Abi3ServerV1Session is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type Abi3ServerV1Session struct {
	Contract     *Abi3ServerV1     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// Abi3ServerV1CallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type Abi3ServerV1CallerSession struct {
	Contract *Abi3ServerV1Caller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// Abi3ServerV1TransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type Abi3ServerV1TransactorSession struct {
	Contract     *Abi3ServerV1Transactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// Abi3ServerV1Raw is an auto generated low-level Go binding around an Ethereum contract.
type Abi3ServerV1Raw struct {
	Contract *Abi3ServerV1 // Generic contract binding to access the raw methods on
}

// Abi3ServerV1CallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type Abi3ServerV1CallerRaw struct {
	Contract *Abi3ServerV1Caller // Generic read-only contract binding to access the raw methods on
}

// Abi3ServerV1TransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type Abi3ServerV1TransactorRaw struct {
	Contract *Abi3ServerV1Transactor // Generic write-only contract binding to access the raw methods on
}

// NewAbi3ServerV1 creates a new instance of Abi3ServerV1, bound to a specific deployed contract.
func NewAbi3ServerV1(address common.Address, backend bind.ContractBackend) (*Abi3ServerV1, error) {
	contract, err := bindAbi3ServerV1(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Abi3ServerV1{Abi3ServerV1Caller: Abi3ServerV1Caller{contract: contract}, Abi3ServerV1Transactor: Abi3ServerV1Transactor{contract: contract}, Abi3ServerV1Filterer: Abi3ServerV1Filterer{contract: contract}}, nil
}

// NewAbi3ServerV1Caller creates a new read-only instance of Abi3ServerV1, bound to a specific deployed contract.
func NewAbi3ServerV1Caller(address common.Address, caller bind.ContractCaller) (*Abi3ServerV1Caller, error) {
	contract, err := bindAbi3ServerV1(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &Abi3ServerV1Caller{contract: contract}, nil
}

// NewAbi3ServerV1Transactor creates a new write-only instance of Abi3ServerV1, bound to a specific deployed contract.
func NewAbi3ServerV1Transactor(address common.Address, transactor bind.ContractTransactor) (*Abi3ServerV1Transactor, error) {
	contract, err := bindAbi3ServerV1(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &Abi3ServerV1Transactor{contract: contract}, nil
}

// NewAbi3ServerV1Filterer creates a new log filterer instance of Abi3ServerV1, bound to a specific deployed contract.
func NewAbi3ServerV1Filterer(address common.Address, filterer bind.ContractFilterer) (*Abi3ServerV1Filterer, error) {
	contract, err := bindAbi3ServerV1(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &Abi3ServerV1Filterer{contract: contract}, nil
}

// bindAbi3ServerV1 binds a generic wrapper to an already deployed contract.
func bindAbi3ServerV1(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := Abi3ServerV1MetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Abi3ServerV1 *Abi3ServerV1Raw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Abi3ServerV1.Contract.Abi3ServerV1Caller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Abi3ServerV1 *Abi3ServerV1Raw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Abi3ServerV1.Contract.Abi3ServerV1Transactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Abi3ServerV1 *Abi3ServerV1Raw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Abi3ServerV1.Contract.Abi3ServerV1Transactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Abi3ServerV1 *Abi3ServerV1CallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Abi3ServerV1.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Abi3ServerV1 *Abi3ServerV1TransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Abi3ServerV1.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Abi3ServerV1 *Abi3ServerV1TransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Abi3ServerV1.Contract.contract.Transact(opts, method, params...)
}

// DAPINAMESETTERROLEDESCRIPTION is a free data retrieval call binding the contract method 0xfce90be8.
//
// Solidity: function DAPI_NAME_SETTER_ROLE_DESCRIPTION() view returns(string)
func (_Abi3ServerV1 *Abi3ServerV1Caller) DAPINAMESETTERROLEDESCRIPTION(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "DAPI_NAME_SETTER_ROLE_DESCRIPTION")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// DAPINAMESETTERROLEDESCRIPTION is a free data retrieval call binding the contract method 0xfce90be8.
//
// Solidity: function DAPI_NAME_SETTER_ROLE_DESCRIPTION() view returns(string)
func (_Abi3ServerV1 *Abi3ServerV1Session) DAPINAMESETTERROLEDESCRIPTION() (string, error) {
	return _Abi3ServerV1.Contract.DAPINAMESETTERROLEDESCRIPTION(&_Abi3ServerV1.CallOpts)
}

// DAPINAMESETTERROLEDESCRIPTION is a free data retrieval call binding the contract method 0xfce90be8.
//
// Solidity: function DAPI_NAME_SETTER_ROLE_DESCRIPTION() view returns(string)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) DAPINAMESETTERROLEDESCRIPTION() (string, error) {
	return _Abi3ServerV1.Contract.DAPINAMESETTERROLEDESCRIPTION(&_Abi3ServerV1.CallOpts)
}

// AccessControlRegistry is a free data retrieval call binding the contract method 0x1ce9ae07.
//
// Solidity: function accessControlRegistry() view returns(address)
func (_Abi3ServerV1 *Abi3ServerV1Caller) AccessControlRegistry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "accessControlRegistry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AccessControlRegistry is a free data retrieval call binding the contract method 0x1ce9ae07.
//
// Solidity: function accessControlRegistry() view returns(address)
func (_Abi3ServerV1 *Abi3ServerV1Session) AccessControlRegistry() (common.Address, error) {
	return _Abi3ServerV1.Contract.AccessControlRegistry(&_Abi3ServerV1.CallOpts)
}

// AccessControlRegistry is a free data retrieval call binding the contract method 0x1ce9ae07.
//
// Solidity: function accessControlRegistry() view returns(address)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) AccessControlRegistry() (common.Address, error) {
	return _Abi3ServerV1.Contract.AccessControlRegistry(&_Abi3ServerV1.CallOpts)
}

// AdminRole is a free data retrieval call binding the contract method 0x009f2f3c.
//
// Solidity: function adminRole() view returns(bytes32)
func (_Abi3ServerV1 *Abi3ServerV1Caller) AdminRole(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "adminRole")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// AdminRole is a free data retrieval call binding the contract method 0x009f2f3c.
//
// Solidity: function adminRole() view returns(bytes32)
func (_Abi3ServerV1 *Abi3ServerV1Session) AdminRole() ([32]byte, error) {
	return _Abi3ServerV1.Contract.AdminRole(&_Abi3ServerV1.CallOpts)
}

// AdminRole is a free data retrieval call binding the contract method 0x009f2f3c.
//
// Solidity: function adminRole() view returns(bytes32)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) AdminRole() ([32]byte, error) {
	return _Abi3ServerV1.Contract.AdminRole(&_Abi3ServerV1.CallOpts)
}

// AdminRoleDescription is a free data retrieval call binding the contract method 0x4c8f1d8d.
//
// Solidity: function adminRoleDescription() view returns(string)
func (_Abi3ServerV1 *Abi3ServerV1Caller) AdminRoleDescription(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "adminRoleDescription")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// AdminRoleDescription is a free data retrieval call binding the contract method 0x4c8f1d8d.
//
// Solidity: function adminRoleDescription() view returns(string)
func (_Abi3ServerV1 *Abi3ServerV1Session) AdminRoleDescription() (string, error) {
	return _Abi3ServerV1.Contract.AdminRoleDescription(&_Abi3ServerV1.CallOpts)
}

// AdminRoleDescription is a free data retrieval call binding the contract method 0x4c8f1d8d.
//
// Solidity: function adminRoleDescription() view returns(string)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) AdminRoleDescription() (string, error) {
	return _Abi3ServerV1.Contract.AdminRoleDescription(&_Abi3ServerV1.CallOpts)
}

// ContainsBytecode is a free data retrieval call binding the contract method 0x5989eaeb.
//
// Solidity: function containsBytecode(address account) view returns(bool)
func (_Abi3ServerV1 *Abi3ServerV1Caller) ContainsBytecode(opts *bind.CallOpts, account common.Address) (bool, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "containsBytecode", account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ContainsBytecode is a free data retrieval call binding the contract method 0x5989eaeb.
//
// Solidity: function containsBytecode(address account) view returns(bool)
func (_Abi3ServerV1 *Abi3ServerV1Session) ContainsBytecode(account common.Address) (bool, error) {
	return _Abi3ServerV1.Contract.ContainsBytecode(&_Abi3ServerV1.CallOpts, account)
}

// ContainsBytecode is a free data retrieval call binding the contract method 0x5989eaeb.
//
// Solidity: function containsBytecode(address account) view returns(bool)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) ContainsBytecode(account common.Address) (bool, error) {
	return _Abi3ServerV1.Contract.ContainsBytecode(&_Abi3ServerV1.CallOpts, account)
}

// DapiNameHashToDataFeedId is a free data retrieval call binding the contract method 0x472c22f1.
//
// Solidity: function dapiNameHashToDataFeedId(bytes32 ) view returns(bytes32)
func (_Abi3ServerV1 *Abi3ServerV1Caller) DapiNameHashToDataFeedId(opts *bind.CallOpts, arg0 [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "dapiNameHashToDataFeedId", arg0)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DapiNameHashToDataFeedId is a free data retrieval call binding the contract method 0x472c22f1.
//
// Solidity: function dapiNameHashToDataFeedId(bytes32 ) view returns(bytes32)
func (_Abi3ServerV1 *Abi3ServerV1Session) DapiNameHashToDataFeedId(arg0 [32]byte) ([32]byte, error) {
	return _Abi3ServerV1.Contract.DapiNameHashToDataFeedId(&_Abi3ServerV1.CallOpts, arg0)
}

// DapiNameHashToDataFeedId is a free data retrieval call binding the contract method 0x472c22f1.
//
// Solidity: function dapiNameHashToDataFeedId(bytes32 ) view returns(bytes32)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) DapiNameHashToDataFeedId(arg0 [32]byte) ([32]byte, error) {
	return _Abi3ServerV1.Contract.DapiNameHashToDataFeedId(&_Abi3ServerV1.CallOpts, arg0)
}

// DapiNameSetterRole is a free data retrieval call binding the contract method 0x7512449b.
//
// Solidity: function dapiNameSetterRole() view returns(bytes32)
func (_Abi3ServerV1 *Abi3ServerV1Caller) DapiNameSetterRole(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "dapiNameSetterRole")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DapiNameSetterRole is a free data retrieval call binding the contract method 0x7512449b.
//
// Solidity: function dapiNameSetterRole() view returns(bytes32)
func (_Abi3ServerV1 *Abi3ServerV1Session) DapiNameSetterRole() ([32]byte, error) {
	return _Abi3ServerV1.Contract.DapiNameSetterRole(&_Abi3ServerV1.CallOpts)
}

// DapiNameSetterRole is a free data retrieval call binding the contract method 0x7512449b.
//
// Solidity: function dapiNameSetterRole() view returns(bytes32)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) DapiNameSetterRole() ([32]byte, error) {
	return _Abi3ServerV1.Contract.DapiNameSetterRole(&_Abi3ServerV1.CallOpts)
}

// DapiNameToDataFeedId is a free data retrieval call binding the contract method 0x8fca9ab9.
//
// Solidity: function dapiNameToDataFeedId(bytes32 dapiName) view returns(bytes32)
func (_Abi3ServerV1 *Abi3ServerV1Caller) DapiNameToDataFeedId(opts *bind.CallOpts, dapiName [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "dapiNameToDataFeedId", dapiName)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DapiNameToDataFeedId is a free data retrieval call binding the contract method 0x8fca9ab9.
//
// Solidity: function dapiNameToDataFeedId(bytes32 dapiName) view returns(bytes32)
func (_Abi3ServerV1 *Abi3ServerV1Session) DapiNameToDataFeedId(dapiName [32]byte) ([32]byte, error) {
	return _Abi3ServerV1.Contract.DapiNameToDataFeedId(&_Abi3ServerV1.CallOpts, dapiName)
}

// DapiNameToDataFeedId is a free data retrieval call binding the contract method 0x8fca9ab9.
//
// Solidity: function dapiNameToDataFeedId(bytes32 dapiName) view returns(bytes32)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) DapiNameToDataFeedId(dapiName [32]byte) ([32]byte, error) {
	return _Abi3ServerV1.Contract.DapiNameToDataFeedId(&_Abi3ServerV1.CallOpts, dapiName)
}

// DataFeeds is a free data retrieval call binding the contract method 0x67a7cfb7.
//
// Solidity: function dataFeeds(bytes32 dataFeedId) view returns(int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Caller) DataFeeds(opts *bind.CallOpts, dataFeedId [32]byte) (struct {
	Value     *big.Int
	Timestamp uint32
}, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "dataFeeds", dataFeedId)

	outstruct := new(struct {
		Value     *big.Int
		Timestamp uint32
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Value = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Timestamp = *abi.ConvertType(out[1], new(uint32)).(*uint32)

	return *outstruct, err

}

// DataFeeds is a free data retrieval call binding the contract method 0x67a7cfb7.
//
// Solidity: function dataFeeds(bytes32 dataFeedId) view returns(int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Session) DataFeeds(dataFeedId [32]byte) (struct {
	Value     *big.Int
	Timestamp uint32
}, error) {
	return _Abi3ServerV1.Contract.DataFeeds(&_Abi3ServerV1.CallOpts, dataFeedId)
}

// DataFeeds is a free data retrieval call binding the contract method 0x67a7cfb7.
//
// Solidity: function dataFeeds(bytes32 dataFeedId) view returns(int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) DataFeeds(dataFeedId [32]byte) (struct {
	Value     *big.Int
	Timestamp uint32
}, error) {
	return _Abi3ServerV1.Contract.DataFeeds(&_Abi3ServerV1.CallOpts, dataFeedId)
}

// GetBalance is a free data retrieval call binding the contract method 0xf8b2cb4f.
//
// Solidity: function getBalance(address account) view returns(uint256)
func (_Abi3ServerV1 *Abi3ServerV1Caller) GetBalance(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "getBalance", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetBalance is a free data retrieval call binding the contract method 0xf8b2cb4f.
//
// Solidity: function getBalance(address account) view returns(uint256)
func (_Abi3ServerV1 *Abi3ServerV1Session) GetBalance(account common.Address) (*big.Int, error) {
	return _Abi3ServerV1.Contract.GetBalance(&_Abi3ServerV1.CallOpts, account)
}

// GetBalance is a free data retrieval call binding the contract method 0xf8b2cb4f.
//
// Solidity: function getBalance(address account) view returns(uint256)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) GetBalance(account common.Address) (*big.Int, error) {
	return _Abi3ServerV1.Contract.GetBalance(&_Abi3ServerV1.CallOpts, account)
}

// GetBlockBasefee is a free data retrieval call binding the contract method 0x4dcc19fe.
//
// Solidity: function getBlockBasefee() view returns(uint256)
func (_Abi3ServerV1 *Abi3ServerV1Caller) GetBlockBasefee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "getBlockBasefee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetBlockBasefee is a free data retrieval call binding the contract method 0x4dcc19fe.
//
// Solidity: function getBlockBasefee() view returns(uint256)
func (_Abi3ServerV1 *Abi3ServerV1Session) GetBlockBasefee() (*big.Int, error) {
	return _Abi3ServerV1.Contract.GetBlockBasefee(&_Abi3ServerV1.CallOpts)
}

// GetBlockBasefee is a free data retrieval call binding the contract method 0x4dcc19fe.
//
// Solidity: function getBlockBasefee() view returns(uint256)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) GetBlockBasefee() (*big.Int, error) {
	return _Abi3ServerV1.Contract.GetBlockBasefee(&_Abi3ServerV1.CallOpts)
}

// GetBlockNumber is a free data retrieval call binding the contract method 0x42cbb15c.
//
// Solidity: function getBlockNumber() view returns(uint256)
func (_Abi3ServerV1 *Abi3ServerV1Caller) GetBlockNumber(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "getBlockNumber")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetBlockNumber is a free data retrieval call binding the contract method 0x42cbb15c.
//
// Solidity: function getBlockNumber() view returns(uint256)
func (_Abi3ServerV1 *Abi3ServerV1Session) GetBlockNumber() (*big.Int, error) {
	return _Abi3ServerV1.Contract.GetBlockNumber(&_Abi3ServerV1.CallOpts)
}

// GetBlockNumber is a free data retrieval call binding the contract method 0x42cbb15c.
//
// Solidity: function getBlockNumber() view returns(uint256)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) GetBlockNumber() (*big.Int, error) {
	return _Abi3ServerV1.Contract.GetBlockNumber(&_Abi3ServerV1.CallOpts)
}

// GetBlockTimestamp is a free data retrieval call binding the contract method 0x796b89b9.
//
// Solidity: function getBlockTimestamp() view returns(uint256)
func (_Abi3ServerV1 *Abi3ServerV1Caller) GetBlockTimestamp(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "getBlockTimestamp")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetBlockTimestamp is a free data retrieval call binding the contract method 0x796b89b9.
//
// Solidity: function getBlockTimestamp() view returns(uint256)
func (_Abi3ServerV1 *Abi3ServerV1Session) GetBlockTimestamp() (*big.Int, error) {
	return _Abi3ServerV1.Contract.GetBlockTimestamp(&_Abi3ServerV1.CallOpts)
}

// GetBlockTimestamp is a free data retrieval call binding the contract method 0x796b89b9.
//
// Solidity: function getBlockTimestamp() view returns(uint256)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) GetBlockTimestamp() (*big.Int, error) {
	return _Abi3ServerV1.Contract.GetBlockTimestamp(&_Abi3ServerV1.CallOpts)
}

// GetChainId is a free data retrieval call binding the contract method 0x3408e470.
//
// Solidity: function getChainId() view returns(uint256)
func (_Abi3ServerV1 *Abi3ServerV1Caller) GetChainId(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "getChainId")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetChainId is a free data retrieval call binding the contract method 0x3408e470.
//
// Solidity: function getChainId() view returns(uint256)
func (_Abi3ServerV1 *Abi3ServerV1Session) GetChainId() (*big.Int, error) {
	return _Abi3ServerV1.Contract.GetChainId(&_Abi3ServerV1.CallOpts)
}

// GetChainId is a free data retrieval call binding the contract method 0x3408e470.
//
// Solidity: function getChainId() view returns(uint256)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) GetChainId() (*big.Int, error) {
	return _Abi3ServerV1.Contract.GetChainId(&_Abi3ServerV1.CallOpts)
}

// Manager is a free data retrieval call binding the contract method 0x481c6a75.
//
// Solidity: function manager() view returns(address)
func (_Abi3ServerV1 *Abi3ServerV1Caller) Manager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "manager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Manager is a free data retrieval call binding the contract method 0x481c6a75.
//
// Solidity: function manager() view returns(address)
func (_Abi3ServerV1 *Abi3ServerV1Session) Manager() (common.Address, error) {
	return _Abi3ServerV1.Contract.Manager(&_Abi3ServerV1.CallOpts)
}

// Manager is a free data retrieval call binding the contract method 0x481c6a75.
//
// Solidity: function manager() view returns(address)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) Manager() (common.Address, error) {
	return _Abi3ServerV1.Contract.Manager(&_Abi3ServerV1.CallOpts)
}

// OevProxyToBalance is a free data retrieval call binding the contract method 0x8e6ddc27.
//
// Solidity: function oevProxyToBalance(address ) view returns(uint256)
func (_Abi3ServerV1 *Abi3ServerV1Caller) OevProxyToBalance(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "oevProxyToBalance", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// OevProxyToBalance is a free data retrieval call binding the contract method 0x8e6ddc27.
//
// Solidity: function oevProxyToBalance(address ) view returns(uint256)
func (_Abi3ServerV1 *Abi3ServerV1Session) OevProxyToBalance(arg0 common.Address) (*big.Int, error) {
	return _Abi3ServerV1.Contract.OevProxyToBalance(&_Abi3ServerV1.CallOpts, arg0)
}

// OevProxyToBalance is a free data retrieval call binding the contract method 0x8e6ddc27.
//
// Solidity: function oevProxyToBalance(address ) view returns(uint256)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) OevProxyToBalance(arg0 common.Address) (*big.Int, error) {
	return _Abi3ServerV1.Contract.OevProxyToBalance(&_Abi3ServerV1.CallOpts, arg0)
}

// OevProxyToIdToDataFeed is a free data retrieval call binding the contract method 0xf83ea108.
//
// Solidity: function oevProxyToIdToDataFeed(address proxy, bytes32 dataFeedId) view returns(int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Caller) OevProxyToIdToDataFeed(opts *bind.CallOpts, proxy common.Address, dataFeedId [32]byte) (struct {
	Value     *big.Int
	Timestamp uint32
}, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "oevProxyToIdToDataFeed", proxy, dataFeedId)

	outstruct := new(struct {
		Value     *big.Int
		Timestamp uint32
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Value = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Timestamp = *abi.ConvertType(out[1], new(uint32)).(*uint32)

	return *outstruct, err

}

// OevProxyToIdToDataFeed is a free data retrieval call binding the contract method 0xf83ea108.
//
// Solidity: function oevProxyToIdToDataFeed(address proxy, bytes32 dataFeedId) view returns(int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Session) OevProxyToIdToDataFeed(proxy common.Address, dataFeedId [32]byte) (struct {
	Value     *big.Int
	Timestamp uint32
}, error) {
	return _Abi3ServerV1.Contract.OevProxyToIdToDataFeed(&_Abi3ServerV1.CallOpts, proxy, dataFeedId)
}

// OevProxyToIdToDataFeed is a free data retrieval call binding the contract method 0xf83ea108.
//
// Solidity: function oevProxyToIdToDataFeed(address proxy, bytes32 dataFeedId) view returns(int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) OevProxyToIdToDataFeed(proxy common.Address, dataFeedId [32]byte) (struct {
	Value     *big.Int
	Timestamp uint32
}, error) {
	return _Abi3ServerV1.Contract.OevProxyToIdToDataFeed(&_Abi3ServerV1.CallOpts, proxy, dataFeedId)
}

// ReadDataFeedWithDapiNameHash is a free data retrieval call binding the contract method 0xb62408a3.
//
// Solidity: function readDataFeedWithDapiNameHash(bytes32 dapiNameHash) view returns(int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Caller) ReadDataFeedWithDapiNameHash(opts *bind.CallOpts, dapiNameHash [32]byte) (struct {
	Value     *big.Int
	Timestamp uint32
}, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "readDataFeedWithDapiNameHash", dapiNameHash)

	outstruct := new(struct {
		Value     *big.Int
		Timestamp uint32
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Value = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Timestamp = *abi.ConvertType(out[1], new(uint32)).(*uint32)

	return *outstruct, err

}

// ReadDataFeedWithDapiNameHash is a free data retrieval call binding the contract method 0xb62408a3.
//
// Solidity: function readDataFeedWithDapiNameHash(bytes32 dapiNameHash) view returns(int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Session) ReadDataFeedWithDapiNameHash(dapiNameHash [32]byte) (struct {
	Value     *big.Int
	Timestamp uint32
}, error) {
	return _Abi3ServerV1.Contract.ReadDataFeedWithDapiNameHash(&_Abi3ServerV1.CallOpts, dapiNameHash)
}

// ReadDataFeedWithDapiNameHash is a free data retrieval call binding the contract method 0xb62408a3.
//
// Solidity: function readDataFeedWithDapiNameHash(bytes32 dapiNameHash) view returns(int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) ReadDataFeedWithDapiNameHash(dapiNameHash [32]byte) (struct {
	Value     *big.Int
	Timestamp uint32
}, error) {
	return _Abi3ServerV1.Contract.ReadDataFeedWithDapiNameHash(&_Abi3ServerV1.CallOpts, dapiNameHash)
}

// ReadDataFeedWithDapiNameHashAsOevProxy is a free data retrieval call binding the contract method 0x32be8f0b.
//
// Solidity: function readDataFeedWithDapiNameHashAsOevProxy(bytes32 dapiNameHash) view returns(int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Caller) ReadDataFeedWithDapiNameHashAsOevProxy(opts *bind.CallOpts, dapiNameHash [32]byte) (struct {
	Value     *big.Int
	Timestamp uint32
}, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "readDataFeedWithDapiNameHashAsOevProxy", dapiNameHash)

	outstruct := new(struct {
		Value     *big.Int
		Timestamp uint32
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Value = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Timestamp = *abi.ConvertType(out[1], new(uint32)).(*uint32)

	return *outstruct, err

}

// ReadDataFeedWithDapiNameHashAsOevProxy is a free data retrieval call binding the contract method 0x32be8f0b.
//
// Solidity: function readDataFeedWithDapiNameHashAsOevProxy(bytes32 dapiNameHash) view returns(int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Session) ReadDataFeedWithDapiNameHashAsOevProxy(dapiNameHash [32]byte) (struct {
	Value     *big.Int
	Timestamp uint32
}, error) {
	return _Abi3ServerV1.Contract.ReadDataFeedWithDapiNameHashAsOevProxy(&_Abi3ServerV1.CallOpts, dapiNameHash)
}

// ReadDataFeedWithDapiNameHashAsOevProxy is a free data retrieval call binding the contract method 0x32be8f0b.
//
// Solidity: function readDataFeedWithDapiNameHashAsOevProxy(bytes32 dapiNameHash) view returns(int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) ReadDataFeedWithDapiNameHashAsOevProxy(dapiNameHash [32]byte) (struct {
	Value     *big.Int
	Timestamp uint32
}, error) {
	return _Abi3ServerV1.Contract.ReadDataFeedWithDapiNameHashAsOevProxy(&_Abi3ServerV1.CallOpts, dapiNameHash)
}

// ReadDataFeedWithId is a free data retrieval call binding the contract method 0xa5fc076f.
//
// Solidity: function readDataFeedWithId(bytes32 dataFeedId) view returns(int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Caller) ReadDataFeedWithId(opts *bind.CallOpts, dataFeedId [32]byte) (struct {
	Value     *big.Int
	Timestamp uint32
}, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "readDataFeedWithId", dataFeedId)

	outstruct := new(struct {
		Value     *big.Int
		Timestamp uint32
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Value = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Timestamp = *abi.ConvertType(out[1], new(uint32)).(*uint32)

	return *outstruct, err

}

// ReadDataFeedWithId is a free data retrieval call binding the contract method 0xa5fc076f.
//
// Solidity: function readDataFeedWithId(bytes32 dataFeedId) view returns(int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Session) ReadDataFeedWithId(dataFeedId [32]byte) (struct {
	Value     *big.Int
	Timestamp uint32
}, error) {
	return _Abi3ServerV1.Contract.ReadDataFeedWithId(&_Abi3ServerV1.CallOpts, dataFeedId)
}

// ReadDataFeedWithId is a free data retrieval call binding the contract method 0xa5fc076f.
//
// Solidity: function readDataFeedWithId(bytes32 dataFeedId) view returns(int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) ReadDataFeedWithId(dataFeedId [32]byte) (struct {
	Value     *big.Int
	Timestamp uint32
}, error) {
	return _Abi3ServerV1.Contract.ReadDataFeedWithId(&_Abi3ServerV1.CallOpts, dataFeedId)
}

// ReadDataFeedWithIdAsOevProxy is a free data retrieval call binding the contract method 0xcfaf4971.
//
// Solidity: function readDataFeedWithIdAsOevProxy(bytes32 dataFeedId) view returns(int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Caller) ReadDataFeedWithIdAsOevProxy(opts *bind.CallOpts, dataFeedId [32]byte) (struct {
	Value     *big.Int
	Timestamp uint32
}, error) {
	var out []interface{}
	err := _Abi3ServerV1.contract.Call(opts, &out, "readDataFeedWithIdAsOevProxy", dataFeedId)

	outstruct := new(struct {
		Value     *big.Int
		Timestamp uint32
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Value = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Timestamp = *abi.ConvertType(out[1], new(uint32)).(*uint32)

	return *outstruct, err

}

// ReadDataFeedWithIdAsOevProxy is a free data retrieval call binding the contract method 0xcfaf4971.
//
// Solidity: function readDataFeedWithIdAsOevProxy(bytes32 dataFeedId) view returns(int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Session) ReadDataFeedWithIdAsOevProxy(dataFeedId [32]byte) (struct {
	Value     *big.Int
	Timestamp uint32
}, error) {
	return _Abi3ServerV1.Contract.ReadDataFeedWithIdAsOevProxy(&_Abi3ServerV1.CallOpts, dataFeedId)
}

// ReadDataFeedWithIdAsOevProxy is a free data retrieval call binding the contract method 0xcfaf4971.
//
// Solidity: function readDataFeedWithIdAsOevProxy(bytes32 dataFeedId) view returns(int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1CallerSession) ReadDataFeedWithIdAsOevProxy(dataFeedId [32]byte) (struct {
	Value     *big.Int
	Timestamp uint32
}, error) {
	return _Abi3ServerV1.Contract.ReadDataFeedWithIdAsOevProxy(&_Abi3ServerV1.CallOpts, dataFeedId)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] returndata)
func (_Abi3ServerV1 *Abi3ServerV1Transactor) Multicall(opts *bind.TransactOpts, data [][]byte) (*types.Transaction, error) {
	return _Abi3ServerV1.contract.Transact(opts, "multicall", data)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] returndata)
func (_Abi3ServerV1 *Abi3ServerV1Session) Multicall(data [][]byte) (*types.Transaction, error) {
	return _Abi3ServerV1.Contract.Multicall(&_Abi3ServerV1.TransactOpts, data)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] returndata)
func (_Abi3ServerV1 *Abi3ServerV1TransactorSession) Multicall(data [][]byte) (*types.Transaction, error) {
	return _Abi3ServerV1.Contract.Multicall(&_Abi3ServerV1.TransactOpts, data)
}

// SetDapiName is a paid mutator transaction binding the contract method 0x91eed085.
//
// Solidity: function setDapiName(bytes32 dapiName, bytes32 dataFeedId) returns()
func (_Abi3ServerV1 *Abi3ServerV1Transactor) SetDapiName(opts *bind.TransactOpts, dapiName [32]byte, dataFeedId [32]byte) (*types.Transaction, error) {
	return _Abi3ServerV1.contract.Transact(opts, "setDapiName", dapiName, dataFeedId)
}

// SetDapiName is a paid mutator transaction binding the contract method 0x91eed085.
//
// Solidity: function setDapiName(bytes32 dapiName, bytes32 dataFeedId) returns()
func (_Abi3ServerV1 *Abi3ServerV1Session) SetDapiName(dapiName [32]byte, dataFeedId [32]byte) (*types.Transaction, error) {
	return _Abi3ServerV1.Contract.SetDapiName(&_Abi3ServerV1.TransactOpts, dapiName, dataFeedId)
}

// SetDapiName is a paid mutator transaction binding the contract method 0x91eed085.
//
// Solidity: function setDapiName(bytes32 dapiName, bytes32 dataFeedId) returns()
func (_Abi3ServerV1 *Abi3ServerV1TransactorSession) SetDapiName(dapiName [32]byte, dataFeedId [32]byte) (*types.Transaction, error) {
	return _Abi3ServerV1.Contract.SetDapiName(&_Abi3ServerV1.TransactOpts, dapiName, dataFeedId)
}

// TryMulticall is a paid mutator transaction binding the contract method 0x437b9116.
//
// Solidity: function tryMulticall(bytes[] data) returns(bool[] successes, bytes[] returndata)
func (_Abi3ServerV1 *Abi3ServerV1Transactor) TryMulticall(opts *bind.TransactOpts, data [][]byte) (*types.Transaction, error) {
	return _Abi3ServerV1.contract.Transact(opts, "tryMulticall", data)
}

// TryMulticall is a paid mutator transaction binding the contract method 0x437b9116.
//
// Solidity: function tryMulticall(bytes[] data) returns(bool[] successes, bytes[] returndata)
func (_Abi3ServerV1 *Abi3ServerV1Session) TryMulticall(data [][]byte) (*types.Transaction, error) {
	return _Abi3ServerV1.Contract.TryMulticall(&_Abi3ServerV1.TransactOpts, data)
}

// TryMulticall is a paid mutator transaction binding the contract method 0x437b9116.
//
// Solidity: function tryMulticall(bytes[] data) returns(bool[] successes, bytes[] returndata)
func (_Abi3ServerV1 *Abi3ServerV1TransactorSession) TryMulticall(data [][]byte) (*types.Transaction, error) {
	return _Abi3ServerV1.Contract.TryMulticall(&_Abi3ServerV1.TransactOpts, data)
}

// UpdateBeaconSetWithBeacons is a paid mutator transaction binding the contract method 0x00aae33f.
//
// Solidity: function updateBeaconSetWithBeacons(bytes32[] beaconIds) returns(bytes32 beaconSetId)
func (_Abi3ServerV1 *Abi3ServerV1Transactor) UpdateBeaconSetWithBeacons(opts *bind.TransactOpts, beaconIds [][32]byte) (*types.Transaction, error) {
	return _Abi3ServerV1.contract.Transact(opts, "updateBeaconSetWithBeacons", beaconIds)
}

// UpdateBeaconSetWithBeacons is a paid mutator transaction binding the contract method 0x00aae33f.
//
// Solidity: function updateBeaconSetWithBeacons(bytes32[] beaconIds) returns(bytes32 beaconSetId)
func (_Abi3ServerV1 *Abi3ServerV1Session) UpdateBeaconSetWithBeacons(beaconIds [][32]byte) (*types.Transaction, error) {
	return _Abi3ServerV1.Contract.UpdateBeaconSetWithBeacons(&_Abi3ServerV1.TransactOpts, beaconIds)
}

// UpdateBeaconSetWithBeacons is a paid mutator transaction binding the contract method 0x00aae33f.
//
// Solidity: function updateBeaconSetWithBeacons(bytes32[] beaconIds) returns(bytes32 beaconSetId)
func (_Abi3ServerV1 *Abi3ServerV1TransactorSession) UpdateBeaconSetWithBeacons(beaconIds [][32]byte) (*types.Transaction, error) {
	return _Abi3ServerV1.Contract.UpdateBeaconSetWithBeacons(&_Abi3ServerV1.TransactOpts, beaconIds)
}

// UpdateBeaconWithSignedData is a paid mutator transaction binding the contract method 0x1a0a0b3e.
//
// Solidity: function updateBeaconWithSignedData(address airnode, bytes32 templateId, uint256 timestamp, bytes data, bytes signature) returns(bytes32 beaconId)
func (_Abi3ServerV1 *Abi3ServerV1Transactor) UpdateBeaconWithSignedData(opts *bind.TransactOpts, airnode common.Address, templateId [32]byte, timestamp *big.Int, data []byte, signature []byte) (*types.Transaction, error) {
	return _Abi3ServerV1.contract.Transact(opts, "updateBeaconWithSignedData", airnode, templateId, timestamp, data, signature)
}

// UpdateBeaconWithSignedData is a paid mutator transaction binding the contract method 0x1a0a0b3e.
//
// Solidity: function updateBeaconWithSignedData(address airnode, bytes32 templateId, uint256 timestamp, bytes data, bytes signature) returns(bytes32 beaconId)
func (_Abi3ServerV1 *Abi3ServerV1Session) UpdateBeaconWithSignedData(airnode common.Address, templateId [32]byte, timestamp *big.Int, data []byte, signature []byte) (*types.Transaction, error) {
	return _Abi3ServerV1.Contract.UpdateBeaconWithSignedData(&_Abi3ServerV1.TransactOpts, airnode, templateId, timestamp, data, signature)
}

// UpdateBeaconWithSignedData is a paid mutator transaction binding the contract method 0x1a0a0b3e.
//
// Solidity: function updateBeaconWithSignedData(address airnode, bytes32 templateId, uint256 timestamp, bytes data, bytes signature) returns(bytes32 beaconId)
func (_Abi3ServerV1 *Abi3ServerV1TransactorSession) UpdateBeaconWithSignedData(airnode common.Address, templateId [32]byte, timestamp *big.Int, data []byte, signature []byte) (*types.Transaction, error) {
	return _Abi3ServerV1.Contract.UpdateBeaconWithSignedData(&_Abi3ServerV1.TransactOpts, airnode, templateId, timestamp, data, signature)
}

// UpdateOevProxyDataFeedWithSignedData is a paid mutator transaction binding the contract method 0xe6ec76ac.
//
// Solidity: function updateOevProxyDataFeedWithSignedData(address oevProxy, bytes32 dataFeedId, bytes32 updateId, uint256 timestamp, bytes data, bytes[] packedOevUpdateSignatures) payable returns()
func (_Abi3ServerV1 *Abi3ServerV1Transactor) UpdateOevProxyDataFeedWithSignedData(opts *bind.TransactOpts, oevProxy common.Address, dataFeedId [32]byte, updateId [32]byte, timestamp *big.Int, data []byte, packedOevUpdateSignatures [][]byte) (*types.Transaction, error) {
	return _Abi3ServerV1.contract.Transact(opts, "updateOevProxyDataFeedWithSignedData", oevProxy, dataFeedId, updateId, timestamp, data, packedOevUpdateSignatures)
}

// UpdateOevProxyDataFeedWithSignedData is a paid mutator transaction binding the contract method 0xe6ec76ac.
//
// Solidity: function updateOevProxyDataFeedWithSignedData(address oevProxy, bytes32 dataFeedId, bytes32 updateId, uint256 timestamp, bytes data, bytes[] packedOevUpdateSignatures) payable returns()
func (_Abi3ServerV1 *Abi3ServerV1Session) UpdateOevProxyDataFeedWithSignedData(oevProxy common.Address, dataFeedId [32]byte, updateId [32]byte, timestamp *big.Int, data []byte, packedOevUpdateSignatures [][]byte) (*types.Transaction, error) {
	return _Abi3ServerV1.Contract.UpdateOevProxyDataFeedWithSignedData(&_Abi3ServerV1.TransactOpts, oevProxy, dataFeedId, updateId, timestamp, data, packedOevUpdateSignatures)
}

// UpdateOevProxyDataFeedWithSignedData is a paid mutator transaction binding the contract method 0xe6ec76ac.
//
// Solidity: function updateOevProxyDataFeedWithSignedData(address oevProxy, bytes32 dataFeedId, bytes32 updateId, uint256 timestamp, bytes data, bytes[] packedOevUpdateSignatures) payable returns()
func (_Abi3ServerV1 *Abi3ServerV1TransactorSession) UpdateOevProxyDataFeedWithSignedData(oevProxy common.Address, dataFeedId [32]byte, updateId [32]byte, timestamp *big.Int, data []byte, packedOevUpdateSignatures [][]byte) (*types.Transaction, error) {
	return _Abi3ServerV1.Contract.UpdateOevProxyDataFeedWithSignedData(&_Abi3ServerV1.TransactOpts, oevProxy, dataFeedId, updateId, timestamp, data, packedOevUpdateSignatures)
}

// Withdraw is a paid mutator transaction binding the contract method 0x51cff8d9.
//
// Solidity: function withdraw(address oevProxy) returns()
func (_Abi3ServerV1 *Abi3ServerV1Transactor) Withdraw(opts *bind.TransactOpts, oevProxy common.Address) (*types.Transaction, error) {
	return _Abi3ServerV1.contract.Transact(opts, "withdraw", oevProxy)
}

// Withdraw is a paid mutator transaction binding the contract method 0x51cff8d9.
//
// Solidity: function withdraw(address oevProxy) returns()
func (_Abi3ServerV1 *Abi3ServerV1Session) Withdraw(oevProxy common.Address) (*types.Transaction, error) {
	return _Abi3ServerV1.Contract.Withdraw(&_Abi3ServerV1.TransactOpts, oevProxy)
}

// Withdraw is a paid mutator transaction binding the contract method 0x51cff8d9.
//
// Solidity: function withdraw(address oevProxy) returns()
func (_Abi3ServerV1 *Abi3ServerV1TransactorSession) Withdraw(oevProxy common.Address) (*types.Transaction, error) {
	return _Abi3ServerV1.Contract.Withdraw(&_Abi3ServerV1.TransactOpts, oevProxy)
}

// Abi3ServerV1SetDapiNameIterator is returned from FilterSetDapiName and is used to iterate over the raw logs and unpacked data for SetDapiName events raised by the Abi3ServerV1 contract.
type Abi3ServerV1SetDapiNameIterator struct {
	Event *Abi3ServerV1SetDapiName // Event containing the contract specifics and raw log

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
func (it *Abi3ServerV1SetDapiNameIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Abi3ServerV1SetDapiName)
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
		it.Event = new(Abi3ServerV1SetDapiName)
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
func (it *Abi3ServerV1SetDapiNameIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Abi3ServerV1SetDapiNameIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Abi3ServerV1SetDapiName represents a SetDapiName event raised by the Abi3ServerV1 contract.
type Abi3ServerV1SetDapiName struct {
	DataFeedId [32]byte
	DapiName   [32]byte
	Sender     common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSetDapiName is a free log retrieval operation binding the contract event 0xf3a9aac9b6ac0f842cb5d9b3491cd5fc1b6a6778d97fd9529f587339865294f5.
//
// Solidity: event SetDapiName(bytes32 indexed dataFeedId, bytes32 indexed dapiName, address sender)
func (_Abi3ServerV1 *Abi3ServerV1Filterer) FilterSetDapiName(opts *bind.FilterOpts, dataFeedId [][32]byte, dapiName [][32]byte) (*Abi3ServerV1SetDapiNameIterator, error) {

	var dataFeedIdRule []interface{}
	for _, dataFeedIdItem := range dataFeedId {
		dataFeedIdRule = append(dataFeedIdRule, dataFeedIdItem)
	}
	var dapiNameRule []interface{}
	for _, dapiNameItem := range dapiName {
		dapiNameRule = append(dapiNameRule, dapiNameItem)
	}

	logs, sub, err := _Abi3ServerV1.contract.FilterLogs(opts, "SetDapiName", dataFeedIdRule, dapiNameRule)
	if err != nil {
		return nil, err
	}
	return &Abi3ServerV1SetDapiNameIterator{contract: _Abi3ServerV1.contract, event: "SetDapiName", logs: logs, sub: sub}, nil
}

// WatchSetDapiName is a free log subscription operation binding the contract event 0xf3a9aac9b6ac0f842cb5d9b3491cd5fc1b6a6778d97fd9529f587339865294f5.
//
// Solidity: event SetDapiName(bytes32 indexed dataFeedId, bytes32 indexed dapiName, address sender)
func (_Abi3ServerV1 *Abi3ServerV1Filterer) WatchSetDapiName(opts *bind.WatchOpts, sink chan<- *Abi3ServerV1SetDapiName, dataFeedId [][32]byte, dapiName [][32]byte) (event.Subscription, error) {

	var dataFeedIdRule []interface{}
	for _, dataFeedIdItem := range dataFeedId {
		dataFeedIdRule = append(dataFeedIdRule, dataFeedIdItem)
	}
	var dapiNameRule []interface{}
	for _, dapiNameItem := range dapiName {
		dapiNameRule = append(dapiNameRule, dapiNameItem)
	}

	logs, sub, err := _Abi3ServerV1.contract.WatchLogs(opts, "SetDapiName", dataFeedIdRule, dapiNameRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Abi3ServerV1SetDapiName)
				if err := _Abi3ServerV1.contract.UnpackLog(event, "SetDapiName", log); err != nil {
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

// ParseSetDapiName is a log parse operation binding the contract event 0xf3a9aac9b6ac0f842cb5d9b3491cd5fc1b6a6778d97fd9529f587339865294f5.
//
// Solidity: event SetDapiName(bytes32 indexed dataFeedId, bytes32 indexed dapiName, address sender)
func (_Abi3ServerV1 *Abi3ServerV1Filterer) ParseSetDapiName(log types.Log) (*Abi3ServerV1SetDapiName, error) {
	event := new(Abi3ServerV1SetDapiName)
	if err := _Abi3ServerV1.contract.UnpackLog(event, "SetDapiName", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// Abi3ServerV1UpdatedBeaconSetWithBeaconsIterator is returned from FilterUpdatedBeaconSetWithBeacons and is used to iterate over the raw logs and unpacked data for UpdatedBeaconSetWithBeacons events raised by the Abi3ServerV1 contract.
type Abi3ServerV1UpdatedBeaconSetWithBeaconsIterator struct {
	Event *Abi3ServerV1UpdatedBeaconSetWithBeacons // Event containing the contract specifics and raw log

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
func (it *Abi3ServerV1UpdatedBeaconSetWithBeaconsIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Abi3ServerV1UpdatedBeaconSetWithBeacons)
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
		it.Event = new(Abi3ServerV1UpdatedBeaconSetWithBeacons)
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
func (it *Abi3ServerV1UpdatedBeaconSetWithBeaconsIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Abi3ServerV1UpdatedBeaconSetWithBeaconsIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Abi3ServerV1UpdatedBeaconSetWithBeacons represents a UpdatedBeaconSetWithBeacons event raised by the Abi3ServerV1 contract.
type Abi3ServerV1UpdatedBeaconSetWithBeacons struct {
	BeaconSetId [32]byte
	Value       *big.Int
	Timestamp   uint32
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterUpdatedBeaconSetWithBeacons is a free log retrieval operation binding the contract event 0xb7712be6248d021e8c56ac9613c09491354a4d0f4ad0b7db1a664b35be4b2349.
//
// Solidity: event UpdatedBeaconSetWithBeacons(bytes32 indexed beaconSetId, int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Filterer) FilterUpdatedBeaconSetWithBeacons(opts *bind.FilterOpts, beaconSetId [][32]byte) (*Abi3ServerV1UpdatedBeaconSetWithBeaconsIterator, error) {

	var beaconSetIdRule []interface{}
	for _, beaconSetIdItem := range beaconSetId {
		beaconSetIdRule = append(beaconSetIdRule, beaconSetIdItem)
	}

	logs, sub, err := _Abi3ServerV1.contract.FilterLogs(opts, "UpdatedBeaconSetWithBeacons", beaconSetIdRule)
	if err != nil {
		return nil, err
	}
	return &Abi3ServerV1UpdatedBeaconSetWithBeaconsIterator{contract: _Abi3ServerV1.contract, event: "UpdatedBeaconSetWithBeacons", logs: logs, sub: sub}, nil
}

// WatchUpdatedBeaconSetWithBeacons is a free log subscription operation binding the contract event 0xb7712be6248d021e8c56ac9613c09491354a4d0f4ad0b7db1a664b35be4b2349.
//
// Solidity: event UpdatedBeaconSetWithBeacons(bytes32 indexed beaconSetId, int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Filterer) WatchUpdatedBeaconSetWithBeacons(opts *bind.WatchOpts, sink chan<- *Abi3ServerV1UpdatedBeaconSetWithBeacons, beaconSetId [][32]byte) (event.Subscription, error) {

	var beaconSetIdRule []interface{}
	for _, beaconSetIdItem := range beaconSetId {
		beaconSetIdRule = append(beaconSetIdRule, beaconSetIdItem)
	}

	logs, sub, err := _Abi3ServerV1.contract.WatchLogs(opts, "UpdatedBeaconSetWithBeacons", beaconSetIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Abi3ServerV1UpdatedBeaconSetWithBeacons)
				if err := _Abi3ServerV1.contract.UnpackLog(event, "UpdatedBeaconSetWithBeacons", log); err != nil {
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

// ParseUpdatedBeaconSetWithBeacons is a log parse operation binding the contract event 0xb7712be6248d021e8c56ac9613c09491354a4d0f4ad0b7db1a664b35be4b2349.
//
// Solidity: event UpdatedBeaconSetWithBeacons(bytes32 indexed beaconSetId, int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Filterer) ParseUpdatedBeaconSetWithBeacons(log types.Log) (*Abi3ServerV1UpdatedBeaconSetWithBeacons, error) {
	event := new(Abi3ServerV1UpdatedBeaconSetWithBeacons)
	if err := _Abi3ServerV1.contract.UnpackLog(event, "UpdatedBeaconSetWithBeacons", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// Abi3ServerV1UpdatedBeaconWithSignedDataIterator is returned from FilterUpdatedBeaconWithSignedData and is used to iterate over the raw logs and unpacked data for UpdatedBeaconWithSignedData events raised by the Abi3ServerV1 contract.
type Abi3ServerV1UpdatedBeaconWithSignedDataIterator struct {
	Event *Abi3ServerV1UpdatedBeaconWithSignedData // Event containing the contract specifics and raw log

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
func (it *Abi3ServerV1UpdatedBeaconWithSignedDataIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Abi3ServerV1UpdatedBeaconWithSignedData)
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
		it.Event = new(Abi3ServerV1UpdatedBeaconWithSignedData)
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
func (it *Abi3ServerV1UpdatedBeaconWithSignedDataIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Abi3ServerV1UpdatedBeaconWithSignedDataIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Abi3ServerV1UpdatedBeaconWithSignedData represents a UpdatedBeaconWithSignedData event raised by the Abi3ServerV1 contract.
type Abi3ServerV1UpdatedBeaconWithSignedData struct {
	BeaconId  [32]byte
	Value     *big.Int
	Timestamp uint32
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterUpdatedBeaconWithSignedData is a free log retrieval operation binding the contract event 0x1ffdb573afe7273932e253bc4b8a17b9da4d37d7219ba05e464358975b36efb7.
//
// Solidity: event UpdatedBeaconWithSignedData(bytes32 indexed beaconId, int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Filterer) FilterUpdatedBeaconWithSignedData(opts *bind.FilterOpts, beaconId [][32]byte) (*Abi3ServerV1UpdatedBeaconWithSignedDataIterator, error) {

	var beaconIdRule []interface{}
	for _, beaconIdItem := range beaconId {
		beaconIdRule = append(beaconIdRule, beaconIdItem)
	}

	logs, sub, err := _Abi3ServerV1.contract.FilterLogs(opts, "UpdatedBeaconWithSignedData", beaconIdRule)
	if err != nil {
		return nil, err
	}
	return &Abi3ServerV1UpdatedBeaconWithSignedDataIterator{contract: _Abi3ServerV1.contract, event: "UpdatedBeaconWithSignedData", logs: logs, sub: sub}, nil
}

// WatchUpdatedBeaconWithSignedData is a free log subscription operation binding the contract event 0x1ffdb573afe7273932e253bc4b8a17b9da4d37d7219ba05e464358975b36efb7.
//
// Solidity: event UpdatedBeaconWithSignedData(bytes32 indexed beaconId, int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Filterer) WatchUpdatedBeaconWithSignedData(opts *bind.WatchOpts, sink chan<- *Abi3ServerV1UpdatedBeaconWithSignedData, beaconId [][32]byte) (event.Subscription, error) {

	var beaconIdRule []interface{}
	for _, beaconIdItem := range beaconId {
		beaconIdRule = append(beaconIdRule, beaconIdItem)
	}

	logs, sub, err := _Abi3ServerV1.contract.WatchLogs(opts, "UpdatedBeaconWithSignedData", beaconIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Abi3ServerV1UpdatedBeaconWithSignedData)
				if err := _Abi3ServerV1.contract.UnpackLog(event, "UpdatedBeaconWithSignedData", log); err != nil {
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

// ParseUpdatedBeaconWithSignedData is a log parse operation binding the contract event 0x1ffdb573afe7273932e253bc4b8a17b9da4d37d7219ba05e464358975b36efb7.
//
// Solidity: event UpdatedBeaconWithSignedData(bytes32 indexed beaconId, int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Filterer) ParseUpdatedBeaconWithSignedData(log types.Log) (*Abi3ServerV1UpdatedBeaconWithSignedData, error) {
	event := new(Abi3ServerV1UpdatedBeaconWithSignedData)
	if err := _Abi3ServerV1.contract.UnpackLog(event, "UpdatedBeaconWithSignedData", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// Abi3ServerV1UpdatedOevProxyBeaconSetWithSignedDataIterator is returned from FilterUpdatedOevProxyBeaconSetWithSignedData and is used to iterate over the raw logs and unpacked data for UpdatedOevProxyBeaconSetWithSignedData events raised by the Abi3ServerV1 contract.
type Abi3ServerV1UpdatedOevProxyBeaconSetWithSignedDataIterator struct {
	Event *Abi3ServerV1UpdatedOevProxyBeaconSetWithSignedData // Event containing the contract specifics and raw log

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
func (it *Abi3ServerV1UpdatedOevProxyBeaconSetWithSignedDataIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Abi3ServerV1UpdatedOevProxyBeaconSetWithSignedData)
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
		it.Event = new(Abi3ServerV1UpdatedOevProxyBeaconSetWithSignedData)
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
func (it *Abi3ServerV1UpdatedOevProxyBeaconSetWithSignedDataIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Abi3ServerV1UpdatedOevProxyBeaconSetWithSignedDataIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Abi3ServerV1UpdatedOevProxyBeaconSetWithSignedData represents a UpdatedOevProxyBeaconSetWithSignedData event raised by the Abi3ServerV1 contract.
type Abi3ServerV1UpdatedOevProxyBeaconSetWithSignedData struct {
	BeaconSetId [32]byte
	Proxy       common.Address
	UpdateId    [32]byte
	Value       *big.Int
	Timestamp   uint32
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterUpdatedOevProxyBeaconSetWithSignedData is a free log retrieval operation binding the contract event 0xdd29860e0772a39dea2ff0520d79f8efdffe48c903d6bbbc0c2cc65dc6568a7f.
//
// Solidity: event UpdatedOevProxyBeaconSetWithSignedData(bytes32 indexed beaconSetId, address indexed proxy, bytes32 indexed updateId, int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Filterer) FilterUpdatedOevProxyBeaconSetWithSignedData(opts *bind.FilterOpts, beaconSetId [][32]byte, proxy []common.Address, updateId [][32]byte) (*Abi3ServerV1UpdatedOevProxyBeaconSetWithSignedDataIterator, error) {

	var beaconSetIdRule []interface{}
	for _, beaconSetIdItem := range beaconSetId {
		beaconSetIdRule = append(beaconSetIdRule, beaconSetIdItem)
	}
	var proxyRule []interface{}
	for _, proxyItem := range proxy {
		proxyRule = append(proxyRule, proxyItem)
	}
	var updateIdRule []interface{}
	for _, updateIdItem := range updateId {
		updateIdRule = append(updateIdRule, updateIdItem)
	}

	logs, sub, err := _Abi3ServerV1.contract.FilterLogs(opts, "UpdatedOevProxyBeaconSetWithSignedData", beaconSetIdRule, proxyRule, updateIdRule)
	if err != nil {
		return nil, err
	}
	return &Abi3ServerV1UpdatedOevProxyBeaconSetWithSignedDataIterator{contract: _Abi3ServerV1.contract, event: "UpdatedOevProxyBeaconSetWithSignedData", logs: logs, sub: sub}, nil
}

// WatchUpdatedOevProxyBeaconSetWithSignedData is a free log subscription operation binding the contract event 0xdd29860e0772a39dea2ff0520d79f8efdffe48c903d6bbbc0c2cc65dc6568a7f.
//
// Solidity: event UpdatedOevProxyBeaconSetWithSignedData(bytes32 indexed beaconSetId, address indexed proxy, bytes32 indexed updateId, int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Filterer) WatchUpdatedOevProxyBeaconSetWithSignedData(opts *bind.WatchOpts, sink chan<- *Abi3ServerV1UpdatedOevProxyBeaconSetWithSignedData, beaconSetId [][32]byte, proxy []common.Address, updateId [][32]byte) (event.Subscription, error) {

	var beaconSetIdRule []interface{}
	for _, beaconSetIdItem := range beaconSetId {
		beaconSetIdRule = append(beaconSetIdRule, beaconSetIdItem)
	}
	var proxyRule []interface{}
	for _, proxyItem := range proxy {
		proxyRule = append(proxyRule, proxyItem)
	}
	var updateIdRule []interface{}
	for _, updateIdItem := range updateId {
		updateIdRule = append(updateIdRule, updateIdItem)
	}

	logs, sub, err := _Abi3ServerV1.contract.WatchLogs(opts, "UpdatedOevProxyBeaconSetWithSignedData", beaconSetIdRule, proxyRule, updateIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Abi3ServerV1UpdatedOevProxyBeaconSetWithSignedData)
				if err := _Abi3ServerV1.contract.UnpackLog(event, "UpdatedOevProxyBeaconSetWithSignedData", log); err != nil {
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

// ParseUpdatedOevProxyBeaconSetWithSignedData is a log parse operation binding the contract event 0xdd29860e0772a39dea2ff0520d79f8efdffe48c903d6bbbc0c2cc65dc6568a7f.
//
// Solidity: event UpdatedOevProxyBeaconSetWithSignedData(bytes32 indexed beaconSetId, address indexed proxy, bytes32 indexed updateId, int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Filterer) ParseUpdatedOevProxyBeaconSetWithSignedData(log types.Log) (*Abi3ServerV1UpdatedOevProxyBeaconSetWithSignedData, error) {
	event := new(Abi3ServerV1UpdatedOevProxyBeaconSetWithSignedData)
	if err := _Abi3ServerV1.contract.UnpackLog(event, "UpdatedOevProxyBeaconSetWithSignedData", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// Abi3ServerV1UpdatedOevProxyBeaconWithSignedDataIterator is returned from FilterUpdatedOevProxyBeaconWithSignedData and is used to iterate over the raw logs and unpacked data for UpdatedOevProxyBeaconWithSignedData events raised by the Abi3ServerV1 contract.
type Abi3ServerV1UpdatedOevProxyBeaconWithSignedDataIterator struct {
	Event *Abi3ServerV1UpdatedOevProxyBeaconWithSignedData // Event containing the contract specifics and raw log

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
func (it *Abi3ServerV1UpdatedOevProxyBeaconWithSignedDataIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Abi3ServerV1UpdatedOevProxyBeaconWithSignedData)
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
		it.Event = new(Abi3ServerV1UpdatedOevProxyBeaconWithSignedData)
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
func (it *Abi3ServerV1UpdatedOevProxyBeaconWithSignedDataIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Abi3ServerV1UpdatedOevProxyBeaconWithSignedDataIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Abi3ServerV1UpdatedOevProxyBeaconWithSignedData represents a UpdatedOevProxyBeaconWithSignedData event raised by the Abi3ServerV1 contract.
type Abi3ServerV1UpdatedOevProxyBeaconWithSignedData struct {
	BeaconId  [32]byte
	Proxy     common.Address
	UpdateId  [32]byte
	Value     *big.Int
	Timestamp uint32
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterUpdatedOevProxyBeaconWithSignedData is a free log retrieval operation binding the contract event 0xc856aaa4e639403f366ad68f07eb69bad4c044a35b0369c4ef1ea3a427a6a0ee.
//
// Solidity: event UpdatedOevProxyBeaconWithSignedData(bytes32 indexed beaconId, address indexed proxy, bytes32 indexed updateId, int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Filterer) FilterUpdatedOevProxyBeaconWithSignedData(opts *bind.FilterOpts, beaconId [][32]byte, proxy []common.Address, updateId [][32]byte) (*Abi3ServerV1UpdatedOevProxyBeaconWithSignedDataIterator, error) {

	var beaconIdRule []interface{}
	for _, beaconIdItem := range beaconId {
		beaconIdRule = append(beaconIdRule, beaconIdItem)
	}
	var proxyRule []interface{}
	for _, proxyItem := range proxy {
		proxyRule = append(proxyRule, proxyItem)
	}
	var updateIdRule []interface{}
	for _, updateIdItem := range updateId {
		updateIdRule = append(updateIdRule, updateIdItem)
	}

	logs, sub, err := _Abi3ServerV1.contract.FilterLogs(opts, "UpdatedOevProxyBeaconWithSignedData", beaconIdRule, proxyRule, updateIdRule)
	if err != nil {
		return nil, err
	}
	return &Abi3ServerV1UpdatedOevProxyBeaconWithSignedDataIterator{contract: _Abi3ServerV1.contract, event: "UpdatedOevProxyBeaconWithSignedData", logs: logs, sub: sub}, nil
}

// WatchUpdatedOevProxyBeaconWithSignedData is a free log subscription operation binding the contract event 0xc856aaa4e639403f366ad68f07eb69bad4c044a35b0369c4ef1ea3a427a6a0ee.
//
// Solidity: event UpdatedOevProxyBeaconWithSignedData(bytes32 indexed beaconId, address indexed proxy, bytes32 indexed updateId, int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Filterer) WatchUpdatedOevProxyBeaconWithSignedData(opts *bind.WatchOpts, sink chan<- *Abi3ServerV1UpdatedOevProxyBeaconWithSignedData, beaconId [][32]byte, proxy []common.Address, updateId [][32]byte) (event.Subscription, error) {

	var beaconIdRule []interface{}
	for _, beaconIdItem := range beaconId {
		beaconIdRule = append(beaconIdRule, beaconIdItem)
	}
	var proxyRule []interface{}
	for _, proxyItem := range proxy {
		proxyRule = append(proxyRule, proxyItem)
	}
	var updateIdRule []interface{}
	for _, updateIdItem := range updateId {
		updateIdRule = append(updateIdRule, updateIdItem)
	}

	logs, sub, err := _Abi3ServerV1.contract.WatchLogs(opts, "UpdatedOevProxyBeaconWithSignedData", beaconIdRule, proxyRule, updateIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Abi3ServerV1UpdatedOevProxyBeaconWithSignedData)
				if err := _Abi3ServerV1.contract.UnpackLog(event, "UpdatedOevProxyBeaconWithSignedData", log); err != nil {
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

// ParseUpdatedOevProxyBeaconWithSignedData is a log parse operation binding the contract event 0xc856aaa4e639403f366ad68f07eb69bad4c044a35b0369c4ef1ea3a427a6a0ee.
//
// Solidity: event UpdatedOevProxyBeaconWithSignedData(bytes32 indexed beaconId, address indexed proxy, bytes32 indexed updateId, int224 value, uint32 timestamp)
func (_Abi3ServerV1 *Abi3ServerV1Filterer) ParseUpdatedOevProxyBeaconWithSignedData(log types.Log) (*Abi3ServerV1UpdatedOevProxyBeaconWithSignedData, error) {
	event := new(Abi3ServerV1UpdatedOevProxyBeaconWithSignedData)
	if err := _Abi3ServerV1.contract.UnpackLog(event, "UpdatedOevProxyBeaconWithSignedData", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// Abi3ServerV1WithdrewIterator is returned from FilterWithdrew and is used to iterate over the raw logs and unpacked data for Withdrew events raised by the Abi3ServerV1 contract.
type Abi3ServerV1WithdrewIterator struct {
	Event *Abi3ServerV1Withdrew // Event containing the contract specifics and raw log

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
func (it *Abi3ServerV1WithdrewIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Abi3ServerV1Withdrew)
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
		it.Event = new(Abi3ServerV1Withdrew)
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
func (it *Abi3ServerV1WithdrewIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Abi3ServerV1WithdrewIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Abi3ServerV1Withdrew represents a Withdrew event raised by the Abi3ServerV1 contract.
type Abi3ServerV1Withdrew struct {
	OevProxy       common.Address
	OevBeneficiary common.Address
	Amount         *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterWithdrew is a free log retrieval operation binding the contract event 0x0472be967f9a37138dfea1875af44784cafb79f92044ab33d7d6958eddd9ca6c.
//
// Solidity: event Withdrew(address indexed oevProxy, address oevBeneficiary, uint256 amount)
func (_Abi3ServerV1 *Abi3ServerV1Filterer) FilterWithdrew(opts *bind.FilterOpts, oevProxy []common.Address) (*Abi3ServerV1WithdrewIterator, error) {

	var oevProxyRule []interface{}
	for _, oevProxyItem := range oevProxy {
		oevProxyRule = append(oevProxyRule, oevProxyItem)
	}

	logs, sub, err := _Abi3ServerV1.contract.FilterLogs(opts, "Withdrew", oevProxyRule)
	if err != nil {
		return nil, err
	}
	return &Abi3ServerV1WithdrewIterator{contract: _Abi3ServerV1.contract, event: "Withdrew", logs: logs, sub: sub}, nil
}

// WatchWithdrew is a free log subscription operation binding the contract event 0x0472be967f9a37138dfea1875af44784cafb79f92044ab33d7d6958eddd9ca6c.
//
// Solidity: event Withdrew(address indexed oevProxy, address oevBeneficiary, uint256 amount)
func (_Abi3ServerV1 *Abi3ServerV1Filterer) WatchWithdrew(opts *bind.WatchOpts, sink chan<- *Abi3ServerV1Withdrew, oevProxy []common.Address) (event.Subscription, error) {

	var oevProxyRule []interface{}
	for _, oevProxyItem := range oevProxy {
		oevProxyRule = append(oevProxyRule, oevProxyItem)
	}

	logs, sub, err := _Abi3ServerV1.contract.WatchLogs(opts, "Withdrew", oevProxyRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Abi3ServerV1Withdrew)
				if err := _Abi3ServerV1.contract.UnpackLog(event, "Withdrew", log); err != nil {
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

// ParseWithdrew is a log parse operation binding the contract event 0x0472be967f9a37138dfea1875af44784cafb79f92044ab33d7d6958eddd9ca6c.
//
// Solidity: event Withdrew(address indexed oevProxy, address oevBeneficiary, uint256 amount)
func (_Abi3ServerV1 *Abi3ServerV1Filterer) ParseWithdrew(log types.Log) (*Abi3ServerV1Withdrew, error) {
	event := new(Abi3ServerV1Withdrew)
	if err := _Abi3ServerV1.contract.UnpackLog(event, "Withdrew", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
