// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package virtuswap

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

// VirtuSwapFactoryMetaData contains all meta data concerning the VirtuSwapFactory contract.
var VirtuSwapFactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"allowList\",\"type\":\"address[]\"}],\"name\":\"DefaultAllowListChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newExchangeReserve\",\"type\":\"address\"}],\"name\":\"ExchangeReserveAddressChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"}],\"name\":\"FactoryNewAdmin\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newEmergencyAdmin\",\"type\":\"address\"}],\"name\":\"FactoryNewEmergencyAdmin\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newPendingAdmin\",\"type\":\"address\"}],\"name\":\"FactoryNewPendingAdmin\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newPendingEmergencyAdmin\",\"type\":\"address\"}],\"name\":\"FactoryNewPendingEmergencyAdmin\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newVPoolManager\",\"type\":\"address\"}],\"name\":\"FactoryVPoolManagerChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"poolAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"factory\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint16\",\"name\":\"fee\",\"type\":\"uint16\"},{\"indexed\":false,\"internalType\":\"uint16\",\"name\":\"vFee\",\"type\":\"uint16\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"maxReserveRatio\",\"type\":\"uint256\"}],\"name\":\"PairCreated\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"acceptAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"acceptEmergencyAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"admin\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"allPairs\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"allPairsLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenB\",\"type\":\"address\"}],\"name\":\"createPair\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"pair\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"emergencyAdmin\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"exchangeReserves\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"pairs\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingAdmin\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingEmergencyAdmin\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolCreationDefaults\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"uint16\",\"name\":\"fee\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"vFee\",\"type\":\"uint16\"},{\"internalType\":\"uint256\",\"name\":\"maxReserveRatio\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_defaultAllowList\",\"type\":\"address[]\"}],\"name\":\"setDefaultAllowList\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_exchangeReserves\",\"type\":\"address\"}],\"name\":\"setExchangeReservesAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newPendingAdmin\",\"type\":\"address\"}],\"name\":\"setPendingAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newPendingEmergencyAdmin\",\"type\":\"address\"}],\"name\":\"setPendingEmergencyAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_vPoolManager\",\"type\":\"address\"}],\"name\":\"setVPoolManagerAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vPoolManager\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// VirtuSwapFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use VirtuSwapFactoryMetaData.ABI instead.
var VirtuSwapFactoryABI = VirtuSwapFactoryMetaData.ABI

// VirtuSwapFactory is an auto generated Go binding around an Ethereum contract.
type VirtuSwapFactory struct {
	VirtuSwapFactoryCaller     // Read-only binding to the contract
	VirtuSwapFactoryTransactor // Write-only binding to the contract
	VirtuSwapFactoryFilterer   // Log filterer for contract events
}

// VirtuSwapFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type VirtuSwapFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtuSwapFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VirtuSwapFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtuSwapFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VirtuSwapFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtuSwapFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VirtuSwapFactorySession struct {
	Contract     *VirtuSwapFactory // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VirtuSwapFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VirtuSwapFactoryCallerSession struct {
	Contract *VirtuSwapFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts           // Call options to use throughout this session
}

// VirtuSwapFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VirtuSwapFactoryTransactorSession struct {
	Contract     *VirtuSwapFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts           // Transaction auth options to use throughout this session
}

// VirtuSwapFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type VirtuSwapFactoryRaw struct {
	Contract *VirtuSwapFactory // Generic contract binding to access the raw methods on
}

// VirtuSwapFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VirtuSwapFactoryCallerRaw struct {
	Contract *VirtuSwapFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// VirtuSwapFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VirtuSwapFactoryTransactorRaw struct {
	Contract *VirtuSwapFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVirtuSwapFactory creates a new instance of VirtuSwapFactory, bound to a specific deployed contract.
func NewVirtuSwapFactory(address common.Address, backend bind.ContractBackend) (*VirtuSwapFactory, error) {
	contract, err := bindVirtuSwapFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VirtuSwapFactory{VirtuSwapFactoryCaller: VirtuSwapFactoryCaller{contract: contract}, VirtuSwapFactoryTransactor: VirtuSwapFactoryTransactor{contract: contract}, VirtuSwapFactoryFilterer: VirtuSwapFactoryFilterer{contract: contract}}, nil
}

// NewVirtuSwapFactoryCaller creates a new read-only instance of VirtuSwapFactory, bound to a specific deployed contract.
func NewVirtuSwapFactoryCaller(address common.Address, caller bind.ContractCaller) (*VirtuSwapFactoryCaller, error) {
	contract, err := bindVirtuSwapFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VirtuSwapFactoryCaller{contract: contract}, nil
}

// NewVirtuSwapFactoryTransactor creates a new write-only instance of VirtuSwapFactory, bound to a specific deployed contract.
func NewVirtuSwapFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*VirtuSwapFactoryTransactor, error) {
	contract, err := bindVirtuSwapFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VirtuSwapFactoryTransactor{contract: contract}, nil
}

// NewVirtuSwapFactoryFilterer creates a new log filterer instance of VirtuSwapFactory, bound to a specific deployed contract.
func NewVirtuSwapFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*VirtuSwapFactoryFilterer, error) {
	contract, err := bindVirtuSwapFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VirtuSwapFactoryFilterer{contract: contract}, nil
}

// bindVirtuSwapFactory binds a generic wrapper to an already deployed contract.
func bindVirtuSwapFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VirtuSwapFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VirtuSwapFactory *VirtuSwapFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VirtuSwapFactory.Contract.VirtuSwapFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VirtuSwapFactory *VirtuSwapFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtuSwapFactory.Contract.VirtuSwapFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VirtuSwapFactory *VirtuSwapFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VirtuSwapFactory.Contract.VirtuSwapFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VirtuSwapFactory *VirtuSwapFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VirtuSwapFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VirtuSwapFactory *VirtuSwapFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtuSwapFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VirtuSwapFactory *VirtuSwapFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VirtuSwapFactory.Contract.contract.Transact(opts, method, params...)
}

// Admin is a free data retrieval call binding the contract method 0xf851a440.
//
// Solidity: function admin() view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactoryCaller) Admin(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtuSwapFactory.contract.Call(opts, &out, "admin")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Admin is a free data retrieval call binding the contract method 0xf851a440.
//
// Solidity: function admin() view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactorySession) Admin() (common.Address, error) {
	return _VirtuSwapFactory.Contract.Admin(&_VirtuSwapFactory.CallOpts)
}

// Admin is a free data retrieval call binding the contract method 0xf851a440.
//
// Solidity: function admin() view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactoryCallerSession) Admin() (common.Address, error) {
	return _VirtuSwapFactory.Contract.Admin(&_VirtuSwapFactory.CallOpts)
}

// AllPairs is a free data retrieval call binding the contract method 0x1e3dd18b.
//
// Solidity: function allPairs(uint256 ) view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactoryCaller) AllPairs(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _VirtuSwapFactory.contract.Call(opts, &out, "allPairs", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AllPairs is a free data retrieval call binding the contract method 0x1e3dd18b.
//
// Solidity: function allPairs(uint256 ) view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactorySession) AllPairs(arg0 *big.Int) (common.Address, error) {
	return _VirtuSwapFactory.Contract.AllPairs(&_VirtuSwapFactory.CallOpts, arg0)
}

// AllPairs is a free data retrieval call binding the contract method 0x1e3dd18b.
//
// Solidity: function allPairs(uint256 ) view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactoryCallerSession) AllPairs(arg0 *big.Int) (common.Address, error) {
	return _VirtuSwapFactory.Contract.AllPairs(&_VirtuSwapFactory.CallOpts, arg0)
}

// AllPairsLength is a free data retrieval call binding the contract method 0x574f2ba3.
//
// Solidity: function allPairsLength() view returns(uint256)
func (_VirtuSwapFactory *VirtuSwapFactoryCaller) AllPairsLength(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapFactory.contract.Call(opts, &out, "allPairsLength")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AllPairsLength is a free data retrieval call binding the contract method 0x574f2ba3.
//
// Solidity: function allPairsLength() view returns(uint256)
func (_VirtuSwapFactory *VirtuSwapFactorySession) AllPairsLength() (*big.Int, error) {
	return _VirtuSwapFactory.Contract.AllPairsLength(&_VirtuSwapFactory.CallOpts)
}

// AllPairsLength is a free data retrieval call binding the contract method 0x574f2ba3.
//
// Solidity: function allPairsLength() view returns(uint256)
func (_VirtuSwapFactory *VirtuSwapFactoryCallerSession) AllPairsLength() (*big.Int, error) {
	return _VirtuSwapFactory.Contract.AllPairsLength(&_VirtuSwapFactory.CallOpts)
}

// EmergencyAdmin is a free data retrieval call binding the contract method 0x70905dce.
//
// Solidity: function emergencyAdmin() view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactoryCaller) EmergencyAdmin(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtuSwapFactory.contract.Call(opts, &out, "emergencyAdmin")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// EmergencyAdmin is a free data retrieval call binding the contract method 0x70905dce.
//
// Solidity: function emergencyAdmin() view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactorySession) EmergencyAdmin() (common.Address, error) {
	return _VirtuSwapFactory.Contract.EmergencyAdmin(&_VirtuSwapFactory.CallOpts)
}

// EmergencyAdmin is a free data retrieval call binding the contract method 0x70905dce.
//
// Solidity: function emergencyAdmin() view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactoryCallerSession) EmergencyAdmin() (common.Address, error) {
	return _VirtuSwapFactory.Contract.EmergencyAdmin(&_VirtuSwapFactory.CallOpts)
}

// ExchangeReserves is a free data retrieval call binding the contract method 0xfea77eae.
//
// Solidity: function exchangeReserves() view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactoryCaller) ExchangeReserves(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtuSwapFactory.contract.Call(opts, &out, "exchangeReserves")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ExchangeReserves is a free data retrieval call binding the contract method 0xfea77eae.
//
// Solidity: function exchangeReserves() view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactorySession) ExchangeReserves() (common.Address, error) {
	return _VirtuSwapFactory.Contract.ExchangeReserves(&_VirtuSwapFactory.CallOpts)
}

// ExchangeReserves is a free data retrieval call binding the contract method 0xfea77eae.
//
// Solidity: function exchangeReserves() view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactoryCallerSession) ExchangeReserves() (common.Address, error) {
	return _VirtuSwapFactory.Contract.ExchangeReserves(&_VirtuSwapFactory.CallOpts)
}

// Pairs is a free data retrieval call binding the contract method 0x69454b86.
//
// Solidity: function pairs(address , address ) view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactoryCaller) Pairs(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (common.Address, error) {
	var out []interface{}
	err := _VirtuSwapFactory.contract.Call(opts, &out, "pairs", arg0, arg1)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Pairs is a free data retrieval call binding the contract method 0x69454b86.
//
// Solidity: function pairs(address , address ) view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactorySession) Pairs(arg0 common.Address, arg1 common.Address) (common.Address, error) {
	return _VirtuSwapFactory.Contract.Pairs(&_VirtuSwapFactory.CallOpts, arg0, arg1)
}

// Pairs is a free data retrieval call binding the contract method 0x69454b86.
//
// Solidity: function pairs(address , address ) view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactoryCallerSession) Pairs(arg0 common.Address, arg1 common.Address) (common.Address, error) {
	return _VirtuSwapFactory.Contract.Pairs(&_VirtuSwapFactory.CallOpts, arg0, arg1)
}

// PendingAdmin is a free data retrieval call binding the contract method 0x26782247.
//
// Solidity: function pendingAdmin() view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactoryCaller) PendingAdmin(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtuSwapFactory.contract.Call(opts, &out, "pendingAdmin")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingAdmin is a free data retrieval call binding the contract method 0x26782247.
//
// Solidity: function pendingAdmin() view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactorySession) PendingAdmin() (common.Address, error) {
	return _VirtuSwapFactory.Contract.PendingAdmin(&_VirtuSwapFactory.CallOpts)
}

// PendingAdmin is a free data retrieval call binding the contract method 0x26782247.
//
// Solidity: function pendingAdmin() view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactoryCallerSession) PendingAdmin() (common.Address, error) {
	return _VirtuSwapFactory.Contract.PendingAdmin(&_VirtuSwapFactory.CallOpts)
}

// PendingEmergencyAdmin is a free data retrieval call binding the contract method 0xb5358fab.
//
// Solidity: function pendingEmergencyAdmin() view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactoryCaller) PendingEmergencyAdmin(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtuSwapFactory.contract.Call(opts, &out, "pendingEmergencyAdmin")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingEmergencyAdmin is a free data retrieval call binding the contract method 0xb5358fab.
//
// Solidity: function pendingEmergencyAdmin() view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactorySession) PendingEmergencyAdmin() (common.Address, error) {
	return _VirtuSwapFactory.Contract.PendingEmergencyAdmin(&_VirtuSwapFactory.CallOpts)
}

// PendingEmergencyAdmin is a free data retrieval call binding the contract method 0xb5358fab.
//
// Solidity: function pendingEmergencyAdmin() view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactoryCallerSession) PendingEmergencyAdmin() (common.Address, error) {
	return _VirtuSwapFactory.Contract.PendingEmergencyAdmin(&_VirtuSwapFactory.CallOpts)
}

// PoolCreationDefaults is a free data retrieval call binding the contract method 0x0d19c79d.
//
// Solidity: function poolCreationDefaults() view returns(address factory, address token0, address token1, uint16 fee, uint16 vFee, uint256 maxReserveRatio)
func (_VirtuSwapFactory *VirtuSwapFactoryCaller) PoolCreationDefaults(opts *bind.CallOpts) (struct {
	Factory         common.Address
	Token0          common.Address
	Token1          common.Address
	Fee             uint16
	VFee            uint16
	MaxReserveRatio *big.Int
}, error) {
	var out []interface{}
	err := _VirtuSwapFactory.contract.Call(opts, &out, "poolCreationDefaults")

	outstruct := new(struct {
		Factory         common.Address
		Token0          common.Address
		Token1          common.Address
		Fee             uint16
		VFee            uint16
		MaxReserveRatio *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Factory = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Token0 = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	outstruct.Token1 = *abi.ConvertType(out[2], new(common.Address)).(*common.Address)
	outstruct.Fee = *abi.ConvertType(out[3], new(uint16)).(*uint16)
	outstruct.VFee = *abi.ConvertType(out[4], new(uint16)).(*uint16)
	outstruct.MaxReserveRatio = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// PoolCreationDefaults is a free data retrieval call binding the contract method 0x0d19c79d.
//
// Solidity: function poolCreationDefaults() view returns(address factory, address token0, address token1, uint16 fee, uint16 vFee, uint256 maxReserveRatio)
func (_VirtuSwapFactory *VirtuSwapFactorySession) PoolCreationDefaults() (struct {
	Factory         common.Address
	Token0          common.Address
	Token1          common.Address
	Fee             uint16
	VFee            uint16
	MaxReserveRatio *big.Int
}, error) {
	return _VirtuSwapFactory.Contract.PoolCreationDefaults(&_VirtuSwapFactory.CallOpts)
}

// PoolCreationDefaults is a free data retrieval call binding the contract method 0x0d19c79d.
//
// Solidity: function poolCreationDefaults() view returns(address factory, address token0, address token1, uint16 fee, uint16 vFee, uint256 maxReserveRatio)
func (_VirtuSwapFactory *VirtuSwapFactoryCallerSession) PoolCreationDefaults() (struct {
	Factory         common.Address
	Token0          common.Address
	Token1          common.Address
	Fee             uint16
	VFee            uint16
	MaxReserveRatio *big.Int
}, error) {
	return _VirtuSwapFactory.Contract.PoolCreationDefaults(&_VirtuSwapFactory.CallOpts)
}

// VPoolManager is a free data retrieval call binding the contract method 0x37e0376b.
//
// Solidity: function vPoolManager() view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactoryCaller) VPoolManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtuSwapFactory.contract.Call(opts, &out, "vPoolManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// VPoolManager is a free data retrieval call binding the contract method 0x37e0376b.
//
// Solidity: function vPoolManager() view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactorySession) VPoolManager() (common.Address, error) {
	return _VirtuSwapFactory.Contract.VPoolManager(&_VirtuSwapFactory.CallOpts)
}

// VPoolManager is a free data retrieval call binding the contract method 0x37e0376b.
//
// Solidity: function vPoolManager() view returns(address)
func (_VirtuSwapFactory *VirtuSwapFactoryCallerSession) VPoolManager() (common.Address, error) {
	return _VirtuSwapFactory.Contract.VPoolManager(&_VirtuSwapFactory.CallOpts)
}

// AcceptAdmin is a paid mutator transaction binding the contract method 0x0e18b681.
//
// Solidity: function acceptAdmin() returns()
func (_VirtuSwapFactory *VirtuSwapFactoryTransactor) AcceptAdmin(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtuSwapFactory.contract.Transact(opts, "acceptAdmin")
}

// AcceptAdmin is a paid mutator transaction binding the contract method 0x0e18b681.
//
// Solidity: function acceptAdmin() returns()
func (_VirtuSwapFactory *VirtuSwapFactorySession) AcceptAdmin() (*types.Transaction, error) {
	return _VirtuSwapFactory.Contract.AcceptAdmin(&_VirtuSwapFactory.TransactOpts)
}

// AcceptAdmin is a paid mutator transaction binding the contract method 0x0e18b681.
//
// Solidity: function acceptAdmin() returns()
func (_VirtuSwapFactory *VirtuSwapFactoryTransactorSession) AcceptAdmin() (*types.Transaction, error) {
	return _VirtuSwapFactory.Contract.AcceptAdmin(&_VirtuSwapFactory.TransactOpts)
}

// AcceptEmergencyAdmin is a paid mutator transaction binding the contract method 0x5e278915.
//
// Solidity: function acceptEmergencyAdmin() returns()
func (_VirtuSwapFactory *VirtuSwapFactoryTransactor) AcceptEmergencyAdmin(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtuSwapFactory.contract.Transact(opts, "acceptEmergencyAdmin")
}

// AcceptEmergencyAdmin is a paid mutator transaction binding the contract method 0x5e278915.
//
// Solidity: function acceptEmergencyAdmin() returns()
func (_VirtuSwapFactory *VirtuSwapFactorySession) AcceptEmergencyAdmin() (*types.Transaction, error) {
	return _VirtuSwapFactory.Contract.AcceptEmergencyAdmin(&_VirtuSwapFactory.TransactOpts)
}

// AcceptEmergencyAdmin is a paid mutator transaction binding the contract method 0x5e278915.
//
// Solidity: function acceptEmergencyAdmin() returns()
func (_VirtuSwapFactory *VirtuSwapFactoryTransactorSession) AcceptEmergencyAdmin() (*types.Transaction, error) {
	return _VirtuSwapFactory.Contract.AcceptEmergencyAdmin(&_VirtuSwapFactory.TransactOpts)
}

// CreatePair is a paid mutator transaction binding the contract method 0xc9c65396.
//
// Solidity: function createPair(address tokenA, address tokenB) returns(address pair)
func (_VirtuSwapFactory *VirtuSwapFactoryTransactor) CreatePair(opts *bind.TransactOpts, tokenA common.Address, tokenB common.Address) (*types.Transaction, error) {
	return _VirtuSwapFactory.contract.Transact(opts, "createPair", tokenA, tokenB)
}

// CreatePair is a paid mutator transaction binding the contract method 0xc9c65396.
//
// Solidity: function createPair(address tokenA, address tokenB) returns(address pair)
func (_VirtuSwapFactory *VirtuSwapFactorySession) CreatePair(tokenA common.Address, tokenB common.Address) (*types.Transaction, error) {
	return _VirtuSwapFactory.Contract.CreatePair(&_VirtuSwapFactory.TransactOpts, tokenA, tokenB)
}

// CreatePair is a paid mutator transaction binding the contract method 0xc9c65396.
//
// Solidity: function createPair(address tokenA, address tokenB) returns(address pair)
func (_VirtuSwapFactory *VirtuSwapFactoryTransactorSession) CreatePair(tokenA common.Address, tokenB common.Address) (*types.Transaction, error) {
	return _VirtuSwapFactory.Contract.CreatePair(&_VirtuSwapFactory.TransactOpts, tokenA, tokenB)
}

// SetDefaultAllowList is a paid mutator transaction binding the contract method 0x8d018b4d.
//
// Solidity: function setDefaultAllowList(address[] _defaultAllowList) returns()
func (_VirtuSwapFactory *VirtuSwapFactoryTransactor) SetDefaultAllowList(opts *bind.TransactOpts, _defaultAllowList []common.Address) (*types.Transaction, error) {
	return _VirtuSwapFactory.contract.Transact(opts, "setDefaultAllowList", _defaultAllowList)
}

// SetDefaultAllowList is a paid mutator transaction binding the contract method 0x8d018b4d.
//
// Solidity: function setDefaultAllowList(address[] _defaultAllowList) returns()
func (_VirtuSwapFactory *VirtuSwapFactorySession) SetDefaultAllowList(_defaultAllowList []common.Address) (*types.Transaction, error) {
	return _VirtuSwapFactory.Contract.SetDefaultAllowList(&_VirtuSwapFactory.TransactOpts, _defaultAllowList)
}

// SetDefaultAllowList is a paid mutator transaction binding the contract method 0x8d018b4d.
//
// Solidity: function setDefaultAllowList(address[] _defaultAllowList) returns()
func (_VirtuSwapFactory *VirtuSwapFactoryTransactorSession) SetDefaultAllowList(_defaultAllowList []common.Address) (*types.Transaction, error) {
	return _VirtuSwapFactory.Contract.SetDefaultAllowList(&_VirtuSwapFactory.TransactOpts, _defaultAllowList)
}

// SetExchangeReservesAddress is a paid mutator transaction binding the contract method 0xc4ce80d1.
//
// Solidity: function setExchangeReservesAddress(address _exchangeReserves) returns()
func (_VirtuSwapFactory *VirtuSwapFactoryTransactor) SetExchangeReservesAddress(opts *bind.TransactOpts, _exchangeReserves common.Address) (*types.Transaction, error) {
	return _VirtuSwapFactory.contract.Transact(opts, "setExchangeReservesAddress", _exchangeReserves)
}

// SetExchangeReservesAddress is a paid mutator transaction binding the contract method 0xc4ce80d1.
//
// Solidity: function setExchangeReservesAddress(address _exchangeReserves) returns()
func (_VirtuSwapFactory *VirtuSwapFactorySession) SetExchangeReservesAddress(_exchangeReserves common.Address) (*types.Transaction, error) {
	return _VirtuSwapFactory.Contract.SetExchangeReservesAddress(&_VirtuSwapFactory.TransactOpts, _exchangeReserves)
}

// SetExchangeReservesAddress is a paid mutator transaction binding the contract method 0xc4ce80d1.
//
// Solidity: function setExchangeReservesAddress(address _exchangeReserves) returns()
func (_VirtuSwapFactory *VirtuSwapFactoryTransactorSession) SetExchangeReservesAddress(_exchangeReserves common.Address) (*types.Transaction, error) {
	return _VirtuSwapFactory.Contract.SetExchangeReservesAddress(&_VirtuSwapFactory.TransactOpts, _exchangeReserves)
}

// SetPendingAdmin is a paid mutator transaction binding the contract method 0x4dd18bf5.
//
// Solidity: function setPendingAdmin(address newPendingAdmin) returns()
func (_VirtuSwapFactory *VirtuSwapFactoryTransactor) SetPendingAdmin(opts *bind.TransactOpts, newPendingAdmin common.Address) (*types.Transaction, error) {
	return _VirtuSwapFactory.contract.Transact(opts, "setPendingAdmin", newPendingAdmin)
}

// SetPendingAdmin is a paid mutator transaction binding the contract method 0x4dd18bf5.
//
// Solidity: function setPendingAdmin(address newPendingAdmin) returns()
func (_VirtuSwapFactory *VirtuSwapFactorySession) SetPendingAdmin(newPendingAdmin common.Address) (*types.Transaction, error) {
	return _VirtuSwapFactory.Contract.SetPendingAdmin(&_VirtuSwapFactory.TransactOpts, newPendingAdmin)
}

// SetPendingAdmin is a paid mutator transaction binding the contract method 0x4dd18bf5.
//
// Solidity: function setPendingAdmin(address newPendingAdmin) returns()
func (_VirtuSwapFactory *VirtuSwapFactoryTransactorSession) SetPendingAdmin(newPendingAdmin common.Address) (*types.Transaction, error) {
	return _VirtuSwapFactory.Contract.SetPendingAdmin(&_VirtuSwapFactory.TransactOpts, newPendingAdmin)
}

// SetPendingEmergencyAdmin is a paid mutator transaction binding the contract method 0xad4d1ee5.
//
// Solidity: function setPendingEmergencyAdmin(address newPendingEmergencyAdmin) returns()
func (_VirtuSwapFactory *VirtuSwapFactoryTransactor) SetPendingEmergencyAdmin(opts *bind.TransactOpts, newPendingEmergencyAdmin common.Address) (*types.Transaction, error) {
	return _VirtuSwapFactory.contract.Transact(opts, "setPendingEmergencyAdmin", newPendingEmergencyAdmin)
}

// SetPendingEmergencyAdmin is a paid mutator transaction binding the contract method 0xad4d1ee5.
//
// Solidity: function setPendingEmergencyAdmin(address newPendingEmergencyAdmin) returns()
func (_VirtuSwapFactory *VirtuSwapFactorySession) SetPendingEmergencyAdmin(newPendingEmergencyAdmin common.Address) (*types.Transaction, error) {
	return _VirtuSwapFactory.Contract.SetPendingEmergencyAdmin(&_VirtuSwapFactory.TransactOpts, newPendingEmergencyAdmin)
}

// SetPendingEmergencyAdmin is a paid mutator transaction binding the contract method 0xad4d1ee5.
//
// Solidity: function setPendingEmergencyAdmin(address newPendingEmergencyAdmin) returns()
func (_VirtuSwapFactory *VirtuSwapFactoryTransactorSession) SetPendingEmergencyAdmin(newPendingEmergencyAdmin common.Address) (*types.Transaction, error) {
	return _VirtuSwapFactory.Contract.SetPendingEmergencyAdmin(&_VirtuSwapFactory.TransactOpts, newPendingEmergencyAdmin)
}

// SetVPoolManagerAddress is a paid mutator transaction binding the contract method 0x6d495f83.
//
// Solidity: function setVPoolManagerAddress(address _vPoolManager) returns()
func (_VirtuSwapFactory *VirtuSwapFactoryTransactor) SetVPoolManagerAddress(opts *bind.TransactOpts, _vPoolManager common.Address) (*types.Transaction, error) {
	return _VirtuSwapFactory.contract.Transact(opts, "setVPoolManagerAddress", _vPoolManager)
}

// SetVPoolManagerAddress is a paid mutator transaction binding the contract method 0x6d495f83.
//
// Solidity: function setVPoolManagerAddress(address _vPoolManager) returns()
func (_VirtuSwapFactory *VirtuSwapFactorySession) SetVPoolManagerAddress(_vPoolManager common.Address) (*types.Transaction, error) {
	return _VirtuSwapFactory.Contract.SetVPoolManagerAddress(&_VirtuSwapFactory.TransactOpts, _vPoolManager)
}

// SetVPoolManagerAddress is a paid mutator transaction binding the contract method 0x6d495f83.
//
// Solidity: function setVPoolManagerAddress(address _vPoolManager) returns()
func (_VirtuSwapFactory *VirtuSwapFactoryTransactorSession) SetVPoolManagerAddress(_vPoolManager common.Address) (*types.Transaction, error) {
	return _VirtuSwapFactory.Contract.SetVPoolManagerAddress(&_VirtuSwapFactory.TransactOpts, _vPoolManager)
}

// VirtuSwapFactoryDefaultAllowListChangedIterator is returned from FilterDefaultAllowListChanged and is used to iterate over the raw logs and unpacked data for DefaultAllowListChanged events raised by the VirtuSwapFactory contract.
type VirtuSwapFactoryDefaultAllowListChangedIterator struct {
	Event *VirtuSwapFactoryDefaultAllowListChanged // Event containing the contract specifics and raw log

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
func (it *VirtuSwapFactoryDefaultAllowListChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapFactoryDefaultAllowListChanged)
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
		it.Event = new(VirtuSwapFactoryDefaultAllowListChanged)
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
func (it *VirtuSwapFactoryDefaultAllowListChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapFactoryDefaultAllowListChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapFactoryDefaultAllowListChanged represents a DefaultAllowListChanged event raised by the VirtuSwapFactory contract.
type VirtuSwapFactoryDefaultAllowListChanged struct {
	AllowList []common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterDefaultAllowListChanged is a free log retrieval operation binding the contract event 0x3100a95101e6b59aeaea5117410f1539971c1536f72dc73ce806a450c85e394c.
//
// Solidity: event DefaultAllowListChanged(address[] allowList)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) FilterDefaultAllowListChanged(opts *bind.FilterOpts) (*VirtuSwapFactoryDefaultAllowListChangedIterator, error) {

	logs, sub, err := _VirtuSwapFactory.contract.FilterLogs(opts, "DefaultAllowListChanged")
	if err != nil {
		return nil, err
	}
	return &VirtuSwapFactoryDefaultAllowListChangedIterator{contract: _VirtuSwapFactory.contract, event: "DefaultAllowListChanged", logs: logs, sub: sub}, nil
}

// WatchDefaultAllowListChanged is a free log subscription operation binding the contract event 0x3100a95101e6b59aeaea5117410f1539971c1536f72dc73ce806a450c85e394c.
//
// Solidity: event DefaultAllowListChanged(address[] allowList)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) WatchDefaultAllowListChanged(opts *bind.WatchOpts, sink chan<- *VirtuSwapFactoryDefaultAllowListChanged) (event.Subscription, error) {

	logs, sub, err := _VirtuSwapFactory.contract.WatchLogs(opts, "DefaultAllowListChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapFactoryDefaultAllowListChanged)
				if err := _VirtuSwapFactory.contract.UnpackLog(event, "DefaultAllowListChanged", log); err != nil {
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

// ParseDefaultAllowListChanged is a log parse operation binding the contract event 0x3100a95101e6b59aeaea5117410f1539971c1536f72dc73ce806a450c85e394c.
//
// Solidity: event DefaultAllowListChanged(address[] allowList)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) ParseDefaultAllowListChanged(log types.Log) (*VirtuSwapFactoryDefaultAllowListChanged, error) {
	event := new(VirtuSwapFactoryDefaultAllowListChanged)
	if err := _VirtuSwapFactory.contract.UnpackLog(event, "DefaultAllowListChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapFactoryExchangeReserveAddressChangedIterator is returned from FilterExchangeReserveAddressChanged and is used to iterate over the raw logs and unpacked data for ExchangeReserveAddressChanged events raised by the VirtuSwapFactory contract.
type VirtuSwapFactoryExchangeReserveAddressChangedIterator struct {
	Event *VirtuSwapFactoryExchangeReserveAddressChanged // Event containing the contract specifics and raw log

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
func (it *VirtuSwapFactoryExchangeReserveAddressChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapFactoryExchangeReserveAddressChanged)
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
		it.Event = new(VirtuSwapFactoryExchangeReserveAddressChanged)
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
func (it *VirtuSwapFactoryExchangeReserveAddressChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapFactoryExchangeReserveAddressChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapFactoryExchangeReserveAddressChanged represents a ExchangeReserveAddressChanged event raised by the VirtuSwapFactory contract.
type VirtuSwapFactoryExchangeReserveAddressChanged struct {
	NewExchangeReserve common.Address
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterExchangeReserveAddressChanged is a free log retrieval operation binding the contract event 0x565432aa4b07668ec2d26adccb36e35bebdd6779cc94dca1f3b704e253b40105.
//
// Solidity: event ExchangeReserveAddressChanged(address newExchangeReserve)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) FilterExchangeReserveAddressChanged(opts *bind.FilterOpts) (*VirtuSwapFactoryExchangeReserveAddressChangedIterator, error) {

	logs, sub, err := _VirtuSwapFactory.contract.FilterLogs(opts, "ExchangeReserveAddressChanged")
	if err != nil {
		return nil, err
	}
	return &VirtuSwapFactoryExchangeReserveAddressChangedIterator{contract: _VirtuSwapFactory.contract, event: "ExchangeReserveAddressChanged", logs: logs, sub: sub}, nil
}

// WatchExchangeReserveAddressChanged is a free log subscription operation binding the contract event 0x565432aa4b07668ec2d26adccb36e35bebdd6779cc94dca1f3b704e253b40105.
//
// Solidity: event ExchangeReserveAddressChanged(address newExchangeReserve)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) WatchExchangeReserveAddressChanged(opts *bind.WatchOpts, sink chan<- *VirtuSwapFactoryExchangeReserveAddressChanged) (event.Subscription, error) {

	logs, sub, err := _VirtuSwapFactory.contract.WatchLogs(opts, "ExchangeReserveAddressChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapFactoryExchangeReserveAddressChanged)
				if err := _VirtuSwapFactory.contract.UnpackLog(event, "ExchangeReserveAddressChanged", log); err != nil {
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

// ParseExchangeReserveAddressChanged is a log parse operation binding the contract event 0x565432aa4b07668ec2d26adccb36e35bebdd6779cc94dca1f3b704e253b40105.
//
// Solidity: event ExchangeReserveAddressChanged(address newExchangeReserve)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) ParseExchangeReserveAddressChanged(log types.Log) (*VirtuSwapFactoryExchangeReserveAddressChanged, error) {
	event := new(VirtuSwapFactoryExchangeReserveAddressChanged)
	if err := _VirtuSwapFactory.contract.UnpackLog(event, "ExchangeReserveAddressChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapFactoryFactoryNewAdminIterator is returned from FilterFactoryNewAdmin and is used to iterate over the raw logs and unpacked data for FactoryNewAdmin events raised by the VirtuSwapFactory contract.
type VirtuSwapFactoryFactoryNewAdminIterator struct {
	Event *VirtuSwapFactoryFactoryNewAdmin // Event containing the contract specifics and raw log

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
func (it *VirtuSwapFactoryFactoryNewAdminIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapFactoryFactoryNewAdmin)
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
		it.Event = new(VirtuSwapFactoryFactoryNewAdmin)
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
func (it *VirtuSwapFactoryFactoryNewAdminIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapFactoryFactoryNewAdminIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapFactoryFactoryNewAdmin represents a FactoryNewAdmin event raised by the VirtuSwapFactory contract.
type VirtuSwapFactoryFactoryNewAdmin struct {
	NewAdmin common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterFactoryNewAdmin is a free log retrieval operation binding the contract event 0x49979123b2bc91263f3f2f1a87e92ce0e486c6c70943d1d67f8beee550efb663.
//
// Solidity: event FactoryNewAdmin(address newAdmin)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) FilterFactoryNewAdmin(opts *bind.FilterOpts) (*VirtuSwapFactoryFactoryNewAdminIterator, error) {

	logs, sub, err := _VirtuSwapFactory.contract.FilterLogs(opts, "FactoryNewAdmin")
	if err != nil {
		return nil, err
	}
	return &VirtuSwapFactoryFactoryNewAdminIterator{contract: _VirtuSwapFactory.contract, event: "FactoryNewAdmin", logs: logs, sub: sub}, nil
}

// WatchFactoryNewAdmin is a free log subscription operation binding the contract event 0x49979123b2bc91263f3f2f1a87e92ce0e486c6c70943d1d67f8beee550efb663.
//
// Solidity: event FactoryNewAdmin(address newAdmin)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) WatchFactoryNewAdmin(opts *bind.WatchOpts, sink chan<- *VirtuSwapFactoryFactoryNewAdmin) (event.Subscription, error) {

	logs, sub, err := _VirtuSwapFactory.contract.WatchLogs(opts, "FactoryNewAdmin")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapFactoryFactoryNewAdmin)
				if err := _VirtuSwapFactory.contract.UnpackLog(event, "FactoryNewAdmin", log); err != nil {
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

// ParseFactoryNewAdmin is a log parse operation binding the contract event 0x49979123b2bc91263f3f2f1a87e92ce0e486c6c70943d1d67f8beee550efb663.
//
// Solidity: event FactoryNewAdmin(address newAdmin)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) ParseFactoryNewAdmin(log types.Log) (*VirtuSwapFactoryFactoryNewAdmin, error) {
	event := new(VirtuSwapFactoryFactoryNewAdmin)
	if err := _VirtuSwapFactory.contract.UnpackLog(event, "FactoryNewAdmin", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapFactoryFactoryNewEmergencyAdminIterator is returned from FilterFactoryNewEmergencyAdmin and is used to iterate over the raw logs and unpacked data for FactoryNewEmergencyAdmin events raised by the VirtuSwapFactory contract.
type VirtuSwapFactoryFactoryNewEmergencyAdminIterator struct {
	Event *VirtuSwapFactoryFactoryNewEmergencyAdmin // Event containing the contract specifics and raw log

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
func (it *VirtuSwapFactoryFactoryNewEmergencyAdminIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapFactoryFactoryNewEmergencyAdmin)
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
		it.Event = new(VirtuSwapFactoryFactoryNewEmergencyAdmin)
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
func (it *VirtuSwapFactoryFactoryNewEmergencyAdminIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapFactoryFactoryNewEmergencyAdminIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapFactoryFactoryNewEmergencyAdmin represents a FactoryNewEmergencyAdmin event raised by the VirtuSwapFactory contract.
type VirtuSwapFactoryFactoryNewEmergencyAdmin struct {
	NewEmergencyAdmin common.Address
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterFactoryNewEmergencyAdmin is a free log retrieval operation binding the contract event 0x4e08187fea80af9168fe976bfc7234414071130284ac83e2a6563750f74a2cf3.
//
// Solidity: event FactoryNewEmergencyAdmin(address newEmergencyAdmin)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) FilterFactoryNewEmergencyAdmin(opts *bind.FilterOpts) (*VirtuSwapFactoryFactoryNewEmergencyAdminIterator, error) {

	logs, sub, err := _VirtuSwapFactory.contract.FilterLogs(opts, "FactoryNewEmergencyAdmin")
	if err != nil {
		return nil, err
	}
	return &VirtuSwapFactoryFactoryNewEmergencyAdminIterator{contract: _VirtuSwapFactory.contract, event: "FactoryNewEmergencyAdmin", logs: logs, sub: sub}, nil
}

// WatchFactoryNewEmergencyAdmin is a free log subscription operation binding the contract event 0x4e08187fea80af9168fe976bfc7234414071130284ac83e2a6563750f74a2cf3.
//
// Solidity: event FactoryNewEmergencyAdmin(address newEmergencyAdmin)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) WatchFactoryNewEmergencyAdmin(opts *bind.WatchOpts, sink chan<- *VirtuSwapFactoryFactoryNewEmergencyAdmin) (event.Subscription, error) {

	logs, sub, err := _VirtuSwapFactory.contract.WatchLogs(opts, "FactoryNewEmergencyAdmin")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapFactoryFactoryNewEmergencyAdmin)
				if err := _VirtuSwapFactory.contract.UnpackLog(event, "FactoryNewEmergencyAdmin", log); err != nil {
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

// ParseFactoryNewEmergencyAdmin is a log parse operation binding the contract event 0x4e08187fea80af9168fe976bfc7234414071130284ac83e2a6563750f74a2cf3.
//
// Solidity: event FactoryNewEmergencyAdmin(address newEmergencyAdmin)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) ParseFactoryNewEmergencyAdmin(log types.Log) (*VirtuSwapFactoryFactoryNewEmergencyAdmin, error) {
	event := new(VirtuSwapFactoryFactoryNewEmergencyAdmin)
	if err := _VirtuSwapFactory.contract.UnpackLog(event, "FactoryNewEmergencyAdmin", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapFactoryFactoryNewPendingAdminIterator is returned from FilterFactoryNewPendingAdmin and is used to iterate over the raw logs and unpacked data for FactoryNewPendingAdmin events raised by the VirtuSwapFactory contract.
type VirtuSwapFactoryFactoryNewPendingAdminIterator struct {
	Event *VirtuSwapFactoryFactoryNewPendingAdmin // Event containing the contract specifics and raw log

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
func (it *VirtuSwapFactoryFactoryNewPendingAdminIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapFactoryFactoryNewPendingAdmin)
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
		it.Event = new(VirtuSwapFactoryFactoryNewPendingAdmin)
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
func (it *VirtuSwapFactoryFactoryNewPendingAdminIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapFactoryFactoryNewPendingAdminIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapFactoryFactoryNewPendingAdmin represents a FactoryNewPendingAdmin event raised by the VirtuSwapFactory contract.
type VirtuSwapFactoryFactoryNewPendingAdmin struct {
	NewPendingAdmin common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterFactoryNewPendingAdmin is a free log retrieval operation binding the contract event 0x07a0003b2bc46a6950059c8ae85d2c7e50e9b46f922fe6aba4317d26f2f6f0f9.
//
// Solidity: event FactoryNewPendingAdmin(address newPendingAdmin)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) FilterFactoryNewPendingAdmin(opts *bind.FilterOpts) (*VirtuSwapFactoryFactoryNewPendingAdminIterator, error) {

	logs, sub, err := _VirtuSwapFactory.contract.FilterLogs(opts, "FactoryNewPendingAdmin")
	if err != nil {
		return nil, err
	}
	return &VirtuSwapFactoryFactoryNewPendingAdminIterator{contract: _VirtuSwapFactory.contract, event: "FactoryNewPendingAdmin", logs: logs, sub: sub}, nil
}

// WatchFactoryNewPendingAdmin is a free log subscription operation binding the contract event 0x07a0003b2bc46a6950059c8ae85d2c7e50e9b46f922fe6aba4317d26f2f6f0f9.
//
// Solidity: event FactoryNewPendingAdmin(address newPendingAdmin)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) WatchFactoryNewPendingAdmin(opts *bind.WatchOpts, sink chan<- *VirtuSwapFactoryFactoryNewPendingAdmin) (event.Subscription, error) {

	logs, sub, err := _VirtuSwapFactory.contract.WatchLogs(opts, "FactoryNewPendingAdmin")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapFactoryFactoryNewPendingAdmin)
				if err := _VirtuSwapFactory.contract.UnpackLog(event, "FactoryNewPendingAdmin", log); err != nil {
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

// ParseFactoryNewPendingAdmin is a log parse operation binding the contract event 0x07a0003b2bc46a6950059c8ae85d2c7e50e9b46f922fe6aba4317d26f2f6f0f9.
//
// Solidity: event FactoryNewPendingAdmin(address newPendingAdmin)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) ParseFactoryNewPendingAdmin(log types.Log) (*VirtuSwapFactoryFactoryNewPendingAdmin, error) {
	event := new(VirtuSwapFactoryFactoryNewPendingAdmin)
	if err := _VirtuSwapFactory.contract.UnpackLog(event, "FactoryNewPendingAdmin", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapFactoryFactoryNewPendingEmergencyAdminIterator is returned from FilterFactoryNewPendingEmergencyAdmin and is used to iterate over the raw logs and unpacked data for FactoryNewPendingEmergencyAdmin events raised by the VirtuSwapFactory contract.
type VirtuSwapFactoryFactoryNewPendingEmergencyAdminIterator struct {
	Event *VirtuSwapFactoryFactoryNewPendingEmergencyAdmin // Event containing the contract specifics and raw log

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
func (it *VirtuSwapFactoryFactoryNewPendingEmergencyAdminIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapFactoryFactoryNewPendingEmergencyAdmin)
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
		it.Event = new(VirtuSwapFactoryFactoryNewPendingEmergencyAdmin)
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
func (it *VirtuSwapFactoryFactoryNewPendingEmergencyAdminIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapFactoryFactoryNewPendingEmergencyAdminIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapFactoryFactoryNewPendingEmergencyAdmin represents a FactoryNewPendingEmergencyAdmin event raised by the VirtuSwapFactory contract.
type VirtuSwapFactoryFactoryNewPendingEmergencyAdmin struct {
	NewPendingEmergencyAdmin common.Address
	Raw                      types.Log // Blockchain specific contextual infos
}

// FilterFactoryNewPendingEmergencyAdmin is a free log retrieval operation binding the contract event 0xe193ea528cfd9222d51ca7a5197c2f22df949ae773d1069cfabeffa68fe856bd.
//
// Solidity: event FactoryNewPendingEmergencyAdmin(address newPendingEmergencyAdmin)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) FilterFactoryNewPendingEmergencyAdmin(opts *bind.FilterOpts) (*VirtuSwapFactoryFactoryNewPendingEmergencyAdminIterator, error) {

	logs, sub, err := _VirtuSwapFactory.contract.FilterLogs(opts, "FactoryNewPendingEmergencyAdmin")
	if err != nil {
		return nil, err
	}
	return &VirtuSwapFactoryFactoryNewPendingEmergencyAdminIterator{contract: _VirtuSwapFactory.contract, event: "FactoryNewPendingEmergencyAdmin", logs: logs, sub: sub}, nil
}

// WatchFactoryNewPendingEmergencyAdmin is a free log subscription operation binding the contract event 0xe193ea528cfd9222d51ca7a5197c2f22df949ae773d1069cfabeffa68fe856bd.
//
// Solidity: event FactoryNewPendingEmergencyAdmin(address newPendingEmergencyAdmin)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) WatchFactoryNewPendingEmergencyAdmin(opts *bind.WatchOpts, sink chan<- *VirtuSwapFactoryFactoryNewPendingEmergencyAdmin) (event.Subscription, error) {

	logs, sub, err := _VirtuSwapFactory.contract.WatchLogs(opts, "FactoryNewPendingEmergencyAdmin")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapFactoryFactoryNewPendingEmergencyAdmin)
				if err := _VirtuSwapFactory.contract.UnpackLog(event, "FactoryNewPendingEmergencyAdmin", log); err != nil {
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

// ParseFactoryNewPendingEmergencyAdmin is a log parse operation binding the contract event 0xe193ea528cfd9222d51ca7a5197c2f22df949ae773d1069cfabeffa68fe856bd.
//
// Solidity: event FactoryNewPendingEmergencyAdmin(address newPendingEmergencyAdmin)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) ParseFactoryNewPendingEmergencyAdmin(log types.Log) (*VirtuSwapFactoryFactoryNewPendingEmergencyAdmin, error) {
	event := new(VirtuSwapFactoryFactoryNewPendingEmergencyAdmin)
	if err := _VirtuSwapFactory.contract.UnpackLog(event, "FactoryNewPendingEmergencyAdmin", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapFactoryFactoryVPoolManagerChangedIterator is returned from FilterFactoryVPoolManagerChanged and is used to iterate over the raw logs and unpacked data for FactoryVPoolManagerChanged events raised by the VirtuSwapFactory contract.
type VirtuSwapFactoryFactoryVPoolManagerChangedIterator struct {
	Event *VirtuSwapFactoryFactoryVPoolManagerChanged // Event containing the contract specifics and raw log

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
func (it *VirtuSwapFactoryFactoryVPoolManagerChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapFactoryFactoryVPoolManagerChanged)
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
		it.Event = new(VirtuSwapFactoryFactoryVPoolManagerChanged)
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
func (it *VirtuSwapFactoryFactoryVPoolManagerChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapFactoryFactoryVPoolManagerChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapFactoryFactoryVPoolManagerChanged represents a FactoryVPoolManagerChanged event raised by the VirtuSwapFactory contract.
type VirtuSwapFactoryFactoryVPoolManagerChanged struct {
	NewVPoolManager common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterFactoryVPoolManagerChanged is a free log retrieval operation binding the contract event 0xe823a8e80e62dc26cf857355ee4f23825d6881b26707a1a9a9b3248ac3af0aec.
//
// Solidity: event FactoryVPoolManagerChanged(address newVPoolManager)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) FilterFactoryVPoolManagerChanged(opts *bind.FilterOpts) (*VirtuSwapFactoryFactoryVPoolManagerChangedIterator, error) {

	logs, sub, err := _VirtuSwapFactory.contract.FilterLogs(opts, "FactoryVPoolManagerChanged")
	if err != nil {
		return nil, err
	}
	return &VirtuSwapFactoryFactoryVPoolManagerChangedIterator{contract: _VirtuSwapFactory.contract, event: "FactoryVPoolManagerChanged", logs: logs, sub: sub}, nil
}

// WatchFactoryVPoolManagerChanged is a free log subscription operation binding the contract event 0xe823a8e80e62dc26cf857355ee4f23825d6881b26707a1a9a9b3248ac3af0aec.
//
// Solidity: event FactoryVPoolManagerChanged(address newVPoolManager)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) WatchFactoryVPoolManagerChanged(opts *bind.WatchOpts, sink chan<- *VirtuSwapFactoryFactoryVPoolManagerChanged) (event.Subscription, error) {

	logs, sub, err := _VirtuSwapFactory.contract.WatchLogs(opts, "FactoryVPoolManagerChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapFactoryFactoryVPoolManagerChanged)
				if err := _VirtuSwapFactory.contract.UnpackLog(event, "FactoryVPoolManagerChanged", log); err != nil {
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

// ParseFactoryVPoolManagerChanged is a log parse operation binding the contract event 0xe823a8e80e62dc26cf857355ee4f23825d6881b26707a1a9a9b3248ac3af0aec.
//
// Solidity: event FactoryVPoolManagerChanged(address newVPoolManager)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) ParseFactoryVPoolManagerChanged(log types.Log) (*VirtuSwapFactoryFactoryVPoolManagerChanged, error) {
	event := new(VirtuSwapFactoryFactoryVPoolManagerChanged)
	if err := _VirtuSwapFactory.contract.UnpackLog(event, "FactoryVPoolManagerChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapFactoryPairCreatedIterator is returned from FilterPairCreated and is used to iterate over the raw logs and unpacked data for PairCreated events raised by the VirtuSwapFactory contract.
type VirtuSwapFactoryPairCreatedIterator struct {
	Event *VirtuSwapFactoryPairCreated // Event containing the contract specifics and raw log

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
func (it *VirtuSwapFactoryPairCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapFactoryPairCreated)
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
		it.Event = new(VirtuSwapFactoryPairCreated)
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
func (it *VirtuSwapFactoryPairCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapFactoryPairCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapFactoryPairCreated represents a PairCreated event raised by the VirtuSwapFactory contract.
type VirtuSwapFactoryPairCreated struct {
	PoolAddress     common.Address
	Factory         common.Address
	Token0          common.Address
	Token1          common.Address
	Fee             uint16
	VFee            uint16
	MaxReserveRatio *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterPairCreated is a free log retrieval operation binding the contract event 0x70084adbff44be952e8bb87558f46235532635d476e79e29558665fa7d6c12ce.
//
// Solidity: event PairCreated(address poolAddress, address factory, address token0, address token1, uint16 fee, uint16 vFee, uint256 maxReserveRatio)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) FilterPairCreated(opts *bind.FilterOpts) (*VirtuSwapFactoryPairCreatedIterator, error) {

	logs, sub, err := _VirtuSwapFactory.contract.FilterLogs(opts, "PairCreated")
	if err != nil {
		return nil, err
	}
	return &VirtuSwapFactoryPairCreatedIterator{contract: _VirtuSwapFactory.contract, event: "PairCreated", logs: logs, sub: sub}, nil
}

// WatchPairCreated is a free log subscription operation binding the contract event 0x70084adbff44be952e8bb87558f46235532635d476e79e29558665fa7d6c12ce.
//
// Solidity: event PairCreated(address poolAddress, address factory, address token0, address token1, uint16 fee, uint16 vFee, uint256 maxReserveRatio)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) WatchPairCreated(opts *bind.WatchOpts, sink chan<- *VirtuSwapFactoryPairCreated) (event.Subscription, error) {

	logs, sub, err := _VirtuSwapFactory.contract.WatchLogs(opts, "PairCreated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapFactoryPairCreated)
				if err := _VirtuSwapFactory.contract.UnpackLog(event, "PairCreated", log); err != nil {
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

// ParsePairCreated is a log parse operation binding the contract event 0x70084adbff44be952e8bb87558f46235532635d476e79e29558665fa7d6c12ce.
//
// Solidity: event PairCreated(address poolAddress, address factory, address token0, address token1, uint16 fee, uint16 vFee, uint256 maxReserveRatio)
func (_VirtuSwapFactory *VirtuSwapFactoryFilterer) ParsePairCreated(log types.Log) (*VirtuSwapFactoryPairCreated, error) {
	event := new(VirtuSwapFactoryPairCreated)
	if err := _VirtuSwapFactory.contract.UnpackLog(event, "PairCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
