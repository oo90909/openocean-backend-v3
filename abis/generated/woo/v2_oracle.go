// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package woo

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

// IWooracleV22State is an auto generated low-level Go binding around an user-defined struct.
type IWooracleV22State struct {
	Price      *big.Int
	Spread     uint64
	Coeff      uint64
	WoFeasible bool
}

// WooracleV2MetaData contains all meta data concerning the WooracleV2 contract.
var WooracleV2MetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"stateMutability\":\"nonpayable\",\"type\":\"fallback\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"name\":\"basesMap\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"bound\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"clOracles\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"oracle\",\"type\":\"address\"},{\"internalType\":\"uint8\",\"name\":\"decimal\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"cloPreferred\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_base\",\"type\":\"address\"}],\"name\":\"cloPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"refPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"refTimestamp\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"_id\",\"type\":\"uint8\"}],\"name\":\"getBase\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"stuckToken\",\"type\":\"address\"}],\"name\":\"inCaseTokenGotStuck\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"infos\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"price\",\"type\":\"uint128\"},{\"internalType\":\"uint64\",\"name\":\"coeff\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"spread\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"isAdmin\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"isGuardian\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_base\",\"type\":\"address\"}],\"name\":\"isWoFeasible\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_base\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"_price\",\"type\":\"uint128\"},{\"internalType\":\"uint256\",\"name\":\"_ts\",\"type\":\"uint256\"}],\"name\":\"postPrice\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_base\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"_price\",\"type\":\"uint128\"}],\"name\":\"postPrice\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_bases\",\"type\":\"address[]\"},{\"internalType\":\"uint128[]\",\"name\":\"_prices\",\"type\":\"uint128[]\"},{\"internalType\":\"uint256\",\"name\":\"_ts\",\"type\":\"uint256\"}],\"name\":\"postPriceList\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_base\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"_price\",\"type\":\"uint128\"},{\"internalType\":\"uint64\",\"name\":\"_spread\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"_coeff\",\"type\":\"uint64\"},{\"internalType\":\"uint256\",\"name\":\"_ts\",\"type\":\"uint256\"}],\"name\":\"postState\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_base\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"_price\",\"type\":\"uint128\"},{\"internalType\":\"uint64\",\"name\":\"_spread\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"_coeff\",\"type\":\"uint64\"}],\"name\":\"postState\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_bases\",\"type\":\"address[]\"},{\"internalType\":\"uint128[]\",\"name\":\"_prices\",\"type\":\"uint128[]\"},{\"internalType\":\"uint64[]\",\"name\":\"_spreads\",\"type\":\"uint64[]\"},{\"internalType\":\"uint64[]\",\"name\":\"_coeffs\",\"type\":\"uint64[]\"},{\"internalType\":\"uint256\",\"name\":\"_ts\",\"type\":\"uint256\"}],\"name\":\"postStateList\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_base\",\"type\":\"address\"}],\"name\":\"price\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"priceOut\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"feasible\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"priceRanges\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"min\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"max\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"quoteToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_addr\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_flag\",\"type\":\"bool\"}],\"name\":\"setAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"_id\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"_base\",\"type\":\"address\"}],\"name\":\"setBase\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"_bound\",\"type\":\"uint64\"}],\"name\":\"setBound\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_oracle\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_cloPreferred\",\"type\":\"bool\"}],\"name\":\"setCLOracle\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_cloPreferred\",\"type\":\"bool\"}],\"name\":\"setCloPreferred\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_addr\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_flag\",\"type\":\"bool\"}],\"name\":\"setGuardian\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_quote\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_oracle\",\"type\":\"address\"}],\"name\":\"setQuoteToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_base\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"_min\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"_max\",\"type\":\"uint128\"}],\"name\":\"setRange\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_staleDuration\",\"type\":\"uint256\"}],\"name\":\"setStaleDuration\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_wooPP\",\"type\":\"address\"}],\"name\":\"setWooPP\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"staleDuration\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_base\",\"type\":\"address\"}],\"name\":\"state\",\"outputs\":[{\"components\":[{\"internalType\":\"uint128\",\"name\":\"price\",\"type\":\"uint128\"},{\"internalType\":\"uint64\",\"name\":\"spread\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"coeff\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"woFeasible\",\"type\":\"bool\"}],\"internalType\":\"structIWooracleV2_2.State\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"timestamp\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_base\",\"type\":\"address\"}],\"name\":\"woState\",\"outputs\":[{\"components\":[{\"internalType\":\"uint128\",\"name\":\"price\",\"type\":\"uint128\"},{\"internalType\":\"uint64\",\"name\":\"spread\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"coeff\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"woFeasible\",\"type\":\"bool\"}],\"internalType\":\"structIWooracleV2_2.State\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"wooPP\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// WooracleV2ABI is the input ABI used to generate the binding from.
// Deprecated: Use WooracleV2MetaData.ABI instead.
var WooracleV2ABI = WooracleV2MetaData.ABI

// WooracleV2 is an auto generated Go binding around an Ethereum contract.
type WooracleV2 struct {
	WooracleV2Caller     // Read-only binding to the contract
	WooracleV2Transactor // Write-only binding to the contract
	WooracleV2Filterer   // Log filterer for contract events
}

// WooracleV2Caller is an auto generated read-only Go binding around an Ethereum contract.
type WooracleV2Caller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WooracleV2Transactor is an auto generated write-only Go binding around an Ethereum contract.
type WooracleV2Transactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WooracleV2Filterer is an auto generated log filtering Go binding around an Ethereum contract events.
type WooracleV2Filterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WooracleV2Session is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type WooracleV2Session struct {
	Contract     *WooracleV2       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// WooracleV2CallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type WooracleV2CallerSession struct {
	Contract *WooracleV2Caller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// WooracleV2TransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type WooracleV2TransactorSession struct {
	Contract     *WooracleV2Transactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// WooracleV2Raw is an auto generated low-level Go binding around an Ethereum contract.
type WooracleV2Raw struct {
	Contract *WooracleV2 // Generic contract binding to access the raw methods on
}

// WooracleV2CallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type WooracleV2CallerRaw struct {
	Contract *WooracleV2Caller // Generic read-only contract binding to access the raw methods on
}

// WooracleV2TransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type WooracleV2TransactorRaw struct {
	Contract *WooracleV2Transactor // Generic write-only contract binding to access the raw methods on
}

// NewWooracleV2 creates a new instance of WooracleV2, bound to a specific deployed contract.
func NewWooracleV2(address common.Address, backend bind.ContractBackend) (*WooracleV2, error) {
	contract, err := bindWooracleV2(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &WooracleV2{WooracleV2Caller: WooracleV2Caller{contract: contract}, WooracleV2Transactor: WooracleV2Transactor{contract: contract}, WooracleV2Filterer: WooracleV2Filterer{contract: contract}}, nil
}

// NewWooracleV2Caller creates a new read-only instance of WooracleV2, bound to a specific deployed contract.
func NewWooracleV2Caller(address common.Address, caller bind.ContractCaller) (*WooracleV2Caller, error) {
	contract, err := bindWooracleV2(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &WooracleV2Caller{contract: contract}, nil
}

// NewWooracleV2Transactor creates a new write-only instance of WooracleV2, bound to a specific deployed contract.
func NewWooracleV2Transactor(address common.Address, transactor bind.ContractTransactor) (*WooracleV2Transactor, error) {
	contract, err := bindWooracleV2(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &WooracleV2Transactor{contract: contract}, nil
}

// NewWooracleV2Filterer creates a new log filterer instance of WooracleV2, bound to a specific deployed contract.
func NewWooracleV2Filterer(address common.Address, filterer bind.ContractFilterer) (*WooracleV2Filterer, error) {
	contract, err := bindWooracleV2(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &WooracleV2Filterer{contract: contract}, nil
}

// bindWooracleV2 binds a generic wrapper to an already deployed contract.
func bindWooracleV2(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := WooracleV2MetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_WooracleV2 *WooracleV2Raw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _WooracleV2.Contract.WooracleV2Caller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_WooracleV2 *WooracleV2Raw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WooracleV2.Contract.WooracleV2Transactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_WooracleV2 *WooracleV2Raw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _WooracleV2.Contract.WooracleV2Transactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_WooracleV2 *WooracleV2CallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _WooracleV2.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_WooracleV2 *WooracleV2TransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WooracleV2.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_WooracleV2 *WooracleV2TransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _WooracleV2.Contract.contract.Transact(opts, method, params...)
}

// BasesMap is a free data retrieval call binding the contract method 0xe52d06ab.
//
// Solidity: function basesMap(uint8 ) view returns(address)
func (_WooracleV2 *WooracleV2Caller) BasesMap(opts *bind.CallOpts, arg0 uint8) (common.Address, error) {
	var out []interface{}
	err := _WooracleV2.contract.Call(opts, &out, "basesMap", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BasesMap is a free data retrieval call binding the contract method 0xe52d06ab.
//
// Solidity: function basesMap(uint8 ) view returns(address)
func (_WooracleV2 *WooracleV2Session) BasesMap(arg0 uint8) (common.Address, error) {
	return _WooracleV2.Contract.BasesMap(&_WooracleV2.CallOpts, arg0)
}

// BasesMap is a free data retrieval call binding the contract method 0xe52d06ab.
//
// Solidity: function basesMap(uint8 ) view returns(address)
func (_WooracleV2 *WooracleV2CallerSession) BasesMap(arg0 uint8) (common.Address, error) {
	return _WooracleV2.Contract.BasesMap(&_WooracleV2.CallOpts, arg0)
}

// Bound is a free data retrieval call binding the contract method 0xbe4df7d6.
//
// Solidity: function bound() view returns(uint64)
func (_WooracleV2 *WooracleV2Caller) Bound(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _WooracleV2.contract.Call(opts, &out, "bound")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// Bound is a free data retrieval call binding the contract method 0xbe4df7d6.
//
// Solidity: function bound() view returns(uint64)
func (_WooracleV2 *WooracleV2Session) Bound() (uint64, error) {
	return _WooracleV2.Contract.Bound(&_WooracleV2.CallOpts)
}

// Bound is a free data retrieval call binding the contract method 0xbe4df7d6.
//
// Solidity: function bound() view returns(uint64)
func (_WooracleV2 *WooracleV2CallerSession) Bound() (uint64, error) {
	return _WooracleV2.Contract.Bound(&_WooracleV2.CallOpts)
}

// ClOracles is a free data retrieval call binding the contract method 0xf2030e73.
//
// Solidity: function clOracles(address ) view returns(address oracle, uint8 decimal, bool cloPreferred)
func (_WooracleV2 *WooracleV2Caller) ClOracles(opts *bind.CallOpts, arg0 common.Address) (struct {
	Oracle       common.Address
	Decimal      uint8
	CloPreferred bool
}, error) {
	var out []interface{}
	err := _WooracleV2.contract.Call(opts, &out, "clOracles", arg0)

	outstruct := new(struct {
		Oracle       common.Address
		Decimal      uint8
		CloPreferred bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Oracle = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Decimal = *abi.ConvertType(out[1], new(uint8)).(*uint8)
	outstruct.CloPreferred = *abi.ConvertType(out[2], new(bool)).(*bool)

	return *outstruct, err

}

// ClOracles is a free data retrieval call binding the contract method 0xf2030e73.
//
// Solidity: function clOracles(address ) view returns(address oracle, uint8 decimal, bool cloPreferred)
func (_WooracleV2 *WooracleV2Session) ClOracles(arg0 common.Address) (struct {
	Oracle       common.Address
	Decimal      uint8
	CloPreferred bool
}, error) {
	return _WooracleV2.Contract.ClOracles(&_WooracleV2.CallOpts, arg0)
}

// ClOracles is a free data retrieval call binding the contract method 0xf2030e73.
//
// Solidity: function clOracles(address ) view returns(address oracle, uint8 decimal, bool cloPreferred)
func (_WooracleV2 *WooracleV2CallerSession) ClOracles(arg0 common.Address) (struct {
	Oracle       common.Address
	Decimal      uint8
	CloPreferred bool
}, error) {
	return _WooracleV2.Contract.ClOracles(&_WooracleV2.CallOpts, arg0)
}

// CloPrice is a free data retrieval call binding the contract method 0x0b7841f5.
//
// Solidity: function cloPrice(address _base) view returns(uint256 refPrice, uint256 refTimestamp)
func (_WooracleV2 *WooracleV2Caller) CloPrice(opts *bind.CallOpts, _base common.Address) (struct {
	RefPrice     *big.Int
	RefTimestamp *big.Int
}, error) {
	var out []interface{}
	err := _WooracleV2.contract.Call(opts, &out, "cloPrice", _base)

	outstruct := new(struct {
		RefPrice     *big.Int
		RefTimestamp *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.RefPrice = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.RefTimestamp = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// CloPrice is a free data retrieval call binding the contract method 0x0b7841f5.
//
// Solidity: function cloPrice(address _base) view returns(uint256 refPrice, uint256 refTimestamp)
func (_WooracleV2 *WooracleV2Session) CloPrice(_base common.Address) (struct {
	RefPrice     *big.Int
	RefTimestamp *big.Int
}, error) {
	return _WooracleV2.Contract.CloPrice(&_WooracleV2.CallOpts, _base)
}

// CloPrice is a free data retrieval call binding the contract method 0x0b7841f5.
//
// Solidity: function cloPrice(address _base) view returns(uint256 refPrice, uint256 refTimestamp)
func (_WooracleV2 *WooracleV2CallerSession) CloPrice(_base common.Address) (struct {
	RefPrice     *big.Int
	RefTimestamp *big.Int
}, error) {
	return _WooracleV2.Contract.CloPrice(&_WooracleV2.CallOpts, _base)
}

// Decimals is a free data retrieval call binding the contract method 0xd449a832.
//
// Solidity: function decimals(address ) pure returns(uint8)
func (_WooracleV2 *WooracleV2Caller) Decimals(opts *bind.CallOpts, arg0 common.Address) (uint8, error) {
	var out []interface{}
	err := _WooracleV2.contract.Call(opts, &out, "decimals", arg0)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0xd449a832.
//
// Solidity: function decimals(address ) pure returns(uint8)
func (_WooracleV2 *WooracleV2Session) Decimals(arg0 common.Address) (uint8, error) {
	return _WooracleV2.Contract.Decimals(&_WooracleV2.CallOpts, arg0)
}

// Decimals is a free data retrieval call binding the contract method 0xd449a832.
//
// Solidity: function decimals(address ) pure returns(uint8)
func (_WooracleV2 *WooracleV2CallerSession) Decimals(arg0 common.Address) (uint8, error) {
	return _WooracleV2.Contract.Decimals(&_WooracleV2.CallOpts, arg0)
}

// GetBase is a free data retrieval call binding the contract method 0x5ab2566c.
//
// Solidity: function getBase(uint8 _id) view returns(address)
func (_WooracleV2 *WooracleV2Caller) GetBase(opts *bind.CallOpts, _id uint8) (common.Address, error) {
	var out []interface{}
	err := _WooracleV2.contract.Call(opts, &out, "getBase", _id)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetBase is a free data retrieval call binding the contract method 0x5ab2566c.
//
// Solidity: function getBase(uint8 _id) view returns(address)
func (_WooracleV2 *WooracleV2Session) GetBase(_id uint8) (common.Address, error) {
	return _WooracleV2.Contract.GetBase(&_WooracleV2.CallOpts, _id)
}

// GetBase is a free data retrieval call binding the contract method 0x5ab2566c.
//
// Solidity: function getBase(uint8 _id) view returns(address)
func (_WooracleV2 *WooracleV2CallerSession) GetBase(_id uint8) (common.Address, error) {
	return _WooracleV2.Contract.GetBase(&_WooracleV2.CallOpts, _id)
}

// Infos is a free data retrieval call binding the contract method 0xc6ddb642.
//
// Solidity: function infos(address ) view returns(uint128 price, uint64 coeff, uint64 spread)
func (_WooracleV2 *WooracleV2Caller) Infos(opts *bind.CallOpts, arg0 common.Address) (struct {
	Price  *big.Int
	Coeff  uint64
	Spread uint64
}, error) {
	var out []interface{}
	err := _WooracleV2.contract.Call(opts, &out, "infos", arg0)

	outstruct := new(struct {
		Price  *big.Int
		Coeff  uint64
		Spread uint64
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Price = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Coeff = *abi.ConvertType(out[1], new(uint64)).(*uint64)
	outstruct.Spread = *abi.ConvertType(out[2], new(uint64)).(*uint64)

	return *outstruct, err

}

// Infos is a free data retrieval call binding the contract method 0xc6ddb642.
//
// Solidity: function infos(address ) view returns(uint128 price, uint64 coeff, uint64 spread)
func (_WooracleV2 *WooracleV2Session) Infos(arg0 common.Address) (struct {
	Price  *big.Int
	Coeff  uint64
	Spread uint64
}, error) {
	return _WooracleV2.Contract.Infos(&_WooracleV2.CallOpts, arg0)
}

// Infos is a free data retrieval call binding the contract method 0xc6ddb642.
//
// Solidity: function infos(address ) view returns(uint128 price, uint64 coeff, uint64 spread)
func (_WooracleV2 *WooracleV2CallerSession) Infos(arg0 common.Address) (struct {
	Price  *big.Int
	Coeff  uint64
	Spread uint64
}, error) {
	return _WooracleV2.Contract.Infos(&_WooracleV2.CallOpts, arg0)
}

// IsAdmin is a free data retrieval call binding the contract method 0x24d7806c.
//
// Solidity: function isAdmin(address ) view returns(bool)
func (_WooracleV2 *WooracleV2Caller) IsAdmin(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _WooracleV2.contract.Call(opts, &out, "isAdmin", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAdmin is a free data retrieval call binding the contract method 0x24d7806c.
//
// Solidity: function isAdmin(address ) view returns(bool)
func (_WooracleV2 *WooracleV2Session) IsAdmin(arg0 common.Address) (bool, error) {
	return _WooracleV2.Contract.IsAdmin(&_WooracleV2.CallOpts, arg0)
}

// IsAdmin is a free data retrieval call binding the contract method 0x24d7806c.
//
// Solidity: function isAdmin(address ) view returns(bool)
func (_WooracleV2 *WooracleV2CallerSession) IsAdmin(arg0 common.Address) (bool, error) {
	return _WooracleV2.Contract.IsAdmin(&_WooracleV2.CallOpts, arg0)
}

// IsGuardian is a free data retrieval call binding the contract method 0x0c68ba21.
//
// Solidity: function isGuardian(address ) view returns(bool)
func (_WooracleV2 *WooracleV2Caller) IsGuardian(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _WooracleV2.contract.Call(opts, &out, "isGuardian", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsGuardian is a free data retrieval call binding the contract method 0x0c68ba21.
//
// Solidity: function isGuardian(address ) view returns(bool)
func (_WooracleV2 *WooracleV2Session) IsGuardian(arg0 common.Address) (bool, error) {
	return _WooracleV2.Contract.IsGuardian(&_WooracleV2.CallOpts, arg0)
}

// IsGuardian is a free data retrieval call binding the contract method 0x0c68ba21.
//
// Solidity: function isGuardian(address ) view returns(bool)
func (_WooracleV2 *WooracleV2CallerSession) IsGuardian(arg0 common.Address) (bool, error) {
	return _WooracleV2.Contract.IsGuardian(&_WooracleV2.CallOpts, arg0)
}

// IsWoFeasible is a free data retrieval call binding the contract method 0x37e257fd.
//
// Solidity: function isWoFeasible(address _base) view returns(bool)
func (_WooracleV2 *WooracleV2Caller) IsWoFeasible(opts *bind.CallOpts, _base common.Address) (bool, error) {
	var out []interface{}
	err := _WooracleV2.contract.Call(opts, &out, "isWoFeasible", _base)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsWoFeasible is a free data retrieval call binding the contract method 0x37e257fd.
//
// Solidity: function isWoFeasible(address _base) view returns(bool)
func (_WooracleV2 *WooracleV2Session) IsWoFeasible(_base common.Address) (bool, error) {
	return _WooracleV2.Contract.IsWoFeasible(&_WooracleV2.CallOpts, _base)
}

// IsWoFeasible is a free data retrieval call binding the contract method 0x37e257fd.
//
// Solidity: function isWoFeasible(address _base) view returns(bool)
func (_WooracleV2 *WooracleV2CallerSession) IsWoFeasible(_base common.Address) (bool, error) {
	return _WooracleV2.Contract.IsWoFeasible(&_WooracleV2.CallOpts, _base)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_WooracleV2 *WooracleV2Caller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WooracleV2.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_WooracleV2 *WooracleV2Session) Owner() (common.Address, error) {
	return _WooracleV2.Contract.Owner(&_WooracleV2.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_WooracleV2 *WooracleV2CallerSession) Owner() (common.Address, error) {
	return _WooracleV2.Contract.Owner(&_WooracleV2.CallOpts)
}

// Price is a free data retrieval call binding the contract method 0xaea91078.
//
// Solidity: function price(address _base) view returns(uint256 priceOut, bool feasible)
func (_WooracleV2 *WooracleV2Caller) Price(opts *bind.CallOpts, _base common.Address) (struct {
	PriceOut *big.Int
	Feasible bool
}, error) {
	var out []interface{}
	err := _WooracleV2.contract.Call(opts, &out, "price", _base)

	outstruct := new(struct {
		PriceOut *big.Int
		Feasible bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.PriceOut = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Feasible = *abi.ConvertType(out[1], new(bool)).(*bool)

	return *outstruct, err

}

// Price is a free data retrieval call binding the contract method 0xaea91078.
//
// Solidity: function price(address _base) view returns(uint256 priceOut, bool feasible)
func (_WooracleV2 *WooracleV2Session) Price(_base common.Address) (struct {
	PriceOut *big.Int
	Feasible bool
}, error) {
	return _WooracleV2.Contract.Price(&_WooracleV2.CallOpts, _base)
}

// Price is a free data retrieval call binding the contract method 0xaea91078.
//
// Solidity: function price(address _base) view returns(uint256 priceOut, bool feasible)
func (_WooracleV2 *WooracleV2CallerSession) Price(_base common.Address) (struct {
	PriceOut *big.Int
	Feasible bool
}, error) {
	return _WooracleV2.Contract.Price(&_WooracleV2.CallOpts, _base)
}

// PriceRanges is a free data retrieval call binding the contract method 0xcdf8bf90.
//
// Solidity: function priceRanges(address ) view returns(uint128 min, uint128 max)
func (_WooracleV2 *WooracleV2Caller) PriceRanges(opts *bind.CallOpts, arg0 common.Address) (struct {
	Min *big.Int
	Max *big.Int
}, error) {
	var out []interface{}
	err := _WooracleV2.contract.Call(opts, &out, "priceRanges", arg0)

	outstruct := new(struct {
		Min *big.Int
		Max *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Min = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Max = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// PriceRanges is a free data retrieval call binding the contract method 0xcdf8bf90.
//
// Solidity: function priceRanges(address ) view returns(uint128 min, uint128 max)
func (_WooracleV2 *WooracleV2Session) PriceRanges(arg0 common.Address) (struct {
	Min *big.Int
	Max *big.Int
}, error) {
	return _WooracleV2.Contract.PriceRanges(&_WooracleV2.CallOpts, arg0)
}

// PriceRanges is a free data retrieval call binding the contract method 0xcdf8bf90.
//
// Solidity: function priceRanges(address ) view returns(uint128 min, uint128 max)
func (_WooracleV2 *WooracleV2CallerSession) PriceRanges(arg0 common.Address) (struct {
	Min *big.Int
	Max *big.Int
}, error) {
	return _WooracleV2.Contract.PriceRanges(&_WooracleV2.CallOpts, arg0)
}

// QuoteToken is a free data retrieval call binding the contract method 0x217a4b70.
//
// Solidity: function quoteToken() view returns(address)
func (_WooracleV2 *WooracleV2Caller) QuoteToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WooracleV2.contract.Call(opts, &out, "quoteToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// QuoteToken is a free data retrieval call binding the contract method 0x217a4b70.
//
// Solidity: function quoteToken() view returns(address)
func (_WooracleV2 *WooracleV2Session) QuoteToken() (common.Address, error) {
	return _WooracleV2.Contract.QuoteToken(&_WooracleV2.CallOpts)
}

// QuoteToken is a free data retrieval call binding the contract method 0x217a4b70.
//
// Solidity: function quoteToken() view returns(address)
func (_WooracleV2 *WooracleV2CallerSession) QuoteToken() (common.Address, error) {
	return _WooracleV2.Contract.QuoteToken(&_WooracleV2.CallOpts)
}

// StaleDuration is a free data retrieval call binding the contract method 0xcc6864b1.
//
// Solidity: function staleDuration() view returns(uint256)
func (_WooracleV2 *WooracleV2Caller) StaleDuration(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _WooracleV2.contract.Call(opts, &out, "staleDuration")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// StaleDuration is a free data retrieval call binding the contract method 0xcc6864b1.
//
// Solidity: function staleDuration() view returns(uint256)
func (_WooracleV2 *WooracleV2Session) StaleDuration() (*big.Int, error) {
	return _WooracleV2.Contract.StaleDuration(&_WooracleV2.CallOpts)
}

// StaleDuration is a free data retrieval call binding the contract method 0xcc6864b1.
//
// Solidity: function staleDuration() view returns(uint256)
func (_WooracleV2 *WooracleV2CallerSession) StaleDuration() (*big.Int, error) {
	return _WooracleV2.Contract.StaleDuration(&_WooracleV2.CallOpts)
}

// State is a free data retrieval call binding the contract method 0x31e658a5.
//
// Solidity: function state(address _base) view returns((uint128,uint64,uint64,bool))
func (_WooracleV2 *WooracleV2Caller) State(opts *bind.CallOpts, _base common.Address) (IWooracleV22State, error) {
	var out []interface{}
	err := _WooracleV2.contract.Call(opts, &out, "state", _base)

	if err != nil {
		return *new(IWooracleV22State), err
	}

	out0 := *abi.ConvertType(out[0], new(IWooracleV22State)).(*IWooracleV22State)

	return out0, err

}

// State is a free data retrieval call binding the contract method 0x31e658a5.
//
// Solidity: function state(address _base) view returns((uint128,uint64,uint64,bool))
func (_WooracleV2 *WooracleV2Session) State(_base common.Address) (IWooracleV22State, error) {
	return _WooracleV2.Contract.State(&_WooracleV2.CallOpts, _base)
}

// State is a free data retrieval call binding the contract method 0x31e658a5.
//
// Solidity: function state(address _base) view returns((uint128,uint64,uint64,bool))
func (_WooracleV2 *WooracleV2CallerSession) State(_base common.Address) (IWooracleV22State, error) {
	return _WooracleV2.Contract.State(&_WooracleV2.CallOpts, _base)
}

// Timestamp is a free data retrieval call binding the contract method 0xb80777ea.
//
// Solidity: function timestamp() view returns(uint256)
func (_WooracleV2 *WooracleV2Caller) Timestamp(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _WooracleV2.contract.Call(opts, &out, "timestamp")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Timestamp is a free data retrieval call binding the contract method 0xb80777ea.
//
// Solidity: function timestamp() view returns(uint256)
func (_WooracleV2 *WooracleV2Session) Timestamp() (*big.Int, error) {
	return _WooracleV2.Contract.Timestamp(&_WooracleV2.CallOpts)
}

// Timestamp is a free data retrieval call binding the contract method 0xb80777ea.
//
// Solidity: function timestamp() view returns(uint256)
func (_WooracleV2 *WooracleV2CallerSession) Timestamp() (*big.Int, error) {
	return _WooracleV2.Contract.Timestamp(&_WooracleV2.CallOpts)
}

// WoState is a free data retrieval call binding the contract method 0xc16116d4.
//
// Solidity: function woState(address _base) view returns((uint128,uint64,uint64,bool))
func (_WooracleV2 *WooracleV2Caller) WoState(opts *bind.CallOpts, _base common.Address) (IWooracleV22State, error) {
	var out []interface{}
	err := _WooracleV2.contract.Call(opts, &out, "woState", _base)

	if err != nil {
		return *new(IWooracleV22State), err
	}

	out0 := *abi.ConvertType(out[0], new(IWooracleV22State)).(*IWooracleV22State)

	return out0, err

}

// WoState is a free data retrieval call binding the contract method 0xc16116d4.
//
// Solidity: function woState(address _base) view returns((uint128,uint64,uint64,bool))
func (_WooracleV2 *WooracleV2Session) WoState(_base common.Address) (IWooracleV22State, error) {
	return _WooracleV2.Contract.WoState(&_WooracleV2.CallOpts, _base)
}

// WoState is a free data retrieval call binding the contract method 0xc16116d4.
//
// Solidity: function woState(address _base) view returns((uint128,uint64,uint64,bool))
func (_WooracleV2 *WooracleV2CallerSession) WoState(_base common.Address) (IWooracleV22State, error) {
	return _WooracleV2.Contract.WoState(&_WooracleV2.CallOpts, _base)
}

// WooPP is a free data retrieval call binding the contract method 0xd736ce7c.
//
// Solidity: function wooPP() view returns(address)
func (_WooracleV2 *WooracleV2Caller) WooPP(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WooracleV2.contract.Call(opts, &out, "wooPP")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WooPP is a free data retrieval call binding the contract method 0xd736ce7c.
//
// Solidity: function wooPP() view returns(address)
func (_WooracleV2 *WooracleV2Session) WooPP() (common.Address, error) {
	return _WooracleV2.Contract.WooPP(&_WooracleV2.CallOpts)
}

// WooPP is a free data retrieval call binding the contract method 0xd736ce7c.
//
// Solidity: function wooPP() view returns(address)
func (_WooracleV2 *WooracleV2CallerSession) WooPP() (common.Address, error) {
	return _WooracleV2.Contract.WooPP(&_WooracleV2.CallOpts)
}

// InCaseTokenGotStuck is a paid mutator transaction binding the contract method 0xe1a4e72a.
//
// Solidity: function inCaseTokenGotStuck(address stuckToken) returns()
func (_WooracleV2 *WooracleV2Transactor) InCaseTokenGotStuck(opts *bind.TransactOpts, stuckToken common.Address) (*types.Transaction, error) {
	return _WooracleV2.contract.Transact(opts, "inCaseTokenGotStuck", stuckToken)
}

// InCaseTokenGotStuck is a paid mutator transaction binding the contract method 0xe1a4e72a.
//
// Solidity: function inCaseTokenGotStuck(address stuckToken) returns()
func (_WooracleV2 *WooracleV2Session) InCaseTokenGotStuck(stuckToken common.Address) (*types.Transaction, error) {
	return _WooracleV2.Contract.InCaseTokenGotStuck(&_WooracleV2.TransactOpts, stuckToken)
}

// InCaseTokenGotStuck is a paid mutator transaction binding the contract method 0xe1a4e72a.
//
// Solidity: function inCaseTokenGotStuck(address stuckToken) returns()
func (_WooracleV2 *WooracleV2TransactorSession) InCaseTokenGotStuck(stuckToken common.Address) (*types.Transaction, error) {
	return _WooracleV2.Contract.InCaseTokenGotStuck(&_WooracleV2.TransactOpts, stuckToken)
}

// PostPrice is a paid mutator transaction binding the contract method 0x0925d4a3.
//
// Solidity: function postPrice(address _base, uint128 _price, uint256 _ts) returns()
func (_WooracleV2 *WooracleV2Transactor) PostPrice(opts *bind.TransactOpts, _base common.Address, _price *big.Int, _ts *big.Int) (*types.Transaction, error) {
	return _WooracleV2.contract.Transact(opts, "postPrice", _base, _price, _ts)
}

// PostPrice is a paid mutator transaction binding the contract method 0x0925d4a3.
//
// Solidity: function postPrice(address _base, uint128 _price, uint256 _ts) returns()
func (_WooracleV2 *WooracleV2Session) PostPrice(_base common.Address, _price *big.Int, _ts *big.Int) (*types.Transaction, error) {
	return _WooracleV2.Contract.PostPrice(&_WooracleV2.TransactOpts, _base, _price, _ts)
}

// PostPrice is a paid mutator transaction binding the contract method 0x0925d4a3.
//
// Solidity: function postPrice(address _base, uint128 _price, uint256 _ts) returns()
func (_WooracleV2 *WooracleV2TransactorSession) PostPrice(_base common.Address, _price *big.Int, _ts *big.Int) (*types.Transaction, error) {
	return _WooracleV2.Contract.PostPrice(&_WooracleV2.TransactOpts, _base, _price, _ts)
}

// PostPrice0 is a paid mutator transaction binding the contract method 0xd5bade07.
//
// Solidity: function postPrice(address _base, uint128 _price) returns()
func (_WooracleV2 *WooracleV2Transactor) PostPrice0(opts *bind.TransactOpts, _base common.Address, _price *big.Int) (*types.Transaction, error) {
	return _WooracleV2.contract.Transact(opts, "postPrice0", _base, _price)
}

// PostPrice0 is a paid mutator transaction binding the contract method 0xd5bade07.
//
// Solidity: function postPrice(address _base, uint128 _price) returns()
func (_WooracleV2 *WooracleV2Session) PostPrice0(_base common.Address, _price *big.Int) (*types.Transaction, error) {
	return _WooracleV2.Contract.PostPrice0(&_WooracleV2.TransactOpts, _base, _price)
}

// PostPrice0 is a paid mutator transaction binding the contract method 0xd5bade07.
//
// Solidity: function postPrice(address _base, uint128 _price) returns()
func (_WooracleV2 *WooracleV2TransactorSession) PostPrice0(_base common.Address, _price *big.Int) (*types.Transaction, error) {
	return _WooracleV2.Contract.PostPrice0(&_WooracleV2.TransactOpts, _base, _price)
}

// PostPriceList is a paid mutator transaction binding the contract method 0x9d152ee9.
//
// Solidity: function postPriceList(address[] _bases, uint128[] _prices, uint256 _ts) returns()
func (_WooracleV2 *WooracleV2Transactor) PostPriceList(opts *bind.TransactOpts, _bases []common.Address, _prices []*big.Int, _ts *big.Int) (*types.Transaction, error) {
	return _WooracleV2.contract.Transact(opts, "postPriceList", _bases, _prices, _ts)
}

// PostPriceList is a paid mutator transaction binding the contract method 0x9d152ee9.
//
// Solidity: function postPriceList(address[] _bases, uint128[] _prices, uint256 _ts) returns()
func (_WooracleV2 *WooracleV2Session) PostPriceList(_bases []common.Address, _prices []*big.Int, _ts *big.Int) (*types.Transaction, error) {
	return _WooracleV2.Contract.PostPriceList(&_WooracleV2.TransactOpts, _bases, _prices, _ts)
}

// PostPriceList is a paid mutator transaction binding the contract method 0x9d152ee9.
//
// Solidity: function postPriceList(address[] _bases, uint128[] _prices, uint256 _ts) returns()
func (_WooracleV2 *WooracleV2TransactorSession) PostPriceList(_bases []common.Address, _prices []*big.Int, _ts *big.Int) (*types.Transaction, error) {
	return _WooracleV2.Contract.PostPriceList(&_WooracleV2.TransactOpts, _bases, _prices, _ts)
}

// PostState is a paid mutator transaction binding the contract method 0x447f3843.
//
// Solidity: function postState(address _base, uint128 _price, uint64 _spread, uint64 _coeff, uint256 _ts) returns()
func (_WooracleV2 *WooracleV2Transactor) PostState(opts *bind.TransactOpts, _base common.Address, _price *big.Int, _spread uint64, _coeff uint64, _ts *big.Int) (*types.Transaction, error) {
	return _WooracleV2.contract.Transact(opts, "postState", _base, _price, _spread, _coeff, _ts)
}

// PostState is a paid mutator transaction binding the contract method 0x447f3843.
//
// Solidity: function postState(address _base, uint128 _price, uint64 _spread, uint64 _coeff, uint256 _ts) returns()
func (_WooracleV2 *WooracleV2Session) PostState(_base common.Address, _price *big.Int, _spread uint64, _coeff uint64, _ts *big.Int) (*types.Transaction, error) {
	return _WooracleV2.Contract.PostState(&_WooracleV2.TransactOpts, _base, _price, _spread, _coeff, _ts)
}

// PostState is a paid mutator transaction binding the contract method 0x447f3843.
//
// Solidity: function postState(address _base, uint128 _price, uint64 _spread, uint64 _coeff, uint256 _ts) returns()
func (_WooracleV2 *WooracleV2TransactorSession) PostState(_base common.Address, _price *big.Int, _spread uint64, _coeff uint64, _ts *big.Int) (*types.Transaction, error) {
	return _WooracleV2.Contract.PostState(&_WooracleV2.TransactOpts, _base, _price, _spread, _coeff, _ts)
}

// PostState0 is a paid mutator transaction binding the contract method 0x71ea9205.
//
// Solidity: function postState(address _base, uint128 _price, uint64 _spread, uint64 _coeff) returns()
func (_WooracleV2 *WooracleV2Transactor) PostState0(opts *bind.TransactOpts, _base common.Address, _price *big.Int, _spread uint64, _coeff uint64) (*types.Transaction, error) {
	return _WooracleV2.contract.Transact(opts, "postState0", _base, _price, _spread, _coeff)
}

// PostState0 is a paid mutator transaction binding the contract method 0x71ea9205.
//
// Solidity: function postState(address _base, uint128 _price, uint64 _spread, uint64 _coeff) returns()
func (_WooracleV2 *WooracleV2Session) PostState0(_base common.Address, _price *big.Int, _spread uint64, _coeff uint64) (*types.Transaction, error) {
	return _WooracleV2.Contract.PostState0(&_WooracleV2.TransactOpts, _base, _price, _spread, _coeff)
}

// PostState0 is a paid mutator transaction binding the contract method 0x71ea9205.
//
// Solidity: function postState(address _base, uint128 _price, uint64 _spread, uint64 _coeff) returns()
func (_WooracleV2 *WooracleV2TransactorSession) PostState0(_base common.Address, _price *big.Int, _spread uint64, _coeff uint64) (*types.Transaction, error) {
	return _WooracleV2.Contract.PostState0(&_WooracleV2.TransactOpts, _base, _price, _spread, _coeff)
}

// PostStateList is a paid mutator transaction binding the contract method 0x4a502f39.
//
// Solidity: function postStateList(address[] _bases, uint128[] _prices, uint64[] _spreads, uint64[] _coeffs, uint256 _ts) returns()
func (_WooracleV2 *WooracleV2Transactor) PostStateList(opts *bind.TransactOpts, _bases []common.Address, _prices []*big.Int, _spreads []uint64, _coeffs []uint64, _ts *big.Int) (*types.Transaction, error) {
	return _WooracleV2.contract.Transact(opts, "postStateList", _bases, _prices, _spreads, _coeffs, _ts)
}

// PostStateList is a paid mutator transaction binding the contract method 0x4a502f39.
//
// Solidity: function postStateList(address[] _bases, uint128[] _prices, uint64[] _spreads, uint64[] _coeffs, uint256 _ts) returns()
func (_WooracleV2 *WooracleV2Session) PostStateList(_bases []common.Address, _prices []*big.Int, _spreads []uint64, _coeffs []uint64, _ts *big.Int) (*types.Transaction, error) {
	return _WooracleV2.Contract.PostStateList(&_WooracleV2.TransactOpts, _bases, _prices, _spreads, _coeffs, _ts)
}

// PostStateList is a paid mutator transaction binding the contract method 0x4a502f39.
//
// Solidity: function postStateList(address[] _bases, uint128[] _prices, uint64[] _spreads, uint64[] _coeffs, uint256 _ts) returns()
func (_WooracleV2 *WooracleV2TransactorSession) PostStateList(_bases []common.Address, _prices []*big.Int, _spreads []uint64, _coeffs []uint64, _ts *big.Int) (*types.Transaction, error) {
	return _WooracleV2.Contract.PostStateList(&_WooracleV2.TransactOpts, _bases, _prices, _spreads, _coeffs, _ts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_WooracleV2 *WooracleV2Transactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WooracleV2.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_WooracleV2 *WooracleV2Session) RenounceOwnership() (*types.Transaction, error) {
	return _WooracleV2.Contract.RenounceOwnership(&_WooracleV2.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_WooracleV2 *WooracleV2TransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _WooracleV2.Contract.RenounceOwnership(&_WooracleV2.TransactOpts)
}

// SetAdmin is a paid mutator transaction binding the contract method 0x4b0bddd2.
//
// Solidity: function setAdmin(address _addr, bool _flag) returns()
func (_WooracleV2 *WooracleV2Transactor) SetAdmin(opts *bind.TransactOpts, _addr common.Address, _flag bool) (*types.Transaction, error) {
	return _WooracleV2.contract.Transact(opts, "setAdmin", _addr, _flag)
}

// SetAdmin is a paid mutator transaction binding the contract method 0x4b0bddd2.
//
// Solidity: function setAdmin(address _addr, bool _flag) returns()
func (_WooracleV2 *WooracleV2Session) SetAdmin(_addr common.Address, _flag bool) (*types.Transaction, error) {
	return _WooracleV2.Contract.SetAdmin(&_WooracleV2.TransactOpts, _addr, _flag)
}

// SetAdmin is a paid mutator transaction binding the contract method 0x4b0bddd2.
//
// Solidity: function setAdmin(address _addr, bool _flag) returns()
func (_WooracleV2 *WooracleV2TransactorSession) SetAdmin(_addr common.Address, _flag bool) (*types.Transaction, error) {
	return _WooracleV2.Contract.SetAdmin(&_WooracleV2.TransactOpts, _addr, _flag)
}

// SetBase is a paid mutator transaction binding the contract method 0xc32025a4.
//
// Solidity: function setBase(uint8 _id, address _base) returns()
func (_WooracleV2 *WooracleV2Transactor) SetBase(opts *bind.TransactOpts, _id uint8, _base common.Address) (*types.Transaction, error) {
	return _WooracleV2.contract.Transact(opts, "setBase", _id, _base)
}

// SetBase is a paid mutator transaction binding the contract method 0xc32025a4.
//
// Solidity: function setBase(uint8 _id, address _base) returns()
func (_WooracleV2 *WooracleV2Session) SetBase(_id uint8, _base common.Address) (*types.Transaction, error) {
	return _WooracleV2.Contract.SetBase(&_WooracleV2.TransactOpts, _id, _base)
}

// SetBase is a paid mutator transaction binding the contract method 0xc32025a4.
//
// Solidity: function setBase(uint8 _id, address _base) returns()
func (_WooracleV2 *WooracleV2TransactorSession) SetBase(_id uint8, _base common.Address) (*types.Transaction, error) {
	return _WooracleV2.Contract.SetBase(&_WooracleV2.TransactOpts, _id, _base)
}

// SetBound is a paid mutator transaction binding the contract method 0x1142e753.
//
// Solidity: function setBound(uint64 _bound) returns()
func (_WooracleV2 *WooracleV2Transactor) SetBound(opts *bind.TransactOpts, _bound uint64) (*types.Transaction, error) {
	return _WooracleV2.contract.Transact(opts, "setBound", _bound)
}

// SetBound is a paid mutator transaction binding the contract method 0x1142e753.
//
// Solidity: function setBound(uint64 _bound) returns()
func (_WooracleV2 *WooracleV2Session) SetBound(_bound uint64) (*types.Transaction, error) {
	return _WooracleV2.Contract.SetBound(&_WooracleV2.TransactOpts, _bound)
}

// SetBound is a paid mutator transaction binding the contract method 0x1142e753.
//
// Solidity: function setBound(uint64 _bound) returns()
func (_WooracleV2 *WooracleV2TransactorSession) SetBound(_bound uint64) (*types.Transaction, error) {
	return _WooracleV2.Contract.SetBound(&_WooracleV2.TransactOpts, _bound)
}

// SetCLOracle is a paid mutator transaction binding the contract method 0xa4a2a8c5.
//
// Solidity: function setCLOracle(address _token, address _oracle, bool _cloPreferred) returns()
func (_WooracleV2 *WooracleV2Transactor) SetCLOracle(opts *bind.TransactOpts, _token common.Address, _oracle common.Address, _cloPreferred bool) (*types.Transaction, error) {
	return _WooracleV2.contract.Transact(opts, "setCLOracle", _token, _oracle, _cloPreferred)
}

// SetCLOracle is a paid mutator transaction binding the contract method 0xa4a2a8c5.
//
// Solidity: function setCLOracle(address _token, address _oracle, bool _cloPreferred) returns()
func (_WooracleV2 *WooracleV2Session) SetCLOracle(_token common.Address, _oracle common.Address, _cloPreferred bool) (*types.Transaction, error) {
	return _WooracleV2.Contract.SetCLOracle(&_WooracleV2.TransactOpts, _token, _oracle, _cloPreferred)
}

// SetCLOracle is a paid mutator transaction binding the contract method 0xa4a2a8c5.
//
// Solidity: function setCLOracle(address _token, address _oracle, bool _cloPreferred) returns()
func (_WooracleV2 *WooracleV2TransactorSession) SetCLOracle(_token common.Address, _oracle common.Address, _cloPreferred bool) (*types.Transaction, error) {
	return _WooracleV2.Contract.SetCLOracle(&_WooracleV2.TransactOpts, _token, _oracle, _cloPreferred)
}

// SetCloPreferred is a paid mutator transaction binding the contract method 0x1ffabeb8.
//
// Solidity: function setCloPreferred(address _token, bool _cloPreferred) returns()
func (_WooracleV2 *WooracleV2Transactor) SetCloPreferred(opts *bind.TransactOpts, _token common.Address, _cloPreferred bool) (*types.Transaction, error) {
	return _WooracleV2.contract.Transact(opts, "setCloPreferred", _token, _cloPreferred)
}

// SetCloPreferred is a paid mutator transaction binding the contract method 0x1ffabeb8.
//
// Solidity: function setCloPreferred(address _token, bool _cloPreferred) returns()
func (_WooracleV2 *WooracleV2Session) SetCloPreferred(_token common.Address, _cloPreferred bool) (*types.Transaction, error) {
	return _WooracleV2.Contract.SetCloPreferred(&_WooracleV2.TransactOpts, _token, _cloPreferred)
}

// SetCloPreferred is a paid mutator transaction binding the contract method 0x1ffabeb8.
//
// Solidity: function setCloPreferred(address _token, bool _cloPreferred) returns()
func (_WooracleV2 *WooracleV2TransactorSession) SetCloPreferred(_token common.Address, _cloPreferred bool) (*types.Transaction, error) {
	return _WooracleV2.Contract.SetCloPreferred(&_WooracleV2.TransactOpts, _token, _cloPreferred)
}

// SetGuardian is a paid mutator transaction binding the contract method 0x2b8a1c5a.
//
// Solidity: function setGuardian(address _addr, bool _flag) returns()
func (_WooracleV2 *WooracleV2Transactor) SetGuardian(opts *bind.TransactOpts, _addr common.Address, _flag bool) (*types.Transaction, error) {
	return _WooracleV2.contract.Transact(opts, "setGuardian", _addr, _flag)
}

// SetGuardian is a paid mutator transaction binding the contract method 0x2b8a1c5a.
//
// Solidity: function setGuardian(address _addr, bool _flag) returns()
func (_WooracleV2 *WooracleV2Session) SetGuardian(_addr common.Address, _flag bool) (*types.Transaction, error) {
	return _WooracleV2.Contract.SetGuardian(&_WooracleV2.TransactOpts, _addr, _flag)
}

// SetGuardian is a paid mutator transaction binding the contract method 0x2b8a1c5a.
//
// Solidity: function setGuardian(address _addr, bool _flag) returns()
func (_WooracleV2 *WooracleV2TransactorSession) SetGuardian(_addr common.Address, _flag bool) (*types.Transaction, error) {
	return _WooracleV2.Contract.SetGuardian(&_WooracleV2.TransactOpts, _addr, _flag)
}

// SetQuoteToken is a paid mutator transaction binding the contract method 0x6e27fcd6.
//
// Solidity: function setQuoteToken(address _quote, address _oracle) returns()
func (_WooracleV2 *WooracleV2Transactor) SetQuoteToken(opts *bind.TransactOpts, _quote common.Address, _oracle common.Address) (*types.Transaction, error) {
	return _WooracleV2.contract.Transact(opts, "setQuoteToken", _quote, _oracle)
}

// SetQuoteToken is a paid mutator transaction binding the contract method 0x6e27fcd6.
//
// Solidity: function setQuoteToken(address _quote, address _oracle) returns()
func (_WooracleV2 *WooracleV2Session) SetQuoteToken(_quote common.Address, _oracle common.Address) (*types.Transaction, error) {
	return _WooracleV2.Contract.SetQuoteToken(&_WooracleV2.TransactOpts, _quote, _oracle)
}

// SetQuoteToken is a paid mutator transaction binding the contract method 0x6e27fcd6.
//
// Solidity: function setQuoteToken(address _quote, address _oracle) returns()
func (_WooracleV2 *WooracleV2TransactorSession) SetQuoteToken(_quote common.Address, _oracle common.Address) (*types.Transaction, error) {
	return _WooracleV2.Contract.SetQuoteToken(&_WooracleV2.TransactOpts, _quote, _oracle)
}

// SetRange is a paid mutator transaction binding the contract method 0x28533a6d.
//
// Solidity: function setRange(address _base, uint128 _min, uint128 _max) returns()
func (_WooracleV2 *WooracleV2Transactor) SetRange(opts *bind.TransactOpts, _base common.Address, _min *big.Int, _max *big.Int) (*types.Transaction, error) {
	return _WooracleV2.contract.Transact(opts, "setRange", _base, _min, _max)
}

// SetRange is a paid mutator transaction binding the contract method 0x28533a6d.
//
// Solidity: function setRange(address _base, uint128 _min, uint128 _max) returns()
func (_WooracleV2 *WooracleV2Session) SetRange(_base common.Address, _min *big.Int, _max *big.Int) (*types.Transaction, error) {
	return _WooracleV2.Contract.SetRange(&_WooracleV2.TransactOpts, _base, _min, _max)
}

// SetRange is a paid mutator transaction binding the contract method 0x28533a6d.
//
// Solidity: function setRange(address _base, uint128 _min, uint128 _max) returns()
func (_WooracleV2 *WooracleV2TransactorSession) SetRange(_base common.Address, _min *big.Int, _max *big.Int) (*types.Transaction, error) {
	return _WooracleV2.Contract.SetRange(&_WooracleV2.TransactOpts, _base, _min, _max)
}

// SetStaleDuration is a paid mutator transaction binding the contract method 0x99235fd4.
//
// Solidity: function setStaleDuration(uint256 _staleDuration) returns()
func (_WooracleV2 *WooracleV2Transactor) SetStaleDuration(opts *bind.TransactOpts, _staleDuration *big.Int) (*types.Transaction, error) {
	return _WooracleV2.contract.Transact(opts, "setStaleDuration", _staleDuration)
}

// SetStaleDuration is a paid mutator transaction binding the contract method 0x99235fd4.
//
// Solidity: function setStaleDuration(uint256 _staleDuration) returns()
func (_WooracleV2 *WooracleV2Session) SetStaleDuration(_staleDuration *big.Int) (*types.Transaction, error) {
	return _WooracleV2.Contract.SetStaleDuration(&_WooracleV2.TransactOpts, _staleDuration)
}

// SetStaleDuration is a paid mutator transaction binding the contract method 0x99235fd4.
//
// Solidity: function setStaleDuration(uint256 _staleDuration) returns()
func (_WooracleV2 *WooracleV2TransactorSession) SetStaleDuration(_staleDuration *big.Int) (*types.Transaction, error) {
	return _WooracleV2.Contract.SetStaleDuration(&_WooracleV2.TransactOpts, _staleDuration)
}

// SetWooPP is a paid mutator transaction binding the contract method 0x5bc9f65d.
//
// Solidity: function setWooPP(address _wooPP) returns()
func (_WooracleV2 *WooracleV2Transactor) SetWooPP(opts *bind.TransactOpts, _wooPP common.Address) (*types.Transaction, error) {
	return _WooracleV2.contract.Transact(opts, "setWooPP", _wooPP)
}

// SetWooPP is a paid mutator transaction binding the contract method 0x5bc9f65d.
//
// Solidity: function setWooPP(address _wooPP) returns()
func (_WooracleV2 *WooracleV2Session) SetWooPP(_wooPP common.Address) (*types.Transaction, error) {
	return _WooracleV2.Contract.SetWooPP(&_WooracleV2.TransactOpts, _wooPP)
}

// SetWooPP is a paid mutator transaction binding the contract method 0x5bc9f65d.
//
// Solidity: function setWooPP(address _wooPP) returns()
func (_WooracleV2 *WooracleV2TransactorSession) SetWooPP(_wooPP common.Address) (*types.Transaction, error) {
	return _WooracleV2.Contract.SetWooPP(&_WooracleV2.TransactOpts, _wooPP)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_WooracleV2 *WooracleV2Transactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _WooracleV2.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_WooracleV2 *WooracleV2Session) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _WooracleV2.Contract.TransferOwnership(&_WooracleV2.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_WooracleV2 *WooracleV2TransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _WooracleV2.Contract.TransferOwnership(&_WooracleV2.TransactOpts, newOwner)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() returns()
func (_WooracleV2 *WooracleV2Transactor) Fallback(opts *bind.TransactOpts, calldata []byte) (*types.Transaction, error) {
	return _WooracleV2.contract.RawTransact(opts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() returns()
func (_WooracleV2 *WooracleV2Session) Fallback(calldata []byte) (*types.Transaction, error) {
	return _WooracleV2.Contract.Fallback(&_WooracleV2.TransactOpts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() returns()
func (_WooracleV2 *WooracleV2TransactorSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _WooracleV2.Contract.Fallback(&_WooracleV2.TransactOpts, calldata)
}

// WooracleV2OwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the WooracleV2 contract.
type WooracleV2OwnershipTransferredIterator struct {
	Event *WooracleV2OwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *WooracleV2OwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WooracleV2OwnershipTransferred)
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
		it.Event = new(WooracleV2OwnershipTransferred)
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
func (it *WooracleV2OwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WooracleV2OwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WooracleV2OwnershipTransferred represents a OwnershipTransferred event raised by the WooracleV2 contract.
type WooracleV2OwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_WooracleV2 *WooracleV2Filterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*WooracleV2OwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _WooracleV2.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &WooracleV2OwnershipTransferredIterator{contract: _WooracleV2.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_WooracleV2 *WooracleV2Filterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *WooracleV2OwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _WooracleV2.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WooracleV2OwnershipTransferred)
				if err := _WooracleV2.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_WooracleV2 *WooracleV2Filterer) ParseOwnershipTransferred(log types.Log) (*WooracleV2OwnershipTransferred, error) {
	event := new(WooracleV2OwnershipTransferred)
	if err := _WooracleV2.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
