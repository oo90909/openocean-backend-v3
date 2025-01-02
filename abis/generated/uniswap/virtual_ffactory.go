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

// VirtualFFactoryMetaData contains all meta data concerning the VirtualFFactory contract.
var VirtualFFactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AccessControlBadConfirmation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"neededRole\",\"type\":\"bytes32\"}],\"name\":\"AccessControlUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidInitialization\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotInitializing\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardReentrantCall\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenA\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenB\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"pair\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"PairCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"CREATOR_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"allPairsLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"buyTax\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenB\",\"type\":\"address\"}],\"name\":\"createPair\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenB\",\"type\":\"address\"}],\"name\":\"getPair\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"taxVault_\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"buyTax_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"sellTax_\",\"type\":\"uint256\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"pairs\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"callerConfirmation\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"router\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"sellTax\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"router_\",\"type\":\"address\"}],\"name\":\"setRouter\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newVault_\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"buyTax_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"sellTax_\",\"type\":\"uint256\"}],\"name\":\"setTaxParams\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"taxVault\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// VirtualFFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use VirtualFFactoryMetaData.ABI instead.
var VirtualFFactoryABI = VirtualFFactoryMetaData.ABI

// VirtualFFactory is an auto generated Go binding around an Ethereum contract.
type VirtualFFactory struct {
	VirtualFFactoryCaller     // Read-only binding to the contract
	VirtualFFactoryTransactor // Write-only binding to the contract
	VirtualFFactoryFilterer   // Log filterer for contract events
}

// VirtualFFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type VirtualFFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtualFFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VirtualFFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtualFFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VirtualFFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtualFFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VirtualFFactorySession struct {
	Contract     *VirtualFFactory  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VirtualFFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VirtualFFactoryCallerSession struct {
	Contract *VirtualFFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// VirtualFFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VirtualFFactoryTransactorSession struct {
	Contract     *VirtualFFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// VirtualFFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type VirtualFFactoryRaw struct {
	Contract *VirtualFFactory // Generic contract binding to access the raw methods on
}

// VirtualFFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VirtualFFactoryCallerRaw struct {
	Contract *VirtualFFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// VirtualFFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VirtualFFactoryTransactorRaw struct {
	Contract *VirtualFFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVirtualFFactory creates a new instance of VirtualFFactory, bound to a specific deployed contract.
func NewVirtualFFactory(address common.Address, backend bind.ContractBackend) (*VirtualFFactory, error) {
	contract, err := bindVirtualFFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VirtualFFactory{VirtualFFactoryCaller: VirtualFFactoryCaller{contract: contract}, VirtualFFactoryTransactor: VirtualFFactoryTransactor{contract: contract}, VirtualFFactoryFilterer: VirtualFFactoryFilterer{contract: contract}}, nil
}

// NewVirtualFFactoryCaller creates a new read-only instance of VirtualFFactory, bound to a specific deployed contract.
func NewVirtualFFactoryCaller(address common.Address, caller bind.ContractCaller) (*VirtualFFactoryCaller, error) {
	contract, err := bindVirtualFFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VirtualFFactoryCaller{contract: contract}, nil
}

// NewVirtualFFactoryTransactor creates a new write-only instance of VirtualFFactory, bound to a specific deployed contract.
func NewVirtualFFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*VirtualFFactoryTransactor, error) {
	contract, err := bindVirtualFFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VirtualFFactoryTransactor{contract: contract}, nil
}

// NewVirtualFFactoryFilterer creates a new log filterer instance of VirtualFFactory, bound to a specific deployed contract.
func NewVirtualFFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*VirtualFFactoryFilterer, error) {
	contract, err := bindVirtualFFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VirtualFFactoryFilterer{contract: contract}, nil
}

// bindVirtualFFactory binds a generic wrapper to an already deployed contract.
func bindVirtualFFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VirtualFFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VirtualFFactory *VirtualFFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VirtualFFactory.Contract.VirtualFFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VirtualFFactory *VirtualFFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtualFFactory.Contract.VirtualFFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VirtualFFactory *VirtualFFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VirtualFFactory.Contract.VirtualFFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VirtualFFactory *VirtualFFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VirtualFFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VirtualFFactory *VirtualFFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtualFFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VirtualFFactory *VirtualFFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VirtualFFactory.Contract.contract.Transact(opts, method, params...)
}

// ADMINROLE is a free data retrieval call binding the contract method 0x75b238fc.
//
// Solidity: function ADMIN_ROLE() view returns(bytes32)
func (_VirtualFFactory *VirtualFFactoryCaller) ADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _VirtualFFactory.contract.Call(opts, &out, "ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ADMINROLE is a free data retrieval call binding the contract method 0x75b238fc.
//
// Solidity: function ADMIN_ROLE() view returns(bytes32)
func (_VirtualFFactory *VirtualFFactorySession) ADMINROLE() ([32]byte, error) {
	return _VirtualFFactory.Contract.ADMINROLE(&_VirtualFFactory.CallOpts)
}

// ADMINROLE is a free data retrieval call binding the contract method 0x75b238fc.
//
// Solidity: function ADMIN_ROLE() view returns(bytes32)
func (_VirtualFFactory *VirtualFFactoryCallerSession) ADMINROLE() ([32]byte, error) {
	return _VirtualFFactory.Contract.ADMINROLE(&_VirtualFFactory.CallOpts)
}

// CREATORROLE is a free data retrieval call binding the contract method 0x8aeda25a.
//
// Solidity: function CREATOR_ROLE() view returns(bytes32)
func (_VirtualFFactory *VirtualFFactoryCaller) CREATORROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _VirtualFFactory.contract.Call(opts, &out, "CREATOR_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// CREATORROLE is a free data retrieval call binding the contract method 0x8aeda25a.
//
// Solidity: function CREATOR_ROLE() view returns(bytes32)
func (_VirtualFFactory *VirtualFFactorySession) CREATORROLE() ([32]byte, error) {
	return _VirtualFFactory.Contract.CREATORROLE(&_VirtualFFactory.CallOpts)
}

// CREATORROLE is a free data retrieval call binding the contract method 0x8aeda25a.
//
// Solidity: function CREATOR_ROLE() view returns(bytes32)
func (_VirtualFFactory *VirtualFFactoryCallerSession) CREATORROLE() ([32]byte, error) {
	return _VirtualFFactory.Contract.CREATORROLE(&_VirtualFFactory.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_VirtualFFactory *VirtualFFactoryCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _VirtualFFactory.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_VirtualFFactory *VirtualFFactorySession) DEFAULTADMINROLE() ([32]byte, error) {
	return _VirtualFFactory.Contract.DEFAULTADMINROLE(&_VirtualFFactory.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_VirtualFFactory *VirtualFFactoryCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _VirtualFFactory.Contract.DEFAULTADMINROLE(&_VirtualFFactory.CallOpts)
}

// AllPairsLength is a free data retrieval call binding the contract method 0x574f2ba3.
//
// Solidity: function allPairsLength() view returns(uint256)
func (_VirtualFFactory *VirtualFFactoryCaller) AllPairsLength(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtualFFactory.contract.Call(opts, &out, "allPairsLength")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AllPairsLength is a free data retrieval call binding the contract method 0x574f2ba3.
//
// Solidity: function allPairsLength() view returns(uint256)
func (_VirtualFFactory *VirtualFFactorySession) AllPairsLength() (*big.Int, error) {
	return _VirtualFFactory.Contract.AllPairsLength(&_VirtualFFactory.CallOpts)
}

// AllPairsLength is a free data retrieval call binding the contract method 0x574f2ba3.
//
// Solidity: function allPairsLength() view returns(uint256)
func (_VirtualFFactory *VirtualFFactoryCallerSession) AllPairsLength() (*big.Int, error) {
	return _VirtualFFactory.Contract.AllPairsLength(&_VirtualFFactory.CallOpts)
}

// BuyTax is a free data retrieval call binding the contract method 0x4f7041a5.
//
// Solidity: function buyTax() view returns(uint256)
func (_VirtualFFactory *VirtualFFactoryCaller) BuyTax(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtualFFactory.contract.Call(opts, &out, "buyTax")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BuyTax is a free data retrieval call binding the contract method 0x4f7041a5.
//
// Solidity: function buyTax() view returns(uint256)
func (_VirtualFFactory *VirtualFFactorySession) BuyTax() (*big.Int, error) {
	return _VirtualFFactory.Contract.BuyTax(&_VirtualFFactory.CallOpts)
}

// BuyTax is a free data retrieval call binding the contract method 0x4f7041a5.
//
// Solidity: function buyTax() view returns(uint256)
func (_VirtualFFactory *VirtualFFactoryCallerSession) BuyTax() (*big.Int, error) {
	return _VirtualFFactory.Contract.BuyTax(&_VirtualFFactory.CallOpts)
}

// GetPair is a free data retrieval call binding the contract method 0xe6a43905.
//
// Solidity: function getPair(address tokenA, address tokenB) view returns(address)
func (_VirtualFFactory *VirtualFFactoryCaller) GetPair(opts *bind.CallOpts, tokenA common.Address, tokenB common.Address) (common.Address, error) {
	var out []interface{}
	err := _VirtualFFactory.contract.Call(opts, &out, "getPair", tokenA, tokenB)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetPair is a free data retrieval call binding the contract method 0xe6a43905.
//
// Solidity: function getPair(address tokenA, address tokenB) view returns(address)
func (_VirtualFFactory *VirtualFFactorySession) GetPair(tokenA common.Address, tokenB common.Address) (common.Address, error) {
	return _VirtualFFactory.Contract.GetPair(&_VirtualFFactory.CallOpts, tokenA, tokenB)
}

// GetPair is a free data retrieval call binding the contract method 0xe6a43905.
//
// Solidity: function getPair(address tokenA, address tokenB) view returns(address)
func (_VirtualFFactory *VirtualFFactoryCallerSession) GetPair(tokenA common.Address, tokenB common.Address) (common.Address, error) {
	return _VirtualFFactory.Contract.GetPair(&_VirtualFFactory.CallOpts, tokenA, tokenB)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_VirtualFFactory *VirtualFFactoryCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _VirtualFFactory.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_VirtualFFactory *VirtualFFactorySession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _VirtualFFactory.Contract.GetRoleAdmin(&_VirtualFFactory.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_VirtualFFactory *VirtualFFactoryCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _VirtualFFactory.Contract.GetRoleAdmin(&_VirtualFFactory.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_VirtualFFactory *VirtualFFactoryCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _VirtualFFactory.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_VirtualFFactory *VirtualFFactorySession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _VirtualFFactory.Contract.HasRole(&_VirtualFFactory.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_VirtualFFactory *VirtualFFactoryCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _VirtualFFactory.Contract.HasRole(&_VirtualFFactory.CallOpts, role, account)
}

// Pairs is a free data retrieval call binding the contract method 0xb91ac788.
//
// Solidity: function pairs(uint256 ) view returns(address)
func (_VirtualFFactory *VirtualFFactoryCaller) Pairs(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _VirtualFFactory.contract.Call(opts, &out, "pairs", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Pairs is a free data retrieval call binding the contract method 0xb91ac788.
//
// Solidity: function pairs(uint256 ) view returns(address)
func (_VirtualFFactory *VirtualFFactorySession) Pairs(arg0 *big.Int) (common.Address, error) {
	return _VirtualFFactory.Contract.Pairs(&_VirtualFFactory.CallOpts, arg0)
}

// Pairs is a free data retrieval call binding the contract method 0xb91ac788.
//
// Solidity: function pairs(uint256 ) view returns(address)
func (_VirtualFFactory *VirtualFFactoryCallerSession) Pairs(arg0 *big.Int) (common.Address, error) {
	return _VirtualFFactory.Contract.Pairs(&_VirtualFFactory.CallOpts, arg0)
}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_VirtualFFactory *VirtualFFactoryCaller) Router(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtualFFactory.contract.Call(opts, &out, "router")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_VirtualFFactory *VirtualFFactorySession) Router() (common.Address, error) {
	return _VirtualFFactory.Contract.Router(&_VirtualFFactory.CallOpts)
}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_VirtualFFactory *VirtualFFactoryCallerSession) Router() (common.Address, error) {
	return _VirtualFFactory.Contract.Router(&_VirtualFFactory.CallOpts)
}

// SellTax is a free data retrieval call binding the contract method 0xcc1776d3.
//
// Solidity: function sellTax() view returns(uint256)
func (_VirtualFFactory *VirtualFFactoryCaller) SellTax(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtualFFactory.contract.Call(opts, &out, "sellTax")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SellTax is a free data retrieval call binding the contract method 0xcc1776d3.
//
// Solidity: function sellTax() view returns(uint256)
func (_VirtualFFactory *VirtualFFactorySession) SellTax() (*big.Int, error) {
	return _VirtualFFactory.Contract.SellTax(&_VirtualFFactory.CallOpts)
}

// SellTax is a free data retrieval call binding the contract method 0xcc1776d3.
//
// Solidity: function sellTax() view returns(uint256)
func (_VirtualFFactory *VirtualFFactoryCallerSession) SellTax() (*big.Int, error) {
	return _VirtualFFactory.Contract.SellTax(&_VirtualFFactory.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_VirtualFFactory *VirtualFFactoryCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _VirtualFFactory.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_VirtualFFactory *VirtualFFactorySession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _VirtualFFactory.Contract.SupportsInterface(&_VirtualFFactory.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_VirtualFFactory *VirtualFFactoryCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _VirtualFFactory.Contract.SupportsInterface(&_VirtualFFactory.CallOpts, interfaceId)
}

// TaxVault is a free data retrieval call binding the contract method 0xe2ad37b0.
//
// Solidity: function taxVault() view returns(address)
func (_VirtualFFactory *VirtualFFactoryCaller) TaxVault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtualFFactory.contract.Call(opts, &out, "taxVault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TaxVault is a free data retrieval call binding the contract method 0xe2ad37b0.
//
// Solidity: function taxVault() view returns(address)
func (_VirtualFFactory *VirtualFFactorySession) TaxVault() (common.Address, error) {
	return _VirtualFFactory.Contract.TaxVault(&_VirtualFFactory.CallOpts)
}

// TaxVault is a free data retrieval call binding the contract method 0xe2ad37b0.
//
// Solidity: function taxVault() view returns(address)
func (_VirtualFFactory *VirtualFFactoryCallerSession) TaxVault() (common.Address, error) {
	return _VirtualFFactory.Contract.TaxVault(&_VirtualFFactory.CallOpts)
}

// CreatePair is a paid mutator transaction binding the contract method 0xc9c65396.
//
// Solidity: function createPair(address tokenA, address tokenB) returns(address)
func (_VirtualFFactory *VirtualFFactoryTransactor) CreatePair(opts *bind.TransactOpts, tokenA common.Address, tokenB common.Address) (*types.Transaction, error) {
	return _VirtualFFactory.contract.Transact(opts, "createPair", tokenA, tokenB)
}

// CreatePair is a paid mutator transaction binding the contract method 0xc9c65396.
//
// Solidity: function createPair(address tokenA, address tokenB) returns(address)
func (_VirtualFFactory *VirtualFFactorySession) CreatePair(tokenA common.Address, tokenB common.Address) (*types.Transaction, error) {
	return _VirtualFFactory.Contract.CreatePair(&_VirtualFFactory.TransactOpts, tokenA, tokenB)
}

// CreatePair is a paid mutator transaction binding the contract method 0xc9c65396.
//
// Solidity: function createPair(address tokenA, address tokenB) returns(address)
func (_VirtualFFactory *VirtualFFactoryTransactorSession) CreatePair(tokenA common.Address, tokenB common.Address) (*types.Transaction, error) {
	return _VirtualFFactory.Contract.CreatePair(&_VirtualFFactory.TransactOpts, tokenA, tokenB)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_VirtualFFactory *VirtualFFactoryTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _VirtualFFactory.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_VirtualFFactory *VirtualFFactorySession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _VirtualFFactory.Contract.GrantRole(&_VirtualFFactory.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_VirtualFFactory *VirtualFFactoryTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _VirtualFFactory.Contract.GrantRole(&_VirtualFFactory.TransactOpts, role, account)
}

// Initialize is a paid mutator transaction binding the contract method 0x7a1ac61e.
//
// Solidity: function initialize(address taxVault_, uint256 buyTax_, uint256 sellTax_) returns()
func (_VirtualFFactory *VirtualFFactoryTransactor) Initialize(opts *bind.TransactOpts, taxVault_ common.Address, buyTax_ *big.Int, sellTax_ *big.Int) (*types.Transaction, error) {
	return _VirtualFFactory.contract.Transact(opts, "initialize", taxVault_, buyTax_, sellTax_)
}

// Initialize is a paid mutator transaction binding the contract method 0x7a1ac61e.
//
// Solidity: function initialize(address taxVault_, uint256 buyTax_, uint256 sellTax_) returns()
func (_VirtualFFactory *VirtualFFactorySession) Initialize(taxVault_ common.Address, buyTax_ *big.Int, sellTax_ *big.Int) (*types.Transaction, error) {
	return _VirtualFFactory.Contract.Initialize(&_VirtualFFactory.TransactOpts, taxVault_, buyTax_, sellTax_)
}

// Initialize is a paid mutator transaction binding the contract method 0x7a1ac61e.
//
// Solidity: function initialize(address taxVault_, uint256 buyTax_, uint256 sellTax_) returns()
func (_VirtualFFactory *VirtualFFactoryTransactorSession) Initialize(taxVault_ common.Address, buyTax_ *big.Int, sellTax_ *big.Int) (*types.Transaction, error) {
	return _VirtualFFactory.Contract.Initialize(&_VirtualFFactory.TransactOpts, taxVault_, buyTax_, sellTax_)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_VirtualFFactory *VirtualFFactoryTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _VirtualFFactory.contract.Transact(opts, "renounceRole", role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_VirtualFFactory *VirtualFFactorySession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _VirtualFFactory.Contract.RenounceRole(&_VirtualFFactory.TransactOpts, role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_VirtualFFactory *VirtualFFactoryTransactorSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _VirtualFFactory.Contract.RenounceRole(&_VirtualFFactory.TransactOpts, role, callerConfirmation)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_VirtualFFactory *VirtualFFactoryTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _VirtualFFactory.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_VirtualFFactory *VirtualFFactorySession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _VirtualFFactory.Contract.RevokeRole(&_VirtualFFactory.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_VirtualFFactory *VirtualFFactoryTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _VirtualFFactory.Contract.RevokeRole(&_VirtualFFactory.TransactOpts, role, account)
}

// SetRouter is a paid mutator transaction binding the contract method 0xc0d78655.
//
// Solidity: function setRouter(address router_) returns()
func (_VirtualFFactory *VirtualFFactoryTransactor) SetRouter(opts *bind.TransactOpts, router_ common.Address) (*types.Transaction, error) {
	return _VirtualFFactory.contract.Transact(opts, "setRouter", router_)
}

// SetRouter is a paid mutator transaction binding the contract method 0xc0d78655.
//
// Solidity: function setRouter(address router_) returns()
func (_VirtualFFactory *VirtualFFactorySession) SetRouter(router_ common.Address) (*types.Transaction, error) {
	return _VirtualFFactory.Contract.SetRouter(&_VirtualFFactory.TransactOpts, router_)
}

// SetRouter is a paid mutator transaction binding the contract method 0xc0d78655.
//
// Solidity: function setRouter(address router_) returns()
func (_VirtualFFactory *VirtualFFactoryTransactorSession) SetRouter(router_ common.Address) (*types.Transaction, error) {
	return _VirtualFFactory.Contract.SetRouter(&_VirtualFFactory.TransactOpts, router_)
}

// SetTaxParams is a paid mutator transaction binding the contract method 0x7acf6337.
//
// Solidity: function setTaxParams(address newVault_, uint256 buyTax_, uint256 sellTax_) returns()
func (_VirtualFFactory *VirtualFFactoryTransactor) SetTaxParams(opts *bind.TransactOpts, newVault_ common.Address, buyTax_ *big.Int, sellTax_ *big.Int) (*types.Transaction, error) {
	return _VirtualFFactory.contract.Transact(opts, "setTaxParams", newVault_, buyTax_, sellTax_)
}

// SetTaxParams is a paid mutator transaction binding the contract method 0x7acf6337.
//
// Solidity: function setTaxParams(address newVault_, uint256 buyTax_, uint256 sellTax_) returns()
func (_VirtualFFactory *VirtualFFactorySession) SetTaxParams(newVault_ common.Address, buyTax_ *big.Int, sellTax_ *big.Int) (*types.Transaction, error) {
	return _VirtualFFactory.Contract.SetTaxParams(&_VirtualFFactory.TransactOpts, newVault_, buyTax_, sellTax_)
}

// SetTaxParams is a paid mutator transaction binding the contract method 0x7acf6337.
//
// Solidity: function setTaxParams(address newVault_, uint256 buyTax_, uint256 sellTax_) returns()
func (_VirtualFFactory *VirtualFFactoryTransactorSession) SetTaxParams(newVault_ common.Address, buyTax_ *big.Int, sellTax_ *big.Int) (*types.Transaction, error) {
	return _VirtualFFactory.Contract.SetTaxParams(&_VirtualFFactory.TransactOpts, newVault_, buyTax_, sellTax_)
}

// VirtualFFactoryInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the VirtualFFactory contract.
type VirtualFFactoryInitializedIterator struct {
	Event *VirtualFFactoryInitialized // Event containing the contract specifics and raw log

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
func (it *VirtualFFactoryInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualFFactoryInitialized)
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
		it.Event = new(VirtualFFactoryInitialized)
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
func (it *VirtualFFactoryInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualFFactoryInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualFFactoryInitialized represents a Initialized event raised by the VirtualFFactory contract.
type VirtualFFactoryInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_VirtualFFactory *VirtualFFactoryFilterer) FilterInitialized(opts *bind.FilterOpts) (*VirtualFFactoryInitializedIterator, error) {

	logs, sub, err := _VirtualFFactory.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &VirtualFFactoryInitializedIterator{contract: _VirtualFFactory.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_VirtualFFactory *VirtualFFactoryFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *VirtualFFactoryInitialized) (event.Subscription, error) {

	logs, sub, err := _VirtualFFactory.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualFFactoryInitialized)
				if err := _VirtualFFactory.contract.UnpackLog(event, "Initialized", log); err != nil {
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

// ParseInitialized is a log parse operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_VirtualFFactory *VirtualFFactoryFilterer) ParseInitialized(log types.Log) (*VirtualFFactoryInitialized, error) {
	event := new(VirtualFFactoryInitialized)
	if err := _VirtualFFactory.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualFFactoryPairCreatedIterator is returned from FilterPairCreated and is used to iterate over the raw logs and unpacked data for PairCreated events raised by the VirtualFFactory contract.
type VirtualFFactoryPairCreatedIterator struct {
	Event *VirtualFFactoryPairCreated // Event containing the contract specifics and raw log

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
func (it *VirtualFFactoryPairCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualFFactoryPairCreated)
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
		it.Event = new(VirtualFFactoryPairCreated)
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
func (it *VirtualFFactoryPairCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualFFactoryPairCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualFFactoryPairCreated represents a PairCreated event raised by the VirtualFFactory contract.
type VirtualFFactoryPairCreated struct {
	TokenA common.Address
	TokenB common.Address
	Pair   common.Address
	Arg3   *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPairCreated is a free log retrieval operation binding the contract event 0x0d3648bd0f6ba80134a33ba9275ac585d9d315f0ad8355cddefde31afa28d0e9.
//
// Solidity: event PairCreated(address indexed tokenA, address indexed tokenB, address pair, uint256 arg3)
func (_VirtualFFactory *VirtualFFactoryFilterer) FilterPairCreated(opts *bind.FilterOpts, tokenA []common.Address, tokenB []common.Address) (*VirtualFFactoryPairCreatedIterator, error) {

	var tokenARule []interface{}
	for _, tokenAItem := range tokenA {
		tokenARule = append(tokenARule, tokenAItem)
	}
	var tokenBRule []interface{}
	for _, tokenBItem := range tokenB {
		tokenBRule = append(tokenBRule, tokenBItem)
	}

	logs, sub, err := _VirtualFFactory.contract.FilterLogs(opts, "PairCreated", tokenARule, tokenBRule)
	if err != nil {
		return nil, err
	}
	return &VirtualFFactoryPairCreatedIterator{contract: _VirtualFFactory.contract, event: "PairCreated", logs: logs, sub: sub}, nil
}

// WatchPairCreated is a free log subscription operation binding the contract event 0x0d3648bd0f6ba80134a33ba9275ac585d9d315f0ad8355cddefde31afa28d0e9.
//
// Solidity: event PairCreated(address indexed tokenA, address indexed tokenB, address pair, uint256 arg3)
func (_VirtualFFactory *VirtualFFactoryFilterer) WatchPairCreated(opts *bind.WatchOpts, sink chan<- *VirtualFFactoryPairCreated, tokenA []common.Address, tokenB []common.Address) (event.Subscription, error) {

	var tokenARule []interface{}
	for _, tokenAItem := range tokenA {
		tokenARule = append(tokenARule, tokenAItem)
	}
	var tokenBRule []interface{}
	for _, tokenBItem := range tokenB {
		tokenBRule = append(tokenBRule, tokenBItem)
	}

	logs, sub, err := _VirtualFFactory.contract.WatchLogs(opts, "PairCreated", tokenARule, tokenBRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualFFactoryPairCreated)
				if err := _VirtualFFactory.contract.UnpackLog(event, "PairCreated", log); err != nil {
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

// ParsePairCreated is a log parse operation binding the contract event 0x0d3648bd0f6ba80134a33ba9275ac585d9d315f0ad8355cddefde31afa28d0e9.
//
// Solidity: event PairCreated(address indexed tokenA, address indexed tokenB, address pair, uint256 arg3)
func (_VirtualFFactory *VirtualFFactoryFilterer) ParsePairCreated(log types.Log) (*VirtualFFactoryPairCreated, error) {
	event := new(VirtualFFactoryPairCreated)
	if err := _VirtualFFactory.contract.UnpackLog(event, "PairCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualFFactoryRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the VirtualFFactory contract.
type VirtualFFactoryRoleAdminChangedIterator struct {
	Event *VirtualFFactoryRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *VirtualFFactoryRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualFFactoryRoleAdminChanged)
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
		it.Event = new(VirtualFFactoryRoleAdminChanged)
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
func (it *VirtualFFactoryRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualFFactoryRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualFFactoryRoleAdminChanged represents a RoleAdminChanged event raised by the VirtualFFactory contract.
type VirtualFFactoryRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_VirtualFFactory *VirtualFFactoryFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*VirtualFFactoryRoleAdminChangedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _VirtualFFactory.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &VirtualFFactoryRoleAdminChangedIterator{contract: _VirtualFFactory.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_VirtualFFactory *VirtualFFactoryFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *VirtualFFactoryRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _VirtualFFactory.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualFFactoryRoleAdminChanged)
				if err := _VirtualFFactory.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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

// ParseRoleAdminChanged is a log parse operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_VirtualFFactory *VirtualFFactoryFilterer) ParseRoleAdminChanged(log types.Log) (*VirtualFFactoryRoleAdminChanged, error) {
	event := new(VirtualFFactoryRoleAdminChanged)
	if err := _VirtualFFactory.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualFFactoryRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the VirtualFFactory contract.
type VirtualFFactoryRoleGrantedIterator struct {
	Event *VirtualFFactoryRoleGranted // Event containing the contract specifics and raw log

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
func (it *VirtualFFactoryRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualFFactoryRoleGranted)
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
		it.Event = new(VirtualFFactoryRoleGranted)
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
func (it *VirtualFFactoryRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualFFactoryRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualFFactoryRoleGranted represents a RoleGranted event raised by the VirtualFFactory contract.
type VirtualFFactoryRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_VirtualFFactory *VirtualFFactoryFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*VirtualFFactoryRoleGrantedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _VirtualFFactory.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &VirtualFFactoryRoleGrantedIterator{contract: _VirtualFFactory.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_VirtualFFactory *VirtualFFactoryFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *VirtualFFactoryRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _VirtualFFactory.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualFFactoryRoleGranted)
				if err := _VirtualFFactory.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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

// ParseRoleGranted is a log parse operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_VirtualFFactory *VirtualFFactoryFilterer) ParseRoleGranted(log types.Log) (*VirtualFFactoryRoleGranted, error) {
	event := new(VirtualFFactoryRoleGranted)
	if err := _VirtualFFactory.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualFFactoryRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the VirtualFFactory contract.
type VirtualFFactoryRoleRevokedIterator struct {
	Event *VirtualFFactoryRoleRevoked // Event containing the contract specifics and raw log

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
func (it *VirtualFFactoryRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualFFactoryRoleRevoked)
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
		it.Event = new(VirtualFFactoryRoleRevoked)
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
func (it *VirtualFFactoryRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualFFactoryRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualFFactoryRoleRevoked represents a RoleRevoked event raised by the VirtualFFactory contract.
type VirtualFFactoryRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_VirtualFFactory *VirtualFFactoryFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*VirtualFFactoryRoleRevokedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _VirtualFFactory.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &VirtualFFactoryRoleRevokedIterator{contract: _VirtualFFactory.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_VirtualFFactory *VirtualFFactoryFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *VirtualFFactoryRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _VirtualFFactory.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualFFactoryRoleRevoked)
				if err := _VirtualFFactory.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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

// ParseRoleRevoked is a log parse operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_VirtualFFactory *VirtualFFactoryFilterer) ParseRoleRevoked(log types.Log) (*VirtualFFactoryRoleRevoked, error) {
	event := new(VirtualFFactoryRoleRevoked)
	if err := _VirtualFFactory.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
