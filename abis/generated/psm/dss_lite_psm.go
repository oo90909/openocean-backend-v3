// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package psm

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

// DssLitePsmMetaData contains all meta data concerning the DssLitePsm contract.
var DssLitePsmMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"ilk_\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"gem_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"daiJoin_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"pocket_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"name\":\"BuyGem\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"name\":\"Chug\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"}],\"name\":\"Deny\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"}],\"name\":\"Diss\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"what\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"data\",\"type\":\"address\"}],\"name\":\"File\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"what\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"data\",\"type\":\"uint256\"}],\"name\":\"File\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"name\":\"Fill\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"}],\"name\":\"Kiss\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"}],\"name\":\"Rely\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"name\":\"SellGem\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"name\":\"Trim\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"HALTED\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"bud\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"buf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"gemAmt\",\"type\":\"uint256\"}],\"name\":\"buyGem\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"daiInWad\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"gemAmt\",\"type\":\"uint256\"}],\"name\":\"buyGemNoFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"daiInWad\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"chug\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"cut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"dai\",\"outputs\":[{\"internalType\":\"contractGemLike\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"daiJoin\",\"outputs\":[{\"internalType\":\"contractDaiJoinLike\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"dec\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"}],\"name\":\"deny\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"}],\"name\":\"diss\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"what\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"data\",\"type\":\"uint256\"}],\"name\":\"file\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"what\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"data\",\"type\":\"address\"}],\"name\":\"file\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fill\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"gem\",\"outputs\":[{\"internalType\":\"contractGemLike\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"gemJoin\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"gush\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"ilk\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"}],\"name\":\"kiss\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"live\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pocket\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"}],\"name\":\"rely\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rush\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"gemAmt\",\"type\":\"uint256\"}],\"name\":\"sellGem\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"daiOutWad\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"gemAmt\",\"type\":\"uint256\"}],\"name\":\"sellGemNoFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"daiOutWad\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tin\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"to18ConversionFactor\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tout\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"trim\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vat\",\"outputs\":[{\"internalType\":\"contractVatLike\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vow\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"wards\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// DssLitePsmABI is the input ABI used to generate the binding from.
// Deprecated: Use DssLitePsmMetaData.ABI instead.
var DssLitePsmABI = DssLitePsmMetaData.ABI

// DssLitePsm is an auto generated Go binding around an Ethereum contract.
type DssLitePsm struct {
	DssLitePsmCaller     // Read-only binding to the contract
	DssLitePsmTransactor // Write-only binding to the contract
	DssLitePsmFilterer   // Log filterer for contract events
}

// DssLitePsmCaller is an auto generated read-only Go binding around an Ethereum contract.
type DssLitePsmCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DssLitePsmTransactor is an auto generated write-only Go binding around an Ethereum contract.
type DssLitePsmTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DssLitePsmFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type DssLitePsmFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DssLitePsmSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type DssLitePsmSession struct {
	Contract     *DssLitePsm              // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// DssLitePsmCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type DssLitePsmCallerSession struct {
	Contract *DssLitePsmCaller    // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// DssLitePsmTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type DssLitePsmTransactorSession struct {
	Contract     *DssLitePsmTransactor    // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// DssLitePsmRaw is an auto generated low-level Go binding around an Ethereum contract.
type DssLitePsmRaw struct {
	Contract *DssLitePsm // Generic contract binding to access the raw methods on
}

// DssLitePsmCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type DssLitePsmCallerRaw struct {
	Contract *DssLitePsmCaller // Generic read-only contract binding to access the raw methods on
}

// DssLitePsmTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type DssLitePsmTransactorRaw struct {
	Contract *DssLitePsmTransactor // Generic write-only contract binding to access the raw methods on
}

// NewDssLitePsm creates a new instance of DssLitePsm, bound to a specific deployed contract.
func NewDssLitePsm(address common.Address, backend bind.ContractBackend) (*DssLitePsm, error) {
	contract, err := bindDssLitePsm(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &DssLitePsm{DssLitePsmCaller: DssLitePsmCaller{contract: contract}, DssLitePsmTransactor: DssLitePsmTransactor{contract: contract}, DssLitePsmFilterer: DssLitePsmFilterer{contract: contract}}, nil
}

// NewDssLitePsmCaller creates a new read-only instance of DssLitePsm, bound to a specific deployed contract.
func NewDssLitePsmCaller(address common.Address, caller bind.ContractCaller) (*DssLitePsmCaller, error) {
	contract, err := bindDssLitePsm(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &DssLitePsmCaller{contract: contract}, nil
}

// NewDssLitePsmTransactor creates a new write-only instance of DssLitePsm, bound to a specific deployed contract.
func NewDssLitePsmTransactor(address common.Address, transactor bind.ContractTransactor) (*DssLitePsmTransactor, error) {
	contract, err := bindDssLitePsm(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &DssLitePsmTransactor{contract: contract}, nil
}

// NewDssLitePsmFilterer creates a new log filterer instance of DssLitePsm, bound to a specific deployed contract.
func NewDssLitePsmFilterer(address common.Address, filterer bind.ContractFilterer) (*DssLitePsmFilterer, error) {
	contract, err := bindDssLitePsm(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &DssLitePsmFilterer{contract: contract}, nil
}

// bindDssLitePsm binds a generic wrapper to an already deployed contract.
func bindDssLitePsm(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := DssLitePsmMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DssLitePsm *DssLitePsmRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DssLitePsm.Contract.DssLitePsmCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DssLitePsm *DssLitePsmRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DssLitePsm.Contract.DssLitePsmTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DssLitePsm *DssLitePsmRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DssLitePsm.Contract.DssLitePsmTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DssLitePsm *DssLitePsmCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DssLitePsm.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DssLitePsm *DssLitePsmTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DssLitePsm.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DssLitePsm *DssLitePsmTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DssLitePsm.Contract.contract.Transact(opts, method, params...)
}

// HALTED is a free data retrieval call binding the contract method 0x678d7732.
//
// Solidity: function HALTED() view returns(uint256)
func (_DssLitePsm *DssLitePsmCaller) HALTED(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DssLitePsm.contract.Call(opts, &out, "HALTED")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// HALTED is a free data retrieval call binding the contract method 0x678d7732.
//
// Solidity: function HALTED() view returns(uint256)
func (_DssLitePsm *DssLitePsmSession) HALTED() (*big.Int, error) {
	return _DssLitePsm.Contract.HALTED(&_DssLitePsm.CallOpts)
}

// HALTED is a free data retrieval call binding the contract method 0x678d7732.
//
// Solidity: function HALTED() view returns(uint256)
func (_DssLitePsm *DssLitePsmCallerSession) HALTED() (*big.Int, error) {
	return _DssLitePsm.Contract.HALTED(&_DssLitePsm.CallOpts)
}

// Bud is a free data retrieval call binding the contract method 0x4fce7a2a.
//
// Solidity: function bud(address ) view returns(uint256)
func (_DssLitePsm *DssLitePsmCaller) Bud(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _DssLitePsm.contract.Call(opts, &out, "bud", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Bud is a free data retrieval call binding the contract method 0x4fce7a2a.
//
// Solidity: function bud(address ) view returns(uint256)
func (_DssLitePsm *DssLitePsmSession) Bud(arg0 common.Address) (*big.Int, error) {
	return _DssLitePsm.Contract.Bud(&_DssLitePsm.CallOpts, arg0)
}

// Bud is a free data retrieval call binding the contract method 0x4fce7a2a.
//
// Solidity: function bud(address ) view returns(uint256)
func (_DssLitePsm *DssLitePsmCallerSession) Bud(arg0 common.Address) (*big.Int, error) {
	return _DssLitePsm.Contract.Bud(&_DssLitePsm.CallOpts, arg0)
}

// Buf is a free data retrieval call binding the contract method 0x15232515.
//
// Solidity: function buf() view returns(uint256)
func (_DssLitePsm *DssLitePsmCaller) Buf(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DssLitePsm.contract.Call(opts, &out, "buf")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Buf is a free data retrieval call binding the contract method 0x15232515.
//
// Solidity: function buf() view returns(uint256)
func (_DssLitePsm *DssLitePsmSession) Buf() (*big.Int, error) {
	return _DssLitePsm.Contract.Buf(&_DssLitePsm.CallOpts)
}

// Buf is a free data retrieval call binding the contract method 0x15232515.
//
// Solidity: function buf() view returns(uint256)
func (_DssLitePsm *DssLitePsmCallerSession) Buf() (*big.Int, error) {
	return _DssLitePsm.Contract.Buf(&_DssLitePsm.CallOpts)
}

// Cut is a free data retrieval call binding the contract method 0xe6fd604c.
//
// Solidity: function cut() view returns(uint256 wad)
func (_DssLitePsm *DssLitePsmCaller) Cut(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DssLitePsm.contract.Call(opts, &out, "cut")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Cut is a free data retrieval call binding the contract method 0xe6fd604c.
//
// Solidity: function cut() view returns(uint256 wad)
func (_DssLitePsm *DssLitePsmSession) Cut() (*big.Int, error) {
	return _DssLitePsm.Contract.Cut(&_DssLitePsm.CallOpts)
}

// Cut is a free data retrieval call binding the contract method 0xe6fd604c.
//
// Solidity: function cut() view returns(uint256 wad)
func (_DssLitePsm *DssLitePsmCallerSession) Cut() (*big.Int, error) {
	return _DssLitePsm.Contract.Cut(&_DssLitePsm.CallOpts)
}

// Dai is a free data retrieval call binding the contract method 0xf4b9fa75.
//
// Solidity: function dai() view returns(address)
func (_DssLitePsm *DssLitePsmCaller) Dai(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DssLitePsm.contract.Call(opts, &out, "dai")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Dai is a free data retrieval call binding the contract method 0xf4b9fa75.
//
// Solidity: function dai() view returns(address)
func (_DssLitePsm *DssLitePsmSession) Dai() (common.Address, error) {
	return _DssLitePsm.Contract.Dai(&_DssLitePsm.CallOpts)
}

// Dai is a free data retrieval call binding the contract method 0xf4b9fa75.
//
// Solidity: function dai() view returns(address)
func (_DssLitePsm *DssLitePsmCallerSession) Dai() (common.Address, error) {
	return _DssLitePsm.Contract.Dai(&_DssLitePsm.CallOpts)
}

// DaiJoin is a free data retrieval call binding the contract method 0xc11645bc.
//
// Solidity: function daiJoin() view returns(address)
func (_DssLitePsm *DssLitePsmCaller) DaiJoin(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DssLitePsm.contract.Call(opts, &out, "daiJoin")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DaiJoin is a free data retrieval call binding the contract method 0xc11645bc.
//
// Solidity: function daiJoin() view returns(address)
func (_DssLitePsm *DssLitePsmSession) DaiJoin() (common.Address, error) {
	return _DssLitePsm.Contract.DaiJoin(&_DssLitePsm.CallOpts)
}

// DaiJoin is a free data retrieval call binding the contract method 0xc11645bc.
//
// Solidity: function daiJoin() view returns(address)
func (_DssLitePsm *DssLitePsmCallerSession) DaiJoin() (common.Address, error) {
	return _DssLitePsm.Contract.DaiJoin(&_DssLitePsm.CallOpts)
}

// Dec is a free data retrieval call binding the contract method 0xb3bcfa82.
//
// Solidity: function dec() view returns(uint256)
func (_DssLitePsm *DssLitePsmCaller) Dec(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DssLitePsm.contract.Call(opts, &out, "dec")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Dec is a free data retrieval call binding the contract method 0xb3bcfa82.
//
// Solidity: function dec() view returns(uint256)
func (_DssLitePsm *DssLitePsmSession) Dec() (*big.Int, error) {
	return _DssLitePsm.Contract.Dec(&_DssLitePsm.CallOpts)
}

// Dec is a free data retrieval call binding the contract method 0xb3bcfa82.
//
// Solidity: function dec() view returns(uint256)
func (_DssLitePsm *DssLitePsmCallerSession) Dec() (*big.Int, error) {
	return _DssLitePsm.Contract.Dec(&_DssLitePsm.CallOpts)
}

// Gem is a free data retrieval call binding the contract method 0x7bd2bea7.
//
// Solidity: function gem() view returns(address)
func (_DssLitePsm *DssLitePsmCaller) Gem(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DssLitePsm.contract.Call(opts, &out, "gem")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Gem is a free data retrieval call binding the contract method 0x7bd2bea7.
//
// Solidity: function gem() view returns(address)
func (_DssLitePsm *DssLitePsmSession) Gem() (common.Address, error) {
	return _DssLitePsm.Contract.Gem(&_DssLitePsm.CallOpts)
}

// Gem is a free data retrieval call binding the contract method 0x7bd2bea7.
//
// Solidity: function gem() view returns(address)
func (_DssLitePsm *DssLitePsmCallerSession) Gem() (common.Address, error) {
	return _DssLitePsm.Contract.Gem(&_DssLitePsm.CallOpts)
}

// GemJoin is a free data retrieval call binding the contract method 0x01664f66.
//
// Solidity: function gemJoin() view returns(address)
func (_DssLitePsm *DssLitePsmCaller) GemJoin(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DssLitePsm.contract.Call(opts, &out, "gemJoin")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GemJoin is a free data retrieval call binding the contract method 0x01664f66.
//
// Solidity: function gemJoin() view returns(address)
func (_DssLitePsm *DssLitePsmSession) GemJoin() (common.Address, error) {
	return _DssLitePsm.Contract.GemJoin(&_DssLitePsm.CallOpts)
}

// GemJoin is a free data retrieval call binding the contract method 0x01664f66.
//
// Solidity: function gemJoin() view returns(address)
func (_DssLitePsm *DssLitePsmCallerSession) GemJoin() (common.Address, error) {
	return _DssLitePsm.Contract.GemJoin(&_DssLitePsm.CallOpts)
}

// Gush is a free data retrieval call binding the contract method 0x881eb14e.
//
// Solidity: function gush() view returns(uint256 wad)
func (_DssLitePsm *DssLitePsmCaller) Gush(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DssLitePsm.contract.Call(opts, &out, "gush")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Gush is a free data retrieval call binding the contract method 0x881eb14e.
//
// Solidity: function gush() view returns(uint256 wad)
func (_DssLitePsm *DssLitePsmSession) Gush() (*big.Int, error) {
	return _DssLitePsm.Contract.Gush(&_DssLitePsm.CallOpts)
}

// Gush is a free data retrieval call binding the contract method 0x881eb14e.
//
// Solidity: function gush() view returns(uint256 wad)
func (_DssLitePsm *DssLitePsmCallerSession) Gush() (*big.Int, error) {
	return _DssLitePsm.Contract.Gush(&_DssLitePsm.CallOpts)
}

// Ilk is a free data retrieval call binding the contract method 0xc5ce281e.
//
// Solidity: function ilk() view returns(bytes32)
func (_DssLitePsm *DssLitePsmCaller) Ilk(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _DssLitePsm.contract.Call(opts, &out, "ilk")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// Ilk is a free data retrieval call binding the contract method 0xc5ce281e.
//
// Solidity: function ilk() view returns(bytes32)
func (_DssLitePsm *DssLitePsmSession) Ilk() ([32]byte, error) {
	return _DssLitePsm.Contract.Ilk(&_DssLitePsm.CallOpts)
}

// Ilk is a free data retrieval call binding the contract method 0xc5ce281e.
//
// Solidity: function ilk() view returns(bytes32)
func (_DssLitePsm *DssLitePsmCallerSession) Ilk() ([32]byte, error) {
	return _DssLitePsm.Contract.Ilk(&_DssLitePsm.CallOpts)
}

// Live is a free data retrieval call binding the contract method 0x957aa58c.
//
// Solidity: function live() view returns(uint256)
func (_DssLitePsm *DssLitePsmCaller) Live(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DssLitePsm.contract.Call(opts, &out, "live")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Live is a free data retrieval call binding the contract method 0x957aa58c.
//
// Solidity: function live() view returns(uint256)
func (_DssLitePsm *DssLitePsmSession) Live() (*big.Int, error) {
	return _DssLitePsm.Contract.Live(&_DssLitePsm.CallOpts)
}

// Live is a free data retrieval call binding the contract method 0x957aa58c.
//
// Solidity: function live() view returns(uint256)
func (_DssLitePsm *DssLitePsmCallerSession) Live() (*big.Int, error) {
	return _DssLitePsm.Contract.Live(&_DssLitePsm.CallOpts)
}

// Pocket is a free data retrieval call binding the contract method 0xcccef9e2.
//
// Solidity: function pocket() view returns(address)
func (_DssLitePsm *DssLitePsmCaller) Pocket(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DssLitePsm.contract.Call(opts, &out, "pocket")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Pocket is a free data retrieval call binding the contract method 0xcccef9e2.
//
// Solidity: function pocket() view returns(address)
func (_DssLitePsm *DssLitePsmSession) Pocket() (common.Address, error) {
	return _DssLitePsm.Contract.Pocket(&_DssLitePsm.CallOpts)
}

// Pocket is a free data retrieval call binding the contract method 0xcccef9e2.
//
// Solidity: function pocket() view returns(address)
func (_DssLitePsm *DssLitePsmCallerSession) Pocket() (common.Address, error) {
	return _DssLitePsm.Contract.Pocket(&_DssLitePsm.CallOpts)
}

// Rush is a free data retrieval call binding the contract method 0xcbf0bfac.
//
// Solidity: function rush() view returns(uint256 wad)
func (_DssLitePsm *DssLitePsmCaller) Rush(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DssLitePsm.contract.Call(opts, &out, "rush")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Rush is a free data retrieval call binding the contract method 0xcbf0bfac.
//
// Solidity: function rush() view returns(uint256 wad)
func (_DssLitePsm *DssLitePsmSession) Rush() (*big.Int, error) {
	return _DssLitePsm.Contract.Rush(&_DssLitePsm.CallOpts)
}

// Rush is a free data retrieval call binding the contract method 0xcbf0bfac.
//
// Solidity: function rush() view returns(uint256 wad)
func (_DssLitePsm *DssLitePsmCallerSession) Rush() (*big.Int, error) {
	return _DssLitePsm.Contract.Rush(&_DssLitePsm.CallOpts)
}

// Tin is a free data retrieval call binding the contract method 0x568d4b6f.
//
// Solidity: function tin() view returns(uint256)
func (_DssLitePsm *DssLitePsmCaller) Tin(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DssLitePsm.contract.Call(opts, &out, "tin")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Tin is a free data retrieval call binding the contract method 0x568d4b6f.
//
// Solidity: function tin() view returns(uint256)
func (_DssLitePsm *DssLitePsmSession) Tin() (*big.Int, error) {
	return _DssLitePsm.Contract.Tin(&_DssLitePsm.CallOpts)
}

// Tin is a free data retrieval call binding the contract method 0x568d4b6f.
//
// Solidity: function tin() view returns(uint256)
func (_DssLitePsm *DssLitePsmCallerSession) Tin() (*big.Int, error) {
	return _DssLitePsm.Contract.Tin(&_DssLitePsm.CallOpts)
}

// To18ConversionFactor is a free data retrieval call binding the contract method 0x4010f777.
//
// Solidity: function to18ConversionFactor() view returns(uint256)
func (_DssLitePsm *DssLitePsmCaller) To18ConversionFactor(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DssLitePsm.contract.Call(opts, &out, "to18ConversionFactor")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// To18ConversionFactor is a free data retrieval call binding the contract method 0x4010f777.
//
// Solidity: function to18ConversionFactor() view returns(uint256)
func (_DssLitePsm *DssLitePsmSession) To18ConversionFactor() (*big.Int, error) {
	return _DssLitePsm.Contract.To18ConversionFactor(&_DssLitePsm.CallOpts)
}

// To18ConversionFactor is a free data retrieval call binding the contract method 0x4010f777.
//
// Solidity: function to18ConversionFactor() view returns(uint256)
func (_DssLitePsm *DssLitePsmCallerSession) To18ConversionFactor() (*big.Int, error) {
	return _DssLitePsm.Contract.To18ConversionFactor(&_DssLitePsm.CallOpts)
}

// Tout is a free data retrieval call binding the contract method 0xfae036d5.
//
// Solidity: function tout() view returns(uint256)
func (_DssLitePsm *DssLitePsmCaller) Tout(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DssLitePsm.contract.Call(opts, &out, "tout")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Tout is a free data retrieval call binding the contract method 0xfae036d5.
//
// Solidity: function tout() view returns(uint256)
func (_DssLitePsm *DssLitePsmSession) Tout() (*big.Int, error) {
	return _DssLitePsm.Contract.Tout(&_DssLitePsm.CallOpts)
}

// Tout is a free data retrieval call binding the contract method 0xfae036d5.
//
// Solidity: function tout() view returns(uint256)
func (_DssLitePsm *DssLitePsmCallerSession) Tout() (*big.Int, error) {
	return _DssLitePsm.Contract.Tout(&_DssLitePsm.CallOpts)
}

// Vat is a free data retrieval call binding the contract method 0x36569e77.
//
// Solidity: function vat() view returns(address)
func (_DssLitePsm *DssLitePsmCaller) Vat(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DssLitePsm.contract.Call(opts, &out, "vat")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Vat is a free data retrieval call binding the contract method 0x36569e77.
//
// Solidity: function vat() view returns(address)
func (_DssLitePsm *DssLitePsmSession) Vat() (common.Address, error) {
	return _DssLitePsm.Contract.Vat(&_DssLitePsm.CallOpts)
}

// Vat is a free data retrieval call binding the contract method 0x36569e77.
//
// Solidity: function vat() view returns(address)
func (_DssLitePsm *DssLitePsmCallerSession) Vat() (common.Address, error) {
	return _DssLitePsm.Contract.Vat(&_DssLitePsm.CallOpts)
}

// Vow is a free data retrieval call binding the contract method 0x626cb3c5.
//
// Solidity: function vow() view returns(address)
func (_DssLitePsm *DssLitePsmCaller) Vow(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DssLitePsm.contract.Call(opts, &out, "vow")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Vow is a free data retrieval call binding the contract method 0x626cb3c5.
//
// Solidity: function vow() view returns(address)
func (_DssLitePsm *DssLitePsmSession) Vow() (common.Address, error) {
	return _DssLitePsm.Contract.Vow(&_DssLitePsm.CallOpts)
}

// Vow is a free data retrieval call binding the contract method 0x626cb3c5.
//
// Solidity: function vow() view returns(address)
func (_DssLitePsm *DssLitePsmCallerSession) Vow() (common.Address, error) {
	return _DssLitePsm.Contract.Vow(&_DssLitePsm.CallOpts)
}

// Wards is a free data retrieval call binding the contract method 0xbf353dbb.
//
// Solidity: function wards(address ) view returns(uint256)
func (_DssLitePsm *DssLitePsmCaller) Wards(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _DssLitePsm.contract.Call(opts, &out, "wards", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Wards is a free data retrieval call binding the contract method 0xbf353dbb.
//
// Solidity: function wards(address ) view returns(uint256)
func (_DssLitePsm *DssLitePsmSession) Wards(arg0 common.Address) (*big.Int, error) {
	return _DssLitePsm.Contract.Wards(&_DssLitePsm.CallOpts, arg0)
}

// Wards is a free data retrieval call binding the contract method 0xbf353dbb.
//
// Solidity: function wards(address ) view returns(uint256)
func (_DssLitePsm *DssLitePsmCallerSession) Wards(arg0 common.Address) (*big.Int, error) {
	return _DssLitePsm.Contract.Wards(&_DssLitePsm.CallOpts, arg0)
}

// BuyGem is a paid mutator transaction binding the contract method 0x8d7ef9bb.
//
// Solidity: function buyGem(address usr, uint256 gemAmt) returns(uint256 daiInWad)
func (_DssLitePsm *DssLitePsmTransactor) BuyGem(opts *bind.TransactOpts, usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _DssLitePsm.contract.Transact(opts, "buyGem", usr, gemAmt)
}

// BuyGem is a paid mutator transaction binding the contract method 0x8d7ef9bb.
//
// Solidity: function buyGem(address usr, uint256 gemAmt) returns(uint256 daiInWad)
func (_DssLitePsm *DssLitePsmSession) BuyGem(usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _DssLitePsm.Contract.BuyGem(&_DssLitePsm.TransactOpts, usr, gemAmt)
}

// BuyGem is a paid mutator transaction binding the contract method 0x8d7ef9bb.
//
// Solidity: function buyGem(address usr, uint256 gemAmt) returns(uint256 daiInWad)
func (_DssLitePsm *DssLitePsmTransactorSession) BuyGem(usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _DssLitePsm.Contract.BuyGem(&_DssLitePsm.TransactOpts, usr, gemAmt)
}

// BuyGemNoFee is a paid mutator transaction binding the contract method 0x067d9274.
//
// Solidity: function buyGemNoFee(address usr, uint256 gemAmt) returns(uint256 daiInWad)
func (_DssLitePsm *DssLitePsmTransactor) BuyGemNoFee(opts *bind.TransactOpts, usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _DssLitePsm.contract.Transact(opts, "buyGemNoFee", usr, gemAmt)
}

// BuyGemNoFee is a paid mutator transaction binding the contract method 0x067d9274.
//
// Solidity: function buyGemNoFee(address usr, uint256 gemAmt) returns(uint256 daiInWad)
func (_DssLitePsm *DssLitePsmSession) BuyGemNoFee(usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _DssLitePsm.Contract.BuyGemNoFee(&_DssLitePsm.TransactOpts, usr, gemAmt)
}

// BuyGemNoFee is a paid mutator transaction binding the contract method 0x067d9274.
//
// Solidity: function buyGemNoFee(address usr, uint256 gemAmt) returns(uint256 daiInWad)
func (_DssLitePsm *DssLitePsmTransactorSession) BuyGemNoFee(usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _DssLitePsm.Contract.BuyGemNoFee(&_DssLitePsm.TransactOpts, usr, gemAmt)
}

// Chug is a paid mutator transaction binding the contract method 0x9b652df6.
//
// Solidity: function chug() returns(uint256 wad)
func (_DssLitePsm *DssLitePsmTransactor) Chug(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DssLitePsm.contract.Transact(opts, "chug")
}

// Chug is a paid mutator transaction binding the contract method 0x9b652df6.
//
// Solidity: function chug() returns(uint256 wad)
func (_DssLitePsm *DssLitePsmSession) Chug() (*types.Transaction, error) {
	return _DssLitePsm.Contract.Chug(&_DssLitePsm.TransactOpts)
}

// Chug is a paid mutator transaction binding the contract method 0x9b652df6.
//
// Solidity: function chug() returns(uint256 wad)
func (_DssLitePsm *DssLitePsmTransactorSession) Chug() (*types.Transaction, error) {
	return _DssLitePsm.Contract.Chug(&_DssLitePsm.TransactOpts)
}

// Deny is a paid mutator transaction binding the contract method 0x9c52a7f1.
//
// Solidity: function deny(address usr) returns()
func (_DssLitePsm *DssLitePsmTransactor) Deny(opts *bind.TransactOpts, usr common.Address) (*types.Transaction, error) {
	return _DssLitePsm.contract.Transact(opts, "deny", usr)
}

// Deny is a paid mutator transaction binding the contract method 0x9c52a7f1.
//
// Solidity: function deny(address usr) returns()
func (_DssLitePsm *DssLitePsmSession) Deny(usr common.Address) (*types.Transaction, error) {
	return _DssLitePsm.Contract.Deny(&_DssLitePsm.TransactOpts, usr)
}

// Deny is a paid mutator transaction binding the contract method 0x9c52a7f1.
//
// Solidity: function deny(address usr) returns()
func (_DssLitePsm *DssLitePsmTransactorSession) Deny(usr common.Address) (*types.Transaction, error) {
	return _DssLitePsm.Contract.Deny(&_DssLitePsm.TransactOpts, usr)
}

// Diss is a paid mutator transaction binding the contract method 0x65c4ce7a.
//
// Solidity: function diss(address usr) returns()
func (_DssLitePsm *DssLitePsmTransactor) Diss(opts *bind.TransactOpts, usr common.Address) (*types.Transaction, error) {
	return _DssLitePsm.contract.Transact(opts, "diss", usr)
}

// Diss is a paid mutator transaction binding the contract method 0x65c4ce7a.
//
// Solidity: function diss(address usr) returns()
func (_DssLitePsm *DssLitePsmSession) Diss(usr common.Address) (*types.Transaction, error) {
	return _DssLitePsm.Contract.Diss(&_DssLitePsm.TransactOpts, usr)
}

// Diss is a paid mutator transaction binding the contract method 0x65c4ce7a.
//
// Solidity: function diss(address usr) returns()
func (_DssLitePsm *DssLitePsmTransactorSession) Diss(usr common.Address) (*types.Transaction, error) {
	return _DssLitePsm.Contract.Diss(&_DssLitePsm.TransactOpts, usr)
}

// File is a paid mutator transaction binding the contract method 0x29ae8114.
//
// Solidity: function file(bytes32 what, uint256 data) returns()
func (_DssLitePsm *DssLitePsmTransactor) File(opts *bind.TransactOpts, what [32]byte, data *big.Int) (*types.Transaction, error) {
	return _DssLitePsm.contract.Transact(opts, "file", what, data)
}

// File is a paid mutator transaction binding the contract method 0x29ae8114.
//
// Solidity: function file(bytes32 what, uint256 data) returns()
func (_DssLitePsm *DssLitePsmSession) File(what [32]byte, data *big.Int) (*types.Transaction, error) {
	return _DssLitePsm.Contract.File(&_DssLitePsm.TransactOpts, what, data)
}

// File is a paid mutator transaction binding the contract method 0x29ae8114.
//
// Solidity: function file(bytes32 what, uint256 data) returns()
func (_DssLitePsm *DssLitePsmTransactorSession) File(what [32]byte, data *big.Int) (*types.Transaction, error) {
	return _DssLitePsm.Contract.File(&_DssLitePsm.TransactOpts, what, data)
}

// File0 is a paid mutator transaction binding the contract method 0xd4e8be83.
//
// Solidity: function file(bytes32 what, address data) returns()
func (_DssLitePsm *DssLitePsmTransactor) File0(opts *bind.TransactOpts, what [32]byte, data common.Address) (*types.Transaction, error) {
	return _DssLitePsm.contract.Transact(opts, "file0", what, data)
}

// File0 is a paid mutator transaction binding the contract method 0xd4e8be83.
//
// Solidity: function file(bytes32 what, address data) returns()
func (_DssLitePsm *DssLitePsmSession) File0(what [32]byte, data common.Address) (*types.Transaction, error) {
	return _DssLitePsm.Contract.File0(&_DssLitePsm.TransactOpts, what, data)
}

// File0 is a paid mutator transaction binding the contract method 0xd4e8be83.
//
// Solidity: function file(bytes32 what, address data) returns()
func (_DssLitePsm *DssLitePsmTransactorSession) File0(what [32]byte, data common.Address) (*types.Transaction, error) {
	return _DssLitePsm.Contract.File0(&_DssLitePsm.TransactOpts, what, data)
}

// Fill is a paid mutator transaction binding the contract method 0xd9c55ce1.
//
// Solidity: function fill() returns(uint256 wad)
func (_DssLitePsm *DssLitePsmTransactor) Fill(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DssLitePsm.contract.Transact(opts, "fill")
}

// Fill is a paid mutator transaction binding the contract method 0xd9c55ce1.
//
// Solidity: function fill() returns(uint256 wad)
func (_DssLitePsm *DssLitePsmSession) Fill() (*types.Transaction, error) {
	return _DssLitePsm.Contract.Fill(&_DssLitePsm.TransactOpts)
}

// Fill is a paid mutator transaction binding the contract method 0xd9c55ce1.
//
// Solidity: function fill() returns(uint256 wad)
func (_DssLitePsm *DssLitePsmTransactorSession) Fill() (*types.Transaction, error) {
	return _DssLitePsm.Contract.Fill(&_DssLitePsm.TransactOpts)
}

// Kiss is a paid mutator transaction binding the contract method 0xf29c29c4.
//
// Solidity: function kiss(address usr) returns()
func (_DssLitePsm *DssLitePsmTransactor) Kiss(opts *bind.TransactOpts, usr common.Address) (*types.Transaction, error) {
	return _DssLitePsm.contract.Transact(opts, "kiss", usr)
}

// Kiss is a paid mutator transaction binding the contract method 0xf29c29c4.
//
// Solidity: function kiss(address usr) returns()
func (_DssLitePsm *DssLitePsmSession) Kiss(usr common.Address) (*types.Transaction, error) {
	return _DssLitePsm.Contract.Kiss(&_DssLitePsm.TransactOpts, usr)
}

// Kiss is a paid mutator transaction binding the contract method 0xf29c29c4.
//
// Solidity: function kiss(address usr) returns()
func (_DssLitePsm *DssLitePsmTransactorSession) Kiss(usr common.Address) (*types.Transaction, error) {
	return _DssLitePsm.Contract.Kiss(&_DssLitePsm.TransactOpts, usr)
}

// Rely is a paid mutator transaction binding the contract method 0x65fae35e.
//
// Solidity: function rely(address usr) returns()
func (_DssLitePsm *DssLitePsmTransactor) Rely(opts *bind.TransactOpts, usr common.Address) (*types.Transaction, error) {
	return _DssLitePsm.contract.Transact(opts, "rely", usr)
}

// Rely is a paid mutator transaction binding the contract method 0x65fae35e.
//
// Solidity: function rely(address usr) returns()
func (_DssLitePsm *DssLitePsmSession) Rely(usr common.Address) (*types.Transaction, error) {
	return _DssLitePsm.Contract.Rely(&_DssLitePsm.TransactOpts, usr)
}

// Rely is a paid mutator transaction binding the contract method 0x65fae35e.
//
// Solidity: function rely(address usr) returns()
func (_DssLitePsm *DssLitePsmTransactorSession) Rely(usr common.Address) (*types.Transaction, error) {
	return _DssLitePsm.Contract.Rely(&_DssLitePsm.TransactOpts, usr)
}

// SellGem is a paid mutator transaction binding the contract method 0x95991276.
//
// Solidity: function sellGem(address usr, uint256 gemAmt) returns(uint256 daiOutWad)
func (_DssLitePsm *DssLitePsmTransactor) SellGem(opts *bind.TransactOpts, usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _DssLitePsm.contract.Transact(opts, "sellGem", usr, gemAmt)
}

// SellGem is a paid mutator transaction binding the contract method 0x95991276.
//
// Solidity: function sellGem(address usr, uint256 gemAmt) returns(uint256 daiOutWad)
func (_DssLitePsm *DssLitePsmSession) SellGem(usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _DssLitePsm.Contract.SellGem(&_DssLitePsm.TransactOpts, usr, gemAmt)
}

// SellGem is a paid mutator transaction binding the contract method 0x95991276.
//
// Solidity: function sellGem(address usr, uint256 gemAmt) returns(uint256 daiOutWad)
func (_DssLitePsm *DssLitePsmTransactorSession) SellGem(usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _DssLitePsm.Contract.SellGem(&_DssLitePsm.TransactOpts, usr, gemAmt)
}

// SellGemNoFee is a paid mutator transaction binding the contract method 0x86c34f42.
//
// Solidity: function sellGemNoFee(address usr, uint256 gemAmt) returns(uint256 daiOutWad)
func (_DssLitePsm *DssLitePsmTransactor) SellGemNoFee(opts *bind.TransactOpts, usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _DssLitePsm.contract.Transact(opts, "sellGemNoFee", usr, gemAmt)
}

// SellGemNoFee is a paid mutator transaction binding the contract method 0x86c34f42.
//
// Solidity: function sellGemNoFee(address usr, uint256 gemAmt) returns(uint256 daiOutWad)
func (_DssLitePsm *DssLitePsmSession) SellGemNoFee(usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _DssLitePsm.Contract.SellGemNoFee(&_DssLitePsm.TransactOpts, usr, gemAmt)
}

// SellGemNoFee is a paid mutator transaction binding the contract method 0x86c34f42.
//
// Solidity: function sellGemNoFee(address usr, uint256 gemAmt) returns(uint256 daiOutWad)
func (_DssLitePsm *DssLitePsmTransactorSession) SellGemNoFee(usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _DssLitePsm.Contract.SellGemNoFee(&_DssLitePsm.TransactOpts, usr, gemAmt)
}

// Trim is a paid mutator transaction binding the contract method 0x40d9c0e3.
//
// Solidity: function trim() returns(uint256 wad)
func (_DssLitePsm *DssLitePsmTransactor) Trim(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DssLitePsm.contract.Transact(opts, "trim")
}

// Trim is a paid mutator transaction binding the contract method 0x40d9c0e3.
//
// Solidity: function trim() returns(uint256 wad)
func (_DssLitePsm *DssLitePsmSession) Trim() (*types.Transaction, error) {
	return _DssLitePsm.Contract.Trim(&_DssLitePsm.TransactOpts)
}

// Trim is a paid mutator transaction binding the contract method 0x40d9c0e3.
//
// Solidity: function trim() returns(uint256 wad)
func (_DssLitePsm *DssLitePsmTransactorSession) Trim() (*types.Transaction, error) {
	return _DssLitePsm.Contract.Trim(&_DssLitePsm.TransactOpts)
}

// DssLitePsmBuyGemIterator is returned from FilterBuyGem and is used to iterate over the raw logs and unpacked data for BuyGem events raised by the DssLitePsm contract.
type DssLitePsmBuyGemIterator struct {
	Event *DssLitePsmBuyGem // Event containing the contract specifics and raw log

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
func (it *DssLitePsmBuyGemIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DssLitePsmBuyGem)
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
		it.Event = new(DssLitePsmBuyGem)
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
func (it *DssLitePsmBuyGemIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DssLitePsmBuyGemIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DssLitePsmBuyGem represents a BuyGem event raised by the DssLitePsm contract.
type DssLitePsmBuyGem struct {
	Owner common.Address
	Value *big.Int
	Fee   *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterBuyGem is a free log retrieval operation binding the contract event 0x085d06ecf4c34b237767a31c0888e121d89546a77f186f1987c6b8715e1a8caa.
//
// Solidity: event BuyGem(address indexed owner, uint256 value, uint256 fee)
func (_DssLitePsm *DssLitePsmFilterer) FilterBuyGem(opts *bind.FilterOpts, owner []common.Address) (*DssLitePsmBuyGemIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _DssLitePsm.contract.FilterLogs(opts, "BuyGem", ownerRule)
	if err != nil {
		return nil, err
	}
	return &DssLitePsmBuyGemIterator{contract: _DssLitePsm.contract, event: "BuyGem", logs: logs, sub: sub}, nil
}

// WatchBuyGem is a free log subscription operation binding the contract event 0x085d06ecf4c34b237767a31c0888e121d89546a77f186f1987c6b8715e1a8caa.
//
// Solidity: event BuyGem(address indexed owner, uint256 value, uint256 fee)
func (_DssLitePsm *DssLitePsmFilterer) WatchBuyGem(opts *bind.WatchOpts, sink chan<- *DssLitePsmBuyGem, owner []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _DssLitePsm.contract.WatchLogs(opts, "BuyGem", ownerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DssLitePsmBuyGem)
				if err := _DssLitePsm.contract.UnpackLog(event, "BuyGem", log); err != nil {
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

// ParseBuyGem is a log parse operation binding the contract event 0x085d06ecf4c34b237767a31c0888e121d89546a77f186f1987c6b8715e1a8caa.
//
// Solidity: event BuyGem(address indexed owner, uint256 value, uint256 fee)
func (_DssLitePsm *DssLitePsmFilterer) ParseBuyGem(log types.Log) (*DssLitePsmBuyGem, error) {
	event := new(DssLitePsmBuyGem)
	if err := _DssLitePsm.contract.UnpackLog(event, "BuyGem", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DssLitePsmChugIterator is returned from FilterChug and is used to iterate over the raw logs and unpacked data for Chug events raised by the DssLitePsm contract.
type DssLitePsmChugIterator struct {
	Event *DssLitePsmChug // Event containing the contract specifics and raw log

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
func (it *DssLitePsmChugIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DssLitePsmChug)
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
		it.Event = new(DssLitePsmChug)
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
func (it *DssLitePsmChugIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DssLitePsmChugIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DssLitePsmChug represents a Chug event raised by the DssLitePsm contract.
type DssLitePsmChug struct {
	Wad *big.Int
	Raw types.Log // Blockchain specific contextual infos
}

// FilterChug is a free log retrieval operation binding the contract event 0xbaf40fa9da797753c7837b8bae01a8ee6009597a3de9665c6fdf70e870664993.
//
// Solidity: event Chug(uint256 wad)
func (_DssLitePsm *DssLitePsmFilterer) FilterChug(opts *bind.FilterOpts) (*DssLitePsmChugIterator, error) {

	logs, sub, err := _DssLitePsm.contract.FilterLogs(opts, "Chug")
	if err != nil {
		return nil, err
	}
	return &DssLitePsmChugIterator{contract: _DssLitePsm.contract, event: "Chug", logs: logs, sub: sub}, nil
}

// WatchChug is a free log subscription operation binding the contract event 0xbaf40fa9da797753c7837b8bae01a8ee6009597a3de9665c6fdf70e870664993.
//
// Solidity: event Chug(uint256 wad)
func (_DssLitePsm *DssLitePsmFilterer) WatchChug(opts *bind.WatchOpts, sink chan<- *DssLitePsmChug) (event.Subscription, error) {

	logs, sub, err := _DssLitePsm.contract.WatchLogs(opts, "Chug")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DssLitePsmChug)
				if err := _DssLitePsm.contract.UnpackLog(event, "Chug", log); err != nil {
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

// ParseChug is a log parse operation binding the contract event 0xbaf40fa9da797753c7837b8bae01a8ee6009597a3de9665c6fdf70e870664993.
//
// Solidity: event Chug(uint256 wad)
func (_DssLitePsm *DssLitePsmFilterer) ParseChug(log types.Log) (*DssLitePsmChug, error) {
	event := new(DssLitePsmChug)
	if err := _DssLitePsm.contract.UnpackLog(event, "Chug", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DssLitePsmDenyIterator is returned from FilterDeny and is used to iterate over the raw logs and unpacked data for Deny events raised by the DssLitePsm contract.
type DssLitePsmDenyIterator struct {
	Event *DssLitePsmDeny // Event containing the contract specifics and raw log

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
func (it *DssLitePsmDenyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DssLitePsmDeny)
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
		it.Event = new(DssLitePsmDeny)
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
func (it *DssLitePsmDenyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DssLitePsmDenyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DssLitePsmDeny represents a Deny event raised by the DssLitePsm contract.
type DssLitePsmDeny struct {
	Usr common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterDeny is a free log retrieval operation binding the contract event 0x184450df2e323acec0ed3b5c7531b81f9b4cdef7914dfd4c0a4317416bb5251b.
//
// Solidity: event Deny(address indexed usr)
func (_DssLitePsm *DssLitePsmFilterer) FilterDeny(opts *bind.FilterOpts, usr []common.Address) (*DssLitePsmDenyIterator, error) {

	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _DssLitePsm.contract.FilterLogs(opts, "Deny", usrRule)
	if err != nil {
		return nil, err
	}
	return &DssLitePsmDenyIterator{contract: _DssLitePsm.contract, event: "Deny", logs: logs, sub: sub}, nil
}

// WatchDeny is a free log subscription operation binding the contract event 0x184450df2e323acec0ed3b5c7531b81f9b4cdef7914dfd4c0a4317416bb5251b.
//
// Solidity: event Deny(address indexed usr)
func (_DssLitePsm *DssLitePsmFilterer) WatchDeny(opts *bind.WatchOpts, sink chan<- *DssLitePsmDeny, usr []common.Address) (event.Subscription, error) {

	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _DssLitePsm.contract.WatchLogs(opts, "Deny", usrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DssLitePsmDeny)
				if err := _DssLitePsm.contract.UnpackLog(event, "Deny", log); err != nil {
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

// ParseDeny is a log parse operation binding the contract event 0x184450df2e323acec0ed3b5c7531b81f9b4cdef7914dfd4c0a4317416bb5251b.
//
// Solidity: event Deny(address indexed usr)
func (_DssLitePsm *DssLitePsmFilterer) ParseDeny(log types.Log) (*DssLitePsmDeny, error) {
	event := new(DssLitePsmDeny)
	if err := _DssLitePsm.contract.UnpackLog(event, "Deny", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DssLitePsmDissIterator is returned from FilterDiss and is used to iterate over the raw logs and unpacked data for Diss events raised by the DssLitePsm contract.
type DssLitePsmDissIterator struct {
	Event *DssLitePsmDiss // Event containing the contract specifics and raw log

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
func (it *DssLitePsmDissIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DssLitePsmDiss)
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
		it.Event = new(DssLitePsmDiss)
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
func (it *DssLitePsmDissIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DssLitePsmDissIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DssLitePsmDiss represents a Diss event raised by the DssLitePsm contract.
type DssLitePsmDiss struct {
	Usr common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterDiss is a free log retrieval operation binding the contract event 0x12fdafd291eb287a54e3416070923d22aa5072f5ee04c4fb8361615e7508a37c.
//
// Solidity: event Diss(address indexed usr)
func (_DssLitePsm *DssLitePsmFilterer) FilterDiss(opts *bind.FilterOpts, usr []common.Address) (*DssLitePsmDissIterator, error) {

	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _DssLitePsm.contract.FilterLogs(opts, "Diss", usrRule)
	if err != nil {
		return nil, err
	}
	return &DssLitePsmDissIterator{contract: _DssLitePsm.contract, event: "Diss", logs: logs, sub: sub}, nil
}

// WatchDiss is a free log subscription operation binding the contract event 0x12fdafd291eb287a54e3416070923d22aa5072f5ee04c4fb8361615e7508a37c.
//
// Solidity: event Diss(address indexed usr)
func (_DssLitePsm *DssLitePsmFilterer) WatchDiss(opts *bind.WatchOpts, sink chan<- *DssLitePsmDiss, usr []common.Address) (event.Subscription, error) {

	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _DssLitePsm.contract.WatchLogs(opts, "Diss", usrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DssLitePsmDiss)
				if err := _DssLitePsm.contract.UnpackLog(event, "Diss", log); err != nil {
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

// ParseDiss is a log parse operation binding the contract event 0x12fdafd291eb287a54e3416070923d22aa5072f5ee04c4fb8361615e7508a37c.
//
// Solidity: event Diss(address indexed usr)
func (_DssLitePsm *DssLitePsmFilterer) ParseDiss(log types.Log) (*DssLitePsmDiss, error) {
	event := new(DssLitePsmDiss)
	if err := _DssLitePsm.contract.UnpackLog(event, "Diss", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DssLitePsmFileIterator is returned from FilterFile and is used to iterate over the raw logs and unpacked data for File events raised by the DssLitePsm contract.
type DssLitePsmFileIterator struct {
	Event *DssLitePsmFile // Event containing the contract specifics and raw log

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
func (it *DssLitePsmFileIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DssLitePsmFile)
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
		it.Event = new(DssLitePsmFile)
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
func (it *DssLitePsmFileIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DssLitePsmFileIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DssLitePsmFile represents a File event raised by the DssLitePsm contract.
type DssLitePsmFile struct {
	What [32]byte
	Data common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterFile is a free log retrieval operation binding the contract event 0x8fef588b5fc1afbf5b2f06c1a435d513f208da2e6704c3d8f0e0ec91167066ba.
//
// Solidity: event File(bytes32 indexed what, address data)
func (_DssLitePsm *DssLitePsmFilterer) FilterFile(opts *bind.FilterOpts, what [][32]byte) (*DssLitePsmFileIterator, error) {

	var whatRule []interface{}
	for _, whatItem := range what {
		whatRule = append(whatRule, whatItem)
	}

	logs, sub, err := _DssLitePsm.contract.FilterLogs(opts, "File", whatRule)
	if err != nil {
		return nil, err
	}
	return &DssLitePsmFileIterator{contract: _DssLitePsm.contract, event: "File", logs: logs, sub: sub}, nil
}

// WatchFile is a free log subscription operation binding the contract event 0x8fef588b5fc1afbf5b2f06c1a435d513f208da2e6704c3d8f0e0ec91167066ba.
//
// Solidity: event File(bytes32 indexed what, address data)
func (_DssLitePsm *DssLitePsmFilterer) WatchFile(opts *bind.WatchOpts, sink chan<- *DssLitePsmFile, what [][32]byte) (event.Subscription, error) {

	var whatRule []interface{}
	for _, whatItem := range what {
		whatRule = append(whatRule, whatItem)
	}

	logs, sub, err := _DssLitePsm.contract.WatchLogs(opts, "File", whatRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DssLitePsmFile)
				if err := _DssLitePsm.contract.UnpackLog(event, "File", log); err != nil {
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

// ParseFile is a log parse operation binding the contract event 0x8fef588b5fc1afbf5b2f06c1a435d513f208da2e6704c3d8f0e0ec91167066ba.
//
// Solidity: event File(bytes32 indexed what, address data)
func (_DssLitePsm *DssLitePsmFilterer) ParseFile(log types.Log) (*DssLitePsmFile, error) {
	event := new(DssLitePsmFile)
	if err := _DssLitePsm.contract.UnpackLog(event, "File", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DssLitePsmFile0Iterator is returned from FilterFile0 and is used to iterate over the raw logs and unpacked data for File0 events raised by the DssLitePsm contract.
type DssLitePsmFile0Iterator struct {
	Event *DssLitePsmFile0 // Event containing the contract specifics and raw log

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
func (it *DssLitePsmFile0Iterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DssLitePsmFile0)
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
		it.Event = new(DssLitePsmFile0)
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
func (it *DssLitePsmFile0Iterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DssLitePsmFile0Iterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DssLitePsmFile0 represents a File0 event raised by the DssLitePsm contract.
type DssLitePsmFile0 struct {
	What [32]byte
	Data *big.Int
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterFile0 is a free log retrieval operation binding the contract event 0xe986e40cc8c151830d4f61050f4fb2e4add8567caad2d5f5496f9158e91fe4c7.
//
// Solidity: event File(bytes32 indexed what, uint256 data)
func (_DssLitePsm *DssLitePsmFilterer) FilterFile0(opts *bind.FilterOpts, what [][32]byte) (*DssLitePsmFile0Iterator, error) {

	var whatRule []interface{}
	for _, whatItem := range what {
		whatRule = append(whatRule, whatItem)
	}

	logs, sub, err := _DssLitePsm.contract.FilterLogs(opts, "File0", whatRule)
	if err != nil {
		return nil, err
	}
	return &DssLitePsmFile0Iterator{contract: _DssLitePsm.contract, event: "File0", logs: logs, sub: sub}, nil
}

// WatchFile0 is a free log subscription operation binding the contract event 0xe986e40cc8c151830d4f61050f4fb2e4add8567caad2d5f5496f9158e91fe4c7.
//
// Solidity: event File(bytes32 indexed what, uint256 data)
func (_DssLitePsm *DssLitePsmFilterer) WatchFile0(opts *bind.WatchOpts, sink chan<- *DssLitePsmFile0, what [][32]byte) (event.Subscription, error) {

	var whatRule []interface{}
	for _, whatItem := range what {
		whatRule = append(whatRule, whatItem)
	}

	logs, sub, err := _DssLitePsm.contract.WatchLogs(opts, "File0", whatRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DssLitePsmFile0)
				if err := _DssLitePsm.contract.UnpackLog(event, "File0", log); err != nil {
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

// ParseFile0 is a log parse operation binding the contract event 0xe986e40cc8c151830d4f61050f4fb2e4add8567caad2d5f5496f9158e91fe4c7.
//
// Solidity: event File(bytes32 indexed what, uint256 data)
func (_DssLitePsm *DssLitePsmFilterer) ParseFile0(log types.Log) (*DssLitePsmFile0, error) {
	event := new(DssLitePsmFile0)
	if err := _DssLitePsm.contract.UnpackLog(event, "File0", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DssLitePsmFillIterator is returned from FilterFill and is used to iterate over the raw logs and unpacked data for Fill events raised by the DssLitePsm contract.
type DssLitePsmFillIterator struct {
	Event *DssLitePsmFill // Event containing the contract specifics and raw log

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
func (it *DssLitePsmFillIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DssLitePsmFill)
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
		it.Event = new(DssLitePsmFill)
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
func (it *DssLitePsmFillIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DssLitePsmFillIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DssLitePsmFill represents a Fill event raised by the DssLitePsm contract.
type DssLitePsmFill struct {
	Wad *big.Int
	Raw types.Log // Blockchain specific contextual infos
}

// FilterFill is a free log retrieval operation binding the contract event 0x1293e04cd381a7d781bab7dbc1f14f587c30b893b53af97e704717cc02a10254.
//
// Solidity: event Fill(uint256 wad)
func (_DssLitePsm *DssLitePsmFilterer) FilterFill(opts *bind.FilterOpts) (*DssLitePsmFillIterator, error) {

	logs, sub, err := _DssLitePsm.contract.FilterLogs(opts, "Fill")
	if err != nil {
		return nil, err
	}
	return &DssLitePsmFillIterator{contract: _DssLitePsm.contract, event: "Fill", logs: logs, sub: sub}, nil
}

// WatchFill is a free log subscription operation binding the contract event 0x1293e04cd381a7d781bab7dbc1f14f587c30b893b53af97e704717cc02a10254.
//
// Solidity: event Fill(uint256 wad)
func (_DssLitePsm *DssLitePsmFilterer) WatchFill(opts *bind.WatchOpts, sink chan<- *DssLitePsmFill) (event.Subscription, error) {

	logs, sub, err := _DssLitePsm.contract.WatchLogs(opts, "Fill")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DssLitePsmFill)
				if err := _DssLitePsm.contract.UnpackLog(event, "Fill", log); err != nil {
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

// ParseFill is a log parse operation binding the contract event 0x1293e04cd381a7d781bab7dbc1f14f587c30b893b53af97e704717cc02a10254.
//
// Solidity: event Fill(uint256 wad)
func (_DssLitePsm *DssLitePsmFilterer) ParseFill(log types.Log) (*DssLitePsmFill, error) {
	event := new(DssLitePsmFill)
	if err := _DssLitePsm.contract.UnpackLog(event, "Fill", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DssLitePsmKissIterator is returned from FilterKiss and is used to iterate over the raw logs and unpacked data for Kiss events raised by the DssLitePsm contract.
type DssLitePsmKissIterator struct {
	Event *DssLitePsmKiss // Event containing the contract specifics and raw log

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
func (it *DssLitePsmKissIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DssLitePsmKiss)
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
		it.Event = new(DssLitePsmKiss)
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
func (it *DssLitePsmKissIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DssLitePsmKissIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DssLitePsmKiss represents a Kiss event raised by the DssLitePsm contract.
type DssLitePsmKiss struct {
	Usr common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterKiss is a free log retrieval operation binding the contract event 0x6ffc0fabf0709270e42087e84a3bfc36041d3b281266d04ae1962185092fb244.
//
// Solidity: event Kiss(address indexed usr)
func (_DssLitePsm *DssLitePsmFilterer) FilterKiss(opts *bind.FilterOpts, usr []common.Address) (*DssLitePsmKissIterator, error) {

	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _DssLitePsm.contract.FilterLogs(opts, "Kiss", usrRule)
	if err != nil {
		return nil, err
	}
	return &DssLitePsmKissIterator{contract: _DssLitePsm.contract, event: "Kiss", logs: logs, sub: sub}, nil
}

// WatchKiss is a free log subscription operation binding the contract event 0x6ffc0fabf0709270e42087e84a3bfc36041d3b281266d04ae1962185092fb244.
//
// Solidity: event Kiss(address indexed usr)
func (_DssLitePsm *DssLitePsmFilterer) WatchKiss(opts *bind.WatchOpts, sink chan<- *DssLitePsmKiss, usr []common.Address) (event.Subscription, error) {

	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _DssLitePsm.contract.WatchLogs(opts, "Kiss", usrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DssLitePsmKiss)
				if err := _DssLitePsm.contract.UnpackLog(event, "Kiss", log); err != nil {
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

// ParseKiss is a log parse operation binding the contract event 0x6ffc0fabf0709270e42087e84a3bfc36041d3b281266d04ae1962185092fb244.
//
// Solidity: event Kiss(address indexed usr)
func (_DssLitePsm *DssLitePsmFilterer) ParseKiss(log types.Log) (*DssLitePsmKiss, error) {
	event := new(DssLitePsmKiss)
	if err := _DssLitePsm.contract.UnpackLog(event, "Kiss", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DssLitePsmRelyIterator is returned from FilterRely and is used to iterate over the raw logs and unpacked data for Rely events raised by the DssLitePsm contract.
type DssLitePsmRelyIterator struct {
	Event *DssLitePsmRely // Event containing the contract specifics and raw log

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
func (it *DssLitePsmRelyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DssLitePsmRely)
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
		it.Event = new(DssLitePsmRely)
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
func (it *DssLitePsmRelyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DssLitePsmRelyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DssLitePsmRely represents a Rely event raised by the DssLitePsm contract.
type DssLitePsmRely struct {
	Usr common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterRely is a free log retrieval operation binding the contract event 0xdd0e34038ac38b2a1ce960229778ac48a8719bc900b6c4f8d0475c6e8b385a60.
//
// Solidity: event Rely(address indexed usr)
func (_DssLitePsm *DssLitePsmFilterer) FilterRely(opts *bind.FilterOpts, usr []common.Address) (*DssLitePsmRelyIterator, error) {

	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _DssLitePsm.contract.FilterLogs(opts, "Rely", usrRule)
	if err != nil {
		return nil, err
	}
	return &DssLitePsmRelyIterator{contract: _DssLitePsm.contract, event: "Rely", logs: logs, sub: sub}, nil
}

// WatchRely is a free log subscription operation binding the contract event 0xdd0e34038ac38b2a1ce960229778ac48a8719bc900b6c4f8d0475c6e8b385a60.
//
// Solidity: event Rely(address indexed usr)
func (_DssLitePsm *DssLitePsmFilterer) WatchRely(opts *bind.WatchOpts, sink chan<- *DssLitePsmRely, usr []common.Address) (event.Subscription, error) {

	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _DssLitePsm.contract.WatchLogs(opts, "Rely", usrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DssLitePsmRely)
				if err := _DssLitePsm.contract.UnpackLog(event, "Rely", log); err != nil {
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

// ParseRely is a log parse operation binding the contract event 0xdd0e34038ac38b2a1ce960229778ac48a8719bc900b6c4f8d0475c6e8b385a60.
//
// Solidity: event Rely(address indexed usr)
func (_DssLitePsm *DssLitePsmFilterer) ParseRely(log types.Log) (*DssLitePsmRely, error) {
	event := new(DssLitePsmRely)
	if err := _DssLitePsm.contract.UnpackLog(event, "Rely", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DssLitePsmSellGemIterator is returned from FilterSellGem and is used to iterate over the raw logs and unpacked data for SellGem events raised by the DssLitePsm contract.
type DssLitePsmSellGemIterator struct {
	Event *DssLitePsmSellGem // Event containing the contract specifics and raw log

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
func (it *DssLitePsmSellGemIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DssLitePsmSellGem)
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
		it.Event = new(DssLitePsmSellGem)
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
func (it *DssLitePsmSellGemIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DssLitePsmSellGemIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DssLitePsmSellGem represents a SellGem event raised by the DssLitePsm contract.
type DssLitePsmSellGem struct {
	Owner common.Address
	Value *big.Int
	Fee   *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterSellGem is a free log retrieval operation binding the contract event 0xef75f5a47cc9a929968796ceb84f19e7541617b4577f2c228ea95200e1572081.
//
// Solidity: event SellGem(address indexed owner, uint256 value, uint256 fee)
func (_DssLitePsm *DssLitePsmFilterer) FilterSellGem(opts *bind.FilterOpts, owner []common.Address) (*DssLitePsmSellGemIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _DssLitePsm.contract.FilterLogs(opts, "SellGem", ownerRule)
	if err != nil {
		return nil, err
	}
	return &DssLitePsmSellGemIterator{contract: _DssLitePsm.contract, event: "SellGem", logs: logs, sub: sub}, nil
}

// WatchSellGem is a free log subscription operation binding the contract event 0xef75f5a47cc9a929968796ceb84f19e7541617b4577f2c228ea95200e1572081.
//
// Solidity: event SellGem(address indexed owner, uint256 value, uint256 fee)
func (_DssLitePsm *DssLitePsmFilterer) WatchSellGem(opts *bind.WatchOpts, sink chan<- *DssLitePsmSellGem, owner []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _DssLitePsm.contract.WatchLogs(opts, "SellGem", ownerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DssLitePsmSellGem)
				if err := _DssLitePsm.contract.UnpackLog(event, "SellGem", log); err != nil {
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

// ParseSellGem is a log parse operation binding the contract event 0xef75f5a47cc9a929968796ceb84f19e7541617b4577f2c228ea95200e1572081.
//
// Solidity: event SellGem(address indexed owner, uint256 value, uint256 fee)
func (_DssLitePsm *DssLitePsmFilterer) ParseSellGem(log types.Log) (*DssLitePsmSellGem, error) {
	event := new(DssLitePsmSellGem)
	if err := _DssLitePsm.contract.UnpackLog(event, "SellGem", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DssLitePsmTrimIterator is returned from FilterTrim and is used to iterate over the raw logs and unpacked data for Trim events raised by the DssLitePsm contract.
type DssLitePsmTrimIterator struct {
	Event *DssLitePsmTrim // Event containing the contract specifics and raw log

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
func (it *DssLitePsmTrimIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DssLitePsmTrim)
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
		it.Event = new(DssLitePsmTrim)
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
func (it *DssLitePsmTrimIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DssLitePsmTrimIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DssLitePsmTrim represents a Trim event raised by the DssLitePsm contract.
type DssLitePsmTrim struct {
	Wad *big.Int
	Raw types.Log // Blockchain specific contextual infos
}

// FilterTrim is a free log retrieval operation binding the contract event 0xc73c16902381a37c21b07e127e3d0c092955b9fedb2b23e7e9b91ca527545ae6.
//
// Solidity: event Trim(uint256 wad)
func (_DssLitePsm *DssLitePsmFilterer) FilterTrim(opts *bind.FilterOpts) (*DssLitePsmTrimIterator, error) {

	logs, sub, err := _DssLitePsm.contract.FilterLogs(opts, "Trim")
	if err != nil {
		return nil, err
	}
	return &DssLitePsmTrimIterator{contract: _DssLitePsm.contract, event: "Trim", logs: logs, sub: sub}, nil
}

// WatchTrim is a free log subscription operation binding the contract event 0xc73c16902381a37c21b07e127e3d0c092955b9fedb2b23e7e9b91ca527545ae6.
//
// Solidity: event Trim(uint256 wad)
func (_DssLitePsm *DssLitePsmFilterer) WatchTrim(opts *bind.WatchOpts, sink chan<- *DssLitePsmTrim) (event.Subscription, error) {

	logs, sub, err := _DssLitePsm.contract.WatchLogs(opts, "Trim")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DssLitePsmTrim)
				if err := _DssLitePsm.contract.UnpackLog(event, "Trim", log); err != nil {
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

// ParseTrim is a log parse operation binding the contract event 0xc73c16902381a37c21b07e127e3d0c092955b9fedb2b23e7e9b91ca527545ae6.
//
// Solidity: event Trim(uint256 wad)
func (_DssLitePsm *DssLitePsmFilterer) ParseTrim(log types.Log) (*DssLitePsmTrim, error) {
	event := new(DssLitePsmTrim)
	if err := _DssLitePsm.contract.UnpackLog(event, "Trim", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
