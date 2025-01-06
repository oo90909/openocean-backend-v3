// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package usdx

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

// UsdxSalesMetaData contains all meta data concerning the UsdxSales contract.
var UsdxSalesMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIUSDX\",\"name\":\"_usdx\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"_assets\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"_custodians\",\"type\":\"address[]\"},{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"AssetAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"AssetRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"beneficiary\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"collateralAsset\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"collateralAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"usdxAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"feeAmount\",\"type\":\"uint256\"}],\"name\":\"BuySuccess\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"custodian\",\"type\":\"address\"}],\"name\":\"CustodianAddressAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"custodian\",\"type\":\"address\"}],\"name\":\"CustodianAddressRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"wallet\",\"type\":\"address\"}],\"name\":\"CustodyWalletAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"wallet\",\"type\":\"address\"}],\"name\":\"CustodyWalletRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"oldStatus\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"newStatus\",\"type\":\"bool\"}],\"name\":\"UpdateBuyStatus\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldFeeRate\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newFeeRate\",\"type\":\"uint256\"}],\"name\":\"UpdateFeeRate\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"USDX\",\"outputs\":[{\"internalType\":\"contractIUSDX\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"custodian\",\"type\":\"address\"}],\"name\":\"addCustodianAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"addSupportedAsset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_collateralAsset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_collateralAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_custodianAddress\",\"type\":\"address\"}],\"name\":\"buy\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_collateralAsset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_collateralAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_custodianAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"_permitV\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"_permitR\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"_permitS\",\"type\":\"bytes32\"}],\"name\":\"buyWithPermit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"custodian\",\"type\":\"address\"}],\"name\":\"isCustodianAddress\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"isSupportedAsset\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"listCustodians\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"listSupportedAssets\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"custodian\",\"type\":\"address\"}],\"name\":\"removeCustodianAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"removeSupportedAsset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_rate\",\"type\":\"uint256\"}],\"name\":\"updateFeeRate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// UsdxSalesABI is the input ABI used to generate the binding from.
// Deprecated: Use UsdxSalesMetaData.ABI instead.
var UsdxSalesABI = UsdxSalesMetaData.ABI

// UsdxSales is an auto generated Go binding around an Ethereum contract.
type UsdxSales struct {
	UsdxSalesCaller     // Read-only binding to the contract
	UsdxSalesTransactor // Write-only binding to the contract
	UsdxSalesFilterer   // Log filterer for contract events
}

// UsdxSalesCaller is an auto generated read-only Go binding around an Ethereum contract.
type UsdxSalesCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// UsdxSalesTransactor is an auto generated write-only Go binding around an Ethereum contract.
type UsdxSalesTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// UsdxSalesFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type UsdxSalesFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// UsdxSalesSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type UsdxSalesSession struct {
	Contract     *UsdxSales        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// UsdxSalesCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type UsdxSalesCallerSession struct {
	Contract *UsdxSalesCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// UsdxSalesTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type UsdxSalesTransactorSession struct {
	Contract     *UsdxSalesTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// UsdxSalesRaw is an auto generated low-level Go binding around an Ethereum contract.
type UsdxSalesRaw struct {
	Contract *UsdxSales // Generic contract binding to access the raw methods on
}

// UsdxSalesCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type UsdxSalesCallerRaw struct {
	Contract *UsdxSalesCaller // Generic read-only contract binding to access the raw methods on
}

// UsdxSalesTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type UsdxSalesTransactorRaw struct {
	Contract *UsdxSalesTransactor // Generic write-only contract binding to access the raw methods on
}

// NewUsdxSales creates a new instance of UsdxSales, bound to a specific deployed contract.
func NewUsdxSales(address common.Address, backend bind.ContractBackend) (*UsdxSales, error) {
	contract, err := bindUsdxSales(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &UsdxSales{UsdxSalesCaller: UsdxSalesCaller{contract: contract}, UsdxSalesTransactor: UsdxSalesTransactor{contract: contract}, UsdxSalesFilterer: UsdxSalesFilterer{contract: contract}}, nil
}

// NewUsdxSalesCaller creates a new read-only instance of UsdxSales, bound to a specific deployed contract.
func NewUsdxSalesCaller(address common.Address, caller bind.ContractCaller) (*UsdxSalesCaller, error) {
	contract, err := bindUsdxSales(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &UsdxSalesCaller{contract: contract}, nil
}

// NewUsdxSalesTransactor creates a new write-only instance of UsdxSales, bound to a specific deployed contract.
func NewUsdxSalesTransactor(address common.Address, transactor bind.ContractTransactor) (*UsdxSalesTransactor, error) {
	contract, err := bindUsdxSales(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &UsdxSalesTransactor{contract: contract}, nil
}

// NewUsdxSalesFilterer creates a new log filterer instance of UsdxSales, bound to a specific deployed contract.
func NewUsdxSalesFilterer(address common.Address, filterer bind.ContractFilterer) (*UsdxSalesFilterer, error) {
	contract, err := bindUsdxSales(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &UsdxSalesFilterer{contract: contract}, nil
}

// bindUsdxSales binds a generic wrapper to an already deployed contract.
func bindUsdxSales(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := UsdxSalesMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_UsdxSales *UsdxSalesRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _UsdxSales.Contract.UsdxSalesCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_UsdxSales *UsdxSalesRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _UsdxSales.Contract.UsdxSalesTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_UsdxSales *UsdxSalesRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _UsdxSales.Contract.UsdxSalesTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_UsdxSales *UsdxSalesCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _UsdxSales.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_UsdxSales *UsdxSalesTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _UsdxSales.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_UsdxSales *UsdxSalesTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _UsdxSales.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_UsdxSales *UsdxSalesCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _UsdxSales.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_UsdxSales *UsdxSalesSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _UsdxSales.Contract.DEFAULTADMINROLE(&_UsdxSales.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_UsdxSales *UsdxSalesCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _UsdxSales.Contract.DEFAULTADMINROLE(&_UsdxSales.CallOpts)
}

// USDX is a free data retrieval call binding the contract method 0x59cb9fec.
//
// Solidity: function USDX() view returns(address)
func (_UsdxSales *UsdxSalesCaller) USDX(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _UsdxSales.contract.Call(opts, &out, "USDX")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// USDX is a free data retrieval call binding the contract method 0x59cb9fec.
//
// Solidity: function USDX() view returns(address)
func (_UsdxSales *UsdxSalesSession) USDX() (common.Address, error) {
	return _UsdxSales.Contract.USDX(&_UsdxSales.CallOpts)
}

// USDX is a free data retrieval call binding the contract method 0x59cb9fec.
//
// Solidity: function USDX() view returns(address)
func (_UsdxSales *UsdxSalesCallerSession) USDX() (common.Address, error) {
	return _UsdxSales.Contract.USDX(&_UsdxSales.CallOpts)
}

// FeeRate is a free data retrieval call binding the contract method 0x978bbdb9.
//
// Solidity: function feeRate() view returns(uint256)
func (_UsdxSales *UsdxSalesCaller) FeeRate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _UsdxSales.contract.Call(opts, &out, "feeRate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FeeRate is a free data retrieval call binding the contract method 0x978bbdb9.
//
// Solidity: function feeRate() view returns(uint256)
func (_UsdxSales *UsdxSalesSession) FeeRate() (*big.Int, error) {
	return _UsdxSales.Contract.FeeRate(&_UsdxSales.CallOpts)
}

// FeeRate is a free data retrieval call binding the contract method 0x978bbdb9.
//
// Solidity: function feeRate() view returns(uint256)
func (_UsdxSales *UsdxSalesCallerSession) FeeRate() (*big.Int, error) {
	return _UsdxSales.Contract.FeeRate(&_UsdxSales.CallOpts)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_UsdxSales *UsdxSalesCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _UsdxSales.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_UsdxSales *UsdxSalesSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _UsdxSales.Contract.GetRoleAdmin(&_UsdxSales.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_UsdxSales *UsdxSalesCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _UsdxSales.Contract.GetRoleAdmin(&_UsdxSales.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_UsdxSales *UsdxSalesCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _UsdxSales.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_UsdxSales *UsdxSalesSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _UsdxSales.Contract.HasRole(&_UsdxSales.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_UsdxSales *UsdxSalesCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _UsdxSales.Contract.HasRole(&_UsdxSales.CallOpts, role, account)
}

// IsCustodianAddress is a free data retrieval call binding the contract method 0x1cf58ff2.
//
// Solidity: function isCustodianAddress(address custodian) view returns(bool)
func (_UsdxSales *UsdxSalesCaller) IsCustodianAddress(opts *bind.CallOpts, custodian common.Address) (bool, error) {
	var out []interface{}
	err := _UsdxSales.contract.Call(opts, &out, "isCustodianAddress", custodian)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsCustodianAddress is a free data retrieval call binding the contract method 0x1cf58ff2.
//
// Solidity: function isCustodianAddress(address custodian) view returns(bool)
func (_UsdxSales *UsdxSalesSession) IsCustodianAddress(custodian common.Address) (bool, error) {
	return _UsdxSales.Contract.IsCustodianAddress(&_UsdxSales.CallOpts, custodian)
}

// IsCustodianAddress is a free data retrieval call binding the contract method 0x1cf58ff2.
//
// Solidity: function isCustodianAddress(address custodian) view returns(bool)
func (_UsdxSales *UsdxSalesCallerSession) IsCustodianAddress(custodian common.Address) (bool, error) {
	return _UsdxSales.Contract.IsCustodianAddress(&_UsdxSales.CallOpts, custodian)
}

// IsSupportedAsset is a free data retrieval call binding the contract method 0x9be918e6.
//
// Solidity: function isSupportedAsset(address asset) view returns(bool)
func (_UsdxSales *UsdxSalesCaller) IsSupportedAsset(opts *bind.CallOpts, asset common.Address) (bool, error) {
	var out []interface{}
	err := _UsdxSales.contract.Call(opts, &out, "isSupportedAsset", asset)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsSupportedAsset is a free data retrieval call binding the contract method 0x9be918e6.
//
// Solidity: function isSupportedAsset(address asset) view returns(bool)
func (_UsdxSales *UsdxSalesSession) IsSupportedAsset(asset common.Address) (bool, error) {
	return _UsdxSales.Contract.IsSupportedAsset(&_UsdxSales.CallOpts, asset)
}

// IsSupportedAsset is a free data retrieval call binding the contract method 0x9be918e6.
//
// Solidity: function isSupportedAsset(address asset) view returns(bool)
func (_UsdxSales *UsdxSalesCallerSession) IsSupportedAsset(asset common.Address) (bool, error) {
	return _UsdxSales.Contract.IsSupportedAsset(&_UsdxSales.CallOpts, asset)
}

// ListCustodians is a free data retrieval call binding the contract method 0xc0cb2cc7.
//
// Solidity: function listCustodians() view returns(address[])
func (_UsdxSales *UsdxSalesCaller) ListCustodians(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _UsdxSales.contract.Call(opts, &out, "listCustodians")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// ListCustodians is a free data retrieval call binding the contract method 0xc0cb2cc7.
//
// Solidity: function listCustodians() view returns(address[])
func (_UsdxSales *UsdxSalesSession) ListCustodians() ([]common.Address, error) {
	return _UsdxSales.Contract.ListCustodians(&_UsdxSales.CallOpts)
}

// ListCustodians is a free data retrieval call binding the contract method 0xc0cb2cc7.
//
// Solidity: function listCustodians() view returns(address[])
func (_UsdxSales *UsdxSalesCallerSession) ListCustodians() ([]common.Address, error) {
	return _UsdxSales.Contract.ListCustodians(&_UsdxSales.CallOpts)
}

// ListSupportedAssets is a free data retrieval call binding the contract method 0x5436ae9a.
//
// Solidity: function listSupportedAssets() view returns(address[])
func (_UsdxSales *UsdxSalesCaller) ListSupportedAssets(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _UsdxSales.contract.Call(opts, &out, "listSupportedAssets")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// ListSupportedAssets is a free data retrieval call binding the contract method 0x5436ae9a.
//
// Solidity: function listSupportedAssets() view returns(address[])
func (_UsdxSales *UsdxSalesSession) ListSupportedAssets() ([]common.Address, error) {
	return _UsdxSales.Contract.ListSupportedAssets(&_UsdxSales.CallOpts)
}

// ListSupportedAssets is a free data retrieval call binding the contract method 0x5436ae9a.
//
// Solidity: function listSupportedAssets() view returns(address[])
func (_UsdxSales *UsdxSalesCallerSession) ListSupportedAssets() ([]common.Address, error) {
	return _UsdxSales.Contract.ListSupportedAssets(&_UsdxSales.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_UsdxSales *UsdxSalesCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _UsdxSales.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_UsdxSales *UsdxSalesSession) Owner() (common.Address, error) {
	return _UsdxSales.Contract.Owner(&_UsdxSales.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_UsdxSales *UsdxSalesCallerSession) Owner() (common.Address, error) {
	return _UsdxSales.Contract.Owner(&_UsdxSales.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_UsdxSales *UsdxSalesCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _UsdxSales.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_UsdxSales *UsdxSalesSession) Paused() (bool, error) {
	return _UsdxSales.Contract.Paused(&_UsdxSales.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_UsdxSales *UsdxSalesCallerSession) Paused() (bool, error) {
	return _UsdxSales.Contract.Paused(&_UsdxSales.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_UsdxSales *UsdxSalesCaller) PendingOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _UsdxSales.contract.Call(opts, &out, "pendingOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_UsdxSales *UsdxSalesSession) PendingOwner() (common.Address, error) {
	return _UsdxSales.Contract.PendingOwner(&_UsdxSales.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_UsdxSales *UsdxSalesCallerSession) PendingOwner() (common.Address, error) {
	return _UsdxSales.Contract.PendingOwner(&_UsdxSales.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_UsdxSales *UsdxSalesCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _UsdxSales.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_UsdxSales *UsdxSalesSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _UsdxSales.Contract.SupportsInterface(&_UsdxSales.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_UsdxSales *UsdxSalesCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _UsdxSales.Contract.SupportsInterface(&_UsdxSales.CallOpts, interfaceId)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_UsdxSales *UsdxSalesTransactor) AcceptOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _UsdxSales.contract.Transact(opts, "acceptOwnership")
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_UsdxSales *UsdxSalesSession) AcceptOwnership() (*types.Transaction, error) {
	return _UsdxSales.Contract.AcceptOwnership(&_UsdxSales.TransactOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_UsdxSales *UsdxSalesTransactorSession) AcceptOwnership() (*types.Transaction, error) {
	return _UsdxSales.Contract.AcceptOwnership(&_UsdxSales.TransactOpts)
}

// AddCustodianAddress is a paid mutator transaction binding the contract method 0x4be7a64b.
//
// Solidity: function addCustodianAddress(address custodian) returns()
func (_UsdxSales *UsdxSalesTransactor) AddCustodianAddress(opts *bind.TransactOpts, custodian common.Address) (*types.Transaction, error) {
	return _UsdxSales.contract.Transact(opts, "addCustodianAddress", custodian)
}

// AddCustodianAddress is a paid mutator transaction binding the contract method 0x4be7a64b.
//
// Solidity: function addCustodianAddress(address custodian) returns()
func (_UsdxSales *UsdxSalesSession) AddCustodianAddress(custodian common.Address) (*types.Transaction, error) {
	return _UsdxSales.Contract.AddCustodianAddress(&_UsdxSales.TransactOpts, custodian)
}

// AddCustodianAddress is a paid mutator transaction binding the contract method 0x4be7a64b.
//
// Solidity: function addCustodianAddress(address custodian) returns()
func (_UsdxSales *UsdxSalesTransactorSession) AddCustodianAddress(custodian common.Address) (*types.Transaction, error) {
	return _UsdxSales.Contract.AddCustodianAddress(&_UsdxSales.TransactOpts, custodian)
}

// AddSupportedAsset is a paid mutator transaction binding the contract method 0xfac09e87.
//
// Solidity: function addSupportedAsset(address asset) returns()
func (_UsdxSales *UsdxSalesTransactor) AddSupportedAsset(opts *bind.TransactOpts, asset common.Address) (*types.Transaction, error) {
	return _UsdxSales.contract.Transact(opts, "addSupportedAsset", asset)
}

// AddSupportedAsset is a paid mutator transaction binding the contract method 0xfac09e87.
//
// Solidity: function addSupportedAsset(address asset) returns()
func (_UsdxSales *UsdxSalesSession) AddSupportedAsset(asset common.Address) (*types.Transaction, error) {
	return _UsdxSales.Contract.AddSupportedAsset(&_UsdxSales.TransactOpts, asset)
}

// AddSupportedAsset is a paid mutator transaction binding the contract method 0xfac09e87.
//
// Solidity: function addSupportedAsset(address asset) returns()
func (_UsdxSales *UsdxSalesTransactorSession) AddSupportedAsset(asset common.Address) (*types.Transaction, error) {
	return _UsdxSales.Contract.AddSupportedAsset(&_UsdxSales.TransactOpts, asset)
}

// Buy is a paid mutator transaction binding the contract method 0xdb61c76e.
//
// Solidity: function buy(address _collateralAsset, uint256 _collateralAmount, address _custodianAddress) returns()
func (_UsdxSales *UsdxSalesTransactor) Buy(opts *bind.TransactOpts, _collateralAsset common.Address, _collateralAmount *big.Int, _custodianAddress common.Address) (*types.Transaction, error) {
	return _UsdxSales.contract.Transact(opts, "buy", _collateralAsset, _collateralAmount, _custodianAddress)
}

// Buy is a paid mutator transaction binding the contract method 0xdb61c76e.
//
// Solidity: function buy(address _collateralAsset, uint256 _collateralAmount, address _custodianAddress) returns()
func (_UsdxSales *UsdxSalesSession) Buy(_collateralAsset common.Address, _collateralAmount *big.Int, _custodianAddress common.Address) (*types.Transaction, error) {
	return _UsdxSales.Contract.Buy(&_UsdxSales.TransactOpts, _collateralAsset, _collateralAmount, _custodianAddress)
}

// Buy is a paid mutator transaction binding the contract method 0xdb61c76e.
//
// Solidity: function buy(address _collateralAsset, uint256 _collateralAmount, address _custodianAddress) returns()
func (_UsdxSales *UsdxSalesTransactorSession) Buy(_collateralAsset common.Address, _collateralAmount *big.Int, _custodianAddress common.Address) (*types.Transaction, error) {
	return _UsdxSales.Contract.Buy(&_UsdxSales.TransactOpts, _collateralAsset, _collateralAmount, _custodianAddress)
}

// BuyWithPermit is a paid mutator transaction binding the contract method 0x008fbe5e.
//
// Solidity: function buyWithPermit(address _collateralAsset, uint256 _collateralAmount, address _custodianAddress, uint256 _deadline, uint8 _permitV, bytes32 _permitR, bytes32 _permitS) returns()
func (_UsdxSales *UsdxSalesTransactor) BuyWithPermit(opts *bind.TransactOpts, _collateralAsset common.Address, _collateralAmount *big.Int, _custodianAddress common.Address, _deadline *big.Int, _permitV uint8, _permitR [32]byte, _permitS [32]byte) (*types.Transaction, error) {
	return _UsdxSales.contract.Transact(opts, "buyWithPermit", _collateralAsset, _collateralAmount, _custodianAddress, _deadline, _permitV, _permitR, _permitS)
}

// BuyWithPermit is a paid mutator transaction binding the contract method 0x008fbe5e.
//
// Solidity: function buyWithPermit(address _collateralAsset, uint256 _collateralAmount, address _custodianAddress, uint256 _deadline, uint8 _permitV, bytes32 _permitR, bytes32 _permitS) returns()
func (_UsdxSales *UsdxSalesSession) BuyWithPermit(_collateralAsset common.Address, _collateralAmount *big.Int, _custodianAddress common.Address, _deadline *big.Int, _permitV uint8, _permitR [32]byte, _permitS [32]byte) (*types.Transaction, error) {
	return _UsdxSales.Contract.BuyWithPermit(&_UsdxSales.TransactOpts, _collateralAsset, _collateralAmount, _custodianAddress, _deadline, _permitV, _permitR, _permitS)
}

// BuyWithPermit is a paid mutator transaction binding the contract method 0x008fbe5e.
//
// Solidity: function buyWithPermit(address _collateralAsset, uint256 _collateralAmount, address _custodianAddress, uint256 _deadline, uint8 _permitV, bytes32 _permitR, bytes32 _permitS) returns()
func (_UsdxSales *UsdxSalesTransactorSession) BuyWithPermit(_collateralAsset common.Address, _collateralAmount *big.Int, _custodianAddress common.Address, _deadline *big.Int, _permitV uint8, _permitR [32]byte, _permitS [32]byte) (*types.Transaction, error) {
	return _UsdxSales.Contract.BuyWithPermit(&_UsdxSales.TransactOpts, _collateralAsset, _collateralAmount, _custodianAddress, _deadline, _permitV, _permitR, _permitS)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_UsdxSales *UsdxSalesTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _UsdxSales.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_UsdxSales *UsdxSalesSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _UsdxSales.Contract.GrantRole(&_UsdxSales.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_UsdxSales *UsdxSalesTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _UsdxSales.Contract.GrantRole(&_UsdxSales.TransactOpts, role, account)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_UsdxSales *UsdxSalesTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _UsdxSales.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_UsdxSales *UsdxSalesSession) Pause() (*types.Transaction, error) {
	return _UsdxSales.Contract.Pause(&_UsdxSales.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_UsdxSales *UsdxSalesTransactorSession) Pause() (*types.Transaction, error) {
	return _UsdxSales.Contract.Pause(&_UsdxSales.TransactOpts)
}

// RemoveCustodianAddress is a paid mutator transaction binding the contract method 0x4ba87af9.
//
// Solidity: function removeCustodianAddress(address custodian) returns()
func (_UsdxSales *UsdxSalesTransactor) RemoveCustodianAddress(opts *bind.TransactOpts, custodian common.Address) (*types.Transaction, error) {
	return _UsdxSales.contract.Transact(opts, "removeCustodianAddress", custodian)
}

// RemoveCustodianAddress is a paid mutator transaction binding the contract method 0x4ba87af9.
//
// Solidity: function removeCustodianAddress(address custodian) returns()
func (_UsdxSales *UsdxSalesSession) RemoveCustodianAddress(custodian common.Address) (*types.Transaction, error) {
	return _UsdxSales.Contract.RemoveCustodianAddress(&_UsdxSales.TransactOpts, custodian)
}

// RemoveCustodianAddress is a paid mutator transaction binding the contract method 0x4ba87af9.
//
// Solidity: function removeCustodianAddress(address custodian) returns()
func (_UsdxSales *UsdxSalesTransactorSession) RemoveCustodianAddress(custodian common.Address) (*types.Transaction, error) {
	return _UsdxSales.Contract.RemoveCustodianAddress(&_UsdxSales.TransactOpts, custodian)
}

// RemoveSupportedAsset is a paid mutator transaction binding the contract method 0x1c46bc6f.
//
// Solidity: function removeSupportedAsset(address asset) returns()
func (_UsdxSales *UsdxSalesTransactor) RemoveSupportedAsset(opts *bind.TransactOpts, asset common.Address) (*types.Transaction, error) {
	return _UsdxSales.contract.Transact(opts, "removeSupportedAsset", asset)
}

// RemoveSupportedAsset is a paid mutator transaction binding the contract method 0x1c46bc6f.
//
// Solidity: function removeSupportedAsset(address asset) returns()
func (_UsdxSales *UsdxSalesSession) RemoveSupportedAsset(asset common.Address) (*types.Transaction, error) {
	return _UsdxSales.Contract.RemoveSupportedAsset(&_UsdxSales.TransactOpts, asset)
}

// RemoveSupportedAsset is a paid mutator transaction binding the contract method 0x1c46bc6f.
//
// Solidity: function removeSupportedAsset(address asset) returns()
func (_UsdxSales *UsdxSalesTransactorSession) RemoveSupportedAsset(asset common.Address) (*types.Transaction, error) {
	return _UsdxSales.Contract.RemoveSupportedAsset(&_UsdxSales.TransactOpts, asset)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_UsdxSales *UsdxSalesTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _UsdxSales.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_UsdxSales *UsdxSalesSession) RenounceOwnership() (*types.Transaction, error) {
	return _UsdxSales.Contract.RenounceOwnership(&_UsdxSales.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_UsdxSales *UsdxSalesTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _UsdxSales.Contract.RenounceOwnership(&_UsdxSales.TransactOpts)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_UsdxSales *UsdxSalesTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _UsdxSales.contract.Transact(opts, "renounceRole", role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_UsdxSales *UsdxSalesSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _UsdxSales.Contract.RenounceRole(&_UsdxSales.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_UsdxSales *UsdxSalesTransactorSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _UsdxSales.Contract.RenounceRole(&_UsdxSales.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_UsdxSales *UsdxSalesTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _UsdxSales.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_UsdxSales *UsdxSalesSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _UsdxSales.Contract.RevokeRole(&_UsdxSales.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_UsdxSales *UsdxSalesTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _UsdxSales.Contract.RevokeRole(&_UsdxSales.TransactOpts, role, account)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_UsdxSales *UsdxSalesTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _UsdxSales.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_UsdxSales *UsdxSalesSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _UsdxSales.Contract.TransferOwnership(&_UsdxSales.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_UsdxSales *UsdxSalesTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _UsdxSales.Contract.TransferOwnership(&_UsdxSales.TransactOpts, newOwner)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_UsdxSales *UsdxSalesTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _UsdxSales.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_UsdxSales *UsdxSalesSession) Unpause() (*types.Transaction, error) {
	return _UsdxSales.Contract.Unpause(&_UsdxSales.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_UsdxSales *UsdxSalesTransactorSession) Unpause() (*types.Transaction, error) {
	return _UsdxSales.Contract.Unpause(&_UsdxSales.TransactOpts)
}

// UpdateFeeRate is a paid mutator transaction binding the contract method 0x7b84fda5.
//
// Solidity: function updateFeeRate(uint256 _rate) returns()
func (_UsdxSales *UsdxSalesTransactor) UpdateFeeRate(opts *bind.TransactOpts, _rate *big.Int) (*types.Transaction, error) {
	return _UsdxSales.contract.Transact(opts, "updateFeeRate", _rate)
}

// UpdateFeeRate is a paid mutator transaction binding the contract method 0x7b84fda5.
//
// Solidity: function updateFeeRate(uint256 _rate) returns()
func (_UsdxSales *UsdxSalesSession) UpdateFeeRate(_rate *big.Int) (*types.Transaction, error) {
	return _UsdxSales.Contract.UpdateFeeRate(&_UsdxSales.TransactOpts, _rate)
}

// UpdateFeeRate is a paid mutator transaction binding the contract method 0x7b84fda5.
//
// Solidity: function updateFeeRate(uint256 _rate) returns()
func (_UsdxSales *UsdxSalesTransactorSession) UpdateFeeRate(_rate *big.Int) (*types.Transaction, error) {
	return _UsdxSales.Contract.UpdateFeeRate(&_UsdxSales.TransactOpts, _rate)
}

// UsdxSalesAssetAddedIterator is returned from FilterAssetAdded and is used to iterate over the raw logs and unpacked data for AssetAdded events raised by the UsdxSales contract.
type UsdxSalesAssetAddedIterator struct {
	Event *UsdxSalesAssetAdded // Event containing the contract specifics and raw log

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
func (it *UsdxSalesAssetAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdxSalesAssetAdded)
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
		it.Event = new(UsdxSalesAssetAdded)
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
func (it *UsdxSalesAssetAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdxSalesAssetAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdxSalesAssetAdded represents a AssetAdded event raised by the UsdxSales contract.
type UsdxSalesAssetAdded struct {
	Asset common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterAssetAdded is a free log retrieval operation binding the contract event 0x0e3c58ebfb2e7465fbb1c32e6b4f40c3c4f5ca77e8218a386aff8617831260d7.
//
// Solidity: event AssetAdded(address indexed asset)
func (_UsdxSales *UsdxSalesFilterer) FilterAssetAdded(opts *bind.FilterOpts, asset []common.Address) (*UsdxSalesAssetAddedIterator, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _UsdxSales.contract.FilterLogs(opts, "AssetAdded", assetRule)
	if err != nil {
		return nil, err
	}
	return &UsdxSalesAssetAddedIterator{contract: _UsdxSales.contract, event: "AssetAdded", logs: logs, sub: sub}, nil
}

// WatchAssetAdded is a free log subscription operation binding the contract event 0x0e3c58ebfb2e7465fbb1c32e6b4f40c3c4f5ca77e8218a386aff8617831260d7.
//
// Solidity: event AssetAdded(address indexed asset)
func (_UsdxSales *UsdxSalesFilterer) WatchAssetAdded(opts *bind.WatchOpts, sink chan<- *UsdxSalesAssetAdded, asset []common.Address) (event.Subscription, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _UsdxSales.contract.WatchLogs(opts, "AssetAdded", assetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdxSalesAssetAdded)
				if err := _UsdxSales.contract.UnpackLog(event, "AssetAdded", log); err != nil {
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

// ParseAssetAdded is a log parse operation binding the contract event 0x0e3c58ebfb2e7465fbb1c32e6b4f40c3c4f5ca77e8218a386aff8617831260d7.
//
// Solidity: event AssetAdded(address indexed asset)
func (_UsdxSales *UsdxSalesFilterer) ParseAssetAdded(log types.Log) (*UsdxSalesAssetAdded, error) {
	event := new(UsdxSalesAssetAdded)
	if err := _UsdxSales.contract.UnpackLog(event, "AssetAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdxSalesAssetRemovedIterator is returned from FilterAssetRemoved and is used to iterate over the raw logs and unpacked data for AssetRemoved events raised by the UsdxSales contract.
type UsdxSalesAssetRemovedIterator struct {
	Event *UsdxSalesAssetRemoved // Event containing the contract specifics and raw log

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
func (it *UsdxSalesAssetRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdxSalesAssetRemoved)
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
		it.Event = new(UsdxSalesAssetRemoved)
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
func (it *UsdxSalesAssetRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdxSalesAssetRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdxSalesAssetRemoved represents a AssetRemoved event raised by the UsdxSales contract.
type UsdxSalesAssetRemoved struct {
	Asset common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterAssetRemoved is a free log retrieval operation binding the contract event 0x37803e2125c48ee96c38ddf04e826daf335b0e1603579040fd275aba6d06b6fc.
//
// Solidity: event AssetRemoved(address indexed asset)
func (_UsdxSales *UsdxSalesFilterer) FilterAssetRemoved(opts *bind.FilterOpts, asset []common.Address) (*UsdxSalesAssetRemovedIterator, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _UsdxSales.contract.FilterLogs(opts, "AssetRemoved", assetRule)
	if err != nil {
		return nil, err
	}
	return &UsdxSalesAssetRemovedIterator{contract: _UsdxSales.contract, event: "AssetRemoved", logs: logs, sub: sub}, nil
}

// WatchAssetRemoved is a free log subscription operation binding the contract event 0x37803e2125c48ee96c38ddf04e826daf335b0e1603579040fd275aba6d06b6fc.
//
// Solidity: event AssetRemoved(address indexed asset)
func (_UsdxSales *UsdxSalesFilterer) WatchAssetRemoved(opts *bind.WatchOpts, sink chan<- *UsdxSalesAssetRemoved, asset []common.Address) (event.Subscription, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _UsdxSales.contract.WatchLogs(opts, "AssetRemoved", assetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdxSalesAssetRemoved)
				if err := _UsdxSales.contract.UnpackLog(event, "AssetRemoved", log); err != nil {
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

// ParseAssetRemoved is a log parse operation binding the contract event 0x37803e2125c48ee96c38ddf04e826daf335b0e1603579040fd275aba6d06b6fc.
//
// Solidity: event AssetRemoved(address indexed asset)
func (_UsdxSales *UsdxSalesFilterer) ParseAssetRemoved(log types.Log) (*UsdxSalesAssetRemoved, error) {
	event := new(UsdxSalesAssetRemoved)
	if err := _UsdxSales.contract.UnpackLog(event, "AssetRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdxSalesBuySuccessIterator is returned from FilterBuySuccess and is used to iterate over the raw logs and unpacked data for BuySuccess events raised by the UsdxSales contract.
type UsdxSalesBuySuccessIterator struct {
	Event *UsdxSalesBuySuccess // Event containing the contract specifics and raw log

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
func (it *UsdxSalesBuySuccessIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdxSalesBuySuccess)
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
		it.Event = new(UsdxSalesBuySuccess)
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
func (it *UsdxSalesBuySuccessIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdxSalesBuySuccessIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdxSalesBuySuccess represents a BuySuccess event raised by the UsdxSales contract.
type UsdxSalesBuySuccess struct {
	Beneficiary      common.Address
	CollateralAsset  common.Address
	CollateralAmount *big.Int
	UsdxAmount       *big.Int
	FeeAmount        *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterBuySuccess is a free log retrieval operation binding the contract event 0x4b461d9a9aea87b2b40b13df93ed38aab114ba4d0ccef80735d239534532142d.
//
// Solidity: event BuySuccess(address beneficiary, address indexed collateralAsset, uint256 collateralAmount, uint256 usdxAmount, uint256 feeAmount)
func (_UsdxSales *UsdxSalesFilterer) FilterBuySuccess(opts *bind.FilterOpts, collateralAsset []common.Address) (*UsdxSalesBuySuccessIterator, error) {

	var collateralAssetRule []interface{}
	for _, collateralAssetItem := range collateralAsset {
		collateralAssetRule = append(collateralAssetRule, collateralAssetItem)
	}

	logs, sub, err := _UsdxSales.contract.FilterLogs(opts, "BuySuccess", collateralAssetRule)
	if err != nil {
		return nil, err
	}
	return &UsdxSalesBuySuccessIterator{contract: _UsdxSales.contract, event: "BuySuccess", logs: logs, sub: sub}, nil
}

// WatchBuySuccess is a free log subscription operation binding the contract event 0x4b461d9a9aea87b2b40b13df93ed38aab114ba4d0ccef80735d239534532142d.
//
// Solidity: event BuySuccess(address beneficiary, address indexed collateralAsset, uint256 collateralAmount, uint256 usdxAmount, uint256 feeAmount)
func (_UsdxSales *UsdxSalesFilterer) WatchBuySuccess(opts *bind.WatchOpts, sink chan<- *UsdxSalesBuySuccess, collateralAsset []common.Address) (event.Subscription, error) {

	var collateralAssetRule []interface{}
	for _, collateralAssetItem := range collateralAsset {
		collateralAssetRule = append(collateralAssetRule, collateralAssetItem)
	}

	logs, sub, err := _UsdxSales.contract.WatchLogs(opts, "BuySuccess", collateralAssetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdxSalesBuySuccess)
				if err := _UsdxSales.contract.UnpackLog(event, "BuySuccess", log); err != nil {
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

// ParseBuySuccess is a log parse operation binding the contract event 0x4b461d9a9aea87b2b40b13df93ed38aab114ba4d0ccef80735d239534532142d.
//
// Solidity: event BuySuccess(address beneficiary, address indexed collateralAsset, uint256 collateralAmount, uint256 usdxAmount, uint256 feeAmount)
func (_UsdxSales *UsdxSalesFilterer) ParseBuySuccess(log types.Log) (*UsdxSalesBuySuccess, error) {
	event := new(UsdxSalesBuySuccess)
	if err := _UsdxSales.contract.UnpackLog(event, "BuySuccess", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdxSalesCustodianAddressAddedIterator is returned from FilterCustodianAddressAdded and is used to iterate over the raw logs and unpacked data for CustodianAddressAdded events raised by the UsdxSales contract.
type UsdxSalesCustodianAddressAddedIterator struct {
	Event *UsdxSalesCustodianAddressAdded // Event containing the contract specifics and raw log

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
func (it *UsdxSalesCustodianAddressAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdxSalesCustodianAddressAdded)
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
		it.Event = new(UsdxSalesCustodianAddressAdded)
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
func (it *UsdxSalesCustodianAddressAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdxSalesCustodianAddressAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdxSalesCustodianAddressAdded represents a CustodianAddressAdded event raised by the UsdxSales contract.
type UsdxSalesCustodianAddressAdded struct {
	Custodian common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterCustodianAddressAdded is a free log retrieval operation binding the contract event 0xfbd30b5bdd51f5de989170dc23d65aac2de0a6099f5d9d200bc5779d883abcd4.
//
// Solidity: event CustodianAddressAdded(address indexed custodian)
func (_UsdxSales *UsdxSalesFilterer) FilterCustodianAddressAdded(opts *bind.FilterOpts, custodian []common.Address) (*UsdxSalesCustodianAddressAddedIterator, error) {

	var custodianRule []interface{}
	for _, custodianItem := range custodian {
		custodianRule = append(custodianRule, custodianItem)
	}

	logs, sub, err := _UsdxSales.contract.FilterLogs(opts, "CustodianAddressAdded", custodianRule)
	if err != nil {
		return nil, err
	}
	return &UsdxSalesCustodianAddressAddedIterator{contract: _UsdxSales.contract, event: "CustodianAddressAdded", logs: logs, sub: sub}, nil
}

// WatchCustodianAddressAdded is a free log subscription operation binding the contract event 0xfbd30b5bdd51f5de989170dc23d65aac2de0a6099f5d9d200bc5779d883abcd4.
//
// Solidity: event CustodianAddressAdded(address indexed custodian)
func (_UsdxSales *UsdxSalesFilterer) WatchCustodianAddressAdded(opts *bind.WatchOpts, sink chan<- *UsdxSalesCustodianAddressAdded, custodian []common.Address) (event.Subscription, error) {

	var custodianRule []interface{}
	for _, custodianItem := range custodian {
		custodianRule = append(custodianRule, custodianItem)
	}

	logs, sub, err := _UsdxSales.contract.WatchLogs(opts, "CustodianAddressAdded", custodianRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdxSalesCustodianAddressAdded)
				if err := _UsdxSales.contract.UnpackLog(event, "CustodianAddressAdded", log); err != nil {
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

// ParseCustodianAddressAdded is a log parse operation binding the contract event 0xfbd30b5bdd51f5de989170dc23d65aac2de0a6099f5d9d200bc5779d883abcd4.
//
// Solidity: event CustodianAddressAdded(address indexed custodian)
func (_UsdxSales *UsdxSalesFilterer) ParseCustodianAddressAdded(log types.Log) (*UsdxSalesCustodianAddressAdded, error) {
	event := new(UsdxSalesCustodianAddressAdded)
	if err := _UsdxSales.contract.UnpackLog(event, "CustodianAddressAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdxSalesCustodianAddressRemovedIterator is returned from FilterCustodianAddressRemoved and is used to iterate over the raw logs and unpacked data for CustodianAddressRemoved events raised by the UsdxSales contract.
type UsdxSalesCustodianAddressRemovedIterator struct {
	Event *UsdxSalesCustodianAddressRemoved // Event containing the contract specifics and raw log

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
func (it *UsdxSalesCustodianAddressRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdxSalesCustodianAddressRemoved)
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
		it.Event = new(UsdxSalesCustodianAddressRemoved)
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
func (it *UsdxSalesCustodianAddressRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdxSalesCustodianAddressRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdxSalesCustodianAddressRemoved represents a CustodianAddressRemoved event raised by the UsdxSales contract.
type UsdxSalesCustodianAddressRemoved struct {
	Custodian common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterCustodianAddressRemoved is a free log retrieval operation binding the contract event 0x75567811df62a6b68bd5ee394d5808ad7282e19541858be466bc789cad9d4dfb.
//
// Solidity: event CustodianAddressRemoved(address indexed custodian)
func (_UsdxSales *UsdxSalesFilterer) FilterCustodianAddressRemoved(opts *bind.FilterOpts, custodian []common.Address) (*UsdxSalesCustodianAddressRemovedIterator, error) {

	var custodianRule []interface{}
	for _, custodianItem := range custodian {
		custodianRule = append(custodianRule, custodianItem)
	}

	logs, sub, err := _UsdxSales.contract.FilterLogs(opts, "CustodianAddressRemoved", custodianRule)
	if err != nil {
		return nil, err
	}
	return &UsdxSalesCustodianAddressRemovedIterator{contract: _UsdxSales.contract, event: "CustodianAddressRemoved", logs: logs, sub: sub}, nil
}

// WatchCustodianAddressRemoved is a free log subscription operation binding the contract event 0x75567811df62a6b68bd5ee394d5808ad7282e19541858be466bc789cad9d4dfb.
//
// Solidity: event CustodianAddressRemoved(address indexed custodian)
func (_UsdxSales *UsdxSalesFilterer) WatchCustodianAddressRemoved(opts *bind.WatchOpts, sink chan<- *UsdxSalesCustodianAddressRemoved, custodian []common.Address) (event.Subscription, error) {

	var custodianRule []interface{}
	for _, custodianItem := range custodian {
		custodianRule = append(custodianRule, custodianItem)
	}

	logs, sub, err := _UsdxSales.contract.WatchLogs(opts, "CustodianAddressRemoved", custodianRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdxSalesCustodianAddressRemoved)
				if err := _UsdxSales.contract.UnpackLog(event, "CustodianAddressRemoved", log); err != nil {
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

// ParseCustodianAddressRemoved is a log parse operation binding the contract event 0x75567811df62a6b68bd5ee394d5808ad7282e19541858be466bc789cad9d4dfb.
//
// Solidity: event CustodianAddressRemoved(address indexed custodian)
func (_UsdxSales *UsdxSalesFilterer) ParseCustodianAddressRemoved(log types.Log) (*UsdxSalesCustodianAddressRemoved, error) {
	event := new(UsdxSalesCustodianAddressRemoved)
	if err := _UsdxSales.contract.UnpackLog(event, "CustodianAddressRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdxSalesCustodyWalletAddedIterator is returned from FilterCustodyWalletAdded and is used to iterate over the raw logs and unpacked data for CustodyWalletAdded events raised by the UsdxSales contract.
type UsdxSalesCustodyWalletAddedIterator struct {
	Event *UsdxSalesCustodyWalletAdded // Event containing the contract specifics and raw log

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
func (it *UsdxSalesCustodyWalletAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdxSalesCustodyWalletAdded)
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
		it.Event = new(UsdxSalesCustodyWalletAdded)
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
func (it *UsdxSalesCustodyWalletAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdxSalesCustodyWalletAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdxSalesCustodyWalletAdded represents a CustodyWalletAdded event raised by the UsdxSales contract.
type UsdxSalesCustodyWalletAdded struct {
	Wallet common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterCustodyWalletAdded is a free log retrieval operation binding the contract event 0x9b46e6ba2f1ce9747b95144b9e51ab3a0b0a5572c2504004fdfa6192309b4645.
//
// Solidity: event CustodyWalletAdded(address wallet)
func (_UsdxSales *UsdxSalesFilterer) FilterCustodyWalletAdded(opts *bind.FilterOpts) (*UsdxSalesCustodyWalletAddedIterator, error) {

	logs, sub, err := _UsdxSales.contract.FilterLogs(opts, "CustodyWalletAdded")
	if err != nil {
		return nil, err
	}
	return &UsdxSalesCustodyWalletAddedIterator{contract: _UsdxSales.contract, event: "CustodyWalletAdded", logs: logs, sub: sub}, nil
}

// WatchCustodyWalletAdded is a free log subscription operation binding the contract event 0x9b46e6ba2f1ce9747b95144b9e51ab3a0b0a5572c2504004fdfa6192309b4645.
//
// Solidity: event CustodyWalletAdded(address wallet)
func (_UsdxSales *UsdxSalesFilterer) WatchCustodyWalletAdded(opts *bind.WatchOpts, sink chan<- *UsdxSalesCustodyWalletAdded) (event.Subscription, error) {

	logs, sub, err := _UsdxSales.contract.WatchLogs(opts, "CustodyWalletAdded")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdxSalesCustodyWalletAdded)
				if err := _UsdxSales.contract.UnpackLog(event, "CustodyWalletAdded", log); err != nil {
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

// ParseCustodyWalletAdded is a log parse operation binding the contract event 0x9b46e6ba2f1ce9747b95144b9e51ab3a0b0a5572c2504004fdfa6192309b4645.
//
// Solidity: event CustodyWalletAdded(address wallet)
func (_UsdxSales *UsdxSalesFilterer) ParseCustodyWalletAdded(log types.Log) (*UsdxSalesCustodyWalletAdded, error) {
	event := new(UsdxSalesCustodyWalletAdded)
	if err := _UsdxSales.contract.UnpackLog(event, "CustodyWalletAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdxSalesCustodyWalletRemovedIterator is returned from FilterCustodyWalletRemoved and is used to iterate over the raw logs and unpacked data for CustodyWalletRemoved events raised by the UsdxSales contract.
type UsdxSalesCustodyWalletRemovedIterator struct {
	Event *UsdxSalesCustodyWalletRemoved // Event containing the contract specifics and raw log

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
func (it *UsdxSalesCustodyWalletRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdxSalesCustodyWalletRemoved)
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
		it.Event = new(UsdxSalesCustodyWalletRemoved)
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
func (it *UsdxSalesCustodyWalletRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdxSalesCustodyWalletRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdxSalesCustodyWalletRemoved represents a CustodyWalletRemoved event raised by the UsdxSales contract.
type UsdxSalesCustodyWalletRemoved struct {
	Wallet common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterCustodyWalletRemoved is a free log retrieval operation binding the contract event 0x9021e544144d6a7e56e03f150ff1905d12f72b6cec5dc62d14f793c259b00eea.
//
// Solidity: event CustodyWalletRemoved(address wallet)
func (_UsdxSales *UsdxSalesFilterer) FilterCustodyWalletRemoved(opts *bind.FilterOpts) (*UsdxSalesCustodyWalletRemovedIterator, error) {

	logs, sub, err := _UsdxSales.contract.FilterLogs(opts, "CustodyWalletRemoved")
	if err != nil {
		return nil, err
	}
	return &UsdxSalesCustodyWalletRemovedIterator{contract: _UsdxSales.contract, event: "CustodyWalletRemoved", logs: logs, sub: sub}, nil
}

// WatchCustodyWalletRemoved is a free log subscription operation binding the contract event 0x9021e544144d6a7e56e03f150ff1905d12f72b6cec5dc62d14f793c259b00eea.
//
// Solidity: event CustodyWalletRemoved(address wallet)
func (_UsdxSales *UsdxSalesFilterer) WatchCustodyWalletRemoved(opts *bind.WatchOpts, sink chan<- *UsdxSalesCustodyWalletRemoved) (event.Subscription, error) {

	logs, sub, err := _UsdxSales.contract.WatchLogs(opts, "CustodyWalletRemoved")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdxSalesCustodyWalletRemoved)
				if err := _UsdxSales.contract.UnpackLog(event, "CustodyWalletRemoved", log); err != nil {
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

// ParseCustodyWalletRemoved is a log parse operation binding the contract event 0x9021e544144d6a7e56e03f150ff1905d12f72b6cec5dc62d14f793c259b00eea.
//
// Solidity: event CustodyWalletRemoved(address wallet)
func (_UsdxSales *UsdxSalesFilterer) ParseCustodyWalletRemoved(log types.Log) (*UsdxSalesCustodyWalletRemoved, error) {
	event := new(UsdxSalesCustodyWalletRemoved)
	if err := _UsdxSales.contract.UnpackLog(event, "CustodyWalletRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdxSalesOwnershipTransferStartedIterator is returned from FilterOwnershipTransferStarted and is used to iterate over the raw logs and unpacked data for OwnershipTransferStarted events raised by the UsdxSales contract.
type UsdxSalesOwnershipTransferStartedIterator struct {
	Event *UsdxSalesOwnershipTransferStarted // Event containing the contract specifics and raw log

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
func (it *UsdxSalesOwnershipTransferStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdxSalesOwnershipTransferStarted)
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
		it.Event = new(UsdxSalesOwnershipTransferStarted)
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
func (it *UsdxSalesOwnershipTransferStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdxSalesOwnershipTransferStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdxSalesOwnershipTransferStarted represents a OwnershipTransferStarted event raised by the UsdxSales contract.
type UsdxSalesOwnershipTransferStarted struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferStarted is a free log retrieval operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_UsdxSales *UsdxSalesFilterer) FilterOwnershipTransferStarted(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*UsdxSalesOwnershipTransferStartedIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _UsdxSales.contract.FilterLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &UsdxSalesOwnershipTransferStartedIterator{contract: _UsdxSales.contract, event: "OwnershipTransferStarted", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferStarted is a free log subscription operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_UsdxSales *UsdxSalesFilterer) WatchOwnershipTransferStarted(opts *bind.WatchOpts, sink chan<- *UsdxSalesOwnershipTransferStarted, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _UsdxSales.contract.WatchLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdxSalesOwnershipTransferStarted)
				if err := _UsdxSales.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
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

// ParseOwnershipTransferStarted is a log parse operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_UsdxSales *UsdxSalesFilterer) ParseOwnershipTransferStarted(log types.Log) (*UsdxSalesOwnershipTransferStarted, error) {
	event := new(UsdxSalesOwnershipTransferStarted)
	if err := _UsdxSales.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdxSalesOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the UsdxSales contract.
type UsdxSalesOwnershipTransferredIterator struct {
	Event *UsdxSalesOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *UsdxSalesOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdxSalesOwnershipTransferred)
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
		it.Event = new(UsdxSalesOwnershipTransferred)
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
func (it *UsdxSalesOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdxSalesOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdxSalesOwnershipTransferred represents a OwnershipTransferred event raised by the UsdxSales contract.
type UsdxSalesOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_UsdxSales *UsdxSalesFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*UsdxSalesOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _UsdxSales.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &UsdxSalesOwnershipTransferredIterator{contract: _UsdxSales.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_UsdxSales *UsdxSalesFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *UsdxSalesOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _UsdxSales.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdxSalesOwnershipTransferred)
				if err := _UsdxSales.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_UsdxSales *UsdxSalesFilterer) ParseOwnershipTransferred(log types.Log) (*UsdxSalesOwnershipTransferred, error) {
	event := new(UsdxSalesOwnershipTransferred)
	if err := _UsdxSales.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdxSalesPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the UsdxSales contract.
type UsdxSalesPausedIterator struct {
	Event *UsdxSalesPaused // Event containing the contract specifics and raw log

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
func (it *UsdxSalesPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdxSalesPaused)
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
		it.Event = new(UsdxSalesPaused)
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
func (it *UsdxSalesPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdxSalesPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdxSalesPaused represents a Paused event raised by the UsdxSales contract.
type UsdxSalesPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_UsdxSales *UsdxSalesFilterer) FilterPaused(opts *bind.FilterOpts) (*UsdxSalesPausedIterator, error) {

	logs, sub, err := _UsdxSales.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &UsdxSalesPausedIterator{contract: _UsdxSales.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_UsdxSales *UsdxSalesFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *UsdxSalesPaused) (event.Subscription, error) {

	logs, sub, err := _UsdxSales.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdxSalesPaused)
				if err := _UsdxSales.contract.UnpackLog(event, "Paused", log); err != nil {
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

// ParsePaused is a log parse operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_UsdxSales *UsdxSalesFilterer) ParsePaused(log types.Log) (*UsdxSalesPaused, error) {
	event := new(UsdxSalesPaused)
	if err := _UsdxSales.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdxSalesRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the UsdxSales contract.
type UsdxSalesRoleAdminChangedIterator struct {
	Event *UsdxSalesRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *UsdxSalesRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdxSalesRoleAdminChanged)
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
		it.Event = new(UsdxSalesRoleAdminChanged)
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
func (it *UsdxSalesRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdxSalesRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdxSalesRoleAdminChanged represents a RoleAdminChanged event raised by the UsdxSales contract.
type UsdxSalesRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_UsdxSales *UsdxSalesFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*UsdxSalesRoleAdminChangedIterator, error) {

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

	logs, sub, err := _UsdxSales.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &UsdxSalesRoleAdminChangedIterator{contract: _UsdxSales.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_UsdxSales *UsdxSalesFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *UsdxSalesRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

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

	logs, sub, err := _UsdxSales.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdxSalesRoleAdminChanged)
				if err := _UsdxSales.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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
func (_UsdxSales *UsdxSalesFilterer) ParseRoleAdminChanged(log types.Log) (*UsdxSalesRoleAdminChanged, error) {
	event := new(UsdxSalesRoleAdminChanged)
	if err := _UsdxSales.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdxSalesRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the UsdxSales contract.
type UsdxSalesRoleGrantedIterator struct {
	Event *UsdxSalesRoleGranted // Event containing the contract specifics and raw log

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
func (it *UsdxSalesRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdxSalesRoleGranted)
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
		it.Event = new(UsdxSalesRoleGranted)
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
func (it *UsdxSalesRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdxSalesRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdxSalesRoleGranted represents a RoleGranted event raised by the UsdxSales contract.
type UsdxSalesRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_UsdxSales *UsdxSalesFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*UsdxSalesRoleGrantedIterator, error) {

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

	logs, sub, err := _UsdxSales.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &UsdxSalesRoleGrantedIterator{contract: _UsdxSales.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_UsdxSales *UsdxSalesFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *UsdxSalesRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _UsdxSales.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdxSalesRoleGranted)
				if err := _UsdxSales.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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
func (_UsdxSales *UsdxSalesFilterer) ParseRoleGranted(log types.Log) (*UsdxSalesRoleGranted, error) {
	event := new(UsdxSalesRoleGranted)
	if err := _UsdxSales.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdxSalesRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the UsdxSales contract.
type UsdxSalesRoleRevokedIterator struct {
	Event *UsdxSalesRoleRevoked // Event containing the contract specifics and raw log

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
func (it *UsdxSalesRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdxSalesRoleRevoked)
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
		it.Event = new(UsdxSalesRoleRevoked)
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
func (it *UsdxSalesRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdxSalesRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdxSalesRoleRevoked represents a RoleRevoked event raised by the UsdxSales contract.
type UsdxSalesRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_UsdxSales *UsdxSalesFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*UsdxSalesRoleRevokedIterator, error) {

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

	logs, sub, err := _UsdxSales.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &UsdxSalesRoleRevokedIterator{contract: _UsdxSales.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_UsdxSales *UsdxSalesFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *UsdxSalesRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _UsdxSales.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdxSalesRoleRevoked)
				if err := _UsdxSales.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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
func (_UsdxSales *UsdxSalesFilterer) ParseRoleRevoked(log types.Log) (*UsdxSalesRoleRevoked, error) {
	event := new(UsdxSalesRoleRevoked)
	if err := _UsdxSales.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdxSalesUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the UsdxSales contract.
type UsdxSalesUnpausedIterator struct {
	Event *UsdxSalesUnpaused // Event containing the contract specifics and raw log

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
func (it *UsdxSalesUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdxSalesUnpaused)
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
		it.Event = new(UsdxSalesUnpaused)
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
func (it *UsdxSalesUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdxSalesUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdxSalesUnpaused represents a Unpaused event raised by the UsdxSales contract.
type UsdxSalesUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_UsdxSales *UsdxSalesFilterer) FilterUnpaused(opts *bind.FilterOpts) (*UsdxSalesUnpausedIterator, error) {

	logs, sub, err := _UsdxSales.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &UsdxSalesUnpausedIterator{contract: _UsdxSales.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_UsdxSales *UsdxSalesFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *UsdxSalesUnpaused) (event.Subscription, error) {

	logs, sub, err := _UsdxSales.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdxSalesUnpaused)
				if err := _UsdxSales.contract.UnpackLog(event, "Unpaused", log); err != nil {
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

// ParseUnpaused is a log parse operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_UsdxSales *UsdxSalesFilterer) ParseUnpaused(log types.Log) (*UsdxSalesUnpaused, error) {
	event := new(UsdxSalesUnpaused)
	if err := _UsdxSales.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdxSalesUpdateBuyStatusIterator is returned from FilterUpdateBuyStatus and is used to iterate over the raw logs and unpacked data for UpdateBuyStatus events raised by the UsdxSales contract.
type UsdxSalesUpdateBuyStatusIterator struct {
	Event *UsdxSalesUpdateBuyStatus // Event containing the contract specifics and raw log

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
func (it *UsdxSalesUpdateBuyStatusIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdxSalesUpdateBuyStatus)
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
		it.Event = new(UsdxSalesUpdateBuyStatus)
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
func (it *UsdxSalesUpdateBuyStatusIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdxSalesUpdateBuyStatusIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdxSalesUpdateBuyStatus represents a UpdateBuyStatus event raised by the UsdxSales contract.
type UsdxSalesUpdateBuyStatus struct {
	OldStatus bool
	NewStatus bool
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterUpdateBuyStatus is a free log retrieval operation binding the contract event 0x3a5560a8c62f8ebf0b55397a0737d27e521c896b1a15100c5acb039e623e6ea3.
//
// Solidity: event UpdateBuyStatus(bool oldStatus, bool newStatus)
func (_UsdxSales *UsdxSalesFilterer) FilterUpdateBuyStatus(opts *bind.FilterOpts) (*UsdxSalesUpdateBuyStatusIterator, error) {

	logs, sub, err := _UsdxSales.contract.FilterLogs(opts, "UpdateBuyStatus")
	if err != nil {
		return nil, err
	}
	return &UsdxSalesUpdateBuyStatusIterator{contract: _UsdxSales.contract, event: "UpdateBuyStatus", logs: logs, sub: sub}, nil
}

// WatchUpdateBuyStatus is a free log subscription operation binding the contract event 0x3a5560a8c62f8ebf0b55397a0737d27e521c896b1a15100c5acb039e623e6ea3.
//
// Solidity: event UpdateBuyStatus(bool oldStatus, bool newStatus)
func (_UsdxSales *UsdxSalesFilterer) WatchUpdateBuyStatus(opts *bind.WatchOpts, sink chan<- *UsdxSalesUpdateBuyStatus) (event.Subscription, error) {

	logs, sub, err := _UsdxSales.contract.WatchLogs(opts, "UpdateBuyStatus")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdxSalesUpdateBuyStatus)
				if err := _UsdxSales.contract.UnpackLog(event, "UpdateBuyStatus", log); err != nil {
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

// ParseUpdateBuyStatus is a log parse operation binding the contract event 0x3a5560a8c62f8ebf0b55397a0737d27e521c896b1a15100c5acb039e623e6ea3.
//
// Solidity: event UpdateBuyStatus(bool oldStatus, bool newStatus)
func (_UsdxSales *UsdxSalesFilterer) ParseUpdateBuyStatus(log types.Log) (*UsdxSalesUpdateBuyStatus, error) {
	event := new(UsdxSalesUpdateBuyStatus)
	if err := _UsdxSales.contract.UnpackLog(event, "UpdateBuyStatus", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdxSalesUpdateFeeRateIterator is returned from FilterUpdateFeeRate and is used to iterate over the raw logs and unpacked data for UpdateFeeRate events raised by the UsdxSales contract.
type UsdxSalesUpdateFeeRateIterator struct {
	Event *UsdxSalesUpdateFeeRate // Event containing the contract specifics and raw log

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
func (it *UsdxSalesUpdateFeeRateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdxSalesUpdateFeeRate)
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
		it.Event = new(UsdxSalesUpdateFeeRate)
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
func (it *UsdxSalesUpdateFeeRateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdxSalesUpdateFeeRateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdxSalesUpdateFeeRate represents a UpdateFeeRate event raised by the UsdxSales contract.
type UsdxSalesUpdateFeeRate struct {
	OldFeeRate *big.Int
	NewFeeRate *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterUpdateFeeRate is a free log retrieval operation binding the contract event 0x8d10d6dd6545b059182e4bf9534308bf75d7de65cdd8a68c12b7b74f139e58ae.
//
// Solidity: event UpdateFeeRate(uint256 oldFeeRate, uint256 newFeeRate)
func (_UsdxSales *UsdxSalesFilterer) FilterUpdateFeeRate(opts *bind.FilterOpts) (*UsdxSalesUpdateFeeRateIterator, error) {

	logs, sub, err := _UsdxSales.contract.FilterLogs(opts, "UpdateFeeRate")
	if err != nil {
		return nil, err
	}
	return &UsdxSalesUpdateFeeRateIterator{contract: _UsdxSales.contract, event: "UpdateFeeRate", logs: logs, sub: sub}, nil
}

// WatchUpdateFeeRate is a free log subscription operation binding the contract event 0x8d10d6dd6545b059182e4bf9534308bf75d7de65cdd8a68c12b7b74f139e58ae.
//
// Solidity: event UpdateFeeRate(uint256 oldFeeRate, uint256 newFeeRate)
func (_UsdxSales *UsdxSalesFilterer) WatchUpdateFeeRate(opts *bind.WatchOpts, sink chan<- *UsdxSalesUpdateFeeRate) (event.Subscription, error) {

	logs, sub, err := _UsdxSales.contract.WatchLogs(opts, "UpdateFeeRate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdxSalesUpdateFeeRate)
				if err := _UsdxSales.contract.UnpackLog(event, "UpdateFeeRate", log); err != nil {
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

// ParseUpdateFeeRate is a log parse operation binding the contract event 0x8d10d6dd6545b059182e4bf9534308bf75d7de65cdd8a68c12b7b74f139e58ae.
//
// Solidity: event UpdateFeeRate(uint256 oldFeeRate, uint256 newFeeRate)
func (_UsdxSales *UsdxSalesFilterer) ParseUpdateFeeRate(log types.Log) (*UsdxSalesUpdateFeeRate, error) {
	event := new(UsdxSalesUpdateFeeRate)
	if err := _UsdxSales.contract.UnpackLog(event, "UpdateFeeRate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
