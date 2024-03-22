// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package izumi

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

// IzumiFactoryMetaData contains all meta data concerning the IzumiFactory contract.
var IzumiFactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_chargeReceiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_swapX2YModule\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_swapY2XModule\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_liquidityModule\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_limitOrderModule\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_flashModule\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"_defaultFeeChargePercent\",\"type\":\"uint24\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenX\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenY\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"pointDelta\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"NewPool\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"chargeReceiver\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"defaultFeeChargePercent\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"deployPoolParams\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"tokenX\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenY\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"currentPoint\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"pointDelta\",\"type\":\"int24\"},{\"internalType\":\"uint24\",\"name\":\"feeChargePercent\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"pointDelta\",\"type\":\"uint24\"}],\"name\":\"enableFeeAmount\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"name\":\"fee2pointDelta\",\"outputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"flashModule\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"limitOrderModule\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"liquidityModule\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_chargeReceiver\",\"type\":\"address\"}],\"name\":\"modifyChargeReceiver\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"_defaultFeeChargePercent\",\"type\":\"uint24\"}],\"name\":\"modifyDefaultFeeChargePercent\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenX\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenY\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"currentPoint\",\"type\":\"int24\"}],\"name\":\"newPool\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"only_addr_\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"name\":\"pool\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"swapX2YModule\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"swapY2XModule\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IzumiFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use IzumiFactoryMetaData.ABI instead.
var IzumiFactoryABI = IzumiFactoryMetaData.ABI

// IzumiFactory is an auto generated Go binding around an Ethereum contract.
type IzumiFactory struct {
	IzumiFactoryCaller     // Read-only binding to the contract
	IzumiFactoryTransactor // Write-only binding to the contract
	IzumiFactoryFilterer   // Log filterer for contract events
}

// IzumiFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type IzumiFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IzumiFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IzumiFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IzumiFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IzumiFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IzumiFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IzumiFactorySession struct {
	Contract     *IzumiFactory     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IzumiFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IzumiFactoryCallerSession struct {
	Contract *IzumiFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// IzumiFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IzumiFactoryTransactorSession struct {
	Contract     *IzumiFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// IzumiFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type IzumiFactoryRaw struct {
	Contract *IzumiFactory // Generic contract binding to access the raw methods on
}

// IzumiFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IzumiFactoryCallerRaw struct {
	Contract *IzumiFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// IzumiFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IzumiFactoryTransactorRaw struct {
	Contract *IzumiFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIzumiFactory creates a new instance of IzumiFactory, bound to a specific deployed contract.
func NewIzumiFactory(address common.Address, backend bind.ContractBackend) (*IzumiFactory, error) {
	contract, err := bindIzumiFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IzumiFactory{IzumiFactoryCaller: IzumiFactoryCaller{contract: contract}, IzumiFactoryTransactor: IzumiFactoryTransactor{contract: contract}, IzumiFactoryFilterer: IzumiFactoryFilterer{contract: contract}}, nil
}

// NewIzumiFactoryCaller creates a new read-only instance of IzumiFactory, bound to a specific deployed contract.
func NewIzumiFactoryCaller(address common.Address, caller bind.ContractCaller) (*IzumiFactoryCaller, error) {
	contract, err := bindIzumiFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IzumiFactoryCaller{contract: contract}, nil
}

// NewIzumiFactoryTransactor creates a new write-only instance of IzumiFactory, bound to a specific deployed contract.
func NewIzumiFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*IzumiFactoryTransactor, error) {
	contract, err := bindIzumiFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IzumiFactoryTransactor{contract: contract}, nil
}

// NewIzumiFactoryFilterer creates a new log filterer instance of IzumiFactory, bound to a specific deployed contract.
func NewIzumiFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*IzumiFactoryFilterer, error) {
	contract, err := bindIzumiFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IzumiFactoryFilterer{contract: contract}, nil
}

// bindIzumiFactory binds a generic wrapper to an already deployed contract.
func bindIzumiFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IzumiFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IzumiFactory *IzumiFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IzumiFactory.Contract.IzumiFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IzumiFactory *IzumiFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IzumiFactory.Contract.IzumiFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IzumiFactory *IzumiFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IzumiFactory.Contract.IzumiFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IzumiFactory *IzumiFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IzumiFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IzumiFactory *IzumiFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IzumiFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IzumiFactory *IzumiFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IzumiFactory.Contract.contract.Transact(opts, method, params...)
}

// ChargeReceiver is a free data retrieval call binding the contract method 0xd8cd50e2.
//
// Solidity: function chargeReceiver() view returns(address)
func (_IzumiFactory *IzumiFactoryCaller) ChargeReceiver(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IzumiFactory.contract.Call(opts, &out, "chargeReceiver")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ChargeReceiver is a free data retrieval call binding the contract method 0xd8cd50e2.
//
// Solidity: function chargeReceiver() view returns(address)
func (_IzumiFactory *IzumiFactorySession) ChargeReceiver() (common.Address, error) {
	return _IzumiFactory.Contract.ChargeReceiver(&_IzumiFactory.CallOpts)
}

// ChargeReceiver is a free data retrieval call binding the contract method 0xd8cd50e2.
//
// Solidity: function chargeReceiver() view returns(address)
func (_IzumiFactory *IzumiFactoryCallerSession) ChargeReceiver() (common.Address, error) {
	return _IzumiFactory.Contract.ChargeReceiver(&_IzumiFactory.CallOpts)
}

// DefaultFeeChargePercent is a free data retrieval call binding the contract method 0x59950c86.
//
// Solidity: function defaultFeeChargePercent() view returns(uint24)
func (_IzumiFactory *IzumiFactoryCaller) DefaultFeeChargePercent(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiFactory.contract.Call(opts, &out, "defaultFeeChargePercent")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DefaultFeeChargePercent is a free data retrieval call binding the contract method 0x59950c86.
//
// Solidity: function defaultFeeChargePercent() view returns(uint24)
func (_IzumiFactory *IzumiFactorySession) DefaultFeeChargePercent() (*big.Int, error) {
	return _IzumiFactory.Contract.DefaultFeeChargePercent(&_IzumiFactory.CallOpts)
}

// DefaultFeeChargePercent is a free data retrieval call binding the contract method 0x59950c86.
//
// Solidity: function defaultFeeChargePercent() view returns(uint24)
func (_IzumiFactory *IzumiFactoryCallerSession) DefaultFeeChargePercent() (*big.Int, error) {
	return _IzumiFactory.Contract.DefaultFeeChargePercent(&_IzumiFactory.CallOpts)
}

// DeployPoolParams is a free data retrieval call binding the contract method 0xcece24fe.
//
// Solidity: function deployPoolParams() view returns(address tokenX, address tokenY, uint24 fee, int24 currentPoint, int24 pointDelta, uint24 feeChargePercent)
func (_IzumiFactory *IzumiFactoryCaller) DeployPoolParams(opts *bind.CallOpts) (struct {
	TokenX           common.Address
	TokenY           common.Address
	Fee              *big.Int
	CurrentPoint     *big.Int
	PointDelta       *big.Int
	FeeChargePercent *big.Int
}, error) {
	var out []interface{}
	err := _IzumiFactory.contract.Call(opts, &out, "deployPoolParams")

	outstruct := new(struct {
		TokenX           common.Address
		TokenY           common.Address
		Fee              *big.Int
		CurrentPoint     *big.Int
		PointDelta       *big.Int
		FeeChargePercent *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.TokenX = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.TokenY = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	outstruct.Fee = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.CurrentPoint = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.PointDelta = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.FeeChargePercent = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// DeployPoolParams is a free data retrieval call binding the contract method 0xcece24fe.
//
// Solidity: function deployPoolParams() view returns(address tokenX, address tokenY, uint24 fee, int24 currentPoint, int24 pointDelta, uint24 feeChargePercent)
func (_IzumiFactory *IzumiFactorySession) DeployPoolParams() (struct {
	TokenX           common.Address
	TokenY           common.Address
	Fee              *big.Int
	CurrentPoint     *big.Int
	PointDelta       *big.Int
	FeeChargePercent *big.Int
}, error) {
	return _IzumiFactory.Contract.DeployPoolParams(&_IzumiFactory.CallOpts)
}

// DeployPoolParams is a free data retrieval call binding the contract method 0xcece24fe.
//
// Solidity: function deployPoolParams() view returns(address tokenX, address tokenY, uint24 fee, int24 currentPoint, int24 pointDelta, uint24 feeChargePercent)
func (_IzumiFactory *IzumiFactoryCallerSession) DeployPoolParams() (struct {
	TokenX           common.Address
	TokenY           common.Address
	Fee              *big.Int
	CurrentPoint     *big.Int
	PointDelta       *big.Int
	FeeChargePercent *big.Int
}, error) {
	return _IzumiFactory.Contract.DeployPoolParams(&_IzumiFactory.CallOpts)
}

// Fee2pointDelta is a free data retrieval call binding the contract method 0x3ce8e8db.
//
// Solidity: function fee2pointDelta(uint24 ) view returns(int24)
func (_IzumiFactory *IzumiFactoryCaller) Fee2pointDelta(opts *bind.CallOpts, arg0 *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _IzumiFactory.contract.Call(opts, &out, "fee2pointDelta", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Fee2pointDelta is a free data retrieval call binding the contract method 0x3ce8e8db.
//
// Solidity: function fee2pointDelta(uint24 ) view returns(int24)
func (_IzumiFactory *IzumiFactorySession) Fee2pointDelta(arg0 *big.Int) (*big.Int, error) {
	return _IzumiFactory.Contract.Fee2pointDelta(&_IzumiFactory.CallOpts, arg0)
}

// Fee2pointDelta is a free data retrieval call binding the contract method 0x3ce8e8db.
//
// Solidity: function fee2pointDelta(uint24 ) view returns(int24)
func (_IzumiFactory *IzumiFactoryCallerSession) Fee2pointDelta(arg0 *big.Int) (*big.Int, error) {
	return _IzumiFactory.Contract.Fee2pointDelta(&_IzumiFactory.CallOpts, arg0)
}

// FlashModule is a free data retrieval call binding the contract method 0x5deef20a.
//
// Solidity: function flashModule() view returns(address)
func (_IzumiFactory *IzumiFactoryCaller) FlashModule(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IzumiFactory.contract.Call(opts, &out, "flashModule")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FlashModule is a free data retrieval call binding the contract method 0x5deef20a.
//
// Solidity: function flashModule() view returns(address)
func (_IzumiFactory *IzumiFactorySession) FlashModule() (common.Address, error) {
	return _IzumiFactory.Contract.FlashModule(&_IzumiFactory.CallOpts)
}

// FlashModule is a free data retrieval call binding the contract method 0x5deef20a.
//
// Solidity: function flashModule() view returns(address)
func (_IzumiFactory *IzumiFactoryCallerSession) FlashModule() (common.Address, error) {
	return _IzumiFactory.Contract.FlashModule(&_IzumiFactory.CallOpts)
}

// LimitOrderModule is a free data retrieval call binding the contract method 0x476476e0.
//
// Solidity: function limitOrderModule() view returns(address)
func (_IzumiFactory *IzumiFactoryCaller) LimitOrderModule(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IzumiFactory.contract.Call(opts, &out, "limitOrderModule")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// LimitOrderModule is a free data retrieval call binding the contract method 0x476476e0.
//
// Solidity: function limitOrderModule() view returns(address)
func (_IzumiFactory *IzumiFactorySession) LimitOrderModule() (common.Address, error) {
	return _IzumiFactory.Contract.LimitOrderModule(&_IzumiFactory.CallOpts)
}

// LimitOrderModule is a free data retrieval call binding the contract method 0x476476e0.
//
// Solidity: function limitOrderModule() view returns(address)
func (_IzumiFactory *IzumiFactoryCallerSession) LimitOrderModule() (common.Address, error) {
	return _IzumiFactory.Contract.LimitOrderModule(&_IzumiFactory.CallOpts)
}

// LiquidityModule is a free data retrieval call binding the contract method 0x400b6cdc.
//
// Solidity: function liquidityModule() view returns(address)
func (_IzumiFactory *IzumiFactoryCaller) LiquidityModule(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IzumiFactory.contract.Call(opts, &out, "liquidityModule")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// LiquidityModule is a free data retrieval call binding the contract method 0x400b6cdc.
//
// Solidity: function liquidityModule() view returns(address)
func (_IzumiFactory *IzumiFactorySession) LiquidityModule() (common.Address, error) {
	return _IzumiFactory.Contract.LiquidityModule(&_IzumiFactory.CallOpts)
}

// LiquidityModule is a free data retrieval call binding the contract method 0x400b6cdc.
//
// Solidity: function liquidityModule() view returns(address)
func (_IzumiFactory *IzumiFactoryCallerSession) LiquidityModule() (common.Address, error) {
	return _IzumiFactory.Contract.LiquidityModule(&_IzumiFactory.CallOpts)
}

// OnlyAddr is a free data retrieval call binding the contract method 0x3c081898.
//
// Solidity: function only_addr_() view returns(address)
func (_IzumiFactory *IzumiFactoryCaller) OnlyAddr(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IzumiFactory.contract.Call(opts, &out, "only_addr_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// OnlyAddr is a free data retrieval call binding the contract method 0x3c081898.
//
// Solidity: function only_addr_() view returns(address)
func (_IzumiFactory *IzumiFactorySession) OnlyAddr() (common.Address, error) {
	return _IzumiFactory.Contract.OnlyAddr(&_IzumiFactory.CallOpts)
}

// OnlyAddr is a free data retrieval call binding the contract method 0x3c081898.
//
// Solidity: function only_addr_() view returns(address)
func (_IzumiFactory *IzumiFactoryCallerSession) OnlyAddr() (common.Address, error) {
	return _IzumiFactory.Contract.OnlyAddr(&_IzumiFactory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_IzumiFactory *IzumiFactoryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IzumiFactory.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_IzumiFactory *IzumiFactorySession) Owner() (common.Address, error) {
	return _IzumiFactory.Contract.Owner(&_IzumiFactory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_IzumiFactory *IzumiFactoryCallerSession) Owner() (common.Address, error) {
	return _IzumiFactory.Contract.Owner(&_IzumiFactory.CallOpts)
}

// Pool is a free data retrieval call binding the contract method 0xbecbcc6a.
//
// Solidity: function pool(address , address , uint24 ) view returns(address)
func (_IzumiFactory *IzumiFactoryCaller) Pool(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address, arg2 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _IzumiFactory.contract.Call(opts, &out, "pool", arg0, arg1, arg2)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Pool is a free data retrieval call binding the contract method 0xbecbcc6a.
//
// Solidity: function pool(address , address , uint24 ) view returns(address)
func (_IzumiFactory *IzumiFactorySession) Pool(arg0 common.Address, arg1 common.Address, arg2 *big.Int) (common.Address, error) {
	return _IzumiFactory.Contract.Pool(&_IzumiFactory.CallOpts, arg0, arg1, arg2)
}

// Pool is a free data retrieval call binding the contract method 0xbecbcc6a.
//
// Solidity: function pool(address , address , uint24 ) view returns(address)
func (_IzumiFactory *IzumiFactoryCallerSession) Pool(arg0 common.Address, arg1 common.Address, arg2 *big.Int) (common.Address, error) {
	return _IzumiFactory.Contract.Pool(&_IzumiFactory.CallOpts, arg0, arg1, arg2)
}

// SwapX2YModule is a free data retrieval call binding the contract method 0x254ace8f.
//
// Solidity: function swapX2YModule() view returns(address)
func (_IzumiFactory *IzumiFactoryCaller) SwapX2YModule(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IzumiFactory.contract.Call(opts, &out, "swapX2YModule")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SwapX2YModule is a free data retrieval call binding the contract method 0x254ace8f.
//
// Solidity: function swapX2YModule() view returns(address)
func (_IzumiFactory *IzumiFactorySession) SwapX2YModule() (common.Address, error) {
	return _IzumiFactory.Contract.SwapX2YModule(&_IzumiFactory.CallOpts)
}

// SwapX2YModule is a free data retrieval call binding the contract method 0x254ace8f.
//
// Solidity: function swapX2YModule() view returns(address)
func (_IzumiFactory *IzumiFactoryCallerSession) SwapX2YModule() (common.Address, error) {
	return _IzumiFactory.Contract.SwapX2YModule(&_IzumiFactory.CallOpts)
}

// SwapY2XModule is a free data retrieval call binding the contract method 0x86df77de.
//
// Solidity: function swapY2XModule() view returns(address)
func (_IzumiFactory *IzumiFactoryCaller) SwapY2XModule(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IzumiFactory.contract.Call(opts, &out, "swapY2XModule")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SwapY2XModule is a free data retrieval call binding the contract method 0x86df77de.
//
// Solidity: function swapY2XModule() view returns(address)
func (_IzumiFactory *IzumiFactorySession) SwapY2XModule() (common.Address, error) {
	return _IzumiFactory.Contract.SwapY2XModule(&_IzumiFactory.CallOpts)
}

// SwapY2XModule is a free data retrieval call binding the contract method 0x86df77de.
//
// Solidity: function swapY2XModule() view returns(address)
func (_IzumiFactory *IzumiFactoryCallerSession) SwapY2XModule() (common.Address, error) {
	return _IzumiFactory.Contract.SwapY2XModule(&_IzumiFactory.CallOpts)
}

// EnableFeeAmount is a paid mutator transaction binding the contract method 0x10a17ee8.
//
// Solidity: function enableFeeAmount(uint24 fee, uint24 pointDelta) returns()
func (_IzumiFactory *IzumiFactoryTransactor) EnableFeeAmount(opts *bind.TransactOpts, fee *big.Int, pointDelta *big.Int) (*types.Transaction, error) {
	return _IzumiFactory.contract.Transact(opts, "enableFeeAmount", fee, pointDelta)
}

// EnableFeeAmount is a paid mutator transaction binding the contract method 0x10a17ee8.
//
// Solidity: function enableFeeAmount(uint24 fee, uint24 pointDelta) returns()
func (_IzumiFactory *IzumiFactorySession) EnableFeeAmount(fee *big.Int, pointDelta *big.Int) (*types.Transaction, error) {
	return _IzumiFactory.Contract.EnableFeeAmount(&_IzumiFactory.TransactOpts, fee, pointDelta)
}

// EnableFeeAmount is a paid mutator transaction binding the contract method 0x10a17ee8.
//
// Solidity: function enableFeeAmount(uint24 fee, uint24 pointDelta) returns()
func (_IzumiFactory *IzumiFactoryTransactorSession) EnableFeeAmount(fee *big.Int, pointDelta *big.Int) (*types.Transaction, error) {
	return _IzumiFactory.Contract.EnableFeeAmount(&_IzumiFactory.TransactOpts, fee, pointDelta)
}

// ModifyChargeReceiver is a paid mutator transaction binding the contract method 0x3a6edcce.
//
// Solidity: function modifyChargeReceiver(address _chargeReceiver) returns()
func (_IzumiFactory *IzumiFactoryTransactor) ModifyChargeReceiver(opts *bind.TransactOpts, _chargeReceiver common.Address) (*types.Transaction, error) {
	return _IzumiFactory.contract.Transact(opts, "modifyChargeReceiver", _chargeReceiver)
}

// ModifyChargeReceiver is a paid mutator transaction binding the contract method 0x3a6edcce.
//
// Solidity: function modifyChargeReceiver(address _chargeReceiver) returns()
func (_IzumiFactory *IzumiFactorySession) ModifyChargeReceiver(_chargeReceiver common.Address) (*types.Transaction, error) {
	return _IzumiFactory.Contract.ModifyChargeReceiver(&_IzumiFactory.TransactOpts, _chargeReceiver)
}

// ModifyChargeReceiver is a paid mutator transaction binding the contract method 0x3a6edcce.
//
// Solidity: function modifyChargeReceiver(address _chargeReceiver) returns()
func (_IzumiFactory *IzumiFactoryTransactorSession) ModifyChargeReceiver(_chargeReceiver common.Address) (*types.Transaction, error) {
	return _IzumiFactory.Contract.ModifyChargeReceiver(&_IzumiFactory.TransactOpts, _chargeReceiver)
}

// ModifyDefaultFeeChargePercent is a paid mutator transaction binding the contract method 0x66f629f0.
//
// Solidity: function modifyDefaultFeeChargePercent(uint24 _defaultFeeChargePercent) returns()
func (_IzumiFactory *IzumiFactoryTransactor) ModifyDefaultFeeChargePercent(opts *bind.TransactOpts, _defaultFeeChargePercent *big.Int) (*types.Transaction, error) {
	return _IzumiFactory.contract.Transact(opts, "modifyDefaultFeeChargePercent", _defaultFeeChargePercent)
}

// ModifyDefaultFeeChargePercent is a paid mutator transaction binding the contract method 0x66f629f0.
//
// Solidity: function modifyDefaultFeeChargePercent(uint24 _defaultFeeChargePercent) returns()
func (_IzumiFactory *IzumiFactorySession) ModifyDefaultFeeChargePercent(_defaultFeeChargePercent *big.Int) (*types.Transaction, error) {
	return _IzumiFactory.Contract.ModifyDefaultFeeChargePercent(&_IzumiFactory.TransactOpts, _defaultFeeChargePercent)
}

// ModifyDefaultFeeChargePercent is a paid mutator transaction binding the contract method 0x66f629f0.
//
// Solidity: function modifyDefaultFeeChargePercent(uint24 _defaultFeeChargePercent) returns()
func (_IzumiFactory *IzumiFactoryTransactorSession) ModifyDefaultFeeChargePercent(_defaultFeeChargePercent *big.Int) (*types.Transaction, error) {
	return _IzumiFactory.Contract.ModifyDefaultFeeChargePercent(&_IzumiFactory.TransactOpts, _defaultFeeChargePercent)
}

// NewPool is a paid mutator transaction binding the contract method 0x78eda67b.
//
// Solidity: function newPool(address tokenX, address tokenY, uint24 fee, int24 currentPoint) returns(address addr)
func (_IzumiFactory *IzumiFactoryTransactor) NewPool(opts *bind.TransactOpts, tokenX common.Address, tokenY common.Address, fee *big.Int, currentPoint *big.Int) (*types.Transaction, error) {
	return _IzumiFactory.contract.Transact(opts, "newPool", tokenX, tokenY, fee, currentPoint)
}

// NewPool is a paid mutator transaction binding the contract method 0x78eda67b.
//
// Solidity: function newPool(address tokenX, address tokenY, uint24 fee, int24 currentPoint) returns(address addr)
func (_IzumiFactory *IzumiFactorySession) NewPool(tokenX common.Address, tokenY common.Address, fee *big.Int, currentPoint *big.Int) (*types.Transaction, error) {
	return _IzumiFactory.Contract.NewPool(&_IzumiFactory.TransactOpts, tokenX, tokenY, fee, currentPoint)
}

// NewPool is a paid mutator transaction binding the contract method 0x78eda67b.
//
// Solidity: function newPool(address tokenX, address tokenY, uint24 fee, int24 currentPoint) returns(address addr)
func (_IzumiFactory *IzumiFactoryTransactorSession) NewPool(tokenX common.Address, tokenY common.Address, fee *big.Int, currentPoint *big.Int) (*types.Transaction, error) {
	return _IzumiFactory.Contract.NewPool(&_IzumiFactory.TransactOpts, tokenX, tokenY, fee, currentPoint)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_IzumiFactory *IzumiFactoryTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IzumiFactory.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_IzumiFactory *IzumiFactorySession) RenounceOwnership() (*types.Transaction, error) {
	return _IzumiFactory.Contract.RenounceOwnership(&_IzumiFactory.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_IzumiFactory *IzumiFactoryTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _IzumiFactory.Contract.RenounceOwnership(&_IzumiFactory.TransactOpts)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_IzumiFactory *IzumiFactoryTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _IzumiFactory.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_IzumiFactory *IzumiFactorySession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _IzumiFactory.Contract.TransferOwnership(&_IzumiFactory.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_IzumiFactory *IzumiFactoryTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _IzumiFactory.Contract.TransferOwnership(&_IzumiFactory.TransactOpts, newOwner)
}

// IzumiFactoryNewPoolIterator is returned from FilterNewPool and is used to iterate over the raw logs and unpacked data for NewPool events raised by the IzumiFactory contract.
type IzumiFactoryNewPoolIterator struct {
	Event *IzumiFactoryNewPool // Event containing the contract specifics and raw log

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
func (it *IzumiFactoryNewPoolIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IzumiFactoryNewPool)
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
		it.Event = new(IzumiFactoryNewPool)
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
func (it *IzumiFactoryNewPoolIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IzumiFactoryNewPoolIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IzumiFactoryNewPool represents a NewPool event raised by the IzumiFactory contract.
type IzumiFactoryNewPool struct {
	TokenX     common.Address
	TokenY     common.Address
	Fee        *big.Int
	PointDelta *big.Int
	Pool       common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterNewPool is a free log retrieval operation binding the contract event 0xf04da67755adf58739649e2fb9949a6328518141b7ac9e44aa10320688b04900.
//
// Solidity: event NewPool(address indexed tokenX, address indexed tokenY, uint24 indexed fee, uint24 pointDelta, address pool)
func (_IzumiFactory *IzumiFactoryFilterer) FilterNewPool(opts *bind.FilterOpts, tokenX []common.Address, tokenY []common.Address, fee []*big.Int) (*IzumiFactoryNewPoolIterator, error) {

	var tokenXRule []interface{}
	for _, tokenXItem := range tokenX {
		tokenXRule = append(tokenXRule, tokenXItem)
	}
	var tokenYRule []interface{}
	for _, tokenYItem := range tokenY {
		tokenYRule = append(tokenYRule, tokenYItem)
	}
	var feeRule []interface{}
	for _, feeItem := range fee {
		feeRule = append(feeRule, feeItem)
	}

	logs, sub, err := _IzumiFactory.contract.FilterLogs(opts, "NewPool", tokenXRule, tokenYRule, feeRule)
	if err != nil {
		return nil, err
	}
	return &IzumiFactoryNewPoolIterator{contract: _IzumiFactory.contract, event: "NewPool", logs: logs, sub: sub}, nil
}

// WatchNewPool is a free log subscription operation binding the contract event 0xf04da67755adf58739649e2fb9949a6328518141b7ac9e44aa10320688b04900.
//
// Solidity: event NewPool(address indexed tokenX, address indexed tokenY, uint24 indexed fee, uint24 pointDelta, address pool)
func (_IzumiFactory *IzumiFactoryFilterer) WatchNewPool(opts *bind.WatchOpts, sink chan<- *IzumiFactoryNewPool, tokenX []common.Address, tokenY []common.Address, fee []*big.Int) (event.Subscription, error) {

	var tokenXRule []interface{}
	for _, tokenXItem := range tokenX {
		tokenXRule = append(tokenXRule, tokenXItem)
	}
	var tokenYRule []interface{}
	for _, tokenYItem := range tokenY {
		tokenYRule = append(tokenYRule, tokenYItem)
	}
	var feeRule []interface{}
	for _, feeItem := range fee {
		feeRule = append(feeRule, feeItem)
	}

	logs, sub, err := _IzumiFactory.contract.WatchLogs(opts, "NewPool", tokenXRule, tokenYRule, feeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IzumiFactoryNewPool)
				if err := _IzumiFactory.contract.UnpackLog(event, "NewPool", log); err != nil {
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

// ParseNewPool is a log parse operation binding the contract event 0xf04da67755adf58739649e2fb9949a6328518141b7ac9e44aa10320688b04900.
//
// Solidity: event NewPool(address indexed tokenX, address indexed tokenY, uint24 indexed fee, uint24 pointDelta, address pool)
func (_IzumiFactory *IzumiFactoryFilterer) ParseNewPool(log types.Log) (*IzumiFactoryNewPool, error) {
	event := new(IzumiFactoryNewPool)
	if err := _IzumiFactory.contract.UnpackLog(event, "NewPool", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IzumiFactoryOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the IzumiFactory contract.
type IzumiFactoryOwnershipTransferredIterator struct {
	Event *IzumiFactoryOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *IzumiFactoryOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IzumiFactoryOwnershipTransferred)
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
		it.Event = new(IzumiFactoryOwnershipTransferred)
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
func (it *IzumiFactoryOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IzumiFactoryOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IzumiFactoryOwnershipTransferred represents a OwnershipTransferred event raised by the IzumiFactory contract.
type IzumiFactoryOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_IzumiFactory *IzumiFactoryFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*IzumiFactoryOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _IzumiFactory.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &IzumiFactoryOwnershipTransferredIterator{contract: _IzumiFactory.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_IzumiFactory *IzumiFactoryFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *IzumiFactoryOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _IzumiFactory.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IzumiFactoryOwnershipTransferred)
				if err := _IzumiFactory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_IzumiFactory *IzumiFactoryFilterer) ParseOwnershipTransferred(log types.Log) (*IzumiFactoryOwnershipTransferred, error) {
	event := new(IzumiFactoryOwnershipTransferred)
	if err := _IzumiFactory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
