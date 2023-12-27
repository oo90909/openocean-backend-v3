// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package dodo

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

// DodoV1ZooMetaData contains all meta data concerning the DodoV1Zoo contract.
var DodoV1ZooMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_dodoLogic\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_cloneFactory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_defaultSupervisor\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newBorn\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"baseToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"quoteToken\",\"type\":\"address\"}],\"name\":\"DODOBirth\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferPrepared\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"_CLONE_FACTORY_\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_DEFAULT_SUPERVISOR_\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_DODO_LOGIC_\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"_DODOs\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_NEW_OWNER_\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_OWNER_\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"dodo\",\"type\":\"address\"}],\"name\":\"addDODO\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"maintainer\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"baseToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"quoteToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"oracle\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"lpFeeRate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"mtFeeRate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"k\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"gasPriceLimit\",\"type\":\"uint256\"}],\"name\":\"breedDODO\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"newBornDODO\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"claimOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"baseToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"quoteToken\",\"type\":\"address\"}],\"name\":\"getDODO\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getDODOs\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"baseToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"quoteToken\",\"type\":\"address\"}],\"name\":\"isDODORegistered\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"dodo\",\"type\":\"address\"}],\"name\":\"removeDODO\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_cloneFactory\",\"type\":\"address\"}],\"name\":\"setCloneFactory\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_dodoLogic\",\"type\":\"address\"}],\"name\":\"setDODOLogic\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_defaultSupervisor\",\"type\":\"address\"}],\"name\":\"setDefaultSupervisor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// DodoV1ZooABI is the input ABI used to generate the binding from.
// Deprecated: Use DodoV1ZooMetaData.ABI instead.
var DodoV1ZooABI = DodoV1ZooMetaData.ABI

// DodoV1Zoo is an auto generated Go binding around an Ethereum contract.
type DodoV1Zoo struct {
	DodoV1ZooCaller     // Read-only binding to the contract
	DodoV1ZooTransactor // Write-only binding to the contract
	DodoV1ZooFilterer   // Log filterer for contract events
}

// DodoV1ZooCaller is an auto generated read-only Go binding around an Ethereum contract.
type DodoV1ZooCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DodoV1ZooTransactor is an auto generated write-only Go binding around an Ethereum contract.
type DodoV1ZooTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DodoV1ZooFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type DodoV1ZooFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DodoV1ZooSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type DodoV1ZooSession struct {
	Contract     *DodoV1Zoo        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// DodoV1ZooCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type DodoV1ZooCallerSession struct {
	Contract *DodoV1ZooCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// DodoV1ZooTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type DodoV1ZooTransactorSession struct {
	Contract     *DodoV1ZooTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// DodoV1ZooRaw is an auto generated low-level Go binding around an Ethereum contract.
type DodoV1ZooRaw struct {
	Contract *DodoV1Zoo // Generic contract binding to access the raw methods on
}

// DodoV1ZooCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type DodoV1ZooCallerRaw struct {
	Contract *DodoV1ZooCaller // Generic read-only contract binding to access the raw methods on
}

// DodoV1ZooTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type DodoV1ZooTransactorRaw struct {
	Contract *DodoV1ZooTransactor // Generic write-only contract binding to access the raw methods on
}

// NewDodoV1Zoo creates a new instance of DodoV1Zoo, bound to a specific deployed contract.
func NewDodoV1Zoo(address common.Address, backend bind.ContractBackend) (*DodoV1Zoo, error) {
	contract, err := bindDodoV1Zoo(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &DodoV1Zoo{DodoV1ZooCaller: DodoV1ZooCaller{contract: contract}, DodoV1ZooTransactor: DodoV1ZooTransactor{contract: contract}, DodoV1ZooFilterer: DodoV1ZooFilterer{contract: contract}}, nil
}

// NewDodoV1ZooCaller creates a new read-only instance of DodoV1Zoo, bound to a specific deployed contract.
func NewDodoV1ZooCaller(address common.Address, caller bind.ContractCaller) (*DodoV1ZooCaller, error) {
	contract, err := bindDodoV1Zoo(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &DodoV1ZooCaller{contract: contract}, nil
}

// NewDodoV1ZooTransactor creates a new write-only instance of DodoV1Zoo, bound to a specific deployed contract.
func NewDodoV1ZooTransactor(address common.Address, transactor bind.ContractTransactor) (*DodoV1ZooTransactor, error) {
	contract, err := bindDodoV1Zoo(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &DodoV1ZooTransactor{contract: contract}, nil
}

// NewDodoV1ZooFilterer creates a new log filterer instance of DodoV1Zoo, bound to a specific deployed contract.
func NewDodoV1ZooFilterer(address common.Address, filterer bind.ContractFilterer) (*DodoV1ZooFilterer, error) {
	contract, err := bindDodoV1Zoo(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &DodoV1ZooFilterer{contract: contract}, nil
}

// bindDodoV1Zoo binds a generic wrapper to an already deployed contract.
func bindDodoV1Zoo(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := DodoV1ZooMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DodoV1Zoo *DodoV1ZooRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DodoV1Zoo.Contract.DodoV1ZooCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DodoV1Zoo *DodoV1ZooRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV1Zoo.Contract.DodoV1ZooTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DodoV1Zoo *DodoV1ZooRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DodoV1Zoo.Contract.DodoV1ZooTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DodoV1Zoo *DodoV1ZooCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DodoV1Zoo.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DodoV1Zoo *DodoV1ZooTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV1Zoo.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DodoV1Zoo *DodoV1ZooTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DodoV1Zoo.Contract.contract.Transact(opts, method, params...)
}

// CLONEFACTORY is a free data retrieval call binding the contract method 0xeb774d05.
//
// Solidity: function _CLONE_FACTORY_() view returns(address)
func (_DodoV1Zoo *DodoV1ZooCaller) CLONEFACTORY(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DodoV1Zoo.contract.Call(opts, &out, "_CLONE_FACTORY_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// CLONEFACTORY is a free data retrieval call binding the contract method 0xeb774d05.
//
// Solidity: function _CLONE_FACTORY_() view returns(address)
func (_DodoV1Zoo *DodoV1ZooSession) CLONEFACTORY() (common.Address, error) {
	return _DodoV1Zoo.Contract.CLONEFACTORY(&_DodoV1Zoo.CallOpts)
}

// CLONEFACTORY is a free data retrieval call binding the contract method 0xeb774d05.
//
// Solidity: function _CLONE_FACTORY_() view returns(address)
func (_DodoV1Zoo *DodoV1ZooCallerSession) CLONEFACTORY() (common.Address, error) {
	return _DodoV1Zoo.Contract.CLONEFACTORY(&_DodoV1Zoo.CallOpts)
}

// DEFAULTSUPERVISOR is a free data retrieval call binding the contract method 0x3e73d4b4.
//
// Solidity: function _DEFAULT_SUPERVISOR_() view returns(address)
func (_DodoV1Zoo *DodoV1ZooCaller) DEFAULTSUPERVISOR(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DodoV1Zoo.contract.Call(opts, &out, "_DEFAULT_SUPERVISOR_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DEFAULTSUPERVISOR is a free data retrieval call binding the contract method 0x3e73d4b4.
//
// Solidity: function _DEFAULT_SUPERVISOR_() view returns(address)
func (_DodoV1Zoo *DodoV1ZooSession) DEFAULTSUPERVISOR() (common.Address, error) {
	return _DodoV1Zoo.Contract.DEFAULTSUPERVISOR(&_DodoV1Zoo.CallOpts)
}

// DEFAULTSUPERVISOR is a free data retrieval call binding the contract method 0x3e73d4b4.
//
// Solidity: function _DEFAULT_SUPERVISOR_() view returns(address)
func (_DodoV1Zoo *DodoV1ZooCallerSession) DEFAULTSUPERVISOR() (common.Address, error) {
	return _DodoV1Zoo.Contract.DEFAULTSUPERVISOR(&_DodoV1Zoo.CallOpts)
}

// DODOLOGIC is a free data retrieval call binding the contract method 0x9a07cd82.
//
// Solidity: function _DODO_LOGIC_() view returns(address)
func (_DodoV1Zoo *DodoV1ZooCaller) DODOLOGIC(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DodoV1Zoo.contract.Call(opts, &out, "_DODO_LOGIC_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DODOLOGIC is a free data retrieval call binding the contract method 0x9a07cd82.
//
// Solidity: function _DODO_LOGIC_() view returns(address)
func (_DodoV1Zoo *DodoV1ZooSession) DODOLOGIC() (common.Address, error) {
	return _DodoV1Zoo.Contract.DODOLOGIC(&_DodoV1Zoo.CallOpts)
}

// DODOLOGIC is a free data retrieval call binding the contract method 0x9a07cd82.
//
// Solidity: function _DODO_LOGIC_() view returns(address)
func (_DodoV1Zoo *DodoV1ZooCallerSession) DODOLOGIC() (common.Address, error) {
	return _DodoV1Zoo.Contract.DODOLOGIC(&_DodoV1Zoo.CallOpts)
}

// DODOs is a free data retrieval call binding the contract method 0xfa20e0d9.
//
// Solidity: function _DODOs(uint256 ) view returns(address)
func (_DodoV1Zoo *DodoV1ZooCaller) DODOs(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _DodoV1Zoo.contract.Call(opts, &out, "_DODOs", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DODOs is a free data retrieval call binding the contract method 0xfa20e0d9.
//
// Solidity: function _DODOs(uint256 ) view returns(address)
func (_DodoV1Zoo *DodoV1ZooSession) DODOs(arg0 *big.Int) (common.Address, error) {
	return _DodoV1Zoo.Contract.DODOs(&_DodoV1Zoo.CallOpts, arg0)
}

// DODOs is a free data retrieval call binding the contract method 0xfa20e0d9.
//
// Solidity: function _DODOs(uint256 ) view returns(address)
func (_DodoV1Zoo *DodoV1ZooCallerSession) DODOs(arg0 *big.Int) (common.Address, error) {
	return _DodoV1Zoo.Contract.DODOs(&_DodoV1Zoo.CallOpts, arg0)
}

// NEWOWNER is a free data retrieval call binding the contract method 0x8456db15.
//
// Solidity: function _NEW_OWNER_() view returns(address)
func (_DodoV1Zoo *DodoV1ZooCaller) NEWOWNER(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DodoV1Zoo.contract.Call(opts, &out, "_NEW_OWNER_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NEWOWNER is a free data retrieval call binding the contract method 0x8456db15.
//
// Solidity: function _NEW_OWNER_() view returns(address)
func (_DodoV1Zoo *DodoV1ZooSession) NEWOWNER() (common.Address, error) {
	return _DodoV1Zoo.Contract.NEWOWNER(&_DodoV1Zoo.CallOpts)
}

// NEWOWNER is a free data retrieval call binding the contract method 0x8456db15.
//
// Solidity: function _NEW_OWNER_() view returns(address)
func (_DodoV1Zoo *DodoV1ZooCallerSession) NEWOWNER() (common.Address, error) {
	return _DodoV1Zoo.Contract.NEWOWNER(&_DodoV1Zoo.CallOpts)
}

// OWNER is a free data retrieval call binding the contract method 0x16048bc4.
//
// Solidity: function _OWNER_() view returns(address)
func (_DodoV1Zoo *DodoV1ZooCaller) OWNER(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DodoV1Zoo.contract.Call(opts, &out, "_OWNER_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// OWNER is a free data retrieval call binding the contract method 0x16048bc4.
//
// Solidity: function _OWNER_() view returns(address)
func (_DodoV1Zoo *DodoV1ZooSession) OWNER() (common.Address, error) {
	return _DodoV1Zoo.Contract.OWNER(&_DodoV1Zoo.CallOpts)
}

// OWNER is a free data retrieval call binding the contract method 0x16048bc4.
//
// Solidity: function _OWNER_() view returns(address)
func (_DodoV1Zoo *DodoV1ZooCallerSession) OWNER() (common.Address, error) {
	return _DodoV1Zoo.Contract.OWNER(&_DodoV1Zoo.CallOpts)
}

// GetDODO is a free data retrieval call binding the contract method 0x1273b0c6.
//
// Solidity: function getDODO(address baseToken, address quoteToken) view returns(address)
func (_DodoV1Zoo *DodoV1ZooCaller) GetDODO(opts *bind.CallOpts, baseToken common.Address, quoteToken common.Address) (common.Address, error) {
	var out []interface{}
	err := _DodoV1Zoo.contract.Call(opts, &out, "getDODO", baseToken, quoteToken)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetDODO is a free data retrieval call binding the contract method 0x1273b0c6.
//
// Solidity: function getDODO(address baseToken, address quoteToken) view returns(address)
func (_DodoV1Zoo *DodoV1ZooSession) GetDODO(baseToken common.Address, quoteToken common.Address) (common.Address, error) {
	return _DodoV1Zoo.Contract.GetDODO(&_DodoV1Zoo.CallOpts, baseToken, quoteToken)
}

// GetDODO is a free data retrieval call binding the contract method 0x1273b0c6.
//
// Solidity: function getDODO(address baseToken, address quoteToken) view returns(address)
func (_DodoV1Zoo *DodoV1ZooCallerSession) GetDODO(baseToken common.Address, quoteToken common.Address) (common.Address, error) {
	return _DodoV1Zoo.Contract.GetDODO(&_DodoV1Zoo.CallOpts, baseToken, quoteToken)
}

// GetDODOs is a free data retrieval call binding the contract method 0x52491217.
//
// Solidity: function getDODOs() view returns(address[])
func (_DodoV1Zoo *DodoV1ZooCaller) GetDODOs(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _DodoV1Zoo.contract.Call(opts, &out, "getDODOs")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetDODOs is a free data retrieval call binding the contract method 0x52491217.
//
// Solidity: function getDODOs() view returns(address[])
func (_DodoV1Zoo *DodoV1ZooSession) GetDODOs() ([]common.Address, error) {
	return _DodoV1Zoo.Contract.GetDODOs(&_DodoV1Zoo.CallOpts)
}

// GetDODOs is a free data retrieval call binding the contract method 0x52491217.
//
// Solidity: function getDODOs() view returns(address[])
func (_DodoV1Zoo *DodoV1ZooCallerSession) GetDODOs() ([]common.Address, error) {
	return _DodoV1Zoo.Contract.GetDODOs(&_DodoV1Zoo.CallOpts)
}

// IsDODORegistered is a free data retrieval call binding the contract method 0xa0b0a4d1.
//
// Solidity: function isDODORegistered(address baseToken, address quoteToken) view returns(bool)
func (_DodoV1Zoo *DodoV1ZooCaller) IsDODORegistered(opts *bind.CallOpts, baseToken common.Address, quoteToken common.Address) (bool, error) {
	var out []interface{}
	err := _DodoV1Zoo.contract.Call(opts, &out, "isDODORegistered", baseToken, quoteToken)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsDODORegistered is a free data retrieval call binding the contract method 0xa0b0a4d1.
//
// Solidity: function isDODORegistered(address baseToken, address quoteToken) view returns(bool)
func (_DodoV1Zoo *DodoV1ZooSession) IsDODORegistered(baseToken common.Address, quoteToken common.Address) (bool, error) {
	return _DodoV1Zoo.Contract.IsDODORegistered(&_DodoV1Zoo.CallOpts, baseToken, quoteToken)
}

// IsDODORegistered is a free data retrieval call binding the contract method 0xa0b0a4d1.
//
// Solidity: function isDODORegistered(address baseToken, address quoteToken) view returns(bool)
func (_DodoV1Zoo *DodoV1ZooCallerSession) IsDODORegistered(baseToken common.Address, quoteToken common.Address) (bool, error) {
	return _DodoV1Zoo.Contract.IsDODORegistered(&_DodoV1Zoo.CallOpts, baseToken, quoteToken)
}

// AddDODO is a paid mutator transaction binding the contract method 0xecfa2d24.
//
// Solidity: function addDODO(address dodo) returns()
func (_DodoV1Zoo *DodoV1ZooTransactor) AddDODO(opts *bind.TransactOpts, dodo common.Address) (*types.Transaction, error) {
	return _DodoV1Zoo.contract.Transact(opts, "addDODO", dodo)
}

// AddDODO is a paid mutator transaction binding the contract method 0xecfa2d24.
//
// Solidity: function addDODO(address dodo) returns()
func (_DodoV1Zoo *DodoV1ZooSession) AddDODO(dodo common.Address) (*types.Transaction, error) {
	return _DodoV1Zoo.Contract.AddDODO(&_DodoV1Zoo.TransactOpts, dodo)
}

// AddDODO is a paid mutator transaction binding the contract method 0xecfa2d24.
//
// Solidity: function addDODO(address dodo) returns()
func (_DodoV1Zoo *DodoV1ZooTransactorSession) AddDODO(dodo common.Address) (*types.Transaction, error) {
	return _DodoV1Zoo.Contract.AddDODO(&_DodoV1Zoo.TransactOpts, dodo)
}

// BreedDODO is a paid mutator transaction binding the contract method 0x6ace4afd.
//
// Solidity: function breedDODO(address maintainer, address baseToken, address quoteToken, address oracle, uint256 lpFeeRate, uint256 mtFeeRate, uint256 k, uint256 gasPriceLimit) returns(address newBornDODO)
func (_DodoV1Zoo *DodoV1ZooTransactor) BreedDODO(opts *bind.TransactOpts, maintainer common.Address, baseToken common.Address, quoteToken common.Address, oracle common.Address, lpFeeRate *big.Int, mtFeeRate *big.Int, k *big.Int, gasPriceLimit *big.Int) (*types.Transaction, error) {
	return _DodoV1Zoo.contract.Transact(opts, "breedDODO", maintainer, baseToken, quoteToken, oracle, lpFeeRate, mtFeeRate, k, gasPriceLimit)
}

// BreedDODO is a paid mutator transaction binding the contract method 0x6ace4afd.
//
// Solidity: function breedDODO(address maintainer, address baseToken, address quoteToken, address oracle, uint256 lpFeeRate, uint256 mtFeeRate, uint256 k, uint256 gasPriceLimit) returns(address newBornDODO)
func (_DodoV1Zoo *DodoV1ZooSession) BreedDODO(maintainer common.Address, baseToken common.Address, quoteToken common.Address, oracle common.Address, lpFeeRate *big.Int, mtFeeRate *big.Int, k *big.Int, gasPriceLimit *big.Int) (*types.Transaction, error) {
	return _DodoV1Zoo.Contract.BreedDODO(&_DodoV1Zoo.TransactOpts, maintainer, baseToken, quoteToken, oracle, lpFeeRate, mtFeeRate, k, gasPriceLimit)
}

// BreedDODO is a paid mutator transaction binding the contract method 0x6ace4afd.
//
// Solidity: function breedDODO(address maintainer, address baseToken, address quoteToken, address oracle, uint256 lpFeeRate, uint256 mtFeeRate, uint256 k, uint256 gasPriceLimit) returns(address newBornDODO)
func (_DodoV1Zoo *DodoV1ZooTransactorSession) BreedDODO(maintainer common.Address, baseToken common.Address, quoteToken common.Address, oracle common.Address, lpFeeRate *big.Int, mtFeeRate *big.Int, k *big.Int, gasPriceLimit *big.Int) (*types.Transaction, error) {
	return _DodoV1Zoo.Contract.BreedDODO(&_DodoV1Zoo.TransactOpts, maintainer, baseToken, quoteToken, oracle, lpFeeRate, mtFeeRate, k, gasPriceLimit)
}

// ClaimOwnership is a paid mutator transaction binding the contract method 0x4e71e0c8.
//
// Solidity: function claimOwnership() returns()
func (_DodoV1Zoo *DodoV1ZooTransactor) ClaimOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV1Zoo.contract.Transact(opts, "claimOwnership")
}

// ClaimOwnership is a paid mutator transaction binding the contract method 0x4e71e0c8.
//
// Solidity: function claimOwnership() returns()
func (_DodoV1Zoo *DodoV1ZooSession) ClaimOwnership() (*types.Transaction, error) {
	return _DodoV1Zoo.Contract.ClaimOwnership(&_DodoV1Zoo.TransactOpts)
}

// ClaimOwnership is a paid mutator transaction binding the contract method 0x4e71e0c8.
//
// Solidity: function claimOwnership() returns()
func (_DodoV1Zoo *DodoV1ZooTransactorSession) ClaimOwnership() (*types.Transaction, error) {
	return _DodoV1Zoo.Contract.ClaimOwnership(&_DodoV1Zoo.TransactOpts)
}

// RemoveDODO is a paid mutator transaction binding the contract method 0x5891296f.
//
// Solidity: function removeDODO(address dodo) returns()
func (_DodoV1Zoo *DodoV1ZooTransactor) RemoveDODO(opts *bind.TransactOpts, dodo common.Address) (*types.Transaction, error) {
	return _DodoV1Zoo.contract.Transact(opts, "removeDODO", dodo)
}

// RemoveDODO is a paid mutator transaction binding the contract method 0x5891296f.
//
// Solidity: function removeDODO(address dodo) returns()
func (_DodoV1Zoo *DodoV1ZooSession) RemoveDODO(dodo common.Address) (*types.Transaction, error) {
	return _DodoV1Zoo.Contract.RemoveDODO(&_DodoV1Zoo.TransactOpts, dodo)
}

// RemoveDODO is a paid mutator transaction binding the contract method 0x5891296f.
//
// Solidity: function removeDODO(address dodo) returns()
func (_DodoV1Zoo *DodoV1ZooTransactorSession) RemoveDODO(dodo common.Address) (*types.Transaction, error) {
	return _DodoV1Zoo.Contract.RemoveDODO(&_DodoV1Zoo.TransactOpts, dodo)
}

// SetCloneFactory is a paid mutator transaction binding the contract method 0x4f4e6eea.
//
// Solidity: function setCloneFactory(address _cloneFactory) returns()
func (_DodoV1Zoo *DodoV1ZooTransactor) SetCloneFactory(opts *bind.TransactOpts, _cloneFactory common.Address) (*types.Transaction, error) {
	return _DodoV1Zoo.contract.Transact(opts, "setCloneFactory", _cloneFactory)
}

// SetCloneFactory is a paid mutator transaction binding the contract method 0x4f4e6eea.
//
// Solidity: function setCloneFactory(address _cloneFactory) returns()
func (_DodoV1Zoo *DodoV1ZooSession) SetCloneFactory(_cloneFactory common.Address) (*types.Transaction, error) {
	return _DodoV1Zoo.Contract.SetCloneFactory(&_DodoV1Zoo.TransactOpts, _cloneFactory)
}

// SetCloneFactory is a paid mutator transaction binding the contract method 0x4f4e6eea.
//
// Solidity: function setCloneFactory(address _cloneFactory) returns()
func (_DodoV1Zoo *DodoV1ZooTransactorSession) SetCloneFactory(_cloneFactory common.Address) (*types.Transaction, error) {
	return _DodoV1Zoo.Contract.SetCloneFactory(&_DodoV1Zoo.TransactOpts, _cloneFactory)
}

// SetDODOLogic is a paid mutator transaction binding the contract method 0x816bd40e.
//
// Solidity: function setDODOLogic(address _dodoLogic) returns()
func (_DodoV1Zoo *DodoV1ZooTransactor) SetDODOLogic(opts *bind.TransactOpts, _dodoLogic common.Address) (*types.Transaction, error) {
	return _DodoV1Zoo.contract.Transact(opts, "setDODOLogic", _dodoLogic)
}

// SetDODOLogic is a paid mutator transaction binding the contract method 0x816bd40e.
//
// Solidity: function setDODOLogic(address _dodoLogic) returns()
func (_DodoV1Zoo *DodoV1ZooSession) SetDODOLogic(_dodoLogic common.Address) (*types.Transaction, error) {
	return _DodoV1Zoo.Contract.SetDODOLogic(&_DodoV1Zoo.TransactOpts, _dodoLogic)
}

// SetDODOLogic is a paid mutator transaction binding the contract method 0x816bd40e.
//
// Solidity: function setDODOLogic(address _dodoLogic) returns()
func (_DodoV1Zoo *DodoV1ZooTransactorSession) SetDODOLogic(_dodoLogic common.Address) (*types.Transaction, error) {
	return _DodoV1Zoo.Contract.SetDODOLogic(&_DodoV1Zoo.TransactOpts, _dodoLogic)
}

// SetDefaultSupervisor is a paid mutator transaction binding the contract method 0xeef55d3d.
//
// Solidity: function setDefaultSupervisor(address _defaultSupervisor) returns()
func (_DodoV1Zoo *DodoV1ZooTransactor) SetDefaultSupervisor(opts *bind.TransactOpts, _defaultSupervisor common.Address) (*types.Transaction, error) {
	return _DodoV1Zoo.contract.Transact(opts, "setDefaultSupervisor", _defaultSupervisor)
}

// SetDefaultSupervisor is a paid mutator transaction binding the contract method 0xeef55d3d.
//
// Solidity: function setDefaultSupervisor(address _defaultSupervisor) returns()
func (_DodoV1Zoo *DodoV1ZooSession) SetDefaultSupervisor(_defaultSupervisor common.Address) (*types.Transaction, error) {
	return _DodoV1Zoo.Contract.SetDefaultSupervisor(&_DodoV1Zoo.TransactOpts, _defaultSupervisor)
}

// SetDefaultSupervisor is a paid mutator transaction binding the contract method 0xeef55d3d.
//
// Solidity: function setDefaultSupervisor(address _defaultSupervisor) returns()
func (_DodoV1Zoo *DodoV1ZooTransactorSession) SetDefaultSupervisor(_defaultSupervisor common.Address) (*types.Transaction, error) {
	return _DodoV1Zoo.Contract.SetDefaultSupervisor(&_DodoV1Zoo.TransactOpts, _defaultSupervisor)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_DodoV1Zoo *DodoV1ZooTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _DodoV1Zoo.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_DodoV1Zoo *DodoV1ZooSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _DodoV1Zoo.Contract.TransferOwnership(&_DodoV1Zoo.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_DodoV1Zoo *DodoV1ZooTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _DodoV1Zoo.Contract.TransferOwnership(&_DodoV1Zoo.TransactOpts, newOwner)
}

// DodoV1ZooDODOBirthIterator is returned from FilterDODOBirth and is used to iterate over the raw logs and unpacked data for DODOBirth events raised by the DodoV1Zoo contract.
type DodoV1ZooDODOBirthIterator struct {
	Event *DodoV1ZooDODOBirth // Event containing the contract specifics and raw log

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
func (it *DodoV1ZooDODOBirthIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV1ZooDODOBirth)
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
		it.Event = new(DodoV1ZooDODOBirth)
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
func (it *DodoV1ZooDODOBirthIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV1ZooDODOBirthIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV1ZooDODOBirth represents a DODOBirth event raised by the DodoV1Zoo contract.
type DodoV1ZooDODOBirth struct {
	NewBorn    common.Address
	BaseToken  common.Address
	QuoteToken common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterDODOBirth is a free log retrieval operation binding the contract event 0x5c428a2e12ecaa744a080b25b4cda8b86359c82d726575d7d747e07708071f93.
//
// Solidity: event DODOBirth(address newBorn, address baseToken, address quoteToken)
func (_DodoV1Zoo *DodoV1ZooFilterer) FilterDODOBirth(opts *bind.FilterOpts) (*DodoV1ZooDODOBirthIterator, error) {

	logs, sub, err := _DodoV1Zoo.contract.FilterLogs(opts, "DODOBirth")
	if err != nil {
		return nil, err
	}
	return &DodoV1ZooDODOBirthIterator{contract: _DodoV1Zoo.contract, event: "DODOBirth", logs: logs, sub: sub}, nil
}

// WatchDODOBirth is a free log subscription operation binding the contract event 0x5c428a2e12ecaa744a080b25b4cda8b86359c82d726575d7d747e07708071f93.
//
// Solidity: event DODOBirth(address newBorn, address baseToken, address quoteToken)
func (_DodoV1Zoo *DodoV1ZooFilterer) WatchDODOBirth(opts *bind.WatchOpts, sink chan<- *DodoV1ZooDODOBirth) (event.Subscription, error) {

	logs, sub, err := _DodoV1Zoo.contract.WatchLogs(opts, "DODOBirth")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV1ZooDODOBirth)
				if err := _DodoV1Zoo.contract.UnpackLog(event, "DODOBirth", log); err != nil {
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

// ParseDODOBirth is a log parse operation binding the contract event 0x5c428a2e12ecaa744a080b25b4cda8b86359c82d726575d7d747e07708071f93.
//
// Solidity: event DODOBirth(address newBorn, address baseToken, address quoteToken)
func (_DodoV1Zoo *DodoV1ZooFilterer) ParseDODOBirth(log types.Log) (*DodoV1ZooDODOBirth, error) {
	event := new(DodoV1ZooDODOBirth)
	if err := _DodoV1Zoo.contract.UnpackLog(event, "DODOBirth", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV1ZooOwnershipTransferPreparedIterator is returned from FilterOwnershipTransferPrepared and is used to iterate over the raw logs and unpacked data for OwnershipTransferPrepared events raised by the DodoV1Zoo contract.
type DodoV1ZooOwnershipTransferPreparedIterator struct {
	Event *DodoV1ZooOwnershipTransferPrepared // Event containing the contract specifics and raw log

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
func (it *DodoV1ZooOwnershipTransferPreparedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV1ZooOwnershipTransferPrepared)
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
		it.Event = new(DodoV1ZooOwnershipTransferPrepared)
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
func (it *DodoV1ZooOwnershipTransferPreparedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV1ZooOwnershipTransferPreparedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV1ZooOwnershipTransferPrepared represents a OwnershipTransferPrepared event raised by the DodoV1Zoo contract.
type DodoV1ZooOwnershipTransferPrepared struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferPrepared is a free log retrieval operation binding the contract event 0xdcf55418cee3220104fef63f979ff3c4097ad240c0c43dcb33ce837748983e62.
//
// Solidity: event OwnershipTransferPrepared(address indexed previousOwner, address indexed newOwner)
func (_DodoV1Zoo *DodoV1ZooFilterer) FilterOwnershipTransferPrepared(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*DodoV1ZooOwnershipTransferPreparedIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _DodoV1Zoo.contract.FilterLogs(opts, "OwnershipTransferPrepared", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &DodoV1ZooOwnershipTransferPreparedIterator{contract: _DodoV1Zoo.contract, event: "OwnershipTransferPrepared", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferPrepared is a free log subscription operation binding the contract event 0xdcf55418cee3220104fef63f979ff3c4097ad240c0c43dcb33ce837748983e62.
//
// Solidity: event OwnershipTransferPrepared(address indexed previousOwner, address indexed newOwner)
func (_DodoV1Zoo *DodoV1ZooFilterer) WatchOwnershipTransferPrepared(opts *bind.WatchOpts, sink chan<- *DodoV1ZooOwnershipTransferPrepared, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _DodoV1Zoo.contract.WatchLogs(opts, "OwnershipTransferPrepared", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV1ZooOwnershipTransferPrepared)
				if err := _DodoV1Zoo.contract.UnpackLog(event, "OwnershipTransferPrepared", log); err != nil {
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

// ParseOwnershipTransferPrepared is a log parse operation binding the contract event 0xdcf55418cee3220104fef63f979ff3c4097ad240c0c43dcb33ce837748983e62.
//
// Solidity: event OwnershipTransferPrepared(address indexed previousOwner, address indexed newOwner)
func (_DodoV1Zoo *DodoV1ZooFilterer) ParseOwnershipTransferPrepared(log types.Log) (*DodoV1ZooOwnershipTransferPrepared, error) {
	event := new(DodoV1ZooOwnershipTransferPrepared)
	if err := _DodoV1Zoo.contract.UnpackLog(event, "OwnershipTransferPrepared", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV1ZooOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the DodoV1Zoo contract.
type DodoV1ZooOwnershipTransferredIterator struct {
	Event *DodoV1ZooOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *DodoV1ZooOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV1ZooOwnershipTransferred)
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
		it.Event = new(DodoV1ZooOwnershipTransferred)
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
func (it *DodoV1ZooOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV1ZooOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV1ZooOwnershipTransferred represents a OwnershipTransferred event raised by the DodoV1Zoo contract.
type DodoV1ZooOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_DodoV1Zoo *DodoV1ZooFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*DodoV1ZooOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _DodoV1Zoo.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &DodoV1ZooOwnershipTransferredIterator{contract: _DodoV1Zoo.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_DodoV1Zoo *DodoV1ZooFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *DodoV1ZooOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _DodoV1Zoo.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV1ZooOwnershipTransferred)
				if err := _DodoV1Zoo.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_DodoV1Zoo *DodoV1ZooFilterer) ParseOwnershipTransferred(log types.Log) (*DodoV1ZooOwnershipTransferred, error) {
	event := new(DodoV1ZooOwnershipTransferred)
	if err := _DodoV1Zoo.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
