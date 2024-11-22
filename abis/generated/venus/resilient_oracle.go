// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package venus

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

// ResilientOracleTokenConfig is an auto generated low-level Go binding around an user-defined struct.
type ResilientOracleTokenConfig struct {
	Asset                 common.Address
	Oracles               [3]common.Address
	EnableFlagsForOracles [3]bool
}

// ResilientOracleMetaData contains all meta data concerning the ResilientOracle contract.
var ResilientOracleMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"vBnbAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"vaiAddress\",\"type\":\"address\"},{\"internalType\":\"contractBoundValidatorInterface\",\"name\":\"_boundValidator\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"calledContract\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"methodSignature\",\"type\":\"string\"}],\"name\":\"Unauthorized\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldAccessControlManager\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newAccessControlManager\",\"type\":\"address\"}],\"name\":\"NewAccessControlManager\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"role\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bool\",\"name\":\"enable\",\"type\":\"bool\"}],\"name\":\"OracleEnabled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oracle\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"role\",\"type\":\"uint256\"}],\"name\":\"OracleSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"mainOracle\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pivotOracle\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"fallbackOracle\",\"type\":\"address\"}],\"name\":\"TokenConfigAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"BNB_ADDR\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"INVALID_PRICE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"accessControlManager\",\"outputs\":[{\"internalType\":\"contractIAccessControlManagerV8\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"boundValidator\",\"outputs\":[{\"internalType\":\"contractBoundValidatorInterface\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"internalType\":\"enumResilientOracle.OracleRole\",\"name\":\"role\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"enable\",\"type\":\"bool\"}],\"name\":\"enableOracle\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"internalType\":\"enumResilientOracle.OracleRole\",\"name\":\"role\",\"type\":\"uint8\"}],\"name\":\"getOracle\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"oracle\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"enabled\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"getPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"getTokenConfig\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"internalType\":\"address[3]\",\"name\":\"oracles\",\"type\":\"address[3]\"},{\"internalType\":\"bool[3]\",\"name\":\"enableFlagsForOracles\",\"type\":\"bool[3]\"}],\"internalType\":\"structResilientOracle.TokenConfig\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"vToken\",\"type\":\"address\"}],\"name\":\"getUnderlyingPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"accessControlManager_\",\"type\":\"address\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"accessControlManager_\",\"type\":\"address\"}],\"name\":\"setAccessControlManager\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"oracle\",\"type\":\"address\"},{\"internalType\":\"enumResilientOracle.OracleRole\",\"name\":\"role\",\"type\":\"uint8\"}],\"name\":\"setOracle\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"internalType\":\"address[3]\",\"name\":\"oracles\",\"type\":\"address[3]\"},{\"internalType\":\"bool[3]\",\"name\":\"enableFlagsForOracles\",\"type\":\"bool[3]\"}],\"internalType\":\"structResilientOracle.TokenConfig\",\"name\":\"tokenConfig\",\"type\":\"tuple\"}],\"name\":\"setTokenConfig\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"internalType\":\"address[3]\",\"name\":\"oracles\",\"type\":\"address[3]\"},{\"internalType\":\"bool[3]\",\"name\":\"enableFlagsForOracles\",\"type\":\"bool[3]\"}],\"internalType\":\"structResilientOracle.TokenConfig[]\",\"name\":\"tokenConfigs_\",\"type\":\"tuple[]\"}],\"name\":\"setTokenConfigs\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"updateAssetPrice\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"vToken\",\"type\":\"address\"}],\"name\":\"updatePrice\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vBnb\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vai\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// ResilientOracleABI is the input ABI used to generate the binding from.
// Deprecated: Use ResilientOracleMetaData.ABI instead.
var ResilientOracleABI = ResilientOracleMetaData.ABI

// ResilientOracle is an auto generated Go binding around an Ethereum contract.
type ResilientOracle struct {
	ResilientOracleCaller     // Read-only binding to the contract
	ResilientOracleTransactor // Write-only binding to the contract
	ResilientOracleFilterer   // Log filterer for contract events
}

// ResilientOracleCaller is an auto generated read-only Go binding around an Ethereum contract.
type ResilientOracleCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ResilientOracleTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ResilientOracleTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ResilientOracleFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ResilientOracleFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ResilientOracleSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ResilientOracleSession struct {
	Contract     *ResilientOracle  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ResilientOracleCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ResilientOracleCallerSession struct {
	Contract *ResilientOracleCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// ResilientOracleTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ResilientOracleTransactorSession struct {
	Contract     *ResilientOracleTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// ResilientOracleRaw is an auto generated low-level Go binding around an Ethereum contract.
type ResilientOracleRaw struct {
	Contract *ResilientOracle // Generic contract binding to access the raw methods on
}

// ResilientOracleCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ResilientOracleCallerRaw struct {
	Contract *ResilientOracleCaller // Generic read-only contract binding to access the raw methods on
}

// ResilientOracleTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ResilientOracleTransactorRaw struct {
	Contract *ResilientOracleTransactor // Generic write-only contract binding to access the raw methods on
}

// NewResilientOracle creates a new instance of ResilientOracle, bound to a specific deployed contract.
func NewResilientOracle(address common.Address, backend bind.ContractBackend) (*ResilientOracle, error) {
	contract, err := bindResilientOracle(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ResilientOracle{ResilientOracleCaller: ResilientOracleCaller{contract: contract}, ResilientOracleTransactor: ResilientOracleTransactor{contract: contract}, ResilientOracleFilterer: ResilientOracleFilterer{contract: contract}}, nil
}

// NewResilientOracleCaller creates a new read-only instance of ResilientOracle, bound to a specific deployed contract.
func NewResilientOracleCaller(address common.Address, caller bind.ContractCaller) (*ResilientOracleCaller, error) {
	contract, err := bindResilientOracle(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ResilientOracleCaller{contract: contract}, nil
}

// NewResilientOracleTransactor creates a new write-only instance of ResilientOracle, bound to a specific deployed contract.
func NewResilientOracleTransactor(address common.Address, transactor bind.ContractTransactor) (*ResilientOracleTransactor, error) {
	contract, err := bindResilientOracle(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ResilientOracleTransactor{contract: contract}, nil
}

// NewResilientOracleFilterer creates a new log filterer instance of ResilientOracle, bound to a specific deployed contract.
func NewResilientOracleFilterer(address common.Address, filterer bind.ContractFilterer) (*ResilientOracleFilterer, error) {
	contract, err := bindResilientOracle(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ResilientOracleFilterer{contract: contract}, nil
}

// bindResilientOracle binds a generic wrapper to an already deployed contract.
func bindResilientOracle(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ResilientOracleMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ResilientOracle *ResilientOracleRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ResilientOracle.Contract.ResilientOracleCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ResilientOracle *ResilientOracleRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ResilientOracle.Contract.ResilientOracleTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ResilientOracle *ResilientOracleRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ResilientOracle.Contract.ResilientOracleTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ResilientOracle *ResilientOracleCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ResilientOracle.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ResilientOracle *ResilientOracleTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ResilientOracle.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ResilientOracle *ResilientOracleTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ResilientOracle.Contract.contract.Transact(opts, method, params...)
}

// BNBADDR is a free data retrieval call binding the contract method 0x3e83b6b8.
//
// Solidity: function BNB_ADDR() view returns(address)
func (_ResilientOracle *ResilientOracleCaller) BNBADDR(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ResilientOracle.contract.Call(opts, &out, "BNB_ADDR")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BNBADDR is a free data retrieval call binding the contract method 0x3e83b6b8.
//
// Solidity: function BNB_ADDR() view returns(address)
func (_ResilientOracle *ResilientOracleSession) BNBADDR() (common.Address, error) {
	return _ResilientOracle.Contract.BNBADDR(&_ResilientOracle.CallOpts)
}

// BNBADDR is a free data retrieval call binding the contract method 0x3e83b6b8.
//
// Solidity: function BNB_ADDR() view returns(address)
func (_ResilientOracle *ResilientOracleCallerSession) BNBADDR() (common.Address, error) {
	return _ResilientOracle.Contract.BNBADDR(&_ResilientOracle.CallOpts)
}

// INVALIDPRICE is a free data retrieval call binding the contract method 0x4bf39cba.
//
// Solidity: function INVALID_PRICE() view returns(uint256)
func (_ResilientOracle *ResilientOracleCaller) INVALIDPRICE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ResilientOracle.contract.Call(opts, &out, "INVALID_PRICE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// INVALIDPRICE is a free data retrieval call binding the contract method 0x4bf39cba.
//
// Solidity: function INVALID_PRICE() view returns(uint256)
func (_ResilientOracle *ResilientOracleSession) INVALIDPRICE() (*big.Int, error) {
	return _ResilientOracle.Contract.INVALIDPRICE(&_ResilientOracle.CallOpts)
}

// INVALIDPRICE is a free data retrieval call binding the contract method 0x4bf39cba.
//
// Solidity: function INVALID_PRICE() view returns(uint256)
func (_ResilientOracle *ResilientOracleCallerSession) INVALIDPRICE() (*big.Int, error) {
	return _ResilientOracle.Contract.INVALIDPRICE(&_ResilientOracle.CallOpts)
}

// AccessControlManager is a free data retrieval call binding the contract method 0xb4a0bdf3.
//
// Solidity: function accessControlManager() view returns(address)
func (_ResilientOracle *ResilientOracleCaller) AccessControlManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ResilientOracle.contract.Call(opts, &out, "accessControlManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AccessControlManager is a free data retrieval call binding the contract method 0xb4a0bdf3.
//
// Solidity: function accessControlManager() view returns(address)
func (_ResilientOracle *ResilientOracleSession) AccessControlManager() (common.Address, error) {
	return _ResilientOracle.Contract.AccessControlManager(&_ResilientOracle.CallOpts)
}

// AccessControlManager is a free data retrieval call binding the contract method 0xb4a0bdf3.
//
// Solidity: function accessControlManager() view returns(address)
func (_ResilientOracle *ResilientOracleCallerSession) AccessControlManager() (common.Address, error) {
	return _ResilientOracle.Contract.AccessControlManager(&_ResilientOracle.CallOpts)
}

// BoundValidator is a free data retrieval call binding the contract method 0x33d33494.
//
// Solidity: function boundValidator() view returns(address)
func (_ResilientOracle *ResilientOracleCaller) BoundValidator(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ResilientOracle.contract.Call(opts, &out, "boundValidator")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BoundValidator is a free data retrieval call binding the contract method 0x33d33494.
//
// Solidity: function boundValidator() view returns(address)
func (_ResilientOracle *ResilientOracleSession) BoundValidator() (common.Address, error) {
	return _ResilientOracle.Contract.BoundValidator(&_ResilientOracle.CallOpts)
}

// BoundValidator is a free data retrieval call binding the contract method 0x33d33494.
//
// Solidity: function boundValidator() view returns(address)
func (_ResilientOracle *ResilientOracleCallerSession) BoundValidator() (common.Address, error) {
	return _ResilientOracle.Contract.BoundValidator(&_ResilientOracle.CallOpts)
}

// GetOracle is a free data retrieval call binding the contract method 0x8b855da4.
//
// Solidity: function getOracle(address asset, uint8 role) view returns(address oracle, bool enabled)
func (_ResilientOracle *ResilientOracleCaller) GetOracle(opts *bind.CallOpts, asset common.Address, role uint8) (struct {
	Oracle  common.Address
	Enabled bool
}, error) {
	var out []interface{}
	err := _ResilientOracle.contract.Call(opts, &out, "getOracle", asset, role)

	outstruct := new(struct {
		Oracle  common.Address
		Enabled bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Oracle = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Enabled = *abi.ConvertType(out[1], new(bool)).(*bool)

	return *outstruct, err

}

// GetOracle is a free data retrieval call binding the contract method 0x8b855da4.
//
// Solidity: function getOracle(address asset, uint8 role) view returns(address oracle, bool enabled)
func (_ResilientOracle *ResilientOracleSession) GetOracle(asset common.Address, role uint8) (struct {
	Oracle  common.Address
	Enabled bool
}, error) {
	return _ResilientOracle.Contract.GetOracle(&_ResilientOracle.CallOpts, asset, role)
}

// GetOracle is a free data retrieval call binding the contract method 0x8b855da4.
//
// Solidity: function getOracle(address asset, uint8 role) view returns(address oracle, bool enabled)
func (_ResilientOracle *ResilientOracleCallerSession) GetOracle(asset common.Address, role uint8) (struct {
	Oracle  common.Address
	Enabled bool
}, error) {
	return _ResilientOracle.Contract.GetOracle(&_ResilientOracle.CallOpts, asset, role)
}

// GetPrice is a free data retrieval call binding the contract method 0x41976e09.
//
// Solidity: function getPrice(address asset) view returns(uint256)
func (_ResilientOracle *ResilientOracleCaller) GetPrice(opts *bind.CallOpts, asset common.Address) (*big.Int, error) {
	var out []interface{}
	err := _ResilientOracle.contract.Call(opts, &out, "getPrice", asset)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPrice is a free data retrieval call binding the contract method 0x41976e09.
//
// Solidity: function getPrice(address asset) view returns(uint256)
func (_ResilientOracle *ResilientOracleSession) GetPrice(asset common.Address) (*big.Int, error) {
	return _ResilientOracle.Contract.GetPrice(&_ResilientOracle.CallOpts, asset)
}

// GetPrice is a free data retrieval call binding the contract method 0x41976e09.
//
// Solidity: function getPrice(address asset) view returns(uint256)
func (_ResilientOracle *ResilientOracleCallerSession) GetPrice(asset common.Address) (*big.Int, error) {
	return _ResilientOracle.Contract.GetPrice(&_ResilientOracle.CallOpts, asset)
}

// GetTokenConfig is a free data retrieval call binding the contract method 0xcb67e3b1.
//
// Solidity: function getTokenConfig(address asset) view returns((address,address[3],bool[3]))
func (_ResilientOracle *ResilientOracleCaller) GetTokenConfig(opts *bind.CallOpts, asset common.Address) (ResilientOracleTokenConfig, error) {
	var out []interface{}
	err := _ResilientOracle.contract.Call(opts, &out, "getTokenConfig", asset)

	if err != nil {
		return *new(ResilientOracleTokenConfig), err
	}

	out0 := *abi.ConvertType(out[0], new(ResilientOracleTokenConfig)).(*ResilientOracleTokenConfig)

	return out0, err

}

// GetTokenConfig is a free data retrieval call binding the contract method 0xcb67e3b1.
//
// Solidity: function getTokenConfig(address asset) view returns((address,address[3],bool[3]))
func (_ResilientOracle *ResilientOracleSession) GetTokenConfig(asset common.Address) (ResilientOracleTokenConfig, error) {
	return _ResilientOracle.Contract.GetTokenConfig(&_ResilientOracle.CallOpts, asset)
}

// GetTokenConfig is a free data retrieval call binding the contract method 0xcb67e3b1.
//
// Solidity: function getTokenConfig(address asset) view returns((address,address[3],bool[3]))
func (_ResilientOracle *ResilientOracleCallerSession) GetTokenConfig(asset common.Address) (ResilientOracleTokenConfig, error) {
	return _ResilientOracle.Contract.GetTokenConfig(&_ResilientOracle.CallOpts, asset)
}

// GetUnderlyingPrice is a free data retrieval call binding the contract method 0xfc57d4df.
//
// Solidity: function getUnderlyingPrice(address vToken) view returns(uint256)
func (_ResilientOracle *ResilientOracleCaller) GetUnderlyingPrice(opts *bind.CallOpts, vToken common.Address) (*big.Int, error) {
	var out []interface{}
	err := _ResilientOracle.contract.Call(opts, &out, "getUnderlyingPrice", vToken)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetUnderlyingPrice is a free data retrieval call binding the contract method 0xfc57d4df.
//
// Solidity: function getUnderlyingPrice(address vToken) view returns(uint256)
func (_ResilientOracle *ResilientOracleSession) GetUnderlyingPrice(vToken common.Address) (*big.Int, error) {
	return _ResilientOracle.Contract.GetUnderlyingPrice(&_ResilientOracle.CallOpts, vToken)
}

// GetUnderlyingPrice is a free data retrieval call binding the contract method 0xfc57d4df.
//
// Solidity: function getUnderlyingPrice(address vToken) view returns(uint256)
func (_ResilientOracle *ResilientOracleCallerSession) GetUnderlyingPrice(vToken common.Address) (*big.Int, error) {
	return _ResilientOracle.Contract.GetUnderlyingPrice(&_ResilientOracle.CallOpts, vToken)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ResilientOracle *ResilientOracleCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ResilientOracle.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ResilientOracle *ResilientOracleSession) Owner() (common.Address, error) {
	return _ResilientOracle.Contract.Owner(&_ResilientOracle.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ResilientOracle *ResilientOracleCallerSession) Owner() (common.Address, error) {
	return _ResilientOracle.Contract.Owner(&_ResilientOracle.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_ResilientOracle *ResilientOracleCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _ResilientOracle.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_ResilientOracle *ResilientOracleSession) Paused() (bool, error) {
	return _ResilientOracle.Contract.Paused(&_ResilientOracle.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_ResilientOracle *ResilientOracleCallerSession) Paused() (bool, error) {
	return _ResilientOracle.Contract.Paused(&_ResilientOracle.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_ResilientOracle *ResilientOracleCaller) PendingOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ResilientOracle.contract.Call(opts, &out, "pendingOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_ResilientOracle *ResilientOracleSession) PendingOwner() (common.Address, error) {
	return _ResilientOracle.Contract.PendingOwner(&_ResilientOracle.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_ResilientOracle *ResilientOracleCallerSession) PendingOwner() (common.Address, error) {
	return _ResilientOracle.Contract.PendingOwner(&_ResilientOracle.CallOpts)
}

// VBnb is a free data retrieval call binding the contract method 0x5ba3792d.
//
// Solidity: function vBnb() view returns(address)
func (_ResilientOracle *ResilientOracleCaller) VBnb(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ResilientOracle.contract.Call(opts, &out, "vBnb")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// VBnb is a free data retrieval call binding the contract method 0x5ba3792d.
//
// Solidity: function vBnb() view returns(address)
func (_ResilientOracle *ResilientOracleSession) VBnb() (common.Address, error) {
	return _ResilientOracle.Contract.VBnb(&_ResilientOracle.CallOpts)
}

// VBnb is a free data retrieval call binding the contract method 0x5ba3792d.
//
// Solidity: function vBnb() view returns(address)
func (_ResilientOracle *ResilientOracleCallerSession) VBnb() (common.Address, error) {
	return _ResilientOracle.Contract.VBnb(&_ResilientOracle.CallOpts)
}

// Vai is a free data retrieval call binding the contract method 0xb62e4c92.
//
// Solidity: function vai() view returns(address)
func (_ResilientOracle *ResilientOracleCaller) Vai(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ResilientOracle.contract.Call(opts, &out, "vai")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Vai is a free data retrieval call binding the contract method 0xb62e4c92.
//
// Solidity: function vai() view returns(address)
func (_ResilientOracle *ResilientOracleSession) Vai() (common.Address, error) {
	return _ResilientOracle.Contract.Vai(&_ResilientOracle.CallOpts)
}

// Vai is a free data retrieval call binding the contract method 0xb62e4c92.
//
// Solidity: function vai() view returns(address)
func (_ResilientOracle *ResilientOracleCallerSession) Vai() (common.Address, error) {
	return _ResilientOracle.Contract.Vai(&_ResilientOracle.CallOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_ResilientOracle *ResilientOracleTransactor) AcceptOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ResilientOracle.contract.Transact(opts, "acceptOwnership")
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_ResilientOracle *ResilientOracleSession) AcceptOwnership() (*types.Transaction, error) {
	return _ResilientOracle.Contract.AcceptOwnership(&_ResilientOracle.TransactOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_ResilientOracle *ResilientOracleTransactorSession) AcceptOwnership() (*types.Transaction, error) {
	return _ResilientOracle.Contract.AcceptOwnership(&_ResilientOracle.TransactOpts)
}

// EnableOracle is a paid mutator transaction binding the contract method 0x4b932b8f.
//
// Solidity: function enableOracle(address asset, uint8 role, bool enable) returns()
func (_ResilientOracle *ResilientOracleTransactor) EnableOracle(opts *bind.TransactOpts, asset common.Address, role uint8, enable bool) (*types.Transaction, error) {
	return _ResilientOracle.contract.Transact(opts, "enableOracle", asset, role, enable)
}

// EnableOracle is a paid mutator transaction binding the contract method 0x4b932b8f.
//
// Solidity: function enableOracle(address asset, uint8 role, bool enable) returns()
func (_ResilientOracle *ResilientOracleSession) EnableOracle(asset common.Address, role uint8, enable bool) (*types.Transaction, error) {
	return _ResilientOracle.Contract.EnableOracle(&_ResilientOracle.TransactOpts, asset, role, enable)
}

// EnableOracle is a paid mutator transaction binding the contract method 0x4b932b8f.
//
// Solidity: function enableOracle(address asset, uint8 role, bool enable) returns()
func (_ResilientOracle *ResilientOracleTransactorSession) EnableOracle(asset common.Address, role uint8, enable bool) (*types.Transaction, error) {
	return _ResilientOracle.Contract.EnableOracle(&_ResilientOracle.TransactOpts, asset, role, enable)
}

// Initialize is a paid mutator transaction binding the contract method 0xc4d66de8.
//
// Solidity: function initialize(address accessControlManager_) returns()
func (_ResilientOracle *ResilientOracleTransactor) Initialize(opts *bind.TransactOpts, accessControlManager_ common.Address) (*types.Transaction, error) {
	return _ResilientOracle.contract.Transact(opts, "initialize", accessControlManager_)
}

// Initialize is a paid mutator transaction binding the contract method 0xc4d66de8.
//
// Solidity: function initialize(address accessControlManager_) returns()
func (_ResilientOracle *ResilientOracleSession) Initialize(accessControlManager_ common.Address) (*types.Transaction, error) {
	return _ResilientOracle.Contract.Initialize(&_ResilientOracle.TransactOpts, accessControlManager_)
}

// Initialize is a paid mutator transaction binding the contract method 0xc4d66de8.
//
// Solidity: function initialize(address accessControlManager_) returns()
func (_ResilientOracle *ResilientOracleTransactorSession) Initialize(accessControlManager_ common.Address) (*types.Transaction, error) {
	return _ResilientOracle.Contract.Initialize(&_ResilientOracle.TransactOpts, accessControlManager_)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_ResilientOracle *ResilientOracleTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ResilientOracle.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_ResilientOracle *ResilientOracleSession) Pause() (*types.Transaction, error) {
	return _ResilientOracle.Contract.Pause(&_ResilientOracle.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_ResilientOracle *ResilientOracleTransactorSession) Pause() (*types.Transaction, error) {
	return _ResilientOracle.Contract.Pause(&_ResilientOracle.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_ResilientOracle *ResilientOracleTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ResilientOracle.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_ResilientOracle *ResilientOracleSession) RenounceOwnership() (*types.Transaction, error) {
	return _ResilientOracle.Contract.RenounceOwnership(&_ResilientOracle.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_ResilientOracle *ResilientOracleTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _ResilientOracle.Contract.RenounceOwnership(&_ResilientOracle.TransactOpts)
}

// SetAccessControlManager is a paid mutator transaction binding the contract method 0x0e32cb86.
//
// Solidity: function setAccessControlManager(address accessControlManager_) returns()
func (_ResilientOracle *ResilientOracleTransactor) SetAccessControlManager(opts *bind.TransactOpts, accessControlManager_ common.Address) (*types.Transaction, error) {
	return _ResilientOracle.contract.Transact(opts, "setAccessControlManager", accessControlManager_)
}

// SetAccessControlManager is a paid mutator transaction binding the contract method 0x0e32cb86.
//
// Solidity: function setAccessControlManager(address accessControlManager_) returns()
func (_ResilientOracle *ResilientOracleSession) SetAccessControlManager(accessControlManager_ common.Address) (*types.Transaction, error) {
	return _ResilientOracle.Contract.SetAccessControlManager(&_ResilientOracle.TransactOpts, accessControlManager_)
}

// SetAccessControlManager is a paid mutator transaction binding the contract method 0x0e32cb86.
//
// Solidity: function setAccessControlManager(address accessControlManager_) returns()
func (_ResilientOracle *ResilientOracleTransactorSession) SetAccessControlManager(accessControlManager_ common.Address) (*types.Transaction, error) {
	return _ResilientOracle.Contract.SetAccessControlManager(&_ResilientOracle.TransactOpts, accessControlManager_)
}

// SetOracle is a paid mutator transaction binding the contract method 0xa6b1344a.
//
// Solidity: function setOracle(address asset, address oracle, uint8 role) returns()
func (_ResilientOracle *ResilientOracleTransactor) SetOracle(opts *bind.TransactOpts, asset common.Address, oracle common.Address, role uint8) (*types.Transaction, error) {
	return _ResilientOracle.contract.Transact(opts, "setOracle", asset, oracle, role)
}

// SetOracle is a paid mutator transaction binding the contract method 0xa6b1344a.
//
// Solidity: function setOracle(address asset, address oracle, uint8 role) returns()
func (_ResilientOracle *ResilientOracleSession) SetOracle(asset common.Address, oracle common.Address, role uint8) (*types.Transaction, error) {
	return _ResilientOracle.Contract.SetOracle(&_ResilientOracle.TransactOpts, asset, oracle, role)
}

// SetOracle is a paid mutator transaction binding the contract method 0xa6b1344a.
//
// Solidity: function setOracle(address asset, address oracle, uint8 role) returns()
func (_ResilientOracle *ResilientOracleTransactorSession) SetOracle(asset common.Address, oracle common.Address, role uint8) (*types.Transaction, error) {
	return _ResilientOracle.Contract.SetOracle(&_ResilientOracle.TransactOpts, asset, oracle, role)
}

// SetTokenConfig is a paid mutator transaction binding the contract method 0x333a21b0.
//
// Solidity: function setTokenConfig((address,address[3],bool[3]) tokenConfig) returns()
func (_ResilientOracle *ResilientOracleTransactor) SetTokenConfig(opts *bind.TransactOpts, tokenConfig ResilientOracleTokenConfig) (*types.Transaction, error) {
	return _ResilientOracle.contract.Transact(opts, "setTokenConfig", tokenConfig)
}

// SetTokenConfig is a paid mutator transaction binding the contract method 0x333a21b0.
//
// Solidity: function setTokenConfig((address,address[3],bool[3]) tokenConfig) returns()
func (_ResilientOracle *ResilientOracleSession) SetTokenConfig(tokenConfig ResilientOracleTokenConfig) (*types.Transaction, error) {
	return _ResilientOracle.Contract.SetTokenConfig(&_ResilientOracle.TransactOpts, tokenConfig)
}

// SetTokenConfig is a paid mutator transaction binding the contract method 0x333a21b0.
//
// Solidity: function setTokenConfig((address,address[3],bool[3]) tokenConfig) returns()
func (_ResilientOracle *ResilientOracleTransactorSession) SetTokenConfig(tokenConfig ResilientOracleTokenConfig) (*types.Transaction, error) {
	return _ResilientOracle.Contract.SetTokenConfig(&_ResilientOracle.TransactOpts, tokenConfig)
}

// SetTokenConfigs is a paid mutator transaction binding the contract method 0x2cfa3871.
//
// Solidity: function setTokenConfigs((address,address[3],bool[3])[] tokenConfigs_) returns()
func (_ResilientOracle *ResilientOracleTransactor) SetTokenConfigs(opts *bind.TransactOpts, tokenConfigs_ []ResilientOracleTokenConfig) (*types.Transaction, error) {
	return _ResilientOracle.contract.Transact(opts, "setTokenConfigs", tokenConfigs_)
}

// SetTokenConfigs is a paid mutator transaction binding the contract method 0x2cfa3871.
//
// Solidity: function setTokenConfigs((address,address[3],bool[3])[] tokenConfigs_) returns()
func (_ResilientOracle *ResilientOracleSession) SetTokenConfigs(tokenConfigs_ []ResilientOracleTokenConfig) (*types.Transaction, error) {
	return _ResilientOracle.Contract.SetTokenConfigs(&_ResilientOracle.TransactOpts, tokenConfigs_)
}

// SetTokenConfigs is a paid mutator transaction binding the contract method 0x2cfa3871.
//
// Solidity: function setTokenConfigs((address,address[3],bool[3])[] tokenConfigs_) returns()
func (_ResilientOracle *ResilientOracleTransactorSession) SetTokenConfigs(tokenConfigs_ []ResilientOracleTokenConfig) (*types.Transaction, error) {
	return _ResilientOracle.Contract.SetTokenConfigs(&_ResilientOracle.TransactOpts, tokenConfigs_)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_ResilientOracle *ResilientOracleTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _ResilientOracle.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_ResilientOracle *ResilientOracleSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _ResilientOracle.Contract.TransferOwnership(&_ResilientOracle.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_ResilientOracle *ResilientOracleTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _ResilientOracle.Contract.TransferOwnership(&_ResilientOracle.TransactOpts, newOwner)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_ResilientOracle *ResilientOracleTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ResilientOracle.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_ResilientOracle *ResilientOracleSession) Unpause() (*types.Transaction, error) {
	return _ResilientOracle.Contract.Unpause(&_ResilientOracle.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_ResilientOracle *ResilientOracleTransactorSession) Unpause() (*types.Transaction, error) {
	return _ResilientOracle.Contract.Unpause(&_ResilientOracle.TransactOpts)
}

// UpdateAssetPrice is a paid mutator transaction binding the contract method 0xb62cad69.
//
// Solidity: function updateAssetPrice(address asset) returns()
func (_ResilientOracle *ResilientOracleTransactor) UpdateAssetPrice(opts *bind.TransactOpts, asset common.Address) (*types.Transaction, error) {
	return _ResilientOracle.contract.Transact(opts, "updateAssetPrice", asset)
}

// UpdateAssetPrice is a paid mutator transaction binding the contract method 0xb62cad69.
//
// Solidity: function updateAssetPrice(address asset) returns()
func (_ResilientOracle *ResilientOracleSession) UpdateAssetPrice(asset common.Address) (*types.Transaction, error) {
	return _ResilientOracle.Contract.UpdateAssetPrice(&_ResilientOracle.TransactOpts, asset)
}

// UpdateAssetPrice is a paid mutator transaction binding the contract method 0xb62cad69.
//
// Solidity: function updateAssetPrice(address asset) returns()
func (_ResilientOracle *ResilientOracleTransactorSession) UpdateAssetPrice(asset common.Address) (*types.Transaction, error) {
	return _ResilientOracle.Contract.UpdateAssetPrice(&_ResilientOracle.TransactOpts, asset)
}

// UpdatePrice is a paid mutator transaction binding the contract method 0x96e85ced.
//
// Solidity: function updatePrice(address vToken) returns()
func (_ResilientOracle *ResilientOracleTransactor) UpdatePrice(opts *bind.TransactOpts, vToken common.Address) (*types.Transaction, error) {
	return _ResilientOracle.contract.Transact(opts, "updatePrice", vToken)
}

// UpdatePrice is a paid mutator transaction binding the contract method 0x96e85ced.
//
// Solidity: function updatePrice(address vToken) returns()
func (_ResilientOracle *ResilientOracleSession) UpdatePrice(vToken common.Address) (*types.Transaction, error) {
	return _ResilientOracle.Contract.UpdatePrice(&_ResilientOracle.TransactOpts, vToken)
}

// UpdatePrice is a paid mutator transaction binding the contract method 0x96e85ced.
//
// Solidity: function updatePrice(address vToken) returns()
func (_ResilientOracle *ResilientOracleTransactorSession) UpdatePrice(vToken common.Address) (*types.Transaction, error) {
	return _ResilientOracle.Contract.UpdatePrice(&_ResilientOracle.TransactOpts, vToken)
}

// ResilientOracleInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the ResilientOracle contract.
type ResilientOracleInitializedIterator struct {
	Event *ResilientOracleInitialized // Event containing the contract specifics and raw log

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
func (it *ResilientOracleInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ResilientOracleInitialized)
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
		it.Event = new(ResilientOracleInitialized)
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
func (it *ResilientOracleInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ResilientOracleInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ResilientOracleInitialized represents a Initialized event raised by the ResilientOracle contract.
type ResilientOracleInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_ResilientOracle *ResilientOracleFilterer) FilterInitialized(opts *bind.FilterOpts) (*ResilientOracleInitializedIterator, error) {

	logs, sub, err := _ResilientOracle.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &ResilientOracleInitializedIterator{contract: _ResilientOracle.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_ResilientOracle *ResilientOracleFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *ResilientOracleInitialized) (event.Subscription, error) {

	logs, sub, err := _ResilientOracle.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ResilientOracleInitialized)
				if err := _ResilientOracle.contract.UnpackLog(event, "Initialized", log); err != nil {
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

// ParseInitialized is a log parse operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_ResilientOracle *ResilientOracleFilterer) ParseInitialized(log types.Log) (*ResilientOracleInitialized, error) {
	event := new(ResilientOracleInitialized)
	if err := _ResilientOracle.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ResilientOracleNewAccessControlManagerIterator is returned from FilterNewAccessControlManager and is used to iterate over the raw logs and unpacked data for NewAccessControlManager events raised by the ResilientOracle contract.
type ResilientOracleNewAccessControlManagerIterator struct {
	Event *ResilientOracleNewAccessControlManager // Event containing the contract specifics and raw log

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
func (it *ResilientOracleNewAccessControlManagerIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ResilientOracleNewAccessControlManager)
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
		it.Event = new(ResilientOracleNewAccessControlManager)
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
func (it *ResilientOracleNewAccessControlManagerIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ResilientOracleNewAccessControlManagerIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ResilientOracleNewAccessControlManager represents a NewAccessControlManager event raised by the ResilientOracle contract.
type ResilientOracleNewAccessControlManager struct {
	OldAccessControlManager common.Address
	NewAccessControlManager common.Address
	Raw                     types.Log // Blockchain specific contextual infos
}

// FilterNewAccessControlManager is a free log retrieval operation binding the contract event 0x66fd58e82f7b31a2a5c30e0888f3093efe4e111b00cd2b0c31fe014601293aa0.
//
// Solidity: event NewAccessControlManager(address oldAccessControlManager, address newAccessControlManager)
func (_ResilientOracle *ResilientOracleFilterer) FilterNewAccessControlManager(opts *bind.FilterOpts) (*ResilientOracleNewAccessControlManagerIterator, error) {

	logs, sub, err := _ResilientOracle.contract.FilterLogs(opts, "NewAccessControlManager")
	if err != nil {
		return nil, err
	}
	return &ResilientOracleNewAccessControlManagerIterator{contract: _ResilientOracle.contract, event: "NewAccessControlManager", logs: logs, sub: sub}, nil
}

// WatchNewAccessControlManager is a free log subscription operation binding the contract event 0x66fd58e82f7b31a2a5c30e0888f3093efe4e111b00cd2b0c31fe014601293aa0.
//
// Solidity: event NewAccessControlManager(address oldAccessControlManager, address newAccessControlManager)
func (_ResilientOracle *ResilientOracleFilterer) WatchNewAccessControlManager(opts *bind.WatchOpts, sink chan<- *ResilientOracleNewAccessControlManager) (event.Subscription, error) {

	logs, sub, err := _ResilientOracle.contract.WatchLogs(opts, "NewAccessControlManager")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ResilientOracleNewAccessControlManager)
				if err := _ResilientOracle.contract.UnpackLog(event, "NewAccessControlManager", log); err != nil {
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

// ParseNewAccessControlManager is a log parse operation binding the contract event 0x66fd58e82f7b31a2a5c30e0888f3093efe4e111b00cd2b0c31fe014601293aa0.
//
// Solidity: event NewAccessControlManager(address oldAccessControlManager, address newAccessControlManager)
func (_ResilientOracle *ResilientOracleFilterer) ParseNewAccessControlManager(log types.Log) (*ResilientOracleNewAccessControlManager, error) {
	event := new(ResilientOracleNewAccessControlManager)
	if err := _ResilientOracle.contract.UnpackLog(event, "NewAccessControlManager", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ResilientOracleOracleEnabledIterator is returned from FilterOracleEnabled and is used to iterate over the raw logs and unpacked data for OracleEnabled events raised by the ResilientOracle contract.
type ResilientOracleOracleEnabledIterator struct {
	Event *ResilientOracleOracleEnabled // Event containing the contract specifics and raw log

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
func (it *ResilientOracleOracleEnabledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ResilientOracleOracleEnabled)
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
		it.Event = new(ResilientOracleOracleEnabled)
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
func (it *ResilientOracleOracleEnabledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ResilientOracleOracleEnabledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ResilientOracleOracleEnabled represents a OracleEnabled event raised by the ResilientOracle contract.
type ResilientOracleOracleEnabled struct {
	Asset  common.Address
	Role   *big.Int
	Enable bool
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterOracleEnabled is a free log retrieval operation binding the contract event 0xcf3cad1ec87208efbde5d82a0557484a78d4182c3ad16926a5463bc1f7234b3d.
//
// Solidity: event OracleEnabled(address indexed asset, uint256 indexed role, bool indexed enable)
func (_ResilientOracle *ResilientOracleFilterer) FilterOracleEnabled(opts *bind.FilterOpts, asset []common.Address, role []*big.Int, enable []bool) (*ResilientOracleOracleEnabledIterator, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}
	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var enableRule []interface{}
	for _, enableItem := range enable {
		enableRule = append(enableRule, enableItem)
	}

	logs, sub, err := _ResilientOracle.contract.FilterLogs(opts, "OracleEnabled", assetRule, roleRule, enableRule)
	if err != nil {
		return nil, err
	}
	return &ResilientOracleOracleEnabledIterator{contract: _ResilientOracle.contract, event: "OracleEnabled", logs: logs, sub: sub}, nil
}

// WatchOracleEnabled is a free log subscription operation binding the contract event 0xcf3cad1ec87208efbde5d82a0557484a78d4182c3ad16926a5463bc1f7234b3d.
//
// Solidity: event OracleEnabled(address indexed asset, uint256 indexed role, bool indexed enable)
func (_ResilientOracle *ResilientOracleFilterer) WatchOracleEnabled(opts *bind.WatchOpts, sink chan<- *ResilientOracleOracleEnabled, asset []common.Address, role []*big.Int, enable []bool) (event.Subscription, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}
	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var enableRule []interface{}
	for _, enableItem := range enable {
		enableRule = append(enableRule, enableItem)
	}

	logs, sub, err := _ResilientOracle.contract.WatchLogs(opts, "OracleEnabled", assetRule, roleRule, enableRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ResilientOracleOracleEnabled)
				if err := _ResilientOracle.contract.UnpackLog(event, "OracleEnabled", log); err != nil {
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

// ParseOracleEnabled is a log parse operation binding the contract event 0xcf3cad1ec87208efbde5d82a0557484a78d4182c3ad16926a5463bc1f7234b3d.
//
// Solidity: event OracleEnabled(address indexed asset, uint256 indexed role, bool indexed enable)
func (_ResilientOracle *ResilientOracleFilterer) ParseOracleEnabled(log types.Log) (*ResilientOracleOracleEnabled, error) {
	event := new(ResilientOracleOracleEnabled)
	if err := _ResilientOracle.contract.UnpackLog(event, "OracleEnabled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ResilientOracleOracleSetIterator is returned from FilterOracleSet and is used to iterate over the raw logs and unpacked data for OracleSet events raised by the ResilientOracle contract.
type ResilientOracleOracleSetIterator struct {
	Event *ResilientOracleOracleSet // Event containing the contract specifics and raw log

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
func (it *ResilientOracleOracleSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ResilientOracleOracleSet)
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
		it.Event = new(ResilientOracleOracleSet)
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
func (it *ResilientOracleOracleSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ResilientOracleOracleSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ResilientOracleOracleSet represents a OracleSet event raised by the ResilientOracle contract.
type ResilientOracleOracleSet struct {
	Asset  common.Address
	Oracle common.Address
	Role   *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterOracleSet is a free log retrieval operation binding the contract event 0xea681d3efb830ef032a9c29a7215b5ceeeb546250d2c463dbf87817aecda1bf1.
//
// Solidity: event OracleSet(address indexed asset, address indexed oracle, uint256 indexed role)
func (_ResilientOracle *ResilientOracleFilterer) FilterOracleSet(opts *bind.FilterOpts, asset []common.Address, oracle []common.Address, role []*big.Int) (*ResilientOracleOracleSetIterator, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}
	var oracleRule []interface{}
	for _, oracleItem := range oracle {
		oracleRule = append(oracleRule, oracleItem)
	}
	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}

	logs, sub, err := _ResilientOracle.contract.FilterLogs(opts, "OracleSet", assetRule, oracleRule, roleRule)
	if err != nil {
		return nil, err
	}
	return &ResilientOracleOracleSetIterator{contract: _ResilientOracle.contract, event: "OracleSet", logs: logs, sub: sub}, nil
}

// WatchOracleSet is a free log subscription operation binding the contract event 0xea681d3efb830ef032a9c29a7215b5ceeeb546250d2c463dbf87817aecda1bf1.
//
// Solidity: event OracleSet(address indexed asset, address indexed oracle, uint256 indexed role)
func (_ResilientOracle *ResilientOracleFilterer) WatchOracleSet(opts *bind.WatchOpts, sink chan<- *ResilientOracleOracleSet, asset []common.Address, oracle []common.Address, role []*big.Int) (event.Subscription, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}
	var oracleRule []interface{}
	for _, oracleItem := range oracle {
		oracleRule = append(oracleRule, oracleItem)
	}
	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}

	logs, sub, err := _ResilientOracle.contract.WatchLogs(opts, "OracleSet", assetRule, oracleRule, roleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ResilientOracleOracleSet)
				if err := _ResilientOracle.contract.UnpackLog(event, "OracleSet", log); err != nil {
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

// ParseOracleSet is a log parse operation binding the contract event 0xea681d3efb830ef032a9c29a7215b5ceeeb546250d2c463dbf87817aecda1bf1.
//
// Solidity: event OracleSet(address indexed asset, address indexed oracle, uint256 indexed role)
func (_ResilientOracle *ResilientOracleFilterer) ParseOracleSet(log types.Log) (*ResilientOracleOracleSet, error) {
	event := new(ResilientOracleOracleSet)
	if err := _ResilientOracle.contract.UnpackLog(event, "OracleSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ResilientOracleOwnershipTransferStartedIterator is returned from FilterOwnershipTransferStarted and is used to iterate over the raw logs and unpacked data for OwnershipTransferStarted events raised by the ResilientOracle contract.
type ResilientOracleOwnershipTransferStartedIterator struct {
	Event *ResilientOracleOwnershipTransferStarted // Event containing the contract specifics and raw log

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
func (it *ResilientOracleOwnershipTransferStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ResilientOracleOwnershipTransferStarted)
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
		it.Event = new(ResilientOracleOwnershipTransferStarted)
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
func (it *ResilientOracleOwnershipTransferStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ResilientOracleOwnershipTransferStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ResilientOracleOwnershipTransferStarted represents a OwnershipTransferStarted event raised by the ResilientOracle contract.
type ResilientOracleOwnershipTransferStarted struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferStarted is a free log retrieval operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_ResilientOracle *ResilientOracleFilterer) FilterOwnershipTransferStarted(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*ResilientOracleOwnershipTransferStartedIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _ResilientOracle.contract.FilterLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &ResilientOracleOwnershipTransferStartedIterator{contract: _ResilientOracle.contract, event: "OwnershipTransferStarted", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferStarted is a free log subscription operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_ResilientOracle *ResilientOracleFilterer) WatchOwnershipTransferStarted(opts *bind.WatchOpts, sink chan<- *ResilientOracleOwnershipTransferStarted, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _ResilientOracle.contract.WatchLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ResilientOracleOwnershipTransferStarted)
				if err := _ResilientOracle.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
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
func (_ResilientOracle *ResilientOracleFilterer) ParseOwnershipTransferStarted(log types.Log) (*ResilientOracleOwnershipTransferStarted, error) {
	event := new(ResilientOracleOwnershipTransferStarted)
	if err := _ResilientOracle.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ResilientOracleOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the ResilientOracle contract.
type ResilientOracleOwnershipTransferredIterator struct {
	Event *ResilientOracleOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *ResilientOracleOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ResilientOracleOwnershipTransferred)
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
		it.Event = new(ResilientOracleOwnershipTransferred)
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
func (it *ResilientOracleOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ResilientOracleOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ResilientOracleOwnershipTransferred represents a OwnershipTransferred event raised by the ResilientOracle contract.
type ResilientOracleOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_ResilientOracle *ResilientOracleFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*ResilientOracleOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _ResilientOracle.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &ResilientOracleOwnershipTransferredIterator{contract: _ResilientOracle.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_ResilientOracle *ResilientOracleFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *ResilientOracleOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _ResilientOracle.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ResilientOracleOwnershipTransferred)
				if err := _ResilientOracle.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_ResilientOracle *ResilientOracleFilterer) ParseOwnershipTransferred(log types.Log) (*ResilientOracleOwnershipTransferred, error) {
	event := new(ResilientOracleOwnershipTransferred)
	if err := _ResilientOracle.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ResilientOraclePausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the ResilientOracle contract.
type ResilientOraclePausedIterator struct {
	Event *ResilientOraclePaused // Event containing the contract specifics and raw log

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
func (it *ResilientOraclePausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ResilientOraclePaused)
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
		it.Event = new(ResilientOraclePaused)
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
func (it *ResilientOraclePausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ResilientOraclePausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ResilientOraclePaused represents a Paused event raised by the ResilientOracle contract.
type ResilientOraclePaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_ResilientOracle *ResilientOracleFilterer) FilterPaused(opts *bind.FilterOpts) (*ResilientOraclePausedIterator, error) {

	logs, sub, err := _ResilientOracle.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &ResilientOraclePausedIterator{contract: _ResilientOracle.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_ResilientOracle *ResilientOracleFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *ResilientOraclePaused) (event.Subscription, error) {

	logs, sub, err := _ResilientOracle.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ResilientOraclePaused)
				if err := _ResilientOracle.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_ResilientOracle *ResilientOracleFilterer) ParsePaused(log types.Log) (*ResilientOraclePaused, error) {
	event := new(ResilientOraclePaused)
	if err := _ResilientOracle.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ResilientOracleTokenConfigAddedIterator is returned from FilterTokenConfigAdded and is used to iterate over the raw logs and unpacked data for TokenConfigAdded events raised by the ResilientOracle contract.
type ResilientOracleTokenConfigAddedIterator struct {
	Event *ResilientOracleTokenConfigAdded // Event containing the contract specifics and raw log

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
func (it *ResilientOracleTokenConfigAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ResilientOracleTokenConfigAdded)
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
		it.Event = new(ResilientOracleTokenConfigAdded)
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
func (it *ResilientOracleTokenConfigAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ResilientOracleTokenConfigAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ResilientOracleTokenConfigAdded represents a TokenConfigAdded event raised by the ResilientOracle contract.
type ResilientOracleTokenConfigAdded struct {
	Asset          common.Address
	MainOracle     common.Address
	PivotOracle    common.Address
	FallbackOracle common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterTokenConfigAdded is a free log retrieval operation binding the contract event 0xa51ad01e2270c314a7b78f0c60fe66c723f2d06c121d63fcdce776e654878fc1.
//
// Solidity: event TokenConfigAdded(address indexed asset, address indexed mainOracle, address indexed pivotOracle, address fallbackOracle)
func (_ResilientOracle *ResilientOracleFilterer) FilterTokenConfigAdded(opts *bind.FilterOpts, asset []common.Address, mainOracle []common.Address, pivotOracle []common.Address) (*ResilientOracleTokenConfigAddedIterator, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}
	var mainOracleRule []interface{}
	for _, mainOracleItem := range mainOracle {
		mainOracleRule = append(mainOracleRule, mainOracleItem)
	}
	var pivotOracleRule []interface{}
	for _, pivotOracleItem := range pivotOracle {
		pivotOracleRule = append(pivotOracleRule, pivotOracleItem)
	}

	logs, sub, err := _ResilientOracle.contract.FilterLogs(opts, "TokenConfigAdded", assetRule, mainOracleRule, pivotOracleRule)
	if err != nil {
		return nil, err
	}
	return &ResilientOracleTokenConfigAddedIterator{contract: _ResilientOracle.contract, event: "TokenConfigAdded", logs: logs, sub: sub}, nil
}

// WatchTokenConfigAdded is a free log subscription operation binding the contract event 0xa51ad01e2270c314a7b78f0c60fe66c723f2d06c121d63fcdce776e654878fc1.
//
// Solidity: event TokenConfigAdded(address indexed asset, address indexed mainOracle, address indexed pivotOracle, address fallbackOracle)
func (_ResilientOracle *ResilientOracleFilterer) WatchTokenConfigAdded(opts *bind.WatchOpts, sink chan<- *ResilientOracleTokenConfigAdded, asset []common.Address, mainOracle []common.Address, pivotOracle []common.Address) (event.Subscription, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}
	var mainOracleRule []interface{}
	for _, mainOracleItem := range mainOracle {
		mainOracleRule = append(mainOracleRule, mainOracleItem)
	}
	var pivotOracleRule []interface{}
	for _, pivotOracleItem := range pivotOracle {
		pivotOracleRule = append(pivotOracleRule, pivotOracleItem)
	}

	logs, sub, err := _ResilientOracle.contract.WatchLogs(opts, "TokenConfigAdded", assetRule, mainOracleRule, pivotOracleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ResilientOracleTokenConfigAdded)
				if err := _ResilientOracle.contract.UnpackLog(event, "TokenConfigAdded", log); err != nil {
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

// ParseTokenConfigAdded is a log parse operation binding the contract event 0xa51ad01e2270c314a7b78f0c60fe66c723f2d06c121d63fcdce776e654878fc1.
//
// Solidity: event TokenConfigAdded(address indexed asset, address indexed mainOracle, address indexed pivotOracle, address fallbackOracle)
func (_ResilientOracle *ResilientOracleFilterer) ParseTokenConfigAdded(log types.Log) (*ResilientOracleTokenConfigAdded, error) {
	event := new(ResilientOracleTokenConfigAdded)
	if err := _ResilientOracle.contract.UnpackLog(event, "TokenConfigAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ResilientOracleUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the ResilientOracle contract.
type ResilientOracleUnpausedIterator struct {
	Event *ResilientOracleUnpaused // Event containing the contract specifics and raw log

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
func (it *ResilientOracleUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ResilientOracleUnpaused)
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
		it.Event = new(ResilientOracleUnpaused)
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
func (it *ResilientOracleUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ResilientOracleUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ResilientOracleUnpaused represents a Unpaused event raised by the ResilientOracle contract.
type ResilientOracleUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_ResilientOracle *ResilientOracleFilterer) FilterUnpaused(opts *bind.FilterOpts) (*ResilientOracleUnpausedIterator, error) {

	logs, sub, err := _ResilientOracle.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &ResilientOracleUnpausedIterator{contract: _ResilientOracle.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_ResilientOracle *ResilientOracleFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *ResilientOracleUnpaused) (event.Subscription, error) {

	logs, sub, err := _ResilientOracle.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ResilientOracleUnpaused)
				if err := _ResilientOracle.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_ResilientOracle *ResilientOracleFilterer) ParseUnpaused(log types.Log) (*ResilientOracleUnpaused, error) {
	event := new(ResilientOracleUnpaused)
	if err := _ResilientOracle.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
