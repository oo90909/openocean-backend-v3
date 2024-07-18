// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package bancor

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

// BancorConverterRegistryMetaData contains all meta data concerning the BancorConverterRegistry contract.
var BancorConverterRegistryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIContractRegistry\",\"name\":\"_registry\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIConverterAnchor\",\"name\":\"_anchor\",\"type\":\"address\"}],\"name\":\"ConverterAnchorAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIConverterAnchor\",\"name\":\"_anchor\",\"type\":\"address\"}],\"name\":\"ConverterAnchorRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC20Token\",\"name\":\"_convertibleToken\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIConverterAnchor\",\"name\":\"_smartToken\",\"type\":\"address\"}],\"name\":\"ConvertibleTokenAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC20Token\",\"name\":\"_convertibleToken\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIConverterAnchor\",\"name\":\"_smartToken\",\"type\":\"address\"}],\"name\":\"ConvertibleTokenRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIConverterAnchor\",\"name\":\"_liquidityPool\",\"type\":\"address\"}],\"name\":\"LiquidityPoolAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIConverterAnchor\",\"name\":\"_liquidityPool\",\"type\":\"address\"}],\"name\":\"LiquidityPoolRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_prevOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_newOwner\",\"type\":\"address\"}],\"name\":\"OwnerUpdate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIConverterAnchor\",\"name\":\"_smartToken\",\"type\":\"address\"}],\"name\":\"SmartTokenAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIConverterAnchor\",\"name\":\"_smartToken\",\"type\":\"address\"}],\"name\":\"SmartTokenRemoved\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIConverter\",\"name\":\"_converter\",\"type\":\"address\"}],\"name\":\"addConverter\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getAnchor\",\"outputs\":[{\"internalType\":\"contractIConverterAnchor\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAnchorCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAnchors\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_anchors\",\"type\":\"address[]\"}],\"name\":\"getConvertersByAnchors\",\"outputs\":[{\"internalType\":\"contractIConverter[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_smartTokens\",\"type\":\"address[]\"}],\"name\":\"getConvertersBySmartTokens\",\"outputs\":[{\"internalType\":\"contractIConverter[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getConvertibleToken\",\"outputs\":[{\"internalType\":\"contractIERC20Token\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20Token\",\"name\":\"_convertibleToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getConvertibleTokenAnchor\",\"outputs\":[{\"internalType\":\"contractIConverterAnchor\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20Token\",\"name\":\"_convertibleToken\",\"type\":\"address\"}],\"name\":\"getConvertibleTokenAnchorCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20Token\",\"name\":\"_convertibleToken\",\"type\":\"address\"}],\"name\":\"getConvertibleTokenAnchors\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getConvertibleTokenCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20Token\",\"name\":\"_convertibleToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getConvertibleTokenSmartToken\",\"outputs\":[{\"internalType\":\"contractIConverterAnchor\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20Token\",\"name\":\"_convertibleToken\",\"type\":\"address\"}],\"name\":\"getConvertibleTokenSmartTokenCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20Token\",\"name\":\"_convertibleToken\",\"type\":\"address\"}],\"name\":\"getConvertibleTokenSmartTokens\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getConvertibleTokens\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getLiquidityPool\",\"outputs\":[{\"internalType\":\"contractIConverterAnchor\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"_type\",\"type\":\"uint16\"},{\"internalType\":\"contractIERC20Token[]\",\"name\":\"_reserveTokens\",\"type\":\"address[]\"},{\"internalType\":\"uint32[]\",\"name\":\"_reserveWeights\",\"type\":\"uint32[]\"}],\"name\":\"getLiquidityPoolByConfig\",\"outputs\":[{\"internalType\":\"contractIConverterAnchor\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20Token[]\",\"name\":\"_reserveTokens\",\"type\":\"address[]\"},{\"internalType\":\"uint32[]\",\"name\":\"_reserveWeights\",\"type\":\"uint32[]\"}],\"name\":\"getLiquidityPoolByReserveConfig\",\"outputs\":[{\"internalType\":\"contractIConverterAnchor\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLiquidityPoolCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLiquidityPools\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getSmartToken\",\"outputs\":[{\"internalType\":\"contractIConverterAnchor\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSmartTokenCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSmartTokens\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"isAnchor\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIConverter\",\"name\":\"_converter\",\"type\":\"address\"}],\"name\":\"isConverterValid\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"isConvertibleToken\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20Token\",\"name\":\"_convertibleToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"isConvertibleTokenAnchor\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20Token\",\"name\":\"_convertibleToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"isConvertibleTokenSmartToken\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"isLiquidityPool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIConverter\",\"name\":\"_converter\",\"type\":\"address\"}],\"name\":\"isSimilarLiquidityPoolRegistered\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"isSmartToken\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"_type\",\"type\":\"uint16\"},{\"internalType\":\"string\",\"name\":\"_name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_symbol\",\"type\":\"string\"},{\"internalType\":\"uint8\",\"name\":\"_decimals\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"_maxConversionFee\",\"type\":\"uint32\"},{\"internalType\":\"contractIERC20Token[]\",\"name\":\"_reserveTokens\",\"type\":\"address[]\"},{\"internalType\":\"uint32[]\",\"name\":\"_reserveWeights\",\"type\":\"uint32[]\"}],\"name\":\"newConverter\",\"outputs\":[{\"internalType\":\"contractIConverter\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"newOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"onlyOwnerCanUpdateRegistry\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"prevRegistry\",\"outputs\":[{\"internalType\":\"contractIContractRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"registry\",\"outputs\":[{\"internalType\":\"contractIContractRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIConverter\",\"name\":\"_converter\",\"type\":\"address\"}],\"name\":\"removeConverter\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"restoreRegistry\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_onlyOwnerCanUpdateRegistry\",\"type\":\"bool\"}],\"name\":\"restrictRegistryUpdate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"updateRegistry\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// BancorConverterRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use BancorConverterRegistryMetaData.ABI instead.
var BancorConverterRegistryABI = BancorConverterRegistryMetaData.ABI

// BancorConverterRegistry is an auto generated Go binding around an Ethereum contract.
type BancorConverterRegistry struct {
	BancorConverterRegistryCaller     // Read-only binding to the contract
	BancorConverterRegistryTransactor // Write-only binding to the contract
	BancorConverterRegistryFilterer   // Log filterer for contract events
}

// BancorConverterRegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type BancorConverterRegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BancorConverterRegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BancorConverterRegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BancorConverterRegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BancorConverterRegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BancorConverterRegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BancorConverterRegistrySession struct {
	Contract     *BancorConverterRegistry // Generic contract binding to set the session for
	CallOpts     bind.CallOpts            // Call options to use throughout this session
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// BancorConverterRegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BancorConverterRegistryCallerSession struct {
	Contract *BancorConverterRegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                  // Call options to use throughout this session
}

// BancorConverterRegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BancorConverterRegistryTransactorSession struct {
	Contract     *BancorConverterRegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                  // Transaction auth options to use throughout this session
}

// BancorConverterRegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type BancorConverterRegistryRaw struct {
	Contract *BancorConverterRegistry // Generic contract binding to access the raw methods on
}

// BancorConverterRegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BancorConverterRegistryCallerRaw struct {
	Contract *BancorConverterRegistryCaller // Generic read-only contract binding to access the raw methods on
}

// BancorConverterRegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BancorConverterRegistryTransactorRaw struct {
	Contract *BancorConverterRegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBancorConverterRegistry creates a new instance of BancorConverterRegistry, bound to a specific deployed contract.
func NewBancorConverterRegistry(address common.Address, backend bind.ContractBackend) (*BancorConverterRegistry, error) {
	contract, err := bindBancorConverterRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &BancorConverterRegistry{BancorConverterRegistryCaller: BancorConverterRegistryCaller{contract: contract}, BancorConverterRegistryTransactor: BancorConverterRegistryTransactor{contract: contract}, BancorConverterRegistryFilterer: BancorConverterRegistryFilterer{contract: contract}}, nil
}

// NewBancorConverterRegistryCaller creates a new read-only instance of BancorConverterRegistry, bound to a specific deployed contract.
func NewBancorConverterRegistryCaller(address common.Address, caller bind.ContractCaller) (*BancorConverterRegistryCaller, error) {
	contract, err := bindBancorConverterRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BancorConverterRegistryCaller{contract: contract}, nil
}

// NewBancorConverterRegistryTransactor creates a new write-only instance of BancorConverterRegistry, bound to a specific deployed contract.
func NewBancorConverterRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*BancorConverterRegistryTransactor, error) {
	contract, err := bindBancorConverterRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BancorConverterRegistryTransactor{contract: contract}, nil
}

// NewBancorConverterRegistryFilterer creates a new log filterer instance of BancorConverterRegistry, bound to a specific deployed contract.
func NewBancorConverterRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*BancorConverterRegistryFilterer, error) {
	contract, err := bindBancorConverterRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BancorConverterRegistryFilterer{contract: contract}, nil
}

// bindBancorConverterRegistry binds a generic wrapper to an already deployed contract.
func bindBancorConverterRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BancorConverterRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BancorConverterRegistry *BancorConverterRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BancorConverterRegistry.Contract.BancorConverterRegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BancorConverterRegistry *BancorConverterRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BancorConverterRegistry.Contract.BancorConverterRegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BancorConverterRegistry *BancorConverterRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BancorConverterRegistry.Contract.BancorConverterRegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BancorConverterRegistry *BancorConverterRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BancorConverterRegistry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BancorConverterRegistry *BancorConverterRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BancorConverterRegistry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BancorConverterRegistry *BancorConverterRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BancorConverterRegistry.Contract.contract.Transact(opts, method, params...)
}

// GetAnchor is a free data retrieval call binding the contract method 0x4c7df18f.
//
// Solidity: function getAnchor(uint256 _index) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetAnchor(opts *bind.CallOpts, _index *big.Int) (common.Address, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getAnchor", _index)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetAnchor is a free data retrieval call binding the contract method 0x4c7df18f.
//
// Solidity: function getAnchor(uint256 _index) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetAnchor(_index *big.Int) (common.Address, error) {
	return _BancorConverterRegistry.Contract.GetAnchor(&_BancorConverterRegistry.CallOpts, _index)
}

// GetAnchor is a free data retrieval call binding the contract method 0x4c7df18f.
//
// Solidity: function getAnchor(uint256 _index) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetAnchor(_index *big.Int) (common.Address, error) {
	return _BancorConverterRegistry.Contract.GetAnchor(&_BancorConverterRegistry.CallOpts, _index)
}

// GetAnchorCount is a free data retrieval call binding the contract method 0xd3182bed.
//
// Solidity: function getAnchorCount() view returns(uint256)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetAnchorCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getAnchorCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAnchorCount is a free data retrieval call binding the contract method 0xd3182bed.
//
// Solidity: function getAnchorCount() view returns(uint256)
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetAnchorCount() (*big.Int, error) {
	return _BancorConverterRegistry.Contract.GetAnchorCount(&_BancorConverterRegistry.CallOpts)
}

// GetAnchorCount is a free data retrieval call binding the contract method 0xd3182bed.
//
// Solidity: function getAnchorCount() view returns(uint256)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetAnchorCount() (*big.Int, error) {
	return _BancorConverterRegistry.Contract.GetAnchorCount(&_BancorConverterRegistry.CallOpts)
}

// GetAnchors is a free data retrieval call binding the contract method 0xeffb3c6e.
//
// Solidity: function getAnchors() view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetAnchors(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getAnchors")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetAnchors is a free data retrieval call binding the contract method 0xeffb3c6e.
//
// Solidity: function getAnchors() view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetAnchors() ([]common.Address, error) {
	return _BancorConverterRegistry.Contract.GetAnchors(&_BancorConverterRegistry.CallOpts)
}

// GetAnchors is a free data retrieval call binding the contract method 0xeffb3c6e.
//
// Solidity: function getAnchors() view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetAnchors() ([]common.Address, error) {
	return _BancorConverterRegistry.Contract.GetAnchors(&_BancorConverterRegistry.CallOpts)
}

// GetConvertersByAnchors is a free data retrieval call binding the contract method 0x610c0b05.
//
// Solidity: function getConvertersByAnchors(address[] _anchors) view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetConvertersByAnchors(opts *bind.CallOpts, _anchors []common.Address) ([]common.Address, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getConvertersByAnchors", _anchors)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetConvertersByAnchors is a free data retrieval call binding the contract method 0x610c0b05.
//
// Solidity: function getConvertersByAnchors(address[] _anchors) view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetConvertersByAnchors(_anchors []common.Address) ([]common.Address, error) {
	return _BancorConverterRegistry.Contract.GetConvertersByAnchors(&_BancorConverterRegistry.CallOpts, _anchors)
}

// GetConvertersByAnchors is a free data retrieval call binding the contract method 0x610c0b05.
//
// Solidity: function getConvertersByAnchors(address[] _anchors) view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetConvertersByAnchors(_anchors []common.Address) ([]common.Address, error) {
	return _BancorConverterRegistry.Contract.GetConvertersByAnchors(&_BancorConverterRegistry.CallOpts, _anchors)
}

// GetConvertersBySmartTokens is a free data retrieval call binding the contract method 0x1f8e2620.
//
// Solidity: function getConvertersBySmartTokens(address[] _smartTokens) view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetConvertersBySmartTokens(opts *bind.CallOpts, _smartTokens []common.Address) ([]common.Address, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getConvertersBySmartTokens", _smartTokens)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetConvertersBySmartTokens is a free data retrieval call binding the contract method 0x1f8e2620.
//
// Solidity: function getConvertersBySmartTokens(address[] _smartTokens) view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetConvertersBySmartTokens(_smartTokens []common.Address) ([]common.Address, error) {
	return _BancorConverterRegistry.Contract.GetConvertersBySmartTokens(&_BancorConverterRegistry.CallOpts, _smartTokens)
}

// GetConvertersBySmartTokens is a free data retrieval call binding the contract method 0x1f8e2620.
//
// Solidity: function getConvertersBySmartTokens(address[] _smartTokens) view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetConvertersBySmartTokens(_smartTokens []common.Address) ([]common.Address, error) {
	return _BancorConverterRegistry.Contract.GetConvertersBySmartTokens(&_BancorConverterRegistry.CallOpts, _smartTokens)
}

// GetConvertibleToken is a free data retrieval call binding the contract method 0x865cf194.
//
// Solidity: function getConvertibleToken(uint256 _index) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetConvertibleToken(opts *bind.CallOpts, _index *big.Int) (common.Address, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getConvertibleToken", _index)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetConvertibleToken is a free data retrieval call binding the contract method 0x865cf194.
//
// Solidity: function getConvertibleToken(uint256 _index) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetConvertibleToken(_index *big.Int) (common.Address, error) {
	return _BancorConverterRegistry.Contract.GetConvertibleToken(&_BancorConverterRegistry.CallOpts, _index)
}

// GetConvertibleToken is a free data retrieval call binding the contract method 0x865cf194.
//
// Solidity: function getConvertibleToken(uint256 _index) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetConvertibleToken(_index *big.Int) (common.Address, error) {
	return _BancorConverterRegistry.Contract.GetConvertibleToken(&_BancorConverterRegistry.CallOpts, _index)
}

// GetConvertibleTokenAnchor is a free data retrieval call binding the contract method 0x603f51e4.
//
// Solidity: function getConvertibleTokenAnchor(address _convertibleToken, uint256 _index) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetConvertibleTokenAnchor(opts *bind.CallOpts, _convertibleToken common.Address, _index *big.Int) (common.Address, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getConvertibleTokenAnchor", _convertibleToken, _index)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetConvertibleTokenAnchor is a free data retrieval call binding the contract method 0x603f51e4.
//
// Solidity: function getConvertibleTokenAnchor(address _convertibleToken, uint256 _index) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetConvertibleTokenAnchor(_convertibleToken common.Address, _index *big.Int) (common.Address, error) {
	return _BancorConverterRegistry.Contract.GetConvertibleTokenAnchor(&_BancorConverterRegistry.CallOpts, _convertibleToken, _index)
}

// GetConvertibleTokenAnchor is a free data retrieval call binding the contract method 0x603f51e4.
//
// Solidity: function getConvertibleTokenAnchor(address _convertibleToken, uint256 _index) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetConvertibleTokenAnchor(_convertibleToken common.Address, _index *big.Int) (common.Address, error) {
	return _BancorConverterRegistry.Contract.GetConvertibleTokenAnchor(&_BancorConverterRegistry.CallOpts, _convertibleToken, _index)
}

// GetConvertibleTokenAnchorCount is a free data retrieval call binding the contract method 0x49c5f32b.
//
// Solidity: function getConvertibleTokenAnchorCount(address _convertibleToken) view returns(uint256)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetConvertibleTokenAnchorCount(opts *bind.CallOpts, _convertibleToken common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getConvertibleTokenAnchorCount", _convertibleToken)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetConvertibleTokenAnchorCount is a free data retrieval call binding the contract method 0x49c5f32b.
//
// Solidity: function getConvertibleTokenAnchorCount(address _convertibleToken) view returns(uint256)
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetConvertibleTokenAnchorCount(_convertibleToken common.Address) (*big.Int, error) {
	return _BancorConverterRegistry.Contract.GetConvertibleTokenAnchorCount(&_BancorConverterRegistry.CallOpts, _convertibleToken)
}

// GetConvertibleTokenAnchorCount is a free data retrieval call binding the contract method 0x49c5f32b.
//
// Solidity: function getConvertibleTokenAnchorCount(address _convertibleToken) view returns(uint256)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetConvertibleTokenAnchorCount(_convertibleToken common.Address) (*big.Int, error) {
	return _BancorConverterRegistry.Contract.GetConvertibleTokenAnchorCount(&_BancorConverterRegistry.CallOpts, _convertibleToken)
}

// GetConvertibleTokenAnchors is a free data retrieval call binding the contract method 0x11839064.
//
// Solidity: function getConvertibleTokenAnchors(address _convertibleToken) view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetConvertibleTokenAnchors(opts *bind.CallOpts, _convertibleToken common.Address) ([]common.Address, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getConvertibleTokenAnchors", _convertibleToken)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetConvertibleTokenAnchors is a free data retrieval call binding the contract method 0x11839064.
//
// Solidity: function getConvertibleTokenAnchors(address _convertibleToken) view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetConvertibleTokenAnchors(_convertibleToken common.Address) ([]common.Address, error) {
	return _BancorConverterRegistry.Contract.GetConvertibleTokenAnchors(&_BancorConverterRegistry.CallOpts, _convertibleToken)
}

// GetConvertibleTokenAnchors is a free data retrieval call binding the contract method 0x11839064.
//
// Solidity: function getConvertibleTokenAnchors(address _convertibleToken) view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetConvertibleTokenAnchors(_convertibleToken common.Address) ([]common.Address, error) {
	return _BancorConverterRegistry.Contract.GetConvertibleTokenAnchors(&_BancorConverterRegistry.CallOpts, _convertibleToken)
}

// GetConvertibleTokenCount is a free data retrieval call binding the contract method 0x69be4784.
//
// Solidity: function getConvertibleTokenCount() view returns(uint256)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetConvertibleTokenCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getConvertibleTokenCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetConvertibleTokenCount is a free data retrieval call binding the contract method 0x69be4784.
//
// Solidity: function getConvertibleTokenCount() view returns(uint256)
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetConvertibleTokenCount() (*big.Int, error) {
	return _BancorConverterRegistry.Contract.GetConvertibleTokenCount(&_BancorConverterRegistry.CallOpts)
}

// GetConvertibleTokenCount is a free data retrieval call binding the contract method 0x69be4784.
//
// Solidity: function getConvertibleTokenCount() view returns(uint256)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetConvertibleTokenCount() (*big.Int, error) {
	return _BancorConverterRegistry.Contract.GetConvertibleTokenCount(&_BancorConverterRegistry.CallOpts)
}

// GetConvertibleTokenSmartToken is a free data retrieval call binding the contract method 0xd6c4b5b2.
//
// Solidity: function getConvertibleTokenSmartToken(address _convertibleToken, uint256 _index) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetConvertibleTokenSmartToken(opts *bind.CallOpts, _convertibleToken common.Address, _index *big.Int) (common.Address, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getConvertibleTokenSmartToken", _convertibleToken, _index)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetConvertibleTokenSmartToken is a free data retrieval call binding the contract method 0xd6c4b5b2.
//
// Solidity: function getConvertibleTokenSmartToken(address _convertibleToken, uint256 _index) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetConvertibleTokenSmartToken(_convertibleToken common.Address, _index *big.Int) (common.Address, error) {
	return _BancorConverterRegistry.Contract.GetConvertibleTokenSmartToken(&_BancorConverterRegistry.CallOpts, _convertibleToken, _index)
}

// GetConvertibleTokenSmartToken is a free data retrieval call binding the contract method 0xd6c4b5b2.
//
// Solidity: function getConvertibleTokenSmartToken(address _convertibleToken, uint256 _index) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetConvertibleTokenSmartToken(_convertibleToken common.Address, _index *big.Int) (common.Address, error) {
	return _BancorConverterRegistry.Contract.GetConvertibleTokenSmartToken(&_BancorConverterRegistry.CallOpts, _convertibleToken, _index)
}

// GetConvertibleTokenSmartTokenCount is a free data retrieval call binding the contract method 0xa43d5e94.
//
// Solidity: function getConvertibleTokenSmartTokenCount(address _convertibleToken) view returns(uint256)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetConvertibleTokenSmartTokenCount(opts *bind.CallOpts, _convertibleToken common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getConvertibleTokenSmartTokenCount", _convertibleToken)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetConvertibleTokenSmartTokenCount is a free data retrieval call binding the contract method 0xa43d5e94.
//
// Solidity: function getConvertibleTokenSmartTokenCount(address _convertibleToken) view returns(uint256)
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetConvertibleTokenSmartTokenCount(_convertibleToken common.Address) (*big.Int, error) {
	return _BancorConverterRegistry.Contract.GetConvertibleTokenSmartTokenCount(&_BancorConverterRegistry.CallOpts, _convertibleToken)
}

// GetConvertibleTokenSmartTokenCount is a free data retrieval call binding the contract method 0xa43d5e94.
//
// Solidity: function getConvertibleTokenSmartTokenCount(address _convertibleToken) view returns(uint256)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetConvertibleTokenSmartTokenCount(_convertibleToken common.Address) (*big.Int, error) {
	return _BancorConverterRegistry.Contract.GetConvertibleTokenSmartTokenCount(&_BancorConverterRegistry.CallOpts, _convertibleToken)
}

// GetConvertibleTokenSmartTokens is a free data retrieval call binding the contract method 0xf4fb86c0.
//
// Solidity: function getConvertibleTokenSmartTokens(address _convertibleToken) view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetConvertibleTokenSmartTokens(opts *bind.CallOpts, _convertibleToken common.Address) ([]common.Address, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getConvertibleTokenSmartTokens", _convertibleToken)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetConvertibleTokenSmartTokens is a free data retrieval call binding the contract method 0xf4fb86c0.
//
// Solidity: function getConvertibleTokenSmartTokens(address _convertibleToken) view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetConvertibleTokenSmartTokens(_convertibleToken common.Address) ([]common.Address, error) {
	return _BancorConverterRegistry.Contract.GetConvertibleTokenSmartTokens(&_BancorConverterRegistry.CallOpts, _convertibleToken)
}

// GetConvertibleTokenSmartTokens is a free data retrieval call binding the contract method 0xf4fb86c0.
//
// Solidity: function getConvertibleTokenSmartTokens(address _convertibleToken) view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetConvertibleTokenSmartTokens(_convertibleToken common.Address) ([]common.Address, error) {
	return _BancorConverterRegistry.Contract.GetConvertibleTokenSmartTokens(&_BancorConverterRegistry.CallOpts, _convertibleToken)
}

// GetConvertibleTokens is a free data retrieval call binding the contract method 0x5f1b50fe.
//
// Solidity: function getConvertibleTokens() view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetConvertibleTokens(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getConvertibleTokens")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetConvertibleTokens is a free data retrieval call binding the contract method 0x5f1b50fe.
//
// Solidity: function getConvertibleTokens() view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetConvertibleTokens() ([]common.Address, error) {
	return _BancorConverterRegistry.Contract.GetConvertibleTokens(&_BancorConverterRegistry.CallOpts)
}

// GetConvertibleTokens is a free data retrieval call binding the contract method 0x5f1b50fe.
//
// Solidity: function getConvertibleTokens() view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetConvertibleTokens() ([]common.Address, error) {
	return _BancorConverterRegistry.Contract.GetConvertibleTokens(&_BancorConverterRegistry.CallOpts)
}

// GetLiquidityPool is a free data retrieval call binding the contract method 0xa74498aa.
//
// Solidity: function getLiquidityPool(uint256 _index) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetLiquidityPool(opts *bind.CallOpts, _index *big.Int) (common.Address, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getLiquidityPool", _index)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetLiquidityPool is a free data retrieval call binding the contract method 0xa74498aa.
//
// Solidity: function getLiquidityPool(uint256 _index) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetLiquidityPool(_index *big.Int) (common.Address, error) {
	return _BancorConverterRegistry.Contract.GetLiquidityPool(&_BancorConverterRegistry.CallOpts, _index)
}

// GetLiquidityPool is a free data retrieval call binding the contract method 0xa74498aa.
//
// Solidity: function getLiquidityPool(uint256 _index) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetLiquidityPool(_index *big.Int) (common.Address, error) {
	return _BancorConverterRegistry.Contract.GetLiquidityPool(&_BancorConverterRegistry.CallOpts, _index)
}

// GetLiquidityPoolByConfig is a free data retrieval call binding the contract method 0x1d3fccd5.
//
// Solidity: function getLiquidityPoolByConfig(uint16 _type, address[] _reserveTokens, uint32[] _reserveWeights) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetLiquidityPoolByConfig(opts *bind.CallOpts, _type uint16, _reserveTokens []common.Address, _reserveWeights []uint32) (common.Address, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getLiquidityPoolByConfig", _type, _reserveTokens, _reserveWeights)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetLiquidityPoolByConfig is a free data retrieval call binding the contract method 0x1d3fccd5.
//
// Solidity: function getLiquidityPoolByConfig(uint16 _type, address[] _reserveTokens, uint32[] _reserveWeights) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetLiquidityPoolByConfig(_type uint16, _reserveTokens []common.Address, _reserveWeights []uint32) (common.Address, error) {
	return _BancorConverterRegistry.Contract.GetLiquidityPoolByConfig(&_BancorConverterRegistry.CallOpts, _type, _reserveTokens, _reserveWeights)
}

// GetLiquidityPoolByConfig is a free data retrieval call binding the contract method 0x1d3fccd5.
//
// Solidity: function getLiquidityPoolByConfig(uint16 _type, address[] _reserveTokens, uint32[] _reserveWeights) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetLiquidityPoolByConfig(_type uint16, _reserveTokens []common.Address, _reserveWeights []uint32) (common.Address, error) {
	return _BancorConverterRegistry.Contract.GetLiquidityPoolByConfig(&_BancorConverterRegistry.CallOpts, _type, _reserveTokens, _reserveWeights)
}

// GetLiquidityPoolByReserveConfig is a free data retrieval call binding the contract method 0xc22b82f0.
//
// Solidity: function getLiquidityPoolByReserveConfig(address[] _reserveTokens, uint32[] _reserveWeights) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetLiquidityPoolByReserveConfig(opts *bind.CallOpts, _reserveTokens []common.Address, _reserveWeights []uint32) (common.Address, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getLiquidityPoolByReserveConfig", _reserveTokens, _reserveWeights)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetLiquidityPoolByReserveConfig is a free data retrieval call binding the contract method 0xc22b82f0.
//
// Solidity: function getLiquidityPoolByReserveConfig(address[] _reserveTokens, uint32[] _reserveWeights) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetLiquidityPoolByReserveConfig(_reserveTokens []common.Address, _reserveWeights []uint32) (common.Address, error) {
	return _BancorConverterRegistry.Contract.GetLiquidityPoolByReserveConfig(&_BancorConverterRegistry.CallOpts, _reserveTokens, _reserveWeights)
}

// GetLiquidityPoolByReserveConfig is a free data retrieval call binding the contract method 0xc22b82f0.
//
// Solidity: function getLiquidityPoolByReserveConfig(address[] _reserveTokens, uint32[] _reserveWeights) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetLiquidityPoolByReserveConfig(_reserveTokens []common.Address, _reserveWeights []uint32) (common.Address, error) {
	return _BancorConverterRegistry.Contract.GetLiquidityPoolByReserveConfig(&_BancorConverterRegistry.CallOpts, _reserveTokens, _reserveWeights)
}

// GetLiquidityPoolCount is a free data retrieval call binding the contract method 0x7a5f0ffd.
//
// Solidity: function getLiquidityPoolCount() view returns(uint256)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetLiquidityPoolCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getLiquidityPoolCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLiquidityPoolCount is a free data retrieval call binding the contract method 0x7a5f0ffd.
//
// Solidity: function getLiquidityPoolCount() view returns(uint256)
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetLiquidityPoolCount() (*big.Int, error) {
	return _BancorConverterRegistry.Contract.GetLiquidityPoolCount(&_BancorConverterRegistry.CallOpts)
}

// GetLiquidityPoolCount is a free data retrieval call binding the contract method 0x7a5f0ffd.
//
// Solidity: function getLiquidityPoolCount() view returns(uint256)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetLiquidityPoolCount() (*big.Int, error) {
	return _BancorConverterRegistry.Contract.GetLiquidityPoolCount(&_BancorConverterRegistry.CallOpts)
}

// GetLiquidityPools is a free data retrieval call binding the contract method 0x7f45c4c3.
//
// Solidity: function getLiquidityPools() view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetLiquidityPools(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getLiquidityPools")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetLiquidityPools is a free data retrieval call binding the contract method 0x7f45c4c3.
//
// Solidity: function getLiquidityPools() view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetLiquidityPools() ([]common.Address, error) {
	return _BancorConverterRegistry.Contract.GetLiquidityPools(&_BancorConverterRegistry.CallOpts)
}

// GetLiquidityPools is a free data retrieval call binding the contract method 0x7f45c4c3.
//
// Solidity: function getLiquidityPools() view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetLiquidityPools() ([]common.Address, error) {
	return _BancorConverterRegistry.Contract.GetLiquidityPools(&_BancorConverterRegistry.CallOpts)
}

// GetSmartToken is a free data retrieval call binding the contract method 0xa109d214.
//
// Solidity: function getSmartToken(uint256 _index) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetSmartToken(opts *bind.CallOpts, _index *big.Int) (common.Address, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getSmartToken", _index)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetSmartToken is a free data retrieval call binding the contract method 0xa109d214.
//
// Solidity: function getSmartToken(uint256 _index) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetSmartToken(_index *big.Int) (common.Address, error) {
	return _BancorConverterRegistry.Contract.GetSmartToken(&_BancorConverterRegistry.CallOpts, _index)
}

// GetSmartToken is a free data retrieval call binding the contract method 0xa109d214.
//
// Solidity: function getSmartToken(uint256 _index) view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetSmartToken(_index *big.Int) (common.Address, error) {
	return _BancorConverterRegistry.Contract.GetSmartToken(&_BancorConverterRegistry.CallOpts, _index)
}

// GetSmartTokenCount is a free data retrieval call binding the contract method 0xe571049b.
//
// Solidity: function getSmartTokenCount() view returns(uint256)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetSmartTokenCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getSmartTokenCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetSmartTokenCount is a free data retrieval call binding the contract method 0xe571049b.
//
// Solidity: function getSmartTokenCount() view returns(uint256)
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetSmartTokenCount() (*big.Int, error) {
	return _BancorConverterRegistry.Contract.GetSmartTokenCount(&_BancorConverterRegistry.CallOpts)
}

// GetSmartTokenCount is a free data retrieval call binding the contract method 0xe571049b.
//
// Solidity: function getSmartTokenCount() view returns(uint256)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetSmartTokenCount() (*big.Int, error) {
	return _BancorConverterRegistry.Contract.GetSmartTokenCount(&_BancorConverterRegistry.CallOpts)
}

// GetSmartTokens is a free data retrieval call binding the contract method 0x04ceaf41.
//
// Solidity: function getSmartTokens() view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistryCaller) GetSmartTokens(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "getSmartTokens")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetSmartTokens is a free data retrieval call binding the contract method 0x04ceaf41.
//
// Solidity: function getSmartTokens() view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistrySession) GetSmartTokens() ([]common.Address, error) {
	return _BancorConverterRegistry.Contract.GetSmartTokens(&_BancorConverterRegistry.CallOpts)
}

// GetSmartTokens is a free data retrieval call binding the contract method 0x04ceaf41.
//
// Solidity: function getSmartTokens() view returns(address[])
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) GetSmartTokens() ([]common.Address, error) {
	return _BancorConverterRegistry.Contract.GetSmartTokens(&_BancorConverterRegistry.CallOpts)
}

// IsAnchor is a free data retrieval call binding the contract method 0xd8cced2a.
//
// Solidity: function isAnchor(address _value) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) IsAnchor(opts *bind.CallOpts, _value common.Address) (bool, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "isAnchor", _value)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAnchor is a free data retrieval call binding the contract method 0xd8cced2a.
//
// Solidity: function isAnchor(address _value) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistrySession) IsAnchor(_value common.Address) (bool, error) {
	return _BancorConverterRegistry.Contract.IsAnchor(&_BancorConverterRegistry.CallOpts, _value)
}

// IsAnchor is a free data retrieval call binding the contract method 0xd8cced2a.
//
// Solidity: function isAnchor(address _value) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) IsAnchor(_value common.Address) (bool, error) {
	return _BancorConverterRegistry.Contract.IsAnchor(&_BancorConverterRegistry.CallOpts, _value)
}

// IsConverterValid is a free data retrieval call binding the contract method 0x954254f5.
//
// Solidity: function isConverterValid(address _converter) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) IsConverterValid(opts *bind.CallOpts, _converter common.Address) (bool, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "isConverterValid", _converter)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsConverterValid is a free data retrieval call binding the contract method 0x954254f5.
//
// Solidity: function isConverterValid(address _converter) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistrySession) IsConverterValid(_converter common.Address) (bool, error) {
	return _BancorConverterRegistry.Contract.IsConverterValid(&_BancorConverterRegistry.CallOpts, _converter)
}

// IsConverterValid is a free data retrieval call binding the contract method 0x954254f5.
//
// Solidity: function isConverterValid(address _converter) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) IsConverterValid(_converter common.Address) (bool, error) {
	return _BancorConverterRegistry.Contract.IsConverterValid(&_BancorConverterRegistry.CallOpts, _converter)
}

// IsConvertibleToken is a free data retrieval call binding the contract method 0x3ab8857c.
//
// Solidity: function isConvertibleToken(address _value) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) IsConvertibleToken(opts *bind.CallOpts, _value common.Address) (bool, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "isConvertibleToken", _value)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsConvertibleToken is a free data retrieval call binding the contract method 0x3ab8857c.
//
// Solidity: function isConvertibleToken(address _value) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistrySession) IsConvertibleToken(_value common.Address) (bool, error) {
	return _BancorConverterRegistry.Contract.IsConvertibleToken(&_BancorConverterRegistry.CallOpts, _value)
}

// IsConvertibleToken is a free data retrieval call binding the contract method 0x3ab8857c.
//
// Solidity: function isConvertibleToken(address _value) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) IsConvertibleToken(_value common.Address) (bool, error) {
	return _BancorConverterRegistry.Contract.IsConvertibleToken(&_BancorConverterRegistry.CallOpts, _value)
}

// IsConvertibleTokenAnchor is a free data retrieval call binding the contract method 0xb4c4197a.
//
// Solidity: function isConvertibleTokenAnchor(address _convertibleToken, address _value) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) IsConvertibleTokenAnchor(opts *bind.CallOpts, _convertibleToken common.Address, _value common.Address) (bool, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "isConvertibleTokenAnchor", _convertibleToken, _value)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsConvertibleTokenAnchor is a free data retrieval call binding the contract method 0xb4c4197a.
//
// Solidity: function isConvertibleTokenAnchor(address _convertibleToken, address _value) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistrySession) IsConvertibleTokenAnchor(_convertibleToken common.Address, _value common.Address) (bool, error) {
	return _BancorConverterRegistry.Contract.IsConvertibleTokenAnchor(&_BancorConverterRegistry.CallOpts, _convertibleToken, _value)
}

// IsConvertibleTokenAnchor is a free data retrieval call binding the contract method 0xb4c4197a.
//
// Solidity: function isConvertibleTokenAnchor(address _convertibleToken, address _value) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) IsConvertibleTokenAnchor(_convertibleToken common.Address, _value common.Address) (bool, error) {
	return _BancorConverterRegistry.Contract.IsConvertibleTokenAnchor(&_BancorConverterRegistry.CallOpts, _convertibleToken, _value)
}

// IsConvertibleTokenSmartToken is a free data retrieval call binding the contract method 0x725b8786.
//
// Solidity: function isConvertibleTokenSmartToken(address _convertibleToken, address _value) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) IsConvertibleTokenSmartToken(opts *bind.CallOpts, _convertibleToken common.Address, _value common.Address) (bool, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "isConvertibleTokenSmartToken", _convertibleToken, _value)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsConvertibleTokenSmartToken is a free data retrieval call binding the contract method 0x725b8786.
//
// Solidity: function isConvertibleTokenSmartToken(address _convertibleToken, address _value) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistrySession) IsConvertibleTokenSmartToken(_convertibleToken common.Address, _value common.Address) (bool, error) {
	return _BancorConverterRegistry.Contract.IsConvertibleTokenSmartToken(&_BancorConverterRegistry.CallOpts, _convertibleToken, _value)
}

// IsConvertibleTokenSmartToken is a free data retrieval call binding the contract method 0x725b8786.
//
// Solidity: function isConvertibleTokenSmartToken(address _convertibleToken, address _value) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) IsConvertibleTokenSmartToken(_convertibleToken common.Address, _value common.Address) (bool, error) {
	return _BancorConverterRegistry.Contract.IsConvertibleTokenSmartToken(&_BancorConverterRegistry.CallOpts, _convertibleToken, _value)
}

// IsLiquidityPool is a free data retrieval call binding the contract method 0xe85455d7.
//
// Solidity: function isLiquidityPool(address _value) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) IsLiquidityPool(opts *bind.CallOpts, _value common.Address) (bool, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "isLiquidityPool", _value)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsLiquidityPool is a free data retrieval call binding the contract method 0xe85455d7.
//
// Solidity: function isLiquidityPool(address _value) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistrySession) IsLiquidityPool(_value common.Address) (bool, error) {
	return _BancorConverterRegistry.Contract.IsLiquidityPool(&_BancorConverterRegistry.CallOpts, _value)
}

// IsLiquidityPool is a free data retrieval call binding the contract method 0xe85455d7.
//
// Solidity: function isLiquidityPool(address _value) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) IsLiquidityPool(_value common.Address) (bool, error) {
	return _BancorConverterRegistry.Contract.IsLiquidityPool(&_BancorConverterRegistry.CallOpts, _value)
}

// IsSimilarLiquidityPoolRegistered is a free data retrieval call binding the contract method 0x8f1d0e1a.
//
// Solidity: function isSimilarLiquidityPoolRegistered(address _converter) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) IsSimilarLiquidityPoolRegistered(opts *bind.CallOpts, _converter common.Address) (bool, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "isSimilarLiquidityPoolRegistered", _converter)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsSimilarLiquidityPoolRegistered is a free data retrieval call binding the contract method 0x8f1d0e1a.
//
// Solidity: function isSimilarLiquidityPoolRegistered(address _converter) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistrySession) IsSimilarLiquidityPoolRegistered(_converter common.Address) (bool, error) {
	return _BancorConverterRegistry.Contract.IsSimilarLiquidityPoolRegistered(&_BancorConverterRegistry.CallOpts, _converter)
}

// IsSimilarLiquidityPoolRegistered is a free data retrieval call binding the contract method 0x8f1d0e1a.
//
// Solidity: function isSimilarLiquidityPoolRegistered(address _converter) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) IsSimilarLiquidityPoolRegistered(_converter common.Address) (bool, error) {
	return _BancorConverterRegistry.Contract.IsSimilarLiquidityPoolRegistered(&_BancorConverterRegistry.CallOpts, _converter)
}

// IsSmartToken is a free data retrieval call binding the contract method 0x4123ef60.
//
// Solidity: function isSmartToken(address _value) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) IsSmartToken(opts *bind.CallOpts, _value common.Address) (bool, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "isSmartToken", _value)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsSmartToken is a free data retrieval call binding the contract method 0x4123ef60.
//
// Solidity: function isSmartToken(address _value) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistrySession) IsSmartToken(_value common.Address) (bool, error) {
	return _BancorConverterRegistry.Contract.IsSmartToken(&_BancorConverterRegistry.CallOpts, _value)
}

// IsSmartToken is a free data retrieval call binding the contract method 0x4123ef60.
//
// Solidity: function isSmartToken(address _value) view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) IsSmartToken(_value common.Address) (bool, error) {
	return _BancorConverterRegistry.Contract.IsSmartToken(&_BancorConverterRegistry.CallOpts, _value)
}

// NewOwner is a free data retrieval call binding the contract method 0xd4ee1d90.
//
// Solidity: function newOwner() view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) NewOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "newOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NewOwner is a free data retrieval call binding the contract method 0xd4ee1d90.
//
// Solidity: function newOwner() view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistrySession) NewOwner() (common.Address, error) {
	return _BancorConverterRegistry.Contract.NewOwner(&_BancorConverterRegistry.CallOpts)
}

// NewOwner is a free data retrieval call binding the contract method 0xd4ee1d90.
//
// Solidity: function newOwner() view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) NewOwner() (common.Address, error) {
	return _BancorConverterRegistry.Contract.NewOwner(&_BancorConverterRegistry.CallOpts)
}

// OnlyOwnerCanUpdateRegistry is a free data retrieval call binding the contract method 0x2fe8a6ad.
//
// Solidity: function onlyOwnerCanUpdateRegistry() view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) OnlyOwnerCanUpdateRegistry(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "onlyOwnerCanUpdateRegistry")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// OnlyOwnerCanUpdateRegistry is a free data retrieval call binding the contract method 0x2fe8a6ad.
//
// Solidity: function onlyOwnerCanUpdateRegistry() view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistrySession) OnlyOwnerCanUpdateRegistry() (bool, error) {
	return _BancorConverterRegistry.Contract.OnlyOwnerCanUpdateRegistry(&_BancorConverterRegistry.CallOpts)
}

// OnlyOwnerCanUpdateRegistry is a free data retrieval call binding the contract method 0x2fe8a6ad.
//
// Solidity: function onlyOwnerCanUpdateRegistry() view returns(bool)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) OnlyOwnerCanUpdateRegistry() (bool, error) {
	return _BancorConverterRegistry.Contract.OnlyOwnerCanUpdateRegistry(&_BancorConverterRegistry.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistrySession) Owner() (common.Address, error) {
	return _BancorConverterRegistry.Contract.Owner(&_BancorConverterRegistry.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) Owner() (common.Address, error) {
	return _BancorConverterRegistry.Contract.Owner(&_BancorConverterRegistry.CallOpts)
}

// PrevRegistry is a free data retrieval call binding the contract method 0x61cd756e.
//
// Solidity: function prevRegistry() view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) PrevRegistry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "prevRegistry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PrevRegistry is a free data retrieval call binding the contract method 0x61cd756e.
//
// Solidity: function prevRegistry() view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistrySession) PrevRegistry() (common.Address, error) {
	return _BancorConverterRegistry.Contract.PrevRegistry(&_BancorConverterRegistry.CallOpts)
}

// PrevRegistry is a free data retrieval call binding the contract method 0x61cd756e.
//
// Solidity: function prevRegistry() view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) PrevRegistry() (common.Address, error) {
	return _BancorConverterRegistry.Contract.PrevRegistry(&_BancorConverterRegistry.CallOpts)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCaller) Registry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BancorConverterRegistry.contract.Call(opts, &out, "registry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistrySession) Registry() (common.Address, error) {
	return _BancorConverterRegistry.Contract.Registry(&_BancorConverterRegistry.CallOpts)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryCallerSession) Registry() (common.Address, error) {
	return _BancorConverterRegistry.Contract.Registry(&_BancorConverterRegistry.CallOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_BancorConverterRegistry *BancorConverterRegistryTransactor) AcceptOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BancorConverterRegistry.contract.Transact(opts, "acceptOwnership")
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_BancorConverterRegistry *BancorConverterRegistrySession) AcceptOwnership() (*types.Transaction, error) {
	return _BancorConverterRegistry.Contract.AcceptOwnership(&_BancorConverterRegistry.TransactOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_BancorConverterRegistry *BancorConverterRegistryTransactorSession) AcceptOwnership() (*types.Transaction, error) {
	return _BancorConverterRegistry.Contract.AcceptOwnership(&_BancorConverterRegistry.TransactOpts)
}

// AddConverter is a paid mutator transaction binding the contract method 0x6ce1c4dc.
//
// Solidity: function addConverter(address _converter) returns()
func (_BancorConverterRegistry *BancorConverterRegistryTransactor) AddConverter(opts *bind.TransactOpts, _converter common.Address) (*types.Transaction, error) {
	return _BancorConverterRegistry.contract.Transact(opts, "addConverter", _converter)
}

// AddConverter is a paid mutator transaction binding the contract method 0x6ce1c4dc.
//
// Solidity: function addConverter(address _converter) returns()
func (_BancorConverterRegistry *BancorConverterRegistrySession) AddConverter(_converter common.Address) (*types.Transaction, error) {
	return _BancorConverterRegistry.Contract.AddConverter(&_BancorConverterRegistry.TransactOpts, _converter)
}

// AddConverter is a paid mutator transaction binding the contract method 0x6ce1c4dc.
//
// Solidity: function addConverter(address _converter) returns()
func (_BancorConverterRegistry *BancorConverterRegistryTransactorSession) AddConverter(_converter common.Address) (*types.Transaction, error) {
	return _BancorConverterRegistry.Contract.AddConverter(&_BancorConverterRegistry.TransactOpts, _converter)
}

// NewConverter is a paid mutator transaction binding the contract method 0x5a0a6618.
//
// Solidity: function newConverter(uint16 _type, string _name, string _symbol, uint8 _decimals, uint32 _maxConversionFee, address[] _reserveTokens, uint32[] _reserveWeights) returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryTransactor) NewConverter(opts *bind.TransactOpts, _type uint16, _name string, _symbol string, _decimals uint8, _maxConversionFee uint32, _reserveTokens []common.Address, _reserveWeights []uint32) (*types.Transaction, error) {
	return _BancorConverterRegistry.contract.Transact(opts, "newConverter", _type, _name, _symbol, _decimals, _maxConversionFee, _reserveTokens, _reserveWeights)
}

// NewConverter is a paid mutator transaction binding the contract method 0x5a0a6618.
//
// Solidity: function newConverter(uint16 _type, string _name, string _symbol, uint8 _decimals, uint32 _maxConversionFee, address[] _reserveTokens, uint32[] _reserveWeights) returns(address)
func (_BancorConverterRegistry *BancorConverterRegistrySession) NewConverter(_type uint16, _name string, _symbol string, _decimals uint8, _maxConversionFee uint32, _reserveTokens []common.Address, _reserveWeights []uint32) (*types.Transaction, error) {
	return _BancorConverterRegistry.Contract.NewConverter(&_BancorConverterRegistry.TransactOpts, _type, _name, _symbol, _decimals, _maxConversionFee, _reserveTokens, _reserveWeights)
}

// NewConverter is a paid mutator transaction binding the contract method 0x5a0a6618.
//
// Solidity: function newConverter(uint16 _type, string _name, string _symbol, uint8 _decimals, uint32 _maxConversionFee, address[] _reserveTokens, uint32[] _reserveWeights) returns(address)
func (_BancorConverterRegistry *BancorConverterRegistryTransactorSession) NewConverter(_type uint16, _name string, _symbol string, _decimals uint8, _maxConversionFee uint32, _reserveTokens []common.Address, _reserveWeights []uint32) (*types.Transaction, error) {
	return _BancorConverterRegistry.Contract.NewConverter(&_BancorConverterRegistry.TransactOpts, _type, _name, _symbol, _decimals, _maxConversionFee, _reserveTokens, _reserveWeights)
}

// RemoveConverter is a paid mutator transaction binding the contract method 0x9e76a007.
//
// Solidity: function removeConverter(address _converter) returns()
func (_BancorConverterRegistry *BancorConverterRegistryTransactor) RemoveConverter(opts *bind.TransactOpts, _converter common.Address) (*types.Transaction, error) {
	return _BancorConverterRegistry.contract.Transact(opts, "removeConverter", _converter)
}

// RemoveConverter is a paid mutator transaction binding the contract method 0x9e76a007.
//
// Solidity: function removeConverter(address _converter) returns()
func (_BancorConverterRegistry *BancorConverterRegistrySession) RemoveConverter(_converter common.Address) (*types.Transaction, error) {
	return _BancorConverterRegistry.Contract.RemoveConverter(&_BancorConverterRegistry.TransactOpts, _converter)
}

// RemoveConverter is a paid mutator transaction binding the contract method 0x9e76a007.
//
// Solidity: function removeConverter(address _converter) returns()
func (_BancorConverterRegistry *BancorConverterRegistryTransactorSession) RemoveConverter(_converter common.Address) (*types.Transaction, error) {
	return _BancorConverterRegistry.Contract.RemoveConverter(&_BancorConverterRegistry.TransactOpts, _converter)
}

// RestoreRegistry is a paid mutator transaction binding the contract method 0xb4a176d3.
//
// Solidity: function restoreRegistry() returns()
func (_BancorConverterRegistry *BancorConverterRegistryTransactor) RestoreRegistry(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BancorConverterRegistry.contract.Transact(opts, "restoreRegistry")
}

// RestoreRegistry is a paid mutator transaction binding the contract method 0xb4a176d3.
//
// Solidity: function restoreRegistry() returns()
func (_BancorConverterRegistry *BancorConverterRegistrySession) RestoreRegistry() (*types.Transaction, error) {
	return _BancorConverterRegistry.Contract.RestoreRegistry(&_BancorConverterRegistry.TransactOpts)
}

// RestoreRegistry is a paid mutator transaction binding the contract method 0xb4a176d3.
//
// Solidity: function restoreRegistry() returns()
func (_BancorConverterRegistry *BancorConverterRegistryTransactorSession) RestoreRegistry() (*types.Transaction, error) {
	return _BancorConverterRegistry.Contract.RestoreRegistry(&_BancorConverterRegistry.TransactOpts)
}

// RestrictRegistryUpdate is a paid mutator transaction binding the contract method 0x024c7ec7.
//
// Solidity: function restrictRegistryUpdate(bool _onlyOwnerCanUpdateRegistry) returns()
func (_BancorConverterRegistry *BancorConverterRegistryTransactor) RestrictRegistryUpdate(opts *bind.TransactOpts, _onlyOwnerCanUpdateRegistry bool) (*types.Transaction, error) {
	return _BancorConverterRegistry.contract.Transact(opts, "restrictRegistryUpdate", _onlyOwnerCanUpdateRegistry)
}

// RestrictRegistryUpdate is a paid mutator transaction binding the contract method 0x024c7ec7.
//
// Solidity: function restrictRegistryUpdate(bool _onlyOwnerCanUpdateRegistry) returns()
func (_BancorConverterRegistry *BancorConverterRegistrySession) RestrictRegistryUpdate(_onlyOwnerCanUpdateRegistry bool) (*types.Transaction, error) {
	return _BancorConverterRegistry.Contract.RestrictRegistryUpdate(&_BancorConverterRegistry.TransactOpts, _onlyOwnerCanUpdateRegistry)
}

// RestrictRegistryUpdate is a paid mutator transaction binding the contract method 0x024c7ec7.
//
// Solidity: function restrictRegistryUpdate(bool _onlyOwnerCanUpdateRegistry) returns()
func (_BancorConverterRegistry *BancorConverterRegistryTransactorSession) RestrictRegistryUpdate(_onlyOwnerCanUpdateRegistry bool) (*types.Transaction, error) {
	return _BancorConverterRegistry.Contract.RestrictRegistryUpdate(&_BancorConverterRegistry.TransactOpts, _onlyOwnerCanUpdateRegistry)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address _newOwner) returns()
func (_BancorConverterRegistry *BancorConverterRegistryTransactor) TransferOwnership(opts *bind.TransactOpts, _newOwner common.Address) (*types.Transaction, error) {
	return _BancorConverterRegistry.contract.Transact(opts, "transferOwnership", _newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address _newOwner) returns()
func (_BancorConverterRegistry *BancorConverterRegistrySession) TransferOwnership(_newOwner common.Address) (*types.Transaction, error) {
	return _BancorConverterRegistry.Contract.TransferOwnership(&_BancorConverterRegistry.TransactOpts, _newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address _newOwner) returns()
func (_BancorConverterRegistry *BancorConverterRegistryTransactorSession) TransferOwnership(_newOwner common.Address) (*types.Transaction, error) {
	return _BancorConverterRegistry.Contract.TransferOwnership(&_BancorConverterRegistry.TransactOpts, _newOwner)
}

// UpdateRegistry is a paid mutator transaction binding the contract method 0x49d10b64.
//
// Solidity: function updateRegistry() returns()
func (_BancorConverterRegistry *BancorConverterRegistryTransactor) UpdateRegistry(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BancorConverterRegistry.contract.Transact(opts, "updateRegistry")
}

// UpdateRegistry is a paid mutator transaction binding the contract method 0x49d10b64.
//
// Solidity: function updateRegistry() returns()
func (_BancorConverterRegistry *BancorConverterRegistrySession) UpdateRegistry() (*types.Transaction, error) {
	return _BancorConverterRegistry.Contract.UpdateRegistry(&_BancorConverterRegistry.TransactOpts)
}

// UpdateRegistry is a paid mutator transaction binding the contract method 0x49d10b64.
//
// Solidity: function updateRegistry() returns()
func (_BancorConverterRegistry *BancorConverterRegistryTransactorSession) UpdateRegistry() (*types.Transaction, error) {
	return _BancorConverterRegistry.Contract.UpdateRegistry(&_BancorConverterRegistry.TransactOpts)
}

// BancorConverterRegistryConverterAnchorAddedIterator is returned from FilterConverterAnchorAdded and is used to iterate over the raw logs and unpacked data for ConverterAnchorAdded events raised by the BancorConverterRegistry contract.
type BancorConverterRegistryConverterAnchorAddedIterator struct {
	Event *BancorConverterRegistryConverterAnchorAdded // Event containing the contract specifics and raw log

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
func (it *BancorConverterRegistryConverterAnchorAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorConverterRegistryConverterAnchorAdded)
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
		it.Event = new(BancorConverterRegistryConverterAnchorAdded)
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
func (it *BancorConverterRegistryConverterAnchorAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorConverterRegistryConverterAnchorAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorConverterRegistryConverterAnchorAdded represents a ConverterAnchorAdded event raised by the BancorConverterRegistry contract.
type BancorConverterRegistryConverterAnchorAdded struct {
	Anchor common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterConverterAnchorAdded is a free log retrieval operation binding the contract event 0xc0a6d303d67b7ed9fa0abae1c48878df32acc0e7ca4334c7dad2bceeee5956fd.
//
// Solidity: event ConverterAnchorAdded(address indexed _anchor)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) FilterConverterAnchorAdded(opts *bind.FilterOpts, _anchor []common.Address) (*BancorConverterRegistryConverterAnchorAddedIterator, error) {

	var _anchorRule []interface{}
	for _, _anchorItem := range _anchor {
		_anchorRule = append(_anchorRule, _anchorItem)
	}

	logs, sub, err := _BancorConverterRegistry.contract.FilterLogs(opts, "ConverterAnchorAdded", _anchorRule)
	if err != nil {
		return nil, err
	}
	return &BancorConverterRegistryConverterAnchorAddedIterator{contract: _BancorConverterRegistry.contract, event: "ConverterAnchorAdded", logs: logs, sub: sub}, nil
}

// WatchConverterAnchorAdded is a free log subscription operation binding the contract event 0xc0a6d303d67b7ed9fa0abae1c48878df32acc0e7ca4334c7dad2bceeee5956fd.
//
// Solidity: event ConverterAnchorAdded(address indexed _anchor)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) WatchConverterAnchorAdded(opts *bind.WatchOpts, sink chan<- *BancorConverterRegistryConverterAnchorAdded, _anchor []common.Address) (event.Subscription, error) {

	var _anchorRule []interface{}
	for _, _anchorItem := range _anchor {
		_anchorRule = append(_anchorRule, _anchorItem)
	}

	logs, sub, err := _BancorConverterRegistry.contract.WatchLogs(opts, "ConverterAnchorAdded", _anchorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorConverterRegistryConverterAnchorAdded)
				if err := _BancorConverterRegistry.contract.UnpackLog(event, "ConverterAnchorAdded", log); err != nil {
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

// ParseConverterAnchorAdded is a log parse operation binding the contract event 0xc0a6d303d67b7ed9fa0abae1c48878df32acc0e7ca4334c7dad2bceeee5956fd.
//
// Solidity: event ConverterAnchorAdded(address indexed _anchor)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) ParseConverterAnchorAdded(log types.Log) (*BancorConverterRegistryConverterAnchorAdded, error) {
	event := new(BancorConverterRegistryConverterAnchorAdded)
	if err := _BancorConverterRegistry.contract.UnpackLog(event, "ConverterAnchorAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorConverterRegistryConverterAnchorRemovedIterator is returned from FilterConverterAnchorRemoved and is used to iterate over the raw logs and unpacked data for ConverterAnchorRemoved events raised by the BancorConverterRegistry contract.
type BancorConverterRegistryConverterAnchorRemovedIterator struct {
	Event *BancorConverterRegistryConverterAnchorRemoved // Event containing the contract specifics and raw log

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
func (it *BancorConverterRegistryConverterAnchorRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorConverterRegistryConverterAnchorRemoved)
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
		it.Event = new(BancorConverterRegistryConverterAnchorRemoved)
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
func (it *BancorConverterRegistryConverterAnchorRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorConverterRegistryConverterAnchorRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorConverterRegistryConverterAnchorRemoved represents a ConverterAnchorRemoved event raised by the BancorConverterRegistry contract.
type BancorConverterRegistryConverterAnchorRemoved struct {
	Anchor common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterConverterAnchorRemoved is a free log retrieval operation binding the contract event 0xbfdf1baaa7e4871111360083540f067050014f651c9e4610a2a4a4bdf8bfab5d.
//
// Solidity: event ConverterAnchorRemoved(address indexed _anchor)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) FilterConverterAnchorRemoved(opts *bind.FilterOpts, _anchor []common.Address) (*BancorConverterRegistryConverterAnchorRemovedIterator, error) {

	var _anchorRule []interface{}
	for _, _anchorItem := range _anchor {
		_anchorRule = append(_anchorRule, _anchorItem)
	}

	logs, sub, err := _BancorConverterRegistry.contract.FilterLogs(opts, "ConverterAnchorRemoved", _anchorRule)
	if err != nil {
		return nil, err
	}
	return &BancorConverterRegistryConverterAnchorRemovedIterator{contract: _BancorConverterRegistry.contract, event: "ConverterAnchorRemoved", logs: logs, sub: sub}, nil
}

// WatchConverterAnchorRemoved is a free log subscription operation binding the contract event 0xbfdf1baaa7e4871111360083540f067050014f651c9e4610a2a4a4bdf8bfab5d.
//
// Solidity: event ConverterAnchorRemoved(address indexed _anchor)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) WatchConverterAnchorRemoved(opts *bind.WatchOpts, sink chan<- *BancorConverterRegistryConverterAnchorRemoved, _anchor []common.Address) (event.Subscription, error) {

	var _anchorRule []interface{}
	for _, _anchorItem := range _anchor {
		_anchorRule = append(_anchorRule, _anchorItem)
	}

	logs, sub, err := _BancorConverterRegistry.contract.WatchLogs(opts, "ConverterAnchorRemoved", _anchorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorConverterRegistryConverterAnchorRemoved)
				if err := _BancorConverterRegistry.contract.UnpackLog(event, "ConverterAnchorRemoved", log); err != nil {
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

// ParseConverterAnchorRemoved is a log parse operation binding the contract event 0xbfdf1baaa7e4871111360083540f067050014f651c9e4610a2a4a4bdf8bfab5d.
//
// Solidity: event ConverterAnchorRemoved(address indexed _anchor)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) ParseConverterAnchorRemoved(log types.Log) (*BancorConverterRegistryConverterAnchorRemoved, error) {
	event := new(BancorConverterRegistryConverterAnchorRemoved)
	if err := _BancorConverterRegistry.contract.UnpackLog(event, "ConverterAnchorRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorConverterRegistryConvertibleTokenAddedIterator is returned from FilterConvertibleTokenAdded and is used to iterate over the raw logs and unpacked data for ConvertibleTokenAdded events raised by the BancorConverterRegistry contract.
type BancorConverterRegistryConvertibleTokenAddedIterator struct {
	Event *BancorConverterRegistryConvertibleTokenAdded // Event containing the contract specifics and raw log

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
func (it *BancorConverterRegistryConvertibleTokenAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorConverterRegistryConvertibleTokenAdded)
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
		it.Event = new(BancorConverterRegistryConvertibleTokenAdded)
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
func (it *BancorConverterRegistryConvertibleTokenAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorConverterRegistryConvertibleTokenAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorConverterRegistryConvertibleTokenAdded represents a ConvertibleTokenAdded event raised by the BancorConverterRegistry contract.
type BancorConverterRegistryConvertibleTokenAdded struct {
	ConvertibleToken common.Address
	SmartToken       common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterConvertibleTokenAdded is a free log retrieval operation binding the contract event 0xf2e7cf6d6ed3f77039511409a43d4fa5108f09ab71d72b014380364c910233a5.
//
// Solidity: event ConvertibleTokenAdded(address indexed _convertibleToken, address indexed _smartToken)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) FilterConvertibleTokenAdded(opts *bind.FilterOpts, _convertibleToken []common.Address, _smartToken []common.Address) (*BancorConverterRegistryConvertibleTokenAddedIterator, error) {

	var _convertibleTokenRule []interface{}
	for _, _convertibleTokenItem := range _convertibleToken {
		_convertibleTokenRule = append(_convertibleTokenRule, _convertibleTokenItem)
	}
	var _smartTokenRule []interface{}
	for _, _smartTokenItem := range _smartToken {
		_smartTokenRule = append(_smartTokenRule, _smartTokenItem)
	}

	logs, sub, err := _BancorConverterRegistry.contract.FilterLogs(opts, "ConvertibleTokenAdded", _convertibleTokenRule, _smartTokenRule)
	if err != nil {
		return nil, err
	}
	return &BancorConverterRegistryConvertibleTokenAddedIterator{contract: _BancorConverterRegistry.contract, event: "ConvertibleTokenAdded", logs: logs, sub: sub}, nil
}

// WatchConvertibleTokenAdded is a free log subscription operation binding the contract event 0xf2e7cf6d6ed3f77039511409a43d4fa5108f09ab71d72b014380364c910233a5.
//
// Solidity: event ConvertibleTokenAdded(address indexed _convertibleToken, address indexed _smartToken)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) WatchConvertibleTokenAdded(opts *bind.WatchOpts, sink chan<- *BancorConverterRegistryConvertibleTokenAdded, _convertibleToken []common.Address, _smartToken []common.Address) (event.Subscription, error) {

	var _convertibleTokenRule []interface{}
	for _, _convertibleTokenItem := range _convertibleToken {
		_convertibleTokenRule = append(_convertibleTokenRule, _convertibleTokenItem)
	}
	var _smartTokenRule []interface{}
	for _, _smartTokenItem := range _smartToken {
		_smartTokenRule = append(_smartTokenRule, _smartTokenItem)
	}

	logs, sub, err := _BancorConverterRegistry.contract.WatchLogs(opts, "ConvertibleTokenAdded", _convertibleTokenRule, _smartTokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorConverterRegistryConvertibleTokenAdded)
				if err := _BancorConverterRegistry.contract.UnpackLog(event, "ConvertibleTokenAdded", log); err != nil {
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

// ParseConvertibleTokenAdded is a log parse operation binding the contract event 0xf2e7cf6d6ed3f77039511409a43d4fa5108f09ab71d72b014380364c910233a5.
//
// Solidity: event ConvertibleTokenAdded(address indexed _convertibleToken, address indexed _smartToken)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) ParseConvertibleTokenAdded(log types.Log) (*BancorConverterRegistryConvertibleTokenAdded, error) {
	event := new(BancorConverterRegistryConvertibleTokenAdded)
	if err := _BancorConverterRegistry.contract.UnpackLog(event, "ConvertibleTokenAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorConverterRegistryConvertibleTokenRemovedIterator is returned from FilterConvertibleTokenRemoved and is used to iterate over the raw logs and unpacked data for ConvertibleTokenRemoved events raised by the BancorConverterRegistry contract.
type BancorConverterRegistryConvertibleTokenRemovedIterator struct {
	Event *BancorConverterRegistryConvertibleTokenRemoved // Event containing the contract specifics and raw log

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
func (it *BancorConverterRegistryConvertibleTokenRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorConverterRegistryConvertibleTokenRemoved)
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
		it.Event = new(BancorConverterRegistryConvertibleTokenRemoved)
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
func (it *BancorConverterRegistryConvertibleTokenRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorConverterRegistryConvertibleTokenRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorConverterRegistryConvertibleTokenRemoved represents a ConvertibleTokenRemoved event raised by the BancorConverterRegistry contract.
type BancorConverterRegistryConvertibleTokenRemoved struct {
	ConvertibleToken common.Address
	SmartToken       common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterConvertibleTokenRemoved is a free log retrieval operation binding the contract event 0x9430ad6ff45d6c3e126c7711bf0036bd9bc6b202fa19628abd88e59cf43ced43.
//
// Solidity: event ConvertibleTokenRemoved(address indexed _convertibleToken, address indexed _smartToken)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) FilterConvertibleTokenRemoved(opts *bind.FilterOpts, _convertibleToken []common.Address, _smartToken []common.Address) (*BancorConverterRegistryConvertibleTokenRemovedIterator, error) {

	var _convertibleTokenRule []interface{}
	for _, _convertibleTokenItem := range _convertibleToken {
		_convertibleTokenRule = append(_convertibleTokenRule, _convertibleTokenItem)
	}
	var _smartTokenRule []interface{}
	for _, _smartTokenItem := range _smartToken {
		_smartTokenRule = append(_smartTokenRule, _smartTokenItem)
	}

	logs, sub, err := _BancorConverterRegistry.contract.FilterLogs(opts, "ConvertibleTokenRemoved", _convertibleTokenRule, _smartTokenRule)
	if err != nil {
		return nil, err
	}
	return &BancorConverterRegistryConvertibleTokenRemovedIterator{contract: _BancorConverterRegistry.contract, event: "ConvertibleTokenRemoved", logs: logs, sub: sub}, nil
}

// WatchConvertibleTokenRemoved is a free log subscription operation binding the contract event 0x9430ad6ff45d6c3e126c7711bf0036bd9bc6b202fa19628abd88e59cf43ced43.
//
// Solidity: event ConvertibleTokenRemoved(address indexed _convertibleToken, address indexed _smartToken)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) WatchConvertibleTokenRemoved(opts *bind.WatchOpts, sink chan<- *BancorConverterRegistryConvertibleTokenRemoved, _convertibleToken []common.Address, _smartToken []common.Address) (event.Subscription, error) {

	var _convertibleTokenRule []interface{}
	for _, _convertibleTokenItem := range _convertibleToken {
		_convertibleTokenRule = append(_convertibleTokenRule, _convertibleTokenItem)
	}
	var _smartTokenRule []interface{}
	for _, _smartTokenItem := range _smartToken {
		_smartTokenRule = append(_smartTokenRule, _smartTokenItem)
	}

	logs, sub, err := _BancorConverterRegistry.contract.WatchLogs(opts, "ConvertibleTokenRemoved", _convertibleTokenRule, _smartTokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorConverterRegistryConvertibleTokenRemoved)
				if err := _BancorConverterRegistry.contract.UnpackLog(event, "ConvertibleTokenRemoved", log); err != nil {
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

// ParseConvertibleTokenRemoved is a log parse operation binding the contract event 0x9430ad6ff45d6c3e126c7711bf0036bd9bc6b202fa19628abd88e59cf43ced43.
//
// Solidity: event ConvertibleTokenRemoved(address indexed _convertibleToken, address indexed _smartToken)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) ParseConvertibleTokenRemoved(log types.Log) (*BancorConverterRegistryConvertibleTokenRemoved, error) {
	event := new(BancorConverterRegistryConvertibleTokenRemoved)
	if err := _BancorConverterRegistry.contract.UnpackLog(event, "ConvertibleTokenRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorConverterRegistryLiquidityPoolAddedIterator is returned from FilterLiquidityPoolAdded and is used to iterate over the raw logs and unpacked data for LiquidityPoolAdded events raised by the BancorConverterRegistry contract.
type BancorConverterRegistryLiquidityPoolAddedIterator struct {
	Event *BancorConverterRegistryLiquidityPoolAdded // Event containing the contract specifics and raw log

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
func (it *BancorConverterRegistryLiquidityPoolAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorConverterRegistryLiquidityPoolAdded)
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
		it.Event = new(BancorConverterRegistryLiquidityPoolAdded)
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
func (it *BancorConverterRegistryLiquidityPoolAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorConverterRegistryLiquidityPoolAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorConverterRegistryLiquidityPoolAdded represents a LiquidityPoolAdded event raised by the BancorConverterRegistry contract.
type BancorConverterRegistryLiquidityPoolAdded struct {
	LiquidityPool common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterLiquidityPoolAdded is a free log retrieval operation binding the contract event 0xb893f883ef734b712208a877459424ee509832c57e0461fb1ac99ed4d42f2d89.
//
// Solidity: event LiquidityPoolAdded(address indexed _liquidityPool)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) FilterLiquidityPoolAdded(opts *bind.FilterOpts, _liquidityPool []common.Address) (*BancorConverterRegistryLiquidityPoolAddedIterator, error) {

	var _liquidityPoolRule []interface{}
	for _, _liquidityPoolItem := range _liquidityPool {
		_liquidityPoolRule = append(_liquidityPoolRule, _liquidityPoolItem)
	}

	logs, sub, err := _BancorConverterRegistry.contract.FilterLogs(opts, "LiquidityPoolAdded", _liquidityPoolRule)
	if err != nil {
		return nil, err
	}
	return &BancorConverterRegistryLiquidityPoolAddedIterator{contract: _BancorConverterRegistry.contract, event: "LiquidityPoolAdded", logs: logs, sub: sub}, nil
}

// WatchLiquidityPoolAdded is a free log subscription operation binding the contract event 0xb893f883ef734b712208a877459424ee509832c57e0461fb1ac99ed4d42f2d89.
//
// Solidity: event LiquidityPoolAdded(address indexed _liquidityPool)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) WatchLiquidityPoolAdded(opts *bind.WatchOpts, sink chan<- *BancorConverterRegistryLiquidityPoolAdded, _liquidityPool []common.Address) (event.Subscription, error) {

	var _liquidityPoolRule []interface{}
	for _, _liquidityPoolItem := range _liquidityPool {
		_liquidityPoolRule = append(_liquidityPoolRule, _liquidityPoolItem)
	}

	logs, sub, err := _BancorConverterRegistry.contract.WatchLogs(opts, "LiquidityPoolAdded", _liquidityPoolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorConverterRegistryLiquidityPoolAdded)
				if err := _BancorConverterRegistry.contract.UnpackLog(event, "LiquidityPoolAdded", log); err != nil {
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

// ParseLiquidityPoolAdded is a log parse operation binding the contract event 0xb893f883ef734b712208a877459424ee509832c57e0461fb1ac99ed4d42f2d89.
//
// Solidity: event LiquidityPoolAdded(address indexed _liquidityPool)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) ParseLiquidityPoolAdded(log types.Log) (*BancorConverterRegistryLiquidityPoolAdded, error) {
	event := new(BancorConverterRegistryLiquidityPoolAdded)
	if err := _BancorConverterRegistry.contract.UnpackLog(event, "LiquidityPoolAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorConverterRegistryLiquidityPoolRemovedIterator is returned from FilterLiquidityPoolRemoved and is used to iterate over the raw logs and unpacked data for LiquidityPoolRemoved events raised by the BancorConverterRegistry contract.
type BancorConverterRegistryLiquidityPoolRemovedIterator struct {
	Event *BancorConverterRegistryLiquidityPoolRemoved // Event containing the contract specifics and raw log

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
func (it *BancorConverterRegistryLiquidityPoolRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorConverterRegistryLiquidityPoolRemoved)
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
		it.Event = new(BancorConverterRegistryLiquidityPoolRemoved)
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
func (it *BancorConverterRegistryLiquidityPoolRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorConverterRegistryLiquidityPoolRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorConverterRegistryLiquidityPoolRemoved represents a LiquidityPoolRemoved event raised by the BancorConverterRegistry contract.
type BancorConverterRegistryLiquidityPoolRemoved struct {
	LiquidityPool common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterLiquidityPoolRemoved is a free log retrieval operation binding the contract event 0x59c3fbcae88f30e9b0e35c132a7f68c53231dffa4722f197c7ecb0ee013eee60.
//
// Solidity: event LiquidityPoolRemoved(address indexed _liquidityPool)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) FilterLiquidityPoolRemoved(opts *bind.FilterOpts, _liquidityPool []common.Address) (*BancorConverterRegistryLiquidityPoolRemovedIterator, error) {

	var _liquidityPoolRule []interface{}
	for _, _liquidityPoolItem := range _liquidityPool {
		_liquidityPoolRule = append(_liquidityPoolRule, _liquidityPoolItem)
	}

	logs, sub, err := _BancorConverterRegistry.contract.FilterLogs(opts, "LiquidityPoolRemoved", _liquidityPoolRule)
	if err != nil {
		return nil, err
	}
	return &BancorConverterRegistryLiquidityPoolRemovedIterator{contract: _BancorConverterRegistry.contract, event: "LiquidityPoolRemoved", logs: logs, sub: sub}, nil
}

// WatchLiquidityPoolRemoved is a free log subscription operation binding the contract event 0x59c3fbcae88f30e9b0e35c132a7f68c53231dffa4722f197c7ecb0ee013eee60.
//
// Solidity: event LiquidityPoolRemoved(address indexed _liquidityPool)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) WatchLiquidityPoolRemoved(opts *bind.WatchOpts, sink chan<- *BancorConverterRegistryLiquidityPoolRemoved, _liquidityPool []common.Address) (event.Subscription, error) {

	var _liquidityPoolRule []interface{}
	for _, _liquidityPoolItem := range _liquidityPool {
		_liquidityPoolRule = append(_liquidityPoolRule, _liquidityPoolItem)
	}

	logs, sub, err := _BancorConverterRegistry.contract.WatchLogs(opts, "LiquidityPoolRemoved", _liquidityPoolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorConverterRegistryLiquidityPoolRemoved)
				if err := _BancorConverterRegistry.contract.UnpackLog(event, "LiquidityPoolRemoved", log); err != nil {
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

// ParseLiquidityPoolRemoved is a log parse operation binding the contract event 0x59c3fbcae88f30e9b0e35c132a7f68c53231dffa4722f197c7ecb0ee013eee60.
//
// Solidity: event LiquidityPoolRemoved(address indexed _liquidityPool)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) ParseLiquidityPoolRemoved(log types.Log) (*BancorConverterRegistryLiquidityPoolRemoved, error) {
	event := new(BancorConverterRegistryLiquidityPoolRemoved)
	if err := _BancorConverterRegistry.contract.UnpackLog(event, "LiquidityPoolRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorConverterRegistryOwnerUpdateIterator is returned from FilterOwnerUpdate and is used to iterate over the raw logs and unpacked data for OwnerUpdate events raised by the BancorConverterRegistry contract.
type BancorConverterRegistryOwnerUpdateIterator struct {
	Event *BancorConverterRegistryOwnerUpdate // Event containing the contract specifics and raw log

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
func (it *BancorConverterRegistryOwnerUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorConverterRegistryOwnerUpdate)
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
		it.Event = new(BancorConverterRegistryOwnerUpdate)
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
func (it *BancorConverterRegistryOwnerUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorConverterRegistryOwnerUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorConverterRegistryOwnerUpdate represents a OwnerUpdate event raised by the BancorConverterRegistry contract.
type BancorConverterRegistryOwnerUpdate struct {
	PrevOwner common.Address
	NewOwner  common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterOwnerUpdate is a free log retrieval operation binding the contract event 0x343765429aea5a34b3ff6a3785a98a5abb2597aca87bfbb58632c173d585373a.
//
// Solidity: event OwnerUpdate(address indexed _prevOwner, address indexed _newOwner)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) FilterOwnerUpdate(opts *bind.FilterOpts, _prevOwner []common.Address, _newOwner []common.Address) (*BancorConverterRegistryOwnerUpdateIterator, error) {

	var _prevOwnerRule []interface{}
	for _, _prevOwnerItem := range _prevOwner {
		_prevOwnerRule = append(_prevOwnerRule, _prevOwnerItem)
	}
	var _newOwnerRule []interface{}
	for _, _newOwnerItem := range _newOwner {
		_newOwnerRule = append(_newOwnerRule, _newOwnerItem)
	}

	logs, sub, err := _BancorConverterRegistry.contract.FilterLogs(opts, "OwnerUpdate", _prevOwnerRule, _newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &BancorConverterRegistryOwnerUpdateIterator{contract: _BancorConverterRegistry.contract, event: "OwnerUpdate", logs: logs, sub: sub}, nil
}

// WatchOwnerUpdate is a free log subscription operation binding the contract event 0x343765429aea5a34b3ff6a3785a98a5abb2597aca87bfbb58632c173d585373a.
//
// Solidity: event OwnerUpdate(address indexed _prevOwner, address indexed _newOwner)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) WatchOwnerUpdate(opts *bind.WatchOpts, sink chan<- *BancorConverterRegistryOwnerUpdate, _prevOwner []common.Address, _newOwner []common.Address) (event.Subscription, error) {

	var _prevOwnerRule []interface{}
	for _, _prevOwnerItem := range _prevOwner {
		_prevOwnerRule = append(_prevOwnerRule, _prevOwnerItem)
	}
	var _newOwnerRule []interface{}
	for _, _newOwnerItem := range _newOwner {
		_newOwnerRule = append(_newOwnerRule, _newOwnerItem)
	}

	logs, sub, err := _BancorConverterRegistry.contract.WatchLogs(opts, "OwnerUpdate", _prevOwnerRule, _newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorConverterRegistryOwnerUpdate)
				if err := _BancorConverterRegistry.contract.UnpackLog(event, "OwnerUpdate", log); err != nil {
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

// ParseOwnerUpdate is a log parse operation binding the contract event 0x343765429aea5a34b3ff6a3785a98a5abb2597aca87bfbb58632c173d585373a.
//
// Solidity: event OwnerUpdate(address indexed _prevOwner, address indexed _newOwner)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) ParseOwnerUpdate(log types.Log) (*BancorConverterRegistryOwnerUpdate, error) {
	event := new(BancorConverterRegistryOwnerUpdate)
	if err := _BancorConverterRegistry.contract.UnpackLog(event, "OwnerUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorConverterRegistrySmartTokenAddedIterator is returned from FilterSmartTokenAdded and is used to iterate over the raw logs and unpacked data for SmartTokenAdded events raised by the BancorConverterRegistry contract.
type BancorConverterRegistrySmartTokenAddedIterator struct {
	Event *BancorConverterRegistrySmartTokenAdded // Event containing the contract specifics and raw log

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
func (it *BancorConverterRegistrySmartTokenAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorConverterRegistrySmartTokenAdded)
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
		it.Event = new(BancorConverterRegistrySmartTokenAdded)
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
func (it *BancorConverterRegistrySmartTokenAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorConverterRegistrySmartTokenAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorConverterRegistrySmartTokenAdded represents a SmartTokenAdded event raised by the BancorConverterRegistry contract.
type BancorConverterRegistrySmartTokenAdded struct {
	SmartToken common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSmartTokenAdded is a free log retrieval operation binding the contract event 0x88881feecdf61136ac4bdb1f681f2f3746a82910263d21ffea94750d2a78c0ab.
//
// Solidity: event SmartTokenAdded(address indexed _smartToken)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) FilterSmartTokenAdded(opts *bind.FilterOpts, _smartToken []common.Address) (*BancorConverterRegistrySmartTokenAddedIterator, error) {

	var _smartTokenRule []interface{}
	for _, _smartTokenItem := range _smartToken {
		_smartTokenRule = append(_smartTokenRule, _smartTokenItem)
	}

	logs, sub, err := _BancorConverterRegistry.contract.FilterLogs(opts, "SmartTokenAdded", _smartTokenRule)
	if err != nil {
		return nil, err
	}
	return &BancorConverterRegistrySmartTokenAddedIterator{contract: _BancorConverterRegistry.contract, event: "SmartTokenAdded", logs: logs, sub: sub}, nil
}

// WatchSmartTokenAdded is a free log subscription operation binding the contract event 0x88881feecdf61136ac4bdb1f681f2f3746a82910263d21ffea94750d2a78c0ab.
//
// Solidity: event SmartTokenAdded(address indexed _smartToken)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) WatchSmartTokenAdded(opts *bind.WatchOpts, sink chan<- *BancorConverterRegistrySmartTokenAdded, _smartToken []common.Address) (event.Subscription, error) {

	var _smartTokenRule []interface{}
	for _, _smartTokenItem := range _smartToken {
		_smartTokenRule = append(_smartTokenRule, _smartTokenItem)
	}

	logs, sub, err := _BancorConverterRegistry.contract.WatchLogs(opts, "SmartTokenAdded", _smartTokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorConverterRegistrySmartTokenAdded)
				if err := _BancorConverterRegistry.contract.UnpackLog(event, "SmartTokenAdded", log); err != nil {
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

// ParseSmartTokenAdded is a log parse operation binding the contract event 0x88881feecdf61136ac4bdb1f681f2f3746a82910263d21ffea94750d2a78c0ab.
//
// Solidity: event SmartTokenAdded(address indexed _smartToken)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) ParseSmartTokenAdded(log types.Log) (*BancorConverterRegistrySmartTokenAdded, error) {
	event := new(BancorConverterRegistrySmartTokenAdded)
	if err := _BancorConverterRegistry.contract.UnpackLog(event, "SmartTokenAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BancorConverterRegistrySmartTokenRemovedIterator is returned from FilterSmartTokenRemoved and is used to iterate over the raw logs and unpacked data for SmartTokenRemoved events raised by the BancorConverterRegistry contract.
type BancorConverterRegistrySmartTokenRemovedIterator struct {
	Event *BancorConverterRegistrySmartTokenRemoved // Event containing the contract specifics and raw log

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
func (it *BancorConverterRegistrySmartTokenRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BancorConverterRegistrySmartTokenRemoved)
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
		it.Event = new(BancorConverterRegistrySmartTokenRemoved)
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
func (it *BancorConverterRegistrySmartTokenRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BancorConverterRegistrySmartTokenRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BancorConverterRegistrySmartTokenRemoved represents a SmartTokenRemoved event raised by the BancorConverterRegistry contract.
type BancorConverterRegistrySmartTokenRemoved struct {
	SmartToken common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSmartTokenRemoved is a free log retrieval operation binding the contract event 0x2aff63790c7da80d1c50ede92d23bc841c384837735c92c184331f3d7b91e5bf.
//
// Solidity: event SmartTokenRemoved(address indexed _smartToken)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) FilterSmartTokenRemoved(opts *bind.FilterOpts, _smartToken []common.Address) (*BancorConverterRegistrySmartTokenRemovedIterator, error) {

	var _smartTokenRule []interface{}
	for _, _smartTokenItem := range _smartToken {
		_smartTokenRule = append(_smartTokenRule, _smartTokenItem)
	}

	logs, sub, err := _BancorConverterRegistry.contract.FilterLogs(opts, "SmartTokenRemoved", _smartTokenRule)
	if err != nil {
		return nil, err
	}
	return &BancorConverterRegistrySmartTokenRemovedIterator{contract: _BancorConverterRegistry.contract, event: "SmartTokenRemoved", logs: logs, sub: sub}, nil
}

// WatchSmartTokenRemoved is a free log subscription operation binding the contract event 0x2aff63790c7da80d1c50ede92d23bc841c384837735c92c184331f3d7b91e5bf.
//
// Solidity: event SmartTokenRemoved(address indexed _smartToken)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) WatchSmartTokenRemoved(opts *bind.WatchOpts, sink chan<- *BancorConverterRegistrySmartTokenRemoved, _smartToken []common.Address) (event.Subscription, error) {

	var _smartTokenRule []interface{}
	for _, _smartTokenItem := range _smartToken {
		_smartTokenRule = append(_smartTokenRule, _smartTokenItem)
	}

	logs, sub, err := _BancorConverterRegistry.contract.WatchLogs(opts, "SmartTokenRemoved", _smartTokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BancorConverterRegistrySmartTokenRemoved)
				if err := _BancorConverterRegistry.contract.UnpackLog(event, "SmartTokenRemoved", log); err != nil {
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

// ParseSmartTokenRemoved is a log parse operation binding the contract event 0x2aff63790c7da80d1c50ede92d23bc841c384837735c92c184331f3d7b91e5bf.
//
// Solidity: event SmartTokenRemoved(address indexed _smartToken)
func (_BancorConverterRegistry *BancorConverterRegistryFilterer) ParseSmartTokenRemoved(log types.Log) (*BancorConverterRegistrySmartTokenRemoved, error) {
	event := new(BancorConverterRegistrySmartTokenRemoved)
	if err := _BancorConverterRegistry.contract.UnpackLog(event, "SmartTokenRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
