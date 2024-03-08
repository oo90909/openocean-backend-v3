// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package solidly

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

// CamelotFactoryMetaData contains all meta data concerning the CamelotFactory contract.
var CamelotFactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"feeTo_\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"prevOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"FeePercentOwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"prevFeeTo\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newFeeTo\",\"type\":\"address\"}],\"name\":\"FeeToTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"prevOwnerFeeShare\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"ownerFeeShare\",\"type\":\"uint256\"}],\"name\":\"OwnerFeeShareUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"prevOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"pair\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"length\",\"type\":\"uint256\"}],\"name\":\"PairCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"referrer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"prevReferrerFeeShare\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"referrerFeeShare\",\"type\":\"uint256\"}],\"name\":\"ReferrerFeeShareUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"prevOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"SetStableOwnershipTransferred\",\"type\":\"event\"},{\"constant\":true,\"inputs\":[],\"name\":\"OWNER_FEE_SHARE_MAX\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"REFERER_FEE_SHARE_MAX\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"allPairs\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"allPairsLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenB\",\"type\":\"address\"}],\"name\":\"createPair\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"pair\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"feeInfo\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_ownerFeeShare\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_feeTo\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"feePercentOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"feeTo\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"getPair\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"ownerFeeShare\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"referrersFeeShare\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"internalType\":\"address\",\"name\":\"_feePercentOwner\",\"type\":\"address\"}],\"name\":\"setFeePercentOwner\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"internalType\":\"address\",\"name\":\"_feeTo\",\"type\":\"address\"}],\"name\":\"setFeeTo\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"}],\"name\":\"setOwner\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newOwnerFeeShare\",\"type\":\"uint256\"}],\"name\":\"setOwnerFeeShare\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"internalType\":\"address\",\"name\":\"referrer\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"referrerFeeShare\",\"type\":\"uint256\"}],\"name\":\"setReferrerFeeShare\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"internalType\":\"address\",\"name\":\"_setStableOwner\",\"type\":\"address\"}],\"name\":\"setSetStableOwner\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"setStableOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// CamelotFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use CamelotFactoryMetaData.ABI instead.
var CamelotFactoryABI = CamelotFactoryMetaData.ABI

// CamelotFactory is an auto generated Go binding around an Ethereum contract.
type CamelotFactory struct {
	CamelotFactoryCaller     // Read-only binding to the contract
	CamelotFactoryTransactor // Write-only binding to the contract
	CamelotFactoryFilterer   // Log filterer for contract events
}

// CamelotFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type CamelotFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CamelotFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type CamelotFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CamelotFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type CamelotFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CamelotFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type CamelotFactorySession struct {
	Contract     *CamelotFactory   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// CamelotFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type CamelotFactoryCallerSession struct {
	Contract *CamelotFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// CamelotFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type CamelotFactoryTransactorSession struct {
	Contract     *CamelotFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// CamelotFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type CamelotFactoryRaw struct {
	Contract *CamelotFactory // Generic contract binding to access the raw methods on
}

// CamelotFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type CamelotFactoryCallerRaw struct {
	Contract *CamelotFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// CamelotFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type CamelotFactoryTransactorRaw struct {
	Contract *CamelotFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewCamelotFactory creates a new instance of CamelotFactory, bound to a specific deployed contract.
func NewCamelotFactory(address common.Address, backend bind.ContractBackend) (*CamelotFactory, error) {
	contract, err := bindCamelotFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &CamelotFactory{CamelotFactoryCaller: CamelotFactoryCaller{contract: contract}, CamelotFactoryTransactor: CamelotFactoryTransactor{contract: contract}, CamelotFactoryFilterer: CamelotFactoryFilterer{contract: contract}}, nil
}

// NewCamelotFactoryCaller creates a new read-only instance of CamelotFactory, bound to a specific deployed contract.
func NewCamelotFactoryCaller(address common.Address, caller bind.ContractCaller) (*CamelotFactoryCaller, error) {
	contract, err := bindCamelotFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &CamelotFactoryCaller{contract: contract}, nil
}

// NewCamelotFactoryTransactor creates a new write-only instance of CamelotFactory, bound to a specific deployed contract.
func NewCamelotFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*CamelotFactoryTransactor, error) {
	contract, err := bindCamelotFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &CamelotFactoryTransactor{contract: contract}, nil
}

// NewCamelotFactoryFilterer creates a new log filterer instance of CamelotFactory, bound to a specific deployed contract.
func NewCamelotFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*CamelotFactoryFilterer, error) {
	contract, err := bindCamelotFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &CamelotFactoryFilterer{contract: contract}, nil
}

// bindCamelotFactory binds a generic wrapper to an already deployed contract.
func bindCamelotFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := CamelotFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CamelotFactory *CamelotFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CamelotFactory.Contract.CamelotFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CamelotFactory *CamelotFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CamelotFactory.Contract.CamelotFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CamelotFactory *CamelotFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CamelotFactory.Contract.CamelotFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CamelotFactory *CamelotFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CamelotFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CamelotFactory *CamelotFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CamelotFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CamelotFactory *CamelotFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CamelotFactory.Contract.contract.Transact(opts, method, params...)
}

// OWNERFEESHAREMAX is a free data retrieval call binding the contract method 0x90fd0687.
//
// Solidity: function OWNER_FEE_SHARE_MAX() view returns(uint256)
func (_CamelotFactory *CamelotFactoryCaller) OWNERFEESHAREMAX(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _CamelotFactory.contract.Call(opts, &out, "OWNER_FEE_SHARE_MAX")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// OWNERFEESHAREMAX is a free data retrieval call binding the contract method 0x90fd0687.
//
// Solidity: function OWNER_FEE_SHARE_MAX() view returns(uint256)
func (_CamelotFactory *CamelotFactorySession) OWNERFEESHAREMAX() (*big.Int, error) {
	return _CamelotFactory.Contract.OWNERFEESHAREMAX(&_CamelotFactory.CallOpts)
}

// OWNERFEESHAREMAX is a free data retrieval call binding the contract method 0x90fd0687.
//
// Solidity: function OWNER_FEE_SHARE_MAX() view returns(uint256)
func (_CamelotFactory *CamelotFactoryCallerSession) OWNERFEESHAREMAX() (*big.Int, error) {
	return _CamelotFactory.Contract.OWNERFEESHAREMAX(&_CamelotFactory.CallOpts)
}

// REFERERFEESHAREMAX is a free data retrieval call binding the contract method 0x1850bd76.
//
// Solidity: function REFERER_FEE_SHARE_MAX() view returns(uint256)
func (_CamelotFactory *CamelotFactoryCaller) REFERERFEESHAREMAX(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _CamelotFactory.contract.Call(opts, &out, "REFERER_FEE_SHARE_MAX")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// REFERERFEESHAREMAX is a free data retrieval call binding the contract method 0x1850bd76.
//
// Solidity: function REFERER_FEE_SHARE_MAX() view returns(uint256)
func (_CamelotFactory *CamelotFactorySession) REFERERFEESHAREMAX() (*big.Int, error) {
	return _CamelotFactory.Contract.REFERERFEESHAREMAX(&_CamelotFactory.CallOpts)
}

// REFERERFEESHAREMAX is a free data retrieval call binding the contract method 0x1850bd76.
//
// Solidity: function REFERER_FEE_SHARE_MAX() view returns(uint256)
func (_CamelotFactory *CamelotFactoryCallerSession) REFERERFEESHAREMAX() (*big.Int, error) {
	return _CamelotFactory.Contract.REFERERFEESHAREMAX(&_CamelotFactory.CallOpts)
}

// AllPairs is a free data retrieval call binding the contract method 0x1e3dd18b.
//
// Solidity: function allPairs(uint256 ) view returns(address)
func (_CamelotFactory *CamelotFactoryCaller) AllPairs(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _CamelotFactory.contract.Call(opts, &out, "allPairs", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AllPairs is a free data retrieval call binding the contract method 0x1e3dd18b.
//
// Solidity: function allPairs(uint256 ) view returns(address)
func (_CamelotFactory *CamelotFactorySession) AllPairs(arg0 *big.Int) (common.Address, error) {
	return _CamelotFactory.Contract.AllPairs(&_CamelotFactory.CallOpts, arg0)
}

// AllPairs is a free data retrieval call binding the contract method 0x1e3dd18b.
//
// Solidity: function allPairs(uint256 ) view returns(address)
func (_CamelotFactory *CamelotFactoryCallerSession) AllPairs(arg0 *big.Int) (common.Address, error) {
	return _CamelotFactory.Contract.AllPairs(&_CamelotFactory.CallOpts, arg0)
}

// AllPairsLength is a free data retrieval call binding the contract method 0x574f2ba3.
//
// Solidity: function allPairsLength() view returns(uint256)
func (_CamelotFactory *CamelotFactoryCaller) AllPairsLength(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _CamelotFactory.contract.Call(opts, &out, "allPairsLength")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AllPairsLength is a free data retrieval call binding the contract method 0x574f2ba3.
//
// Solidity: function allPairsLength() view returns(uint256)
func (_CamelotFactory *CamelotFactorySession) AllPairsLength() (*big.Int, error) {
	return _CamelotFactory.Contract.AllPairsLength(&_CamelotFactory.CallOpts)
}

// AllPairsLength is a free data retrieval call binding the contract method 0x574f2ba3.
//
// Solidity: function allPairsLength() view returns(uint256)
func (_CamelotFactory *CamelotFactoryCallerSession) AllPairsLength() (*big.Int, error) {
	return _CamelotFactory.Contract.AllPairsLength(&_CamelotFactory.CallOpts)
}

// FeeInfo is a free data retrieval call binding the contract method 0x995b5aae.
//
// Solidity: function feeInfo() view returns(uint256 _ownerFeeShare, address _feeTo)
func (_CamelotFactory *CamelotFactoryCaller) FeeInfo(opts *bind.CallOpts) (struct {
	OwnerFeeShare *big.Int
	FeeTo         common.Address
}, error) {
	var out []interface{}
	err := _CamelotFactory.contract.Call(opts, &out, "feeInfo")

	outstruct := new(struct {
		OwnerFeeShare *big.Int
		FeeTo         common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.OwnerFeeShare = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.FeeTo = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// FeeInfo is a free data retrieval call binding the contract method 0x995b5aae.
//
// Solidity: function feeInfo() view returns(uint256 _ownerFeeShare, address _feeTo)
func (_CamelotFactory *CamelotFactorySession) FeeInfo() (struct {
	OwnerFeeShare *big.Int
	FeeTo         common.Address
}, error) {
	return _CamelotFactory.Contract.FeeInfo(&_CamelotFactory.CallOpts)
}

// FeeInfo is a free data retrieval call binding the contract method 0x995b5aae.
//
// Solidity: function feeInfo() view returns(uint256 _ownerFeeShare, address _feeTo)
func (_CamelotFactory *CamelotFactoryCallerSession) FeeInfo() (struct {
	OwnerFeeShare *big.Int
	FeeTo         common.Address
}, error) {
	return _CamelotFactory.Contract.FeeInfo(&_CamelotFactory.CallOpts)
}

// FeePercentOwner is a free data retrieval call binding the contract method 0x4c217715.
//
// Solidity: function feePercentOwner() view returns(address)
func (_CamelotFactory *CamelotFactoryCaller) FeePercentOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CamelotFactory.contract.Call(opts, &out, "feePercentOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FeePercentOwner is a free data retrieval call binding the contract method 0x4c217715.
//
// Solidity: function feePercentOwner() view returns(address)
func (_CamelotFactory *CamelotFactorySession) FeePercentOwner() (common.Address, error) {
	return _CamelotFactory.Contract.FeePercentOwner(&_CamelotFactory.CallOpts)
}

// FeePercentOwner is a free data retrieval call binding the contract method 0x4c217715.
//
// Solidity: function feePercentOwner() view returns(address)
func (_CamelotFactory *CamelotFactoryCallerSession) FeePercentOwner() (common.Address, error) {
	return _CamelotFactory.Contract.FeePercentOwner(&_CamelotFactory.CallOpts)
}

// FeeTo is a free data retrieval call binding the contract method 0x017e7e58.
//
// Solidity: function feeTo() view returns(address)
func (_CamelotFactory *CamelotFactoryCaller) FeeTo(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CamelotFactory.contract.Call(opts, &out, "feeTo")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FeeTo is a free data retrieval call binding the contract method 0x017e7e58.
//
// Solidity: function feeTo() view returns(address)
func (_CamelotFactory *CamelotFactorySession) FeeTo() (common.Address, error) {
	return _CamelotFactory.Contract.FeeTo(&_CamelotFactory.CallOpts)
}

// FeeTo is a free data retrieval call binding the contract method 0x017e7e58.
//
// Solidity: function feeTo() view returns(address)
func (_CamelotFactory *CamelotFactoryCallerSession) FeeTo() (common.Address, error) {
	return _CamelotFactory.Contract.FeeTo(&_CamelotFactory.CallOpts)
}

// GetPair is a free data retrieval call binding the contract method 0xe6a43905.
//
// Solidity: function getPair(address , address ) view returns(address)
func (_CamelotFactory *CamelotFactoryCaller) GetPair(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (common.Address, error) {
	var out []interface{}
	err := _CamelotFactory.contract.Call(opts, &out, "getPair", arg0, arg1)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetPair is a free data retrieval call binding the contract method 0xe6a43905.
//
// Solidity: function getPair(address , address ) view returns(address)
func (_CamelotFactory *CamelotFactorySession) GetPair(arg0 common.Address, arg1 common.Address) (common.Address, error) {
	return _CamelotFactory.Contract.GetPair(&_CamelotFactory.CallOpts, arg0, arg1)
}

// GetPair is a free data retrieval call binding the contract method 0xe6a43905.
//
// Solidity: function getPair(address , address ) view returns(address)
func (_CamelotFactory *CamelotFactoryCallerSession) GetPair(arg0 common.Address, arg1 common.Address) (common.Address, error) {
	return _CamelotFactory.Contract.GetPair(&_CamelotFactory.CallOpts, arg0, arg1)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CamelotFactory *CamelotFactoryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CamelotFactory.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CamelotFactory *CamelotFactorySession) Owner() (common.Address, error) {
	return _CamelotFactory.Contract.Owner(&_CamelotFactory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CamelotFactory *CamelotFactoryCallerSession) Owner() (common.Address, error) {
	return _CamelotFactory.Contract.Owner(&_CamelotFactory.CallOpts)
}

// OwnerFeeShare is a free data retrieval call binding the contract method 0x69c8b572.
//
// Solidity: function ownerFeeShare() view returns(uint256)
func (_CamelotFactory *CamelotFactoryCaller) OwnerFeeShare(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _CamelotFactory.contract.Call(opts, &out, "ownerFeeShare")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// OwnerFeeShare is a free data retrieval call binding the contract method 0x69c8b572.
//
// Solidity: function ownerFeeShare() view returns(uint256)
func (_CamelotFactory *CamelotFactorySession) OwnerFeeShare() (*big.Int, error) {
	return _CamelotFactory.Contract.OwnerFeeShare(&_CamelotFactory.CallOpts)
}

// OwnerFeeShare is a free data retrieval call binding the contract method 0x69c8b572.
//
// Solidity: function ownerFeeShare() view returns(uint256)
func (_CamelotFactory *CamelotFactoryCallerSession) OwnerFeeShare() (*big.Int, error) {
	return _CamelotFactory.Contract.OwnerFeeShare(&_CamelotFactory.CallOpts)
}

// ReferrersFeeShare is a free data retrieval call binding the contract method 0x7183d47c.
//
// Solidity: function referrersFeeShare(address ) view returns(uint256)
func (_CamelotFactory *CamelotFactoryCaller) ReferrersFeeShare(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _CamelotFactory.contract.Call(opts, &out, "referrersFeeShare", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ReferrersFeeShare is a free data retrieval call binding the contract method 0x7183d47c.
//
// Solidity: function referrersFeeShare(address ) view returns(uint256)
func (_CamelotFactory *CamelotFactorySession) ReferrersFeeShare(arg0 common.Address) (*big.Int, error) {
	return _CamelotFactory.Contract.ReferrersFeeShare(&_CamelotFactory.CallOpts, arg0)
}

// ReferrersFeeShare is a free data retrieval call binding the contract method 0x7183d47c.
//
// Solidity: function referrersFeeShare(address ) view returns(uint256)
func (_CamelotFactory *CamelotFactoryCallerSession) ReferrersFeeShare(arg0 common.Address) (*big.Int, error) {
	return _CamelotFactory.Contract.ReferrersFeeShare(&_CamelotFactory.CallOpts, arg0)
}

// SetStableOwner is a free data retrieval call binding the contract method 0xfc39026a.
//
// Solidity: function setStableOwner() view returns(address)
func (_CamelotFactory *CamelotFactoryCaller) SetStableOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CamelotFactory.contract.Call(opts, &out, "setStableOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SetStableOwner is a free data retrieval call binding the contract method 0xfc39026a.
//
// Solidity: function setStableOwner() view returns(address)
func (_CamelotFactory *CamelotFactorySession) SetStableOwner() (common.Address, error) {
	return _CamelotFactory.Contract.SetStableOwner(&_CamelotFactory.CallOpts)
}

// SetStableOwner is a free data retrieval call binding the contract method 0xfc39026a.
//
// Solidity: function setStableOwner() view returns(address)
func (_CamelotFactory *CamelotFactoryCallerSession) SetStableOwner() (common.Address, error) {
	return _CamelotFactory.Contract.SetStableOwner(&_CamelotFactory.CallOpts)
}

// CreatePair is a paid mutator transaction binding the contract method 0xc9c65396.
//
// Solidity: function createPair(address tokenA, address tokenB) returns(address pair)
func (_CamelotFactory *CamelotFactoryTransactor) CreatePair(opts *bind.TransactOpts, tokenA common.Address, tokenB common.Address) (*types.Transaction, error) {
	return _CamelotFactory.contract.Transact(opts, "createPair", tokenA, tokenB)
}

// CreatePair is a paid mutator transaction binding the contract method 0xc9c65396.
//
// Solidity: function createPair(address tokenA, address tokenB) returns(address pair)
func (_CamelotFactory *CamelotFactorySession) CreatePair(tokenA common.Address, tokenB common.Address) (*types.Transaction, error) {
	return _CamelotFactory.Contract.CreatePair(&_CamelotFactory.TransactOpts, tokenA, tokenB)
}

// CreatePair is a paid mutator transaction binding the contract method 0xc9c65396.
//
// Solidity: function createPair(address tokenA, address tokenB) returns(address pair)
func (_CamelotFactory *CamelotFactoryTransactorSession) CreatePair(tokenA common.Address, tokenB common.Address) (*types.Transaction, error) {
	return _CamelotFactory.Contract.CreatePair(&_CamelotFactory.TransactOpts, tokenA, tokenB)
}

// SetFeePercentOwner is a paid mutator transaction binding the contract method 0xe93f6585.
//
// Solidity: function setFeePercentOwner(address _feePercentOwner) returns()
func (_CamelotFactory *CamelotFactoryTransactor) SetFeePercentOwner(opts *bind.TransactOpts, _feePercentOwner common.Address) (*types.Transaction, error) {
	return _CamelotFactory.contract.Transact(opts, "setFeePercentOwner", _feePercentOwner)
}

// SetFeePercentOwner is a paid mutator transaction binding the contract method 0xe93f6585.
//
// Solidity: function setFeePercentOwner(address _feePercentOwner) returns()
func (_CamelotFactory *CamelotFactorySession) SetFeePercentOwner(_feePercentOwner common.Address) (*types.Transaction, error) {
	return _CamelotFactory.Contract.SetFeePercentOwner(&_CamelotFactory.TransactOpts, _feePercentOwner)
}

// SetFeePercentOwner is a paid mutator transaction binding the contract method 0xe93f6585.
//
// Solidity: function setFeePercentOwner(address _feePercentOwner) returns()
func (_CamelotFactory *CamelotFactoryTransactorSession) SetFeePercentOwner(_feePercentOwner common.Address) (*types.Transaction, error) {
	return _CamelotFactory.Contract.SetFeePercentOwner(&_CamelotFactory.TransactOpts, _feePercentOwner)
}

// SetFeeTo is a paid mutator transaction binding the contract method 0xf46901ed.
//
// Solidity: function setFeeTo(address _feeTo) returns()
func (_CamelotFactory *CamelotFactoryTransactor) SetFeeTo(opts *bind.TransactOpts, _feeTo common.Address) (*types.Transaction, error) {
	return _CamelotFactory.contract.Transact(opts, "setFeeTo", _feeTo)
}

// SetFeeTo is a paid mutator transaction binding the contract method 0xf46901ed.
//
// Solidity: function setFeeTo(address _feeTo) returns()
func (_CamelotFactory *CamelotFactorySession) SetFeeTo(_feeTo common.Address) (*types.Transaction, error) {
	return _CamelotFactory.Contract.SetFeeTo(&_CamelotFactory.TransactOpts, _feeTo)
}

// SetFeeTo is a paid mutator transaction binding the contract method 0xf46901ed.
//
// Solidity: function setFeeTo(address _feeTo) returns()
func (_CamelotFactory *CamelotFactoryTransactorSession) SetFeeTo(_feeTo common.Address) (*types.Transaction, error) {
	return _CamelotFactory.Contract.SetFeeTo(&_CamelotFactory.TransactOpts, _feeTo)
}

// SetOwner is a paid mutator transaction binding the contract method 0x13af4035.
//
// Solidity: function setOwner(address _owner) returns()
func (_CamelotFactory *CamelotFactoryTransactor) SetOwner(opts *bind.TransactOpts, _owner common.Address) (*types.Transaction, error) {
	return _CamelotFactory.contract.Transact(opts, "setOwner", _owner)
}

// SetOwner is a paid mutator transaction binding the contract method 0x13af4035.
//
// Solidity: function setOwner(address _owner) returns()
func (_CamelotFactory *CamelotFactorySession) SetOwner(_owner common.Address) (*types.Transaction, error) {
	return _CamelotFactory.Contract.SetOwner(&_CamelotFactory.TransactOpts, _owner)
}

// SetOwner is a paid mutator transaction binding the contract method 0x13af4035.
//
// Solidity: function setOwner(address _owner) returns()
func (_CamelotFactory *CamelotFactoryTransactorSession) SetOwner(_owner common.Address) (*types.Transaction, error) {
	return _CamelotFactory.Contract.SetOwner(&_CamelotFactory.TransactOpts, _owner)
}

// SetOwnerFeeShare is a paid mutator transaction binding the contract method 0x91b83178.
//
// Solidity: function setOwnerFeeShare(uint256 newOwnerFeeShare) returns()
func (_CamelotFactory *CamelotFactoryTransactor) SetOwnerFeeShare(opts *bind.TransactOpts, newOwnerFeeShare *big.Int) (*types.Transaction, error) {
	return _CamelotFactory.contract.Transact(opts, "setOwnerFeeShare", newOwnerFeeShare)
}

// SetOwnerFeeShare is a paid mutator transaction binding the contract method 0x91b83178.
//
// Solidity: function setOwnerFeeShare(uint256 newOwnerFeeShare) returns()
func (_CamelotFactory *CamelotFactorySession) SetOwnerFeeShare(newOwnerFeeShare *big.Int) (*types.Transaction, error) {
	return _CamelotFactory.Contract.SetOwnerFeeShare(&_CamelotFactory.TransactOpts, newOwnerFeeShare)
}

// SetOwnerFeeShare is a paid mutator transaction binding the contract method 0x91b83178.
//
// Solidity: function setOwnerFeeShare(uint256 newOwnerFeeShare) returns()
func (_CamelotFactory *CamelotFactoryTransactorSession) SetOwnerFeeShare(newOwnerFeeShare *big.Int) (*types.Transaction, error) {
	return _CamelotFactory.Contract.SetOwnerFeeShare(&_CamelotFactory.TransactOpts, newOwnerFeeShare)
}

// SetReferrerFeeShare is a paid mutator transaction binding the contract method 0xc1cf3c7f.
//
// Solidity: function setReferrerFeeShare(address referrer, uint256 referrerFeeShare) returns()
func (_CamelotFactory *CamelotFactoryTransactor) SetReferrerFeeShare(opts *bind.TransactOpts, referrer common.Address, referrerFeeShare *big.Int) (*types.Transaction, error) {
	return _CamelotFactory.contract.Transact(opts, "setReferrerFeeShare", referrer, referrerFeeShare)
}

// SetReferrerFeeShare is a paid mutator transaction binding the contract method 0xc1cf3c7f.
//
// Solidity: function setReferrerFeeShare(address referrer, uint256 referrerFeeShare) returns()
func (_CamelotFactory *CamelotFactorySession) SetReferrerFeeShare(referrer common.Address, referrerFeeShare *big.Int) (*types.Transaction, error) {
	return _CamelotFactory.Contract.SetReferrerFeeShare(&_CamelotFactory.TransactOpts, referrer, referrerFeeShare)
}

// SetReferrerFeeShare is a paid mutator transaction binding the contract method 0xc1cf3c7f.
//
// Solidity: function setReferrerFeeShare(address referrer, uint256 referrerFeeShare) returns()
func (_CamelotFactory *CamelotFactoryTransactorSession) SetReferrerFeeShare(referrer common.Address, referrerFeeShare *big.Int) (*types.Transaction, error) {
	return _CamelotFactory.Contract.SetReferrerFeeShare(&_CamelotFactory.TransactOpts, referrer, referrerFeeShare)
}

// SetSetStableOwner is a paid mutator transaction binding the contract method 0x8692fa7d.
//
// Solidity: function setSetStableOwner(address _setStableOwner) returns()
func (_CamelotFactory *CamelotFactoryTransactor) SetSetStableOwner(opts *bind.TransactOpts, _setStableOwner common.Address) (*types.Transaction, error) {
	return _CamelotFactory.contract.Transact(opts, "setSetStableOwner", _setStableOwner)
}

// SetSetStableOwner is a paid mutator transaction binding the contract method 0x8692fa7d.
//
// Solidity: function setSetStableOwner(address _setStableOwner) returns()
func (_CamelotFactory *CamelotFactorySession) SetSetStableOwner(_setStableOwner common.Address) (*types.Transaction, error) {
	return _CamelotFactory.Contract.SetSetStableOwner(&_CamelotFactory.TransactOpts, _setStableOwner)
}

// SetSetStableOwner is a paid mutator transaction binding the contract method 0x8692fa7d.
//
// Solidity: function setSetStableOwner(address _setStableOwner) returns()
func (_CamelotFactory *CamelotFactoryTransactorSession) SetSetStableOwner(_setStableOwner common.Address) (*types.Transaction, error) {
	return _CamelotFactory.Contract.SetSetStableOwner(&_CamelotFactory.TransactOpts, _setStableOwner)
}

// CamelotFactoryFeePercentOwnershipTransferredIterator is returned from FilterFeePercentOwnershipTransferred and is used to iterate over the raw logs and unpacked data for FeePercentOwnershipTransferred events raised by the CamelotFactory contract.
type CamelotFactoryFeePercentOwnershipTransferredIterator struct {
	Event *CamelotFactoryFeePercentOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *CamelotFactoryFeePercentOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CamelotFactoryFeePercentOwnershipTransferred)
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
		it.Event = new(CamelotFactoryFeePercentOwnershipTransferred)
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
func (it *CamelotFactoryFeePercentOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CamelotFactoryFeePercentOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CamelotFactoryFeePercentOwnershipTransferred represents a FeePercentOwnershipTransferred event raised by the CamelotFactory contract.
type CamelotFactoryFeePercentOwnershipTransferred struct {
	PrevOwner common.Address
	NewOwner  common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterFeePercentOwnershipTransferred is a free log retrieval operation binding the contract event 0xf14fcb76f5835c1d416cc224ffc209c65749cede0d23fd6e6035d4dd1c2e0f8c.
//
// Solidity: event FeePercentOwnershipTransferred(address indexed prevOwner, address indexed newOwner)
func (_CamelotFactory *CamelotFactoryFilterer) FilterFeePercentOwnershipTransferred(opts *bind.FilterOpts, prevOwner []common.Address, newOwner []common.Address) (*CamelotFactoryFeePercentOwnershipTransferredIterator, error) {

	var prevOwnerRule []interface{}
	for _, prevOwnerItem := range prevOwner {
		prevOwnerRule = append(prevOwnerRule, prevOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CamelotFactory.contract.FilterLogs(opts, "FeePercentOwnershipTransferred", prevOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &CamelotFactoryFeePercentOwnershipTransferredIterator{contract: _CamelotFactory.contract, event: "FeePercentOwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchFeePercentOwnershipTransferred is a free log subscription operation binding the contract event 0xf14fcb76f5835c1d416cc224ffc209c65749cede0d23fd6e6035d4dd1c2e0f8c.
//
// Solidity: event FeePercentOwnershipTransferred(address indexed prevOwner, address indexed newOwner)
func (_CamelotFactory *CamelotFactoryFilterer) WatchFeePercentOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *CamelotFactoryFeePercentOwnershipTransferred, prevOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var prevOwnerRule []interface{}
	for _, prevOwnerItem := range prevOwner {
		prevOwnerRule = append(prevOwnerRule, prevOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CamelotFactory.contract.WatchLogs(opts, "FeePercentOwnershipTransferred", prevOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CamelotFactoryFeePercentOwnershipTransferred)
				if err := _CamelotFactory.contract.UnpackLog(event, "FeePercentOwnershipTransferred", log); err != nil {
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

// ParseFeePercentOwnershipTransferred is a log parse operation binding the contract event 0xf14fcb76f5835c1d416cc224ffc209c65749cede0d23fd6e6035d4dd1c2e0f8c.
//
// Solidity: event FeePercentOwnershipTransferred(address indexed prevOwner, address indexed newOwner)
func (_CamelotFactory *CamelotFactoryFilterer) ParseFeePercentOwnershipTransferred(log types.Log) (*CamelotFactoryFeePercentOwnershipTransferred, error) {
	event := new(CamelotFactoryFeePercentOwnershipTransferred)
	if err := _CamelotFactory.contract.UnpackLog(event, "FeePercentOwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CamelotFactoryFeeToTransferredIterator is returned from FilterFeeToTransferred and is used to iterate over the raw logs and unpacked data for FeeToTransferred events raised by the CamelotFactory contract.
type CamelotFactoryFeeToTransferredIterator struct {
	Event *CamelotFactoryFeeToTransferred // Event containing the contract specifics and raw log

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
func (it *CamelotFactoryFeeToTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CamelotFactoryFeeToTransferred)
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
		it.Event = new(CamelotFactoryFeeToTransferred)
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
func (it *CamelotFactoryFeeToTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CamelotFactoryFeeToTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CamelotFactoryFeeToTransferred represents a FeeToTransferred event raised by the CamelotFactory contract.
type CamelotFactoryFeeToTransferred struct {
	PrevFeeTo common.Address
	NewFeeTo  common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterFeeToTransferred is a free log retrieval operation binding the contract event 0x941bed5eb8a4f7abb41f1a8547c6b5fded98a6fbe47dbd60aee080690de5f0d5.
//
// Solidity: event FeeToTransferred(address indexed prevFeeTo, address indexed newFeeTo)
func (_CamelotFactory *CamelotFactoryFilterer) FilterFeeToTransferred(opts *bind.FilterOpts, prevFeeTo []common.Address, newFeeTo []common.Address) (*CamelotFactoryFeeToTransferredIterator, error) {

	var prevFeeToRule []interface{}
	for _, prevFeeToItem := range prevFeeTo {
		prevFeeToRule = append(prevFeeToRule, prevFeeToItem)
	}
	var newFeeToRule []interface{}
	for _, newFeeToItem := range newFeeTo {
		newFeeToRule = append(newFeeToRule, newFeeToItem)
	}

	logs, sub, err := _CamelotFactory.contract.FilterLogs(opts, "FeeToTransferred", prevFeeToRule, newFeeToRule)
	if err != nil {
		return nil, err
	}
	return &CamelotFactoryFeeToTransferredIterator{contract: _CamelotFactory.contract, event: "FeeToTransferred", logs: logs, sub: sub}, nil
}

// WatchFeeToTransferred is a free log subscription operation binding the contract event 0x941bed5eb8a4f7abb41f1a8547c6b5fded98a6fbe47dbd60aee080690de5f0d5.
//
// Solidity: event FeeToTransferred(address indexed prevFeeTo, address indexed newFeeTo)
func (_CamelotFactory *CamelotFactoryFilterer) WatchFeeToTransferred(opts *bind.WatchOpts, sink chan<- *CamelotFactoryFeeToTransferred, prevFeeTo []common.Address, newFeeTo []common.Address) (event.Subscription, error) {

	var prevFeeToRule []interface{}
	for _, prevFeeToItem := range prevFeeTo {
		prevFeeToRule = append(prevFeeToRule, prevFeeToItem)
	}
	var newFeeToRule []interface{}
	for _, newFeeToItem := range newFeeTo {
		newFeeToRule = append(newFeeToRule, newFeeToItem)
	}

	logs, sub, err := _CamelotFactory.contract.WatchLogs(opts, "FeeToTransferred", prevFeeToRule, newFeeToRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CamelotFactoryFeeToTransferred)
				if err := _CamelotFactory.contract.UnpackLog(event, "FeeToTransferred", log); err != nil {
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

// ParseFeeToTransferred is a log parse operation binding the contract event 0x941bed5eb8a4f7abb41f1a8547c6b5fded98a6fbe47dbd60aee080690de5f0d5.
//
// Solidity: event FeeToTransferred(address indexed prevFeeTo, address indexed newFeeTo)
func (_CamelotFactory *CamelotFactoryFilterer) ParseFeeToTransferred(log types.Log) (*CamelotFactoryFeeToTransferred, error) {
	event := new(CamelotFactoryFeeToTransferred)
	if err := _CamelotFactory.contract.UnpackLog(event, "FeeToTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CamelotFactoryOwnerFeeShareUpdatedIterator is returned from FilterOwnerFeeShareUpdated and is used to iterate over the raw logs and unpacked data for OwnerFeeShareUpdated events raised by the CamelotFactory contract.
type CamelotFactoryOwnerFeeShareUpdatedIterator struct {
	Event *CamelotFactoryOwnerFeeShareUpdated // Event containing the contract specifics and raw log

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
func (it *CamelotFactoryOwnerFeeShareUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CamelotFactoryOwnerFeeShareUpdated)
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
		it.Event = new(CamelotFactoryOwnerFeeShareUpdated)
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
func (it *CamelotFactoryOwnerFeeShareUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CamelotFactoryOwnerFeeShareUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CamelotFactoryOwnerFeeShareUpdated represents a OwnerFeeShareUpdated event raised by the CamelotFactory contract.
type CamelotFactoryOwnerFeeShareUpdated struct {
	PrevOwnerFeeShare *big.Int
	OwnerFeeShare     *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterOwnerFeeShareUpdated is a free log retrieval operation binding the contract event 0xd739f5afb7778b0c4f4e62b13ac0a94ccc1556dbcb8dc2d0b907daed378e1e23.
//
// Solidity: event OwnerFeeShareUpdated(uint256 prevOwnerFeeShare, uint256 ownerFeeShare)
func (_CamelotFactory *CamelotFactoryFilterer) FilterOwnerFeeShareUpdated(opts *bind.FilterOpts) (*CamelotFactoryOwnerFeeShareUpdatedIterator, error) {

	logs, sub, err := _CamelotFactory.contract.FilterLogs(opts, "OwnerFeeShareUpdated")
	if err != nil {
		return nil, err
	}
	return &CamelotFactoryOwnerFeeShareUpdatedIterator{contract: _CamelotFactory.contract, event: "OwnerFeeShareUpdated", logs: logs, sub: sub}, nil
}

// WatchOwnerFeeShareUpdated is a free log subscription operation binding the contract event 0xd739f5afb7778b0c4f4e62b13ac0a94ccc1556dbcb8dc2d0b907daed378e1e23.
//
// Solidity: event OwnerFeeShareUpdated(uint256 prevOwnerFeeShare, uint256 ownerFeeShare)
func (_CamelotFactory *CamelotFactoryFilterer) WatchOwnerFeeShareUpdated(opts *bind.WatchOpts, sink chan<- *CamelotFactoryOwnerFeeShareUpdated) (event.Subscription, error) {

	logs, sub, err := _CamelotFactory.contract.WatchLogs(opts, "OwnerFeeShareUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CamelotFactoryOwnerFeeShareUpdated)
				if err := _CamelotFactory.contract.UnpackLog(event, "OwnerFeeShareUpdated", log); err != nil {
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

// ParseOwnerFeeShareUpdated is a log parse operation binding the contract event 0xd739f5afb7778b0c4f4e62b13ac0a94ccc1556dbcb8dc2d0b907daed378e1e23.
//
// Solidity: event OwnerFeeShareUpdated(uint256 prevOwnerFeeShare, uint256 ownerFeeShare)
func (_CamelotFactory *CamelotFactoryFilterer) ParseOwnerFeeShareUpdated(log types.Log) (*CamelotFactoryOwnerFeeShareUpdated, error) {
	event := new(CamelotFactoryOwnerFeeShareUpdated)
	if err := _CamelotFactory.contract.UnpackLog(event, "OwnerFeeShareUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CamelotFactoryOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the CamelotFactory contract.
type CamelotFactoryOwnershipTransferredIterator struct {
	Event *CamelotFactoryOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *CamelotFactoryOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CamelotFactoryOwnershipTransferred)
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
		it.Event = new(CamelotFactoryOwnershipTransferred)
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
func (it *CamelotFactoryOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CamelotFactoryOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CamelotFactoryOwnershipTransferred represents a OwnershipTransferred event raised by the CamelotFactory contract.
type CamelotFactoryOwnershipTransferred struct {
	PrevOwner common.Address
	NewOwner  common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed prevOwner, address indexed newOwner)
func (_CamelotFactory *CamelotFactoryFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, prevOwner []common.Address, newOwner []common.Address) (*CamelotFactoryOwnershipTransferredIterator, error) {

	var prevOwnerRule []interface{}
	for _, prevOwnerItem := range prevOwner {
		prevOwnerRule = append(prevOwnerRule, prevOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CamelotFactory.contract.FilterLogs(opts, "OwnershipTransferred", prevOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &CamelotFactoryOwnershipTransferredIterator{contract: _CamelotFactory.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed prevOwner, address indexed newOwner)
func (_CamelotFactory *CamelotFactoryFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *CamelotFactoryOwnershipTransferred, prevOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var prevOwnerRule []interface{}
	for _, prevOwnerItem := range prevOwner {
		prevOwnerRule = append(prevOwnerRule, prevOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CamelotFactory.contract.WatchLogs(opts, "OwnershipTransferred", prevOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CamelotFactoryOwnershipTransferred)
				if err := _CamelotFactory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
// Solidity: event OwnershipTransferred(address indexed prevOwner, address indexed newOwner)
func (_CamelotFactory *CamelotFactoryFilterer) ParseOwnershipTransferred(log types.Log) (*CamelotFactoryOwnershipTransferred, error) {
	event := new(CamelotFactoryOwnershipTransferred)
	if err := _CamelotFactory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CamelotFactoryPairCreatedIterator is returned from FilterPairCreated and is used to iterate over the raw logs and unpacked data for PairCreated events raised by the CamelotFactory contract.
type CamelotFactoryPairCreatedIterator struct {
	Event *CamelotFactoryPairCreated // Event containing the contract specifics and raw log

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
func (it *CamelotFactoryPairCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CamelotFactoryPairCreated)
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
		it.Event = new(CamelotFactoryPairCreated)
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
func (it *CamelotFactoryPairCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CamelotFactoryPairCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CamelotFactoryPairCreated represents a PairCreated event raised by the CamelotFactory contract.
type CamelotFactoryPairCreated struct {
	Token0 common.Address
	Token1 common.Address
	Pair   common.Address
	Length *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPairCreated is a free log retrieval operation binding the contract event 0x0d3648bd0f6ba80134a33ba9275ac585d9d315f0ad8355cddefde31afa28d0e9.
//
// Solidity: event PairCreated(address indexed token0, address indexed token1, address pair, uint256 length)
func (_CamelotFactory *CamelotFactoryFilterer) FilterPairCreated(opts *bind.FilterOpts, token0 []common.Address, token1 []common.Address) (*CamelotFactoryPairCreatedIterator, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _CamelotFactory.contract.FilterLogs(opts, "PairCreated", token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return &CamelotFactoryPairCreatedIterator{contract: _CamelotFactory.contract, event: "PairCreated", logs: logs, sub: sub}, nil
}

// WatchPairCreated is a free log subscription operation binding the contract event 0x0d3648bd0f6ba80134a33ba9275ac585d9d315f0ad8355cddefde31afa28d0e9.
//
// Solidity: event PairCreated(address indexed token0, address indexed token1, address pair, uint256 length)
func (_CamelotFactory *CamelotFactoryFilterer) WatchPairCreated(opts *bind.WatchOpts, sink chan<- *CamelotFactoryPairCreated, token0 []common.Address, token1 []common.Address) (event.Subscription, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _CamelotFactory.contract.WatchLogs(opts, "PairCreated", token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CamelotFactoryPairCreated)
				if err := _CamelotFactory.contract.UnpackLog(event, "PairCreated", log); err != nil {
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
// Solidity: event PairCreated(address indexed token0, address indexed token1, address pair, uint256 length)
func (_CamelotFactory *CamelotFactoryFilterer) ParsePairCreated(log types.Log) (*CamelotFactoryPairCreated, error) {
	event := new(CamelotFactoryPairCreated)
	if err := _CamelotFactory.contract.UnpackLog(event, "PairCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CamelotFactoryReferrerFeeShareUpdatedIterator is returned from FilterReferrerFeeShareUpdated and is used to iterate over the raw logs and unpacked data for ReferrerFeeShareUpdated events raised by the CamelotFactory contract.
type CamelotFactoryReferrerFeeShareUpdatedIterator struct {
	Event *CamelotFactoryReferrerFeeShareUpdated // Event containing the contract specifics and raw log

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
func (it *CamelotFactoryReferrerFeeShareUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CamelotFactoryReferrerFeeShareUpdated)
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
		it.Event = new(CamelotFactoryReferrerFeeShareUpdated)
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
func (it *CamelotFactoryReferrerFeeShareUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CamelotFactoryReferrerFeeShareUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CamelotFactoryReferrerFeeShareUpdated represents a ReferrerFeeShareUpdated event raised by the CamelotFactory contract.
type CamelotFactoryReferrerFeeShareUpdated struct {
	Referrer             common.Address
	PrevReferrerFeeShare *big.Int
	ReferrerFeeShare     *big.Int
	Raw                  types.Log // Blockchain specific contextual infos
}

// FilterReferrerFeeShareUpdated is a free log retrieval operation binding the contract event 0x4deb2bb31aaa8475916c8556f3e3287795da71076b7419d627eeef223b7dcc58.
//
// Solidity: event ReferrerFeeShareUpdated(address referrer, uint256 prevReferrerFeeShare, uint256 referrerFeeShare)
func (_CamelotFactory *CamelotFactoryFilterer) FilterReferrerFeeShareUpdated(opts *bind.FilterOpts) (*CamelotFactoryReferrerFeeShareUpdatedIterator, error) {

	logs, sub, err := _CamelotFactory.contract.FilterLogs(opts, "ReferrerFeeShareUpdated")
	if err != nil {
		return nil, err
	}
	return &CamelotFactoryReferrerFeeShareUpdatedIterator{contract: _CamelotFactory.contract, event: "ReferrerFeeShareUpdated", logs: logs, sub: sub}, nil
}

// WatchReferrerFeeShareUpdated is a free log subscription operation binding the contract event 0x4deb2bb31aaa8475916c8556f3e3287795da71076b7419d627eeef223b7dcc58.
//
// Solidity: event ReferrerFeeShareUpdated(address referrer, uint256 prevReferrerFeeShare, uint256 referrerFeeShare)
func (_CamelotFactory *CamelotFactoryFilterer) WatchReferrerFeeShareUpdated(opts *bind.WatchOpts, sink chan<- *CamelotFactoryReferrerFeeShareUpdated) (event.Subscription, error) {

	logs, sub, err := _CamelotFactory.contract.WatchLogs(opts, "ReferrerFeeShareUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CamelotFactoryReferrerFeeShareUpdated)
				if err := _CamelotFactory.contract.UnpackLog(event, "ReferrerFeeShareUpdated", log); err != nil {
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

// ParseReferrerFeeShareUpdated is a log parse operation binding the contract event 0x4deb2bb31aaa8475916c8556f3e3287795da71076b7419d627eeef223b7dcc58.
//
// Solidity: event ReferrerFeeShareUpdated(address referrer, uint256 prevReferrerFeeShare, uint256 referrerFeeShare)
func (_CamelotFactory *CamelotFactoryFilterer) ParseReferrerFeeShareUpdated(log types.Log) (*CamelotFactoryReferrerFeeShareUpdated, error) {
	event := new(CamelotFactoryReferrerFeeShareUpdated)
	if err := _CamelotFactory.contract.UnpackLog(event, "ReferrerFeeShareUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CamelotFactorySetStableOwnershipTransferredIterator is returned from FilterSetStableOwnershipTransferred and is used to iterate over the raw logs and unpacked data for SetStableOwnershipTransferred events raised by the CamelotFactory contract.
type CamelotFactorySetStableOwnershipTransferredIterator struct {
	Event *CamelotFactorySetStableOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *CamelotFactorySetStableOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CamelotFactorySetStableOwnershipTransferred)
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
		it.Event = new(CamelotFactorySetStableOwnershipTransferred)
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
func (it *CamelotFactorySetStableOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CamelotFactorySetStableOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CamelotFactorySetStableOwnershipTransferred represents a SetStableOwnershipTransferred event raised by the CamelotFactory contract.
type CamelotFactorySetStableOwnershipTransferred struct {
	PrevOwner common.Address
	NewOwner  common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterSetStableOwnershipTransferred is a free log retrieval operation binding the contract event 0xabdd76bd5d5532d19d3e93704ac3544f45f03dc956b39995d3436d2d166855e5.
//
// Solidity: event SetStableOwnershipTransferred(address indexed prevOwner, address indexed newOwner)
func (_CamelotFactory *CamelotFactoryFilterer) FilterSetStableOwnershipTransferred(opts *bind.FilterOpts, prevOwner []common.Address, newOwner []common.Address) (*CamelotFactorySetStableOwnershipTransferredIterator, error) {

	var prevOwnerRule []interface{}
	for _, prevOwnerItem := range prevOwner {
		prevOwnerRule = append(prevOwnerRule, prevOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CamelotFactory.contract.FilterLogs(opts, "SetStableOwnershipTransferred", prevOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &CamelotFactorySetStableOwnershipTransferredIterator{contract: _CamelotFactory.contract, event: "SetStableOwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchSetStableOwnershipTransferred is a free log subscription operation binding the contract event 0xabdd76bd5d5532d19d3e93704ac3544f45f03dc956b39995d3436d2d166855e5.
//
// Solidity: event SetStableOwnershipTransferred(address indexed prevOwner, address indexed newOwner)
func (_CamelotFactory *CamelotFactoryFilterer) WatchSetStableOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *CamelotFactorySetStableOwnershipTransferred, prevOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var prevOwnerRule []interface{}
	for _, prevOwnerItem := range prevOwner {
		prevOwnerRule = append(prevOwnerRule, prevOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CamelotFactory.contract.WatchLogs(opts, "SetStableOwnershipTransferred", prevOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CamelotFactorySetStableOwnershipTransferred)
				if err := _CamelotFactory.contract.UnpackLog(event, "SetStableOwnershipTransferred", log); err != nil {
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

// ParseSetStableOwnershipTransferred is a log parse operation binding the contract event 0xabdd76bd5d5532d19d3e93704ac3544f45f03dc956b39995d3436d2d166855e5.
//
// Solidity: event SetStableOwnershipTransferred(address indexed prevOwner, address indexed newOwner)
func (_CamelotFactory *CamelotFactoryFilterer) ParseSetStableOwnershipTransferred(log types.Log) (*CamelotFactorySetStableOwnershipTransferred, error) {
	event := new(CamelotFactorySetStableOwnershipTransferred)
	if err := _CamelotFactory.contract.UnpackLog(event, "SetStableOwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
