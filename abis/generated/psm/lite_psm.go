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

// LitePsmMetaData contains all meta data concerning the LitePsm contract.
var LitePsmMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"ilk_\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"gem_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"daiJoin_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"pocket_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"name\":\"BuyGem\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"name\":\"Chug\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"}],\"name\":\"Deny\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"}],\"name\":\"Diss\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"what\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"data\",\"type\":\"address\"}],\"name\":\"File\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"what\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"data\",\"type\":\"uint256\"}],\"name\":\"File\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"name\":\"Fill\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"}],\"name\":\"Kiss\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"}],\"name\":\"Rely\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"name\":\"SellGem\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"name\":\"Trim\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"HALTED\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"bud\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"buf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"gemAmt\",\"type\":\"uint256\"}],\"name\":\"buyGem\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"daiInWad\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"gemAmt\",\"type\":\"uint256\"}],\"name\":\"buyGemNoFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"daiInWad\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"chug\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"cut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"dai\",\"outputs\":[{\"internalType\":\"contractGemLike\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"daiJoin\",\"outputs\":[{\"internalType\":\"contractDaiJoinLike\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"dec\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"}],\"name\":\"deny\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"}],\"name\":\"diss\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"what\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"data\",\"type\":\"uint256\"}],\"name\":\"file\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"what\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"data\",\"type\":\"address\"}],\"name\":\"file\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fill\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"gem\",\"outputs\":[{\"internalType\":\"contractGemLike\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"gemJoin\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"gush\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"ilk\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"}],\"name\":\"kiss\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"live\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pocket\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"}],\"name\":\"rely\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rush\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"gemAmt\",\"type\":\"uint256\"}],\"name\":\"sellGem\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"daiOutWad\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"gemAmt\",\"type\":\"uint256\"}],\"name\":\"sellGemNoFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"daiOutWad\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tin\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"to18ConversionFactor\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tout\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"trim\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vat\",\"outputs\":[{\"internalType\":\"contractVatLike\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vow\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"wards\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// LitePsmABI is the input ABI used to generate the binding from.
// Deprecated: Use LitePsmMetaData.ABI instead.
var LitePsmABI = LitePsmMetaData.ABI

// LitePsm is an auto generated Go binding around an Ethereum contract.
type LitePsm struct {
	LitePsmCaller     // Read-only binding to the contract
	LitePsmTransactor // Write-only binding to the contract
	LitePsmFilterer   // Log filterer for contract events
}

// LitePsmCaller is an auto generated read-only Go binding around an Ethereum contract.
type LitePsmCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LitePsmTransactor is an auto generated write-only Go binding around an Ethereum contract.
type LitePsmTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LitePsmFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type LitePsmFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LitePsmSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type LitePsmSession struct {
	Contract     *LitePsm          // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// LitePsmCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type LitePsmCallerSession struct {
	Contract *LitePsmCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts  // Call options to use throughout this session
}

// LitePsmTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type LitePsmTransactorSession struct {
	Contract     *LitePsmTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// LitePsmRaw is an auto generated low-level Go binding around an Ethereum contract.
type LitePsmRaw struct {
	Contract *LitePsm // Generic contract binding to access the raw methods on
}

// LitePsmCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type LitePsmCallerRaw struct {
	Contract *LitePsmCaller // Generic read-only contract binding to access the raw methods on
}

// LitePsmTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type LitePsmTransactorRaw struct {
	Contract *LitePsmTransactor // Generic write-only contract binding to access the raw methods on
}

// NewLitePsm creates a new instance of LitePsm, bound to a specific deployed contract.
func NewLitePsm(address common.Address, backend bind.ContractBackend) (*LitePsm, error) {
	contract, err := bindLitePsm(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &LitePsm{LitePsmCaller: LitePsmCaller{contract: contract}, LitePsmTransactor: LitePsmTransactor{contract: contract}, LitePsmFilterer: LitePsmFilterer{contract: contract}}, nil
}

// NewLitePsmCaller creates a new read-only instance of LitePsm, bound to a specific deployed contract.
func NewLitePsmCaller(address common.Address, caller bind.ContractCaller) (*LitePsmCaller, error) {
	contract, err := bindLitePsm(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &LitePsmCaller{contract: contract}, nil
}

// NewLitePsmTransactor creates a new write-only instance of LitePsm, bound to a specific deployed contract.
func NewLitePsmTransactor(address common.Address, transactor bind.ContractTransactor) (*LitePsmTransactor, error) {
	contract, err := bindLitePsm(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &LitePsmTransactor{contract: contract}, nil
}

// NewLitePsmFilterer creates a new log filterer instance of LitePsm, bound to a specific deployed contract.
func NewLitePsmFilterer(address common.Address, filterer bind.ContractFilterer) (*LitePsmFilterer, error) {
	contract, err := bindLitePsm(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &LitePsmFilterer{contract: contract}, nil
}

// bindLitePsm binds a generic wrapper to an already deployed contract.
func bindLitePsm(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := LitePsmMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_LitePsm *LitePsmRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _LitePsm.Contract.LitePsmCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_LitePsm *LitePsmRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LitePsm.Contract.LitePsmTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_LitePsm *LitePsmRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _LitePsm.Contract.LitePsmTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_LitePsm *LitePsmCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _LitePsm.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_LitePsm *LitePsmTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LitePsm.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_LitePsm *LitePsmTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _LitePsm.Contract.contract.Transact(opts, method, params...)
}

// HALTED is a free data retrieval call binding the contract method 0x678d7732.
//
// Solidity: function HALTED() view returns(uint256)
func (_LitePsm *LitePsmCaller) HALTED(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LitePsm.contract.Call(opts, &out, "HALTED")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// HALTED is a free data retrieval call binding the contract method 0x678d7732.
//
// Solidity: function HALTED() view returns(uint256)
func (_LitePsm *LitePsmSession) HALTED() (*big.Int, error) {
	return _LitePsm.Contract.HALTED(&_LitePsm.CallOpts)
}

// HALTED is a free data retrieval call binding the contract method 0x678d7732.
//
// Solidity: function HALTED() view returns(uint256)
func (_LitePsm *LitePsmCallerSession) HALTED() (*big.Int, error) {
	return _LitePsm.Contract.HALTED(&_LitePsm.CallOpts)
}

// Bud is a free data retrieval call binding the contract method 0x4fce7a2a.
//
// Solidity: function bud(address ) view returns(uint256)
func (_LitePsm *LitePsmCaller) Bud(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _LitePsm.contract.Call(opts, &out, "bud", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Bud is a free data retrieval call binding the contract method 0x4fce7a2a.
//
// Solidity: function bud(address ) view returns(uint256)
func (_LitePsm *LitePsmSession) Bud(arg0 common.Address) (*big.Int, error) {
	return _LitePsm.Contract.Bud(&_LitePsm.CallOpts, arg0)
}

// Bud is a free data retrieval call binding the contract method 0x4fce7a2a.
//
// Solidity: function bud(address ) view returns(uint256)
func (_LitePsm *LitePsmCallerSession) Bud(arg0 common.Address) (*big.Int, error) {
	return _LitePsm.Contract.Bud(&_LitePsm.CallOpts, arg0)
}

// Buf is a free data retrieval call binding the contract method 0x15232515.
//
// Solidity: function buf() view returns(uint256)
func (_LitePsm *LitePsmCaller) Buf(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LitePsm.contract.Call(opts, &out, "buf")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Buf is a free data retrieval call binding the contract method 0x15232515.
//
// Solidity: function buf() view returns(uint256)
func (_LitePsm *LitePsmSession) Buf() (*big.Int, error) {
	return _LitePsm.Contract.Buf(&_LitePsm.CallOpts)
}

// Buf is a free data retrieval call binding the contract method 0x15232515.
//
// Solidity: function buf() view returns(uint256)
func (_LitePsm *LitePsmCallerSession) Buf() (*big.Int, error) {
	return _LitePsm.Contract.Buf(&_LitePsm.CallOpts)
}

// Cut is a free data retrieval call binding the contract method 0xe6fd604c.
//
// Solidity: function cut() view returns(uint256 wad)
func (_LitePsm *LitePsmCaller) Cut(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LitePsm.contract.Call(opts, &out, "cut")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Cut is a free data retrieval call binding the contract method 0xe6fd604c.
//
// Solidity: function cut() view returns(uint256 wad)
func (_LitePsm *LitePsmSession) Cut() (*big.Int, error) {
	return _LitePsm.Contract.Cut(&_LitePsm.CallOpts)
}

// Cut is a free data retrieval call binding the contract method 0xe6fd604c.
//
// Solidity: function cut() view returns(uint256 wad)
func (_LitePsm *LitePsmCallerSession) Cut() (*big.Int, error) {
	return _LitePsm.Contract.Cut(&_LitePsm.CallOpts)
}

// Dai is a free data retrieval call binding the contract method 0xf4b9fa75.
//
// Solidity: function dai() view returns(address)
func (_LitePsm *LitePsmCaller) Dai(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LitePsm.contract.Call(opts, &out, "dai")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Dai is a free data retrieval call binding the contract method 0xf4b9fa75.
//
// Solidity: function dai() view returns(address)
func (_LitePsm *LitePsmSession) Dai() (common.Address, error) {
	return _LitePsm.Contract.Dai(&_LitePsm.CallOpts)
}

// Dai is a free data retrieval call binding the contract method 0xf4b9fa75.
//
// Solidity: function dai() view returns(address)
func (_LitePsm *LitePsmCallerSession) Dai() (common.Address, error) {
	return _LitePsm.Contract.Dai(&_LitePsm.CallOpts)
}

// DaiJoin is a free data retrieval call binding the contract method 0xc11645bc.
//
// Solidity: function daiJoin() view returns(address)
func (_LitePsm *LitePsmCaller) DaiJoin(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LitePsm.contract.Call(opts, &out, "daiJoin")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DaiJoin is a free data retrieval call binding the contract method 0xc11645bc.
//
// Solidity: function daiJoin() view returns(address)
func (_LitePsm *LitePsmSession) DaiJoin() (common.Address, error) {
	return _LitePsm.Contract.DaiJoin(&_LitePsm.CallOpts)
}

// DaiJoin is a free data retrieval call binding the contract method 0xc11645bc.
//
// Solidity: function daiJoin() view returns(address)
func (_LitePsm *LitePsmCallerSession) DaiJoin() (common.Address, error) {
	return _LitePsm.Contract.DaiJoin(&_LitePsm.CallOpts)
}

// Dec is a free data retrieval call binding the contract method 0xb3bcfa82.
//
// Solidity: function dec() view returns(uint256)
func (_LitePsm *LitePsmCaller) Dec(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LitePsm.contract.Call(opts, &out, "dec")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Dec is a free data retrieval call binding the contract method 0xb3bcfa82.
//
// Solidity: function dec() view returns(uint256)
func (_LitePsm *LitePsmSession) Dec() (*big.Int, error) {
	return _LitePsm.Contract.Dec(&_LitePsm.CallOpts)
}

// Dec is a free data retrieval call binding the contract method 0xb3bcfa82.
//
// Solidity: function dec() view returns(uint256)
func (_LitePsm *LitePsmCallerSession) Dec() (*big.Int, error) {
	return _LitePsm.Contract.Dec(&_LitePsm.CallOpts)
}

// Gem is a free data retrieval call binding the contract method 0x7bd2bea7.
//
// Solidity: function gem() view returns(address)
func (_LitePsm *LitePsmCaller) Gem(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LitePsm.contract.Call(opts, &out, "gem")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Gem is a free data retrieval call binding the contract method 0x7bd2bea7.
//
// Solidity: function gem() view returns(address)
func (_LitePsm *LitePsmSession) Gem() (common.Address, error) {
	return _LitePsm.Contract.Gem(&_LitePsm.CallOpts)
}

// Gem is a free data retrieval call binding the contract method 0x7bd2bea7.
//
// Solidity: function gem() view returns(address)
func (_LitePsm *LitePsmCallerSession) Gem() (common.Address, error) {
	return _LitePsm.Contract.Gem(&_LitePsm.CallOpts)
}

// GemJoin is a free data retrieval call binding the contract method 0x01664f66.
//
// Solidity: function gemJoin() view returns(address)
func (_LitePsm *LitePsmCaller) GemJoin(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LitePsm.contract.Call(opts, &out, "gemJoin")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GemJoin is a free data retrieval call binding the contract method 0x01664f66.
//
// Solidity: function gemJoin() view returns(address)
func (_LitePsm *LitePsmSession) GemJoin() (common.Address, error) {
	return _LitePsm.Contract.GemJoin(&_LitePsm.CallOpts)
}

// GemJoin is a free data retrieval call binding the contract method 0x01664f66.
//
// Solidity: function gemJoin() view returns(address)
func (_LitePsm *LitePsmCallerSession) GemJoin() (common.Address, error) {
	return _LitePsm.Contract.GemJoin(&_LitePsm.CallOpts)
}

// Gush is a free data retrieval call binding the contract method 0x881eb14e.
//
// Solidity: function gush() view returns(uint256 wad)
func (_LitePsm *LitePsmCaller) Gush(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LitePsm.contract.Call(opts, &out, "gush")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Gush is a free data retrieval call binding the contract method 0x881eb14e.
//
// Solidity: function gush() view returns(uint256 wad)
func (_LitePsm *LitePsmSession) Gush() (*big.Int, error) {
	return _LitePsm.Contract.Gush(&_LitePsm.CallOpts)
}

// Gush is a free data retrieval call binding the contract method 0x881eb14e.
//
// Solidity: function gush() view returns(uint256 wad)
func (_LitePsm *LitePsmCallerSession) Gush() (*big.Int, error) {
	return _LitePsm.Contract.Gush(&_LitePsm.CallOpts)
}

// Ilk is a free data retrieval call binding the contract method 0xc5ce281e.
//
// Solidity: function ilk() view returns(bytes32)
func (_LitePsm *LitePsmCaller) Ilk(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _LitePsm.contract.Call(opts, &out, "ilk")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// Ilk is a free data retrieval call binding the contract method 0xc5ce281e.
//
// Solidity: function ilk() view returns(bytes32)
func (_LitePsm *LitePsmSession) Ilk() ([32]byte, error) {
	return _LitePsm.Contract.Ilk(&_LitePsm.CallOpts)
}

// Ilk is a free data retrieval call binding the contract method 0xc5ce281e.
//
// Solidity: function ilk() view returns(bytes32)
func (_LitePsm *LitePsmCallerSession) Ilk() ([32]byte, error) {
	return _LitePsm.Contract.Ilk(&_LitePsm.CallOpts)
}

// Live is a free data retrieval call binding the contract method 0x957aa58c.
//
// Solidity: function live() view returns(uint256)
func (_LitePsm *LitePsmCaller) Live(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LitePsm.contract.Call(opts, &out, "live")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Live is a free data retrieval call binding the contract method 0x957aa58c.
//
// Solidity: function live() view returns(uint256)
func (_LitePsm *LitePsmSession) Live() (*big.Int, error) {
	return _LitePsm.Contract.Live(&_LitePsm.CallOpts)
}

// Live is a free data retrieval call binding the contract method 0x957aa58c.
//
// Solidity: function live() view returns(uint256)
func (_LitePsm *LitePsmCallerSession) Live() (*big.Int, error) {
	return _LitePsm.Contract.Live(&_LitePsm.CallOpts)
}

// Pocket is a free data retrieval call binding the contract method 0xcccef9e2.
//
// Solidity: function pocket() view returns(address)
func (_LitePsm *LitePsmCaller) Pocket(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LitePsm.contract.Call(opts, &out, "pocket")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Pocket is a free data retrieval call binding the contract method 0xcccef9e2.
//
// Solidity: function pocket() view returns(address)
func (_LitePsm *LitePsmSession) Pocket() (common.Address, error) {
	return _LitePsm.Contract.Pocket(&_LitePsm.CallOpts)
}

// Pocket is a free data retrieval call binding the contract method 0xcccef9e2.
//
// Solidity: function pocket() view returns(address)
func (_LitePsm *LitePsmCallerSession) Pocket() (common.Address, error) {
	return _LitePsm.Contract.Pocket(&_LitePsm.CallOpts)
}

// Rush is a free data retrieval call binding the contract method 0xcbf0bfac.
//
// Solidity: function rush() view returns(uint256 wad)
func (_LitePsm *LitePsmCaller) Rush(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LitePsm.contract.Call(opts, &out, "rush")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Rush is a free data retrieval call binding the contract method 0xcbf0bfac.
//
// Solidity: function rush() view returns(uint256 wad)
func (_LitePsm *LitePsmSession) Rush() (*big.Int, error) {
	return _LitePsm.Contract.Rush(&_LitePsm.CallOpts)
}

// Rush is a free data retrieval call binding the contract method 0xcbf0bfac.
//
// Solidity: function rush() view returns(uint256 wad)
func (_LitePsm *LitePsmCallerSession) Rush() (*big.Int, error) {
	return _LitePsm.Contract.Rush(&_LitePsm.CallOpts)
}

// Tin is a free data retrieval call binding the contract method 0x568d4b6f.
//
// Solidity: function tin() view returns(uint256)
func (_LitePsm *LitePsmCaller) Tin(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LitePsm.contract.Call(opts, &out, "tin")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Tin is a free data retrieval call binding the contract method 0x568d4b6f.
//
// Solidity: function tin() view returns(uint256)
func (_LitePsm *LitePsmSession) Tin() (*big.Int, error) {
	return _LitePsm.Contract.Tin(&_LitePsm.CallOpts)
}

// Tin is a free data retrieval call binding the contract method 0x568d4b6f.
//
// Solidity: function tin() view returns(uint256)
func (_LitePsm *LitePsmCallerSession) Tin() (*big.Int, error) {
	return _LitePsm.Contract.Tin(&_LitePsm.CallOpts)
}

// To18ConversionFactor is a free data retrieval call binding the contract method 0x4010f777.
//
// Solidity: function to18ConversionFactor() view returns(uint256)
func (_LitePsm *LitePsmCaller) To18ConversionFactor(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LitePsm.contract.Call(opts, &out, "to18ConversionFactor")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// To18ConversionFactor is a free data retrieval call binding the contract method 0x4010f777.
//
// Solidity: function to18ConversionFactor() view returns(uint256)
func (_LitePsm *LitePsmSession) To18ConversionFactor() (*big.Int, error) {
	return _LitePsm.Contract.To18ConversionFactor(&_LitePsm.CallOpts)
}

// To18ConversionFactor is a free data retrieval call binding the contract method 0x4010f777.
//
// Solidity: function to18ConversionFactor() view returns(uint256)
func (_LitePsm *LitePsmCallerSession) To18ConversionFactor() (*big.Int, error) {
	return _LitePsm.Contract.To18ConversionFactor(&_LitePsm.CallOpts)
}

// Tout is a free data retrieval call binding the contract method 0xfae036d5.
//
// Solidity: function tout() view returns(uint256)
func (_LitePsm *LitePsmCaller) Tout(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LitePsm.contract.Call(opts, &out, "tout")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Tout is a free data retrieval call binding the contract method 0xfae036d5.
//
// Solidity: function tout() view returns(uint256)
func (_LitePsm *LitePsmSession) Tout() (*big.Int, error) {
	return _LitePsm.Contract.Tout(&_LitePsm.CallOpts)
}

// Tout is a free data retrieval call binding the contract method 0xfae036d5.
//
// Solidity: function tout() view returns(uint256)
func (_LitePsm *LitePsmCallerSession) Tout() (*big.Int, error) {
	return _LitePsm.Contract.Tout(&_LitePsm.CallOpts)
}

// Vat is a free data retrieval call binding the contract method 0x36569e77.
//
// Solidity: function vat() view returns(address)
func (_LitePsm *LitePsmCaller) Vat(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LitePsm.contract.Call(opts, &out, "vat")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Vat is a free data retrieval call binding the contract method 0x36569e77.
//
// Solidity: function vat() view returns(address)
func (_LitePsm *LitePsmSession) Vat() (common.Address, error) {
	return _LitePsm.Contract.Vat(&_LitePsm.CallOpts)
}

// Vat is a free data retrieval call binding the contract method 0x36569e77.
//
// Solidity: function vat() view returns(address)
func (_LitePsm *LitePsmCallerSession) Vat() (common.Address, error) {
	return _LitePsm.Contract.Vat(&_LitePsm.CallOpts)
}

// Vow is a free data retrieval call binding the contract method 0x626cb3c5.
//
// Solidity: function vow() view returns(address)
func (_LitePsm *LitePsmCaller) Vow(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LitePsm.contract.Call(opts, &out, "vow")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Vow is a free data retrieval call binding the contract method 0x626cb3c5.
//
// Solidity: function vow() view returns(address)
func (_LitePsm *LitePsmSession) Vow() (common.Address, error) {
	return _LitePsm.Contract.Vow(&_LitePsm.CallOpts)
}

// Vow is a free data retrieval call binding the contract method 0x626cb3c5.
//
// Solidity: function vow() view returns(address)
func (_LitePsm *LitePsmCallerSession) Vow() (common.Address, error) {
	return _LitePsm.Contract.Vow(&_LitePsm.CallOpts)
}

// Wards is a free data retrieval call binding the contract method 0xbf353dbb.
//
// Solidity: function wards(address ) view returns(uint256)
func (_LitePsm *LitePsmCaller) Wards(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _LitePsm.contract.Call(opts, &out, "wards", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Wards is a free data retrieval call binding the contract method 0xbf353dbb.
//
// Solidity: function wards(address ) view returns(uint256)
func (_LitePsm *LitePsmSession) Wards(arg0 common.Address) (*big.Int, error) {
	return _LitePsm.Contract.Wards(&_LitePsm.CallOpts, arg0)
}

// Wards is a free data retrieval call binding the contract method 0xbf353dbb.
//
// Solidity: function wards(address ) view returns(uint256)
func (_LitePsm *LitePsmCallerSession) Wards(arg0 common.Address) (*big.Int, error) {
	return _LitePsm.Contract.Wards(&_LitePsm.CallOpts, arg0)
}

// BuyGem is a paid mutator transaction binding the contract method 0x8d7ef9bb.
//
// Solidity: function buyGem(address usr, uint256 gemAmt) returns(uint256 daiInWad)
func (_LitePsm *LitePsmTransactor) BuyGem(opts *bind.TransactOpts, usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _LitePsm.contract.Transact(opts, "buyGem", usr, gemAmt)
}

// BuyGem is a paid mutator transaction binding the contract method 0x8d7ef9bb.
//
// Solidity: function buyGem(address usr, uint256 gemAmt) returns(uint256 daiInWad)
func (_LitePsm *LitePsmSession) BuyGem(usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _LitePsm.Contract.BuyGem(&_LitePsm.TransactOpts, usr, gemAmt)
}

// BuyGem is a paid mutator transaction binding the contract method 0x8d7ef9bb.
//
// Solidity: function buyGem(address usr, uint256 gemAmt) returns(uint256 daiInWad)
func (_LitePsm *LitePsmTransactorSession) BuyGem(usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _LitePsm.Contract.BuyGem(&_LitePsm.TransactOpts, usr, gemAmt)
}

// BuyGemNoFee is a paid mutator transaction binding the contract method 0x067d9274.
//
// Solidity: function buyGemNoFee(address usr, uint256 gemAmt) returns(uint256 daiInWad)
func (_LitePsm *LitePsmTransactor) BuyGemNoFee(opts *bind.TransactOpts, usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _LitePsm.contract.Transact(opts, "buyGemNoFee", usr, gemAmt)
}

// BuyGemNoFee is a paid mutator transaction binding the contract method 0x067d9274.
//
// Solidity: function buyGemNoFee(address usr, uint256 gemAmt) returns(uint256 daiInWad)
func (_LitePsm *LitePsmSession) BuyGemNoFee(usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _LitePsm.Contract.BuyGemNoFee(&_LitePsm.TransactOpts, usr, gemAmt)
}

// BuyGemNoFee is a paid mutator transaction binding the contract method 0x067d9274.
//
// Solidity: function buyGemNoFee(address usr, uint256 gemAmt) returns(uint256 daiInWad)
func (_LitePsm *LitePsmTransactorSession) BuyGemNoFee(usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _LitePsm.Contract.BuyGemNoFee(&_LitePsm.TransactOpts, usr, gemAmt)
}

// Chug is a paid mutator transaction binding the contract method 0x9b652df6.
//
// Solidity: function chug() returns(uint256 wad)
func (_LitePsm *LitePsmTransactor) Chug(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LitePsm.contract.Transact(opts, "chug")
}

// Chug is a paid mutator transaction binding the contract method 0x9b652df6.
//
// Solidity: function chug() returns(uint256 wad)
func (_LitePsm *LitePsmSession) Chug() (*types.Transaction, error) {
	return _LitePsm.Contract.Chug(&_LitePsm.TransactOpts)
}

// Chug is a paid mutator transaction binding the contract method 0x9b652df6.
//
// Solidity: function chug() returns(uint256 wad)
func (_LitePsm *LitePsmTransactorSession) Chug() (*types.Transaction, error) {
	return _LitePsm.Contract.Chug(&_LitePsm.TransactOpts)
}

// Deny is a paid mutator transaction binding the contract method 0x9c52a7f1.
//
// Solidity: function deny(address usr) returns()
func (_LitePsm *LitePsmTransactor) Deny(opts *bind.TransactOpts, usr common.Address) (*types.Transaction, error) {
	return _LitePsm.contract.Transact(opts, "deny", usr)
}

// Deny is a paid mutator transaction binding the contract method 0x9c52a7f1.
//
// Solidity: function deny(address usr) returns()
func (_LitePsm *LitePsmSession) Deny(usr common.Address) (*types.Transaction, error) {
	return _LitePsm.Contract.Deny(&_LitePsm.TransactOpts, usr)
}

// Deny is a paid mutator transaction binding the contract method 0x9c52a7f1.
//
// Solidity: function deny(address usr) returns()
func (_LitePsm *LitePsmTransactorSession) Deny(usr common.Address) (*types.Transaction, error) {
	return _LitePsm.Contract.Deny(&_LitePsm.TransactOpts, usr)
}

// Diss is a paid mutator transaction binding the contract method 0x65c4ce7a.
//
// Solidity: function diss(address usr) returns()
func (_LitePsm *LitePsmTransactor) Diss(opts *bind.TransactOpts, usr common.Address) (*types.Transaction, error) {
	return _LitePsm.contract.Transact(opts, "diss", usr)
}

// Diss is a paid mutator transaction binding the contract method 0x65c4ce7a.
//
// Solidity: function diss(address usr) returns()
func (_LitePsm *LitePsmSession) Diss(usr common.Address) (*types.Transaction, error) {
	return _LitePsm.Contract.Diss(&_LitePsm.TransactOpts, usr)
}

// Diss is a paid mutator transaction binding the contract method 0x65c4ce7a.
//
// Solidity: function diss(address usr) returns()
func (_LitePsm *LitePsmTransactorSession) Diss(usr common.Address) (*types.Transaction, error) {
	return _LitePsm.Contract.Diss(&_LitePsm.TransactOpts, usr)
}

// File is a paid mutator transaction binding the contract method 0x29ae8114.
//
// Solidity: function file(bytes32 what, uint256 data) returns()
func (_LitePsm *LitePsmTransactor) File(opts *bind.TransactOpts, what [32]byte, data *big.Int) (*types.Transaction, error) {
	return _LitePsm.contract.Transact(opts, "file", what, data)
}

// File is a paid mutator transaction binding the contract method 0x29ae8114.
//
// Solidity: function file(bytes32 what, uint256 data) returns()
func (_LitePsm *LitePsmSession) File(what [32]byte, data *big.Int) (*types.Transaction, error) {
	return _LitePsm.Contract.File(&_LitePsm.TransactOpts, what, data)
}

// File is a paid mutator transaction binding the contract method 0x29ae8114.
//
// Solidity: function file(bytes32 what, uint256 data) returns()
func (_LitePsm *LitePsmTransactorSession) File(what [32]byte, data *big.Int) (*types.Transaction, error) {
	return _LitePsm.Contract.File(&_LitePsm.TransactOpts, what, data)
}

// File0 is a paid mutator transaction binding the contract method 0xd4e8be83.
//
// Solidity: function file(bytes32 what, address data) returns()
func (_LitePsm *LitePsmTransactor) File0(opts *bind.TransactOpts, what [32]byte, data common.Address) (*types.Transaction, error) {
	return _LitePsm.contract.Transact(opts, "file0", what, data)
}

// File0 is a paid mutator transaction binding the contract method 0xd4e8be83.
//
// Solidity: function file(bytes32 what, address data) returns()
func (_LitePsm *LitePsmSession) File0(what [32]byte, data common.Address) (*types.Transaction, error) {
	return _LitePsm.Contract.File0(&_LitePsm.TransactOpts, what, data)
}

// File0 is a paid mutator transaction binding the contract method 0xd4e8be83.
//
// Solidity: function file(bytes32 what, address data) returns()
func (_LitePsm *LitePsmTransactorSession) File0(what [32]byte, data common.Address) (*types.Transaction, error) {
	return _LitePsm.Contract.File0(&_LitePsm.TransactOpts, what, data)
}

// Fill is a paid mutator transaction binding the contract method 0xd9c55ce1.
//
// Solidity: function fill() returns(uint256 wad)
func (_LitePsm *LitePsmTransactor) Fill(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LitePsm.contract.Transact(opts, "fill")
}

// Fill is a paid mutator transaction binding the contract method 0xd9c55ce1.
//
// Solidity: function fill() returns(uint256 wad)
func (_LitePsm *LitePsmSession) Fill() (*types.Transaction, error) {
	return _LitePsm.Contract.Fill(&_LitePsm.TransactOpts)
}

// Fill is a paid mutator transaction binding the contract method 0xd9c55ce1.
//
// Solidity: function fill() returns(uint256 wad)
func (_LitePsm *LitePsmTransactorSession) Fill() (*types.Transaction, error) {
	return _LitePsm.Contract.Fill(&_LitePsm.TransactOpts)
}

// Kiss is a paid mutator transaction binding the contract method 0xf29c29c4.
//
// Solidity: function kiss(address usr) returns()
func (_LitePsm *LitePsmTransactor) Kiss(opts *bind.TransactOpts, usr common.Address) (*types.Transaction, error) {
	return _LitePsm.contract.Transact(opts, "kiss", usr)
}

// Kiss is a paid mutator transaction binding the contract method 0xf29c29c4.
//
// Solidity: function kiss(address usr) returns()
func (_LitePsm *LitePsmSession) Kiss(usr common.Address) (*types.Transaction, error) {
	return _LitePsm.Contract.Kiss(&_LitePsm.TransactOpts, usr)
}

// Kiss is a paid mutator transaction binding the contract method 0xf29c29c4.
//
// Solidity: function kiss(address usr) returns()
func (_LitePsm *LitePsmTransactorSession) Kiss(usr common.Address) (*types.Transaction, error) {
	return _LitePsm.Contract.Kiss(&_LitePsm.TransactOpts, usr)
}

// Rely is a paid mutator transaction binding the contract method 0x65fae35e.
//
// Solidity: function rely(address usr) returns()
func (_LitePsm *LitePsmTransactor) Rely(opts *bind.TransactOpts, usr common.Address) (*types.Transaction, error) {
	return _LitePsm.contract.Transact(opts, "rely", usr)
}

// Rely is a paid mutator transaction binding the contract method 0x65fae35e.
//
// Solidity: function rely(address usr) returns()
func (_LitePsm *LitePsmSession) Rely(usr common.Address) (*types.Transaction, error) {
	return _LitePsm.Contract.Rely(&_LitePsm.TransactOpts, usr)
}

// Rely is a paid mutator transaction binding the contract method 0x65fae35e.
//
// Solidity: function rely(address usr) returns()
func (_LitePsm *LitePsmTransactorSession) Rely(usr common.Address) (*types.Transaction, error) {
	return _LitePsm.Contract.Rely(&_LitePsm.TransactOpts, usr)
}

// SellGem is a paid mutator transaction binding the contract method 0x95991276.
//
// Solidity: function sellGem(address usr, uint256 gemAmt) returns(uint256 daiOutWad)
func (_LitePsm *LitePsmTransactor) SellGem(opts *bind.TransactOpts, usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _LitePsm.contract.Transact(opts, "sellGem", usr, gemAmt)
}

// SellGem is a paid mutator transaction binding the contract method 0x95991276.
//
// Solidity: function sellGem(address usr, uint256 gemAmt) returns(uint256 daiOutWad)
func (_LitePsm *LitePsmSession) SellGem(usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _LitePsm.Contract.SellGem(&_LitePsm.TransactOpts, usr, gemAmt)
}

// SellGem is a paid mutator transaction binding the contract method 0x95991276.
//
// Solidity: function sellGem(address usr, uint256 gemAmt) returns(uint256 daiOutWad)
func (_LitePsm *LitePsmTransactorSession) SellGem(usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _LitePsm.Contract.SellGem(&_LitePsm.TransactOpts, usr, gemAmt)
}

// SellGemNoFee is a paid mutator transaction binding the contract method 0x86c34f42.
//
// Solidity: function sellGemNoFee(address usr, uint256 gemAmt) returns(uint256 daiOutWad)
func (_LitePsm *LitePsmTransactor) SellGemNoFee(opts *bind.TransactOpts, usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _LitePsm.contract.Transact(opts, "sellGemNoFee", usr, gemAmt)
}

// SellGemNoFee is a paid mutator transaction binding the contract method 0x86c34f42.
//
// Solidity: function sellGemNoFee(address usr, uint256 gemAmt) returns(uint256 daiOutWad)
func (_LitePsm *LitePsmSession) SellGemNoFee(usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _LitePsm.Contract.SellGemNoFee(&_LitePsm.TransactOpts, usr, gemAmt)
}

// SellGemNoFee is a paid mutator transaction binding the contract method 0x86c34f42.
//
// Solidity: function sellGemNoFee(address usr, uint256 gemAmt) returns(uint256 daiOutWad)
func (_LitePsm *LitePsmTransactorSession) SellGemNoFee(usr common.Address, gemAmt *big.Int) (*types.Transaction, error) {
	return _LitePsm.Contract.SellGemNoFee(&_LitePsm.TransactOpts, usr, gemAmt)
}

// Trim is a paid mutator transaction binding the contract method 0x40d9c0e3.
//
// Solidity: function trim() returns(uint256 wad)
func (_LitePsm *LitePsmTransactor) Trim(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LitePsm.contract.Transact(opts, "trim")
}

// Trim is a paid mutator transaction binding the contract method 0x40d9c0e3.
//
// Solidity: function trim() returns(uint256 wad)
func (_LitePsm *LitePsmSession) Trim() (*types.Transaction, error) {
	return _LitePsm.Contract.Trim(&_LitePsm.TransactOpts)
}

// Trim is a paid mutator transaction binding the contract method 0x40d9c0e3.
//
// Solidity: function trim() returns(uint256 wad)
func (_LitePsm *LitePsmTransactorSession) Trim() (*types.Transaction, error) {
	return _LitePsm.Contract.Trim(&_LitePsm.TransactOpts)
}

// LitePsmBuyGemIterator is returned from FilterBuyGem and is used to iterate over the raw logs and unpacked data for BuyGem events raised by the LitePsm contract.
type LitePsmBuyGemIterator struct {
	Event *LitePsmBuyGem // Event containing the contract specifics and raw log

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
func (it *LitePsmBuyGemIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LitePsmBuyGem)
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
		it.Event = new(LitePsmBuyGem)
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
func (it *LitePsmBuyGemIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LitePsmBuyGemIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LitePsmBuyGem represents a BuyGem event raised by the LitePsm contract.
type LitePsmBuyGem struct {
	Owner common.Address
	Value *big.Int
	Fee   *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterBuyGem is a free log retrieval operation binding the contract event 0x085d06ecf4c34b237767a31c0888e121d89546a77f186f1987c6b8715e1a8caa.
//
// Solidity: event BuyGem(address indexed owner, uint256 value, uint256 fee)
func (_LitePsm *LitePsmFilterer) FilterBuyGem(opts *bind.FilterOpts, owner []common.Address) (*LitePsmBuyGemIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _LitePsm.contract.FilterLogs(opts, "BuyGem", ownerRule)
	if err != nil {
		return nil, err
	}
	return &LitePsmBuyGemIterator{contract: _LitePsm.contract, event: "BuyGem", logs: logs, sub: sub}, nil
}

// WatchBuyGem is a free log subscription operation binding the contract event 0x085d06ecf4c34b237767a31c0888e121d89546a77f186f1987c6b8715e1a8caa.
//
// Solidity: event BuyGem(address indexed owner, uint256 value, uint256 fee)
func (_LitePsm *LitePsmFilterer) WatchBuyGem(opts *bind.WatchOpts, sink chan<- *LitePsmBuyGem, owner []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _LitePsm.contract.WatchLogs(opts, "BuyGem", ownerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LitePsmBuyGem)
				if err := _LitePsm.contract.UnpackLog(event, "BuyGem", log); err != nil {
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
func (_LitePsm *LitePsmFilterer) ParseBuyGem(log types.Log) (*LitePsmBuyGem, error) {
	event := new(LitePsmBuyGem)
	if err := _LitePsm.contract.UnpackLog(event, "BuyGem", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LitePsmChugIterator is returned from FilterChug and is used to iterate over the raw logs and unpacked data for Chug events raised by the LitePsm contract.
type LitePsmChugIterator struct {
	Event *LitePsmChug // Event containing the contract specifics and raw log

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
func (it *LitePsmChugIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LitePsmChug)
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
		it.Event = new(LitePsmChug)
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
func (it *LitePsmChugIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LitePsmChugIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LitePsmChug represents a Chug event raised by the LitePsm contract.
type LitePsmChug struct {
	Wad *big.Int
	Raw types.Log // Blockchain specific contextual infos
}

// FilterChug is a free log retrieval operation binding the contract event 0xbaf40fa9da797753c7837b8bae01a8ee6009597a3de9665c6fdf70e870664993.
//
// Solidity: event Chug(uint256 wad)
func (_LitePsm *LitePsmFilterer) FilterChug(opts *bind.FilterOpts) (*LitePsmChugIterator, error) {

	logs, sub, err := _LitePsm.contract.FilterLogs(opts, "Chug")
	if err != nil {
		return nil, err
	}
	return &LitePsmChugIterator{contract: _LitePsm.contract, event: "Chug", logs: logs, sub: sub}, nil
}

// WatchChug is a free log subscription operation binding the contract event 0xbaf40fa9da797753c7837b8bae01a8ee6009597a3de9665c6fdf70e870664993.
//
// Solidity: event Chug(uint256 wad)
func (_LitePsm *LitePsmFilterer) WatchChug(opts *bind.WatchOpts, sink chan<- *LitePsmChug) (event.Subscription, error) {

	logs, sub, err := _LitePsm.contract.WatchLogs(opts, "Chug")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LitePsmChug)
				if err := _LitePsm.contract.UnpackLog(event, "Chug", log); err != nil {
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
func (_LitePsm *LitePsmFilterer) ParseChug(log types.Log) (*LitePsmChug, error) {
	event := new(LitePsmChug)
	if err := _LitePsm.contract.UnpackLog(event, "Chug", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LitePsmDenyIterator is returned from FilterDeny and is used to iterate over the raw logs and unpacked data for Deny events raised by the LitePsm contract.
type LitePsmDenyIterator struct {
	Event *LitePsmDeny // Event containing the contract specifics and raw log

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
func (it *LitePsmDenyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LitePsmDeny)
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
		it.Event = new(LitePsmDeny)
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
func (it *LitePsmDenyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LitePsmDenyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LitePsmDeny represents a Deny event raised by the LitePsm contract.
type LitePsmDeny struct {
	Usr common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterDeny is a free log retrieval operation binding the contract event 0x184450df2e323acec0ed3b5c7531b81f9b4cdef7914dfd4c0a4317416bb5251b.
//
// Solidity: event Deny(address indexed usr)
func (_LitePsm *LitePsmFilterer) FilterDeny(opts *bind.FilterOpts, usr []common.Address) (*LitePsmDenyIterator, error) {

	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _LitePsm.contract.FilterLogs(opts, "Deny", usrRule)
	if err != nil {
		return nil, err
	}
	return &LitePsmDenyIterator{contract: _LitePsm.contract, event: "Deny", logs: logs, sub: sub}, nil
}

// WatchDeny is a free log subscription operation binding the contract event 0x184450df2e323acec0ed3b5c7531b81f9b4cdef7914dfd4c0a4317416bb5251b.
//
// Solidity: event Deny(address indexed usr)
func (_LitePsm *LitePsmFilterer) WatchDeny(opts *bind.WatchOpts, sink chan<- *LitePsmDeny, usr []common.Address) (event.Subscription, error) {

	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _LitePsm.contract.WatchLogs(opts, "Deny", usrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LitePsmDeny)
				if err := _LitePsm.contract.UnpackLog(event, "Deny", log); err != nil {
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
func (_LitePsm *LitePsmFilterer) ParseDeny(log types.Log) (*LitePsmDeny, error) {
	event := new(LitePsmDeny)
	if err := _LitePsm.contract.UnpackLog(event, "Deny", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LitePsmDissIterator is returned from FilterDiss and is used to iterate over the raw logs and unpacked data for Diss events raised by the LitePsm contract.
type LitePsmDissIterator struct {
	Event *LitePsmDiss // Event containing the contract specifics and raw log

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
func (it *LitePsmDissIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LitePsmDiss)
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
		it.Event = new(LitePsmDiss)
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
func (it *LitePsmDissIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LitePsmDissIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LitePsmDiss represents a Diss event raised by the LitePsm contract.
type LitePsmDiss struct {
	Usr common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterDiss is a free log retrieval operation binding the contract event 0x12fdafd291eb287a54e3416070923d22aa5072f5ee04c4fb8361615e7508a37c.
//
// Solidity: event Diss(address indexed usr)
func (_LitePsm *LitePsmFilterer) FilterDiss(opts *bind.FilterOpts, usr []common.Address) (*LitePsmDissIterator, error) {

	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _LitePsm.contract.FilterLogs(opts, "Diss", usrRule)
	if err != nil {
		return nil, err
	}
	return &LitePsmDissIterator{contract: _LitePsm.contract, event: "Diss", logs: logs, sub: sub}, nil
}

// WatchDiss is a free log subscription operation binding the contract event 0x12fdafd291eb287a54e3416070923d22aa5072f5ee04c4fb8361615e7508a37c.
//
// Solidity: event Diss(address indexed usr)
func (_LitePsm *LitePsmFilterer) WatchDiss(opts *bind.WatchOpts, sink chan<- *LitePsmDiss, usr []common.Address) (event.Subscription, error) {

	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _LitePsm.contract.WatchLogs(opts, "Diss", usrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LitePsmDiss)
				if err := _LitePsm.contract.UnpackLog(event, "Diss", log); err != nil {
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
func (_LitePsm *LitePsmFilterer) ParseDiss(log types.Log) (*LitePsmDiss, error) {
	event := new(LitePsmDiss)
	if err := _LitePsm.contract.UnpackLog(event, "Diss", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LitePsmFileIterator is returned from FilterFile and is used to iterate over the raw logs and unpacked data for File events raised by the LitePsm contract.
type LitePsmFileIterator struct {
	Event *LitePsmFile // Event containing the contract specifics and raw log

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
func (it *LitePsmFileIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LitePsmFile)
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
		it.Event = new(LitePsmFile)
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
func (it *LitePsmFileIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LitePsmFileIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LitePsmFile represents a File event raised by the LitePsm contract.
type LitePsmFile struct {
	What [32]byte
	Data common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterFile is a free log retrieval operation binding the contract event 0x8fef588b5fc1afbf5b2f06c1a435d513f208da2e6704c3d8f0e0ec91167066ba.
//
// Solidity: event File(bytes32 indexed what, address data)
func (_LitePsm *LitePsmFilterer) FilterFile(opts *bind.FilterOpts, what [][32]byte) (*LitePsmFileIterator, error) {

	var whatRule []interface{}
	for _, whatItem := range what {
		whatRule = append(whatRule, whatItem)
	}

	logs, sub, err := _LitePsm.contract.FilterLogs(opts, "File", whatRule)
	if err != nil {
		return nil, err
	}
	return &LitePsmFileIterator{contract: _LitePsm.contract, event: "File", logs: logs, sub: sub}, nil
}

// WatchFile is a free log subscription operation binding the contract event 0x8fef588b5fc1afbf5b2f06c1a435d513f208da2e6704c3d8f0e0ec91167066ba.
//
// Solidity: event File(bytes32 indexed what, address data)
func (_LitePsm *LitePsmFilterer) WatchFile(opts *bind.WatchOpts, sink chan<- *LitePsmFile, what [][32]byte) (event.Subscription, error) {

	var whatRule []interface{}
	for _, whatItem := range what {
		whatRule = append(whatRule, whatItem)
	}

	logs, sub, err := _LitePsm.contract.WatchLogs(opts, "File", whatRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LitePsmFile)
				if err := _LitePsm.contract.UnpackLog(event, "File", log); err != nil {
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
func (_LitePsm *LitePsmFilterer) ParseFile(log types.Log) (*LitePsmFile, error) {
	event := new(LitePsmFile)
	if err := _LitePsm.contract.UnpackLog(event, "File", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LitePsmFile0Iterator is returned from FilterFile0 and is used to iterate over the raw logs and unpacked data for File0 events raised by the LitePsm contract.
type LitePsmFile0Iterator struct {
	Event *LitePsmFile0 // Event containing the contract specifics and raw log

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
func (it *LitePsmFile0Iterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LitePsmFile0)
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
		it.Event = new(LitePsmFile0)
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
func (it *LitePsmFile0Iterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LitePsmFile0Iterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LitePsmFile0 represents a File0 event raised by the LitePsm contract.
type LitePsmFile0 struct {
	What [32]byte
	Data *big.Int
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterFile0 is a free log retrieval operation binding the contract event 0xe986e40cc8c151830d4f61050f4fb2e4add8567caad2d5f5496f9158e91fe4c7.
//
// Solidity: event File(bytes32 indexed what, uint256 data)
func (_LitePsm *LitePsmFilterer) FilterFile0(opts *bind.FilterOpts, what [][32]byte) (*LitePsmFile0Iterator, error) {

	var whatRule []interface{}
	for _, whatItem := range what {
		whatRule = append(whatRule, whatItem)
	}

	logs, sub, err := _LitePsm.contract.FilterLogs(opts, "File0", whatRule)
	if err != nil {
		return nil, err
	}
	return &LitePsmFile0Iterator{contract: _LitePsm.contract, event: "File0", logs: logs, sub: sub}, nil
}

// WatchFile0 is a free log subscription operation binding the contract event 0xe986e40cc8c151830d4f61050f4fb2e4add8567caad2d5f5496f9158e91fe4c7.
//
// Solidity: event File(bytes32 indexed what, uint256 data)
func (_LitePsm *LitePsmFilterer) WatchFile0(opts *bind.WatchOpts, sink chan<- *LitePsmFile0, what [][32]byte) (event.Subscription, error) {

	var whatRule []interface{}
	for _, whatItem := range what {
		whatRule = append(whatRule, whatItem)
	}

	logs, sub, err := _LitePsm.contract.WatchLogs(opts, "File0", whatRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LitePsmFile0)
				if err := _LitePsm.contract.UnpackLog(event, "File0", log); err != nil {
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
func (_LitePsm *LitePsmFilterer) ParseFile0(log types.Log) (*LitePsmFile0, error) {
	event := new(LitePsmFile0)
	if err := _LitePsm.contract.UnpackLog(event, "File0", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LitePsmFillIterator is returned from FilterFill and is used to iterate over the raw logs and unpacked data for Fill events raised by the LitePsm contract.
type LitePsmFillIterator struct {
	Event *LitePsmFill // Event containing the contract specifics and raw log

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
func (it *LitePsmFillIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LitePsmFill)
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
		it.Event = new(LitePsmFill)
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
func (it *LitePsmFillIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LitePsmFillIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LitePsmFill represents a Fill event raised by the LitePsm contract.
type LitePsmFill struct {
	Wad *big.Int
	Raw types.Log // Blockchain specific contextual infos
}

// FilterFill is a free log retrieval operation binding the contract event 0x1293e04cd381a7d781bab7dbc1f14f587c30b893b53af97e704717cc02a10254.
//
// Solidity: event Fill(uint256 wad)
func (_LitePsm *LitePsmFilterer) FilterFill(opts *bind.FilterOpts) (*LitePsmFillIterator, error) {

	logs, sub, err := _LitePsm.contract.FilterLogs(opts, "Fill")
	if err != nil {
		return nil, err
	}
	return &LitePsmFillIterator{contract: _LitePsm.contract, event: "Fill", logs: logs, sub: sub}, nil
}

// WatchFill is a free log subscription operation binding the contract event 0x1293e04cd381a7d781bab7dbc1f14f587c30b893b53af97e704717cc02a10254.
//
// Solidity: event Fill(uint256 wad)
func (_LitePsm *LitePsmFilterer) WatchFill(opts *bind.WatchOpts, sink chan<- *LitePsmFill) (event.Subscription, error) {

	logs, sub, err := _LitePsm.contract.WatchLogs(opts, "Fill")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LitePsmFill)
				if err := _LitePsm.contract.UnpackLog(event, "Fill", log); err != nil {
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
func (_LitePsm *LitePsmFilterer) ParseFill(log types.Log) (*LitePsmFill, error) {
	event := new(LitePsmFill)
	if err := _LitePsm.contract.UnpackLog(event, "Fill", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LitePsmKissIterator is returned from FilterKiss and is used to iterate over the raw logs and unpacked data for Kiss events raised by the LitePsm contract.
type LitePsmKissIterator struct {
	Event *LitePsmKiss // Event containing the contract specifics and raw log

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
func (it *LitePsmKissIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LitePsmKiss)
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
		it.Event = new(LitePsmKiss)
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
func (it *LitePsmKissIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LitePsmKissIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LitePsmKiss represents a Kiss event raised by the LitePsm contract.
type LitePsmKiss struct {
	Usr common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterKiss is a free log retrieval operation binding the contract event 0x6ffc0fabf0709270e42087e84a3bfc36041d3b281266d04ae1962185092fb244.
//
// Solidity: event Kiss(address indexed usr)
func (_LitePsm *LitePsmFilterer) FilterKiss(opts *bind.FilterOpts, usr []common.Address) (*LitePsmKissIterator, error) {

	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _LitePsm.contract.FilterLogs(opts, "Kiss", usrRule)
	if err != nil {
		return nil, err
	}
	return &LitePsmKissIterator{contract: _LitePsm.contract, event: "Kiss", logs: logs, sub: sub}, nil
}

// WatchKiss is a free log subscription operation binding the contract event 0x6ffc0fabf0709270e42087e84a3bfc36041d3b281266d04ae1962185092fb244.
//
// Solidity: event Kiss(address indexed usr)
func (_LitePsm *LitePsmFilterer) WatchKiss(opts *bind.WatchOpts, sink chan<- *LitePsmKiss, usr []common.Address) (event.Subscription, error) {

	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _LitePsm.contract.WatchLogs(opts, "Kiss", usrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LitePsmKiss)
				if err := _LitePsm.contract.UnpackLog(event, "Kiss", log); err != nil {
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
func (_LitePsm *LitePsmFilterer) ParseKiss(log types.Log) (*LitePsmKiss, error) {
	event := new(LitePsmKiss)
	if err := _LitePsm.contract.UnpackLog(event, "Kiss", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LitePsmRelyIterator is returned from FilterRely and is used to iterate over the raw logs and unpacked data for Rely events raised by the LitePsm contract.
type LitePsmRelyIterator struct {
	Event *LitePsmRely // Event containing the contract specifics and raw log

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
func (it *LitePsmRelyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LitePsmRely)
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
		it.Event = new(LitePsmRely)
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
func (it *LitePsmRelyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LitePsmRelyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LitePsmRely represents a Rely event raised by the LitePsm contract.
type LitePsmRely struct {
	Usr common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterRely is a free log retrieval operation binding the contract event 0xdd0e34038ac38b2a1ce960229778ac48a8719bc900b6c4f8d0475c6e8b385a60.
//
// Solidity: event Rely(address indexed usr)
func (_LitePsm *LitePsmFilterer) FilterRely(opts *bind.FilterOpts, usr []common.Address) (*LitePsmRelyIterator, error) {

	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _LitePsm.contract.FilterLogs(opts, "Rely", usrRule)
	if err != nil {
		return nil, err
	}
	return &LitePsmRelyIterator{contract: _LitePsm.contract, event: "Rely", logs: logs, sub: sub}, nil
}

// WatchRely is a free log subscription operation binding the contract event 0xdd0e34038ac38b2a1ce960229778ac48a8719bc900b6c4f8d0475c6e8b385a60.
//
// Solidity: event Rely(address indexed usr)
func (_LitePsm *LitePsmFilterer) WatchRely(opts *bind.WatchOpts, sink chan<- *LitePsmRely, usr []common.Address) (event.Subscription, error) {

	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _LitePsm.contract.WatchLogs(opts, "Rely", usrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LitePsmRely)
				if err := _LitePsm.contract.UnpackLog(event, "Rely", log); err != nil {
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
func (_LitePsm *LitePsmFilterer) ParseRely(log types.Log) (*LitePsmRely, error) {
	event := new(LitePsmRely)
	if err := _LitePsm.contract.UnpackLog(event, "Rely", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LitePsmSellGemIterator is returned from FilterSellGem and is used to iterate over the raw logs and unpacked data for SellGem events raised by the LitePsm contract.
type LitePsmSellGemIterator struct {
	Event *LitePsmSellGem // Event containing the contract specifics and raw log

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
func (it *LitePsmSellGemIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LitePsmSellGem)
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
		it.Event = new(LitePsmSellGem)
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
func (it *LitePsmSellGemIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LitePsmSellGemIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LitePsmSellGem represents a SellGem event raised by the LitePsm contract.
type LitePsmSellGem struct {
	Owner common.Address
	Value *big.Int
	Fee   *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterSellGem is a free log retrieval operation binding the contract event 0xef75f5a47cc9a929968796ceb84f19e7541617b4577f2c228ea95200e1572081.
//
// Solidity: event SellGem(address indexed owner, uint256 value, uint256 fee)
func (_LitePsm *LitePsmFilterer) FilterSellGem(opts *bind.FilterOpts, owner []common.Address) (*LitePsmSellGemIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _LitePsm.contract.FilterLogs(opts, "SellGem", ownerRule)
	if err != nil {
		return nil, err
	}
	return &LitePsmSellGemIterator{contract: _LitePsm.contract, event: "SellGem", logs: logs, sub: sub}, nil
}

// WatchSellGem is a free log subscription operation binding the contract event 0xef75f5a47cc9a929968796ceb84f19e7541617b4577f2c228ea95200e1572081.
//
// Solidity: event SellGem(address indexed owner, uint256 value, uint256 fee)
func (_LitePsm *LitePsmFilterer) WatchSellGem(opts *bind.WatchOpts, sink chan<- *LitePsmSellGem, owner []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _LitePsm.contract.WatchLogs(opts, "SellGem", ownerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LitePsmSellGem)
				if err := _LitePsm.contract.UnpackLog(event, "SellGem", log); err != nil {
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
func (_LitePsm *LitePsmFilterer) ParseSellGem(log types.Log) (*LitePsmSellGem, error) {
	event := new(LitePsmSellGem)
	if err := _LitePsm.contract.UnpackLog(event, "SellGem", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LitePsmTrimIterator is returned from FilterTrim and is used to iterate over the raw logs and unpacked data for Trim events raised by the LitePsm contract.
type LitePsmTrimIterator struct {
	Event *LitePsmTrim // Event containing the contract specifics and raw log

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
func (it *LitePsmTrimIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LitePsmTrim)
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
		it.Event = new(LitePsmTrim)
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
func (it *LitePsmTrimIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LitePsmTrimIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LitePsmTrim represents a Trim event raised by the LitePsm contract.
type LitePsmTrim struct {
	Wad *big.Int
	Raw types.Log // Blockchain specific contextual infos
}

// FilterTrim is a free log retrieval operation binding the contract event 0xc73c16902381a37c21b07e127e3d0c092955b9fedb2b23e7e9b91ca527545ae6.
//
// Solidity: event Trim(uint256 wad)
func (_LitePsm *LitePsmFilterer) FilterTrim(opts *bind.FilterOpts) (*LitePsmTrimIterator, error) {

	logs, sub, err := _LitePsm.contract.FilterLogs(opts, "Trim")
	if err != nil {
		return nil, err
	}
	return &LitePsmTrimIterator{contract: _LitePsm.contract, event: "Trim", logs: logs, sub: sub}, nil
}

// WatchTrim is a free log subscription operation binding the contract event 0xc73c16902381a37c21b07e127e3d0c092955b9fedb2b23e7e9b91ca527545ae6.
//
// Solidity: event Trim(uint256 wad)
func (_LitePsm *LitePsmFilterer) WatchTrim(opts *bind.WatchOpts, sink chan<- *LitePsmTrim) (event.Subscription, error) {

	logs, sub, err := _LitePsm.contract.WatchLogs(opts, "Trim")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LitePsmTrim)
				if err := _LitePsm.contract.UnpackLog(event, "Trim", log); err != nil {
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
func (_LitePsm *LitePsmFilterer) ParseTrim(log types.Log) (*LitePsmTrim, error) {
	event := new(LitePsmTrim)
	if err := _LitePsm.contract.UnpackLog(event, "Trim", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
