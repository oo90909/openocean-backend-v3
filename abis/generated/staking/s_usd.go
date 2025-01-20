// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package staking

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

// SUSDMetaData contains all meta data concerning the SUSD contract.
var SUSDMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_resolver\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"_currencyKey\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"_synthContractName\",\"type\":\"bytes32\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"principal\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"}],\"name\":\"Burned\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"name\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"destination\",\"type\":\"address\"}],\"name\":\"CacheUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"principal\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"}],\"name\":\"Minted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldOwner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnerChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnerNominated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"isPaused\",\"type\":\"bool\"}],\"name\":\"PauseChanged\",\"type\":\"event\"},{\"payable\":true,\"stateMutability\":\"payable\",\"type\":\"fallback\"},{\"constant\":false,\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"}],\"name\":\"burn\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"burnFeeRate\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"calculateBurnFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"calculateMintFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"capacity\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_capacity\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"currencyKey\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getReserves\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"isResolverCached\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"lastPauseTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"maxTokenAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"mintFeeRate\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"}],\"name\":\"nominateNewOwner\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"nominatedOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[],\"name\":\"rebuildCache\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"resolver\",\"outputs\":[{\"internalType\":\"contractAddressResolver\",\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"resolverAddressesRequired\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"addresses\",\"type\":\"bytes32[]\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_paused\",\"type\":\"bool\"}],\"name\":\"setPaused\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"synthContractName\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"targetSynthIssued\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"token\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"totalIssuedSynths\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"systemSuspension\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"suspended\",\"type\":\"bool\"},{\"internalType\":\"uint248\",\"name\":\"reason\",\"type\":\"uint248\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"issuanceSuspension\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"suspended\",\"type\":\"bool\"},{\"internalType\":\"uint248\",\"name\":\"reason\",\"type\":\"uint248\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"currencyKey\",\"type\":\"bytes32\"}],\"name\":\"rateIsInvalid\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// SUSDABI is the input ABI used to generate the binding from.
// Deprecated: Use SUSDMetaData.ABI instead.
var SUSDABI = SUSDMetaData.ABI

// SUSD is an auto generated Go binding around an Ethereum contract.
type SUSD struct {
	SUSDCaller     // Read-only binding to the contract
	SUSDTransactor // Write-only binding to the contract
	SUSDFilterer   // Log filterer for contract events
}

// SUSDCaller is an auto generated read-only Go binding around an Ethereum contract.
type SUSDCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SUSDTransactor is an auto generated write-only Go binding around an Ethereum contract.
type SUSDTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SUSDFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SUSDFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SUSDSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SUSDSession struct {
	Contract     *SUSD             // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// SUSDCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SUSDCallerSession struct {
	Contract *SUSDCaller   // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// SUSDTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SUSDTransactorSession struct {
	Contract     *SUSDTransactor   // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// SUSDRaw is an auto generated low-level Go binding around an Ethereum contract.
type SUSDRaw struct {
	Contract *SUSD // Generic contract binding to access the raw methods on
}

// SUSDCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SUSDCallerRaw struct {
	Contract *SUSDCaller // Generic read-only contract binding to access the raw methods on
}

// SUSDTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SUSDTransactorRaw struct {
	Contract *SUSDTransactor // Generic write-only contract binding to access the raw methods on
}

// NewSUSD creates a new instance of SUSD, bound to a specific deployed contract.
func NewSUSD(address common.Address, backend bind.ContractBackend) (*SUSD, error) {
	contract, err := bindSUSD(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SUSD{SUSDCaller: SUSDCaller{contract: contract}, SUSDTransactor: SUSDTransactor{contract: contract}, SUSDFilterer: SUSDFilterer{contract: contract}}, nil
}

// NewSUSDCaller creates a new read-only instance of SUSD, bound to a specific deployed contract.
func NewSUSDCaller(address common.Address, caller bind.ContractCaller) (*SUSDCaller, error) {
	contract, err := bindSUSD(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SUSDCaller{contract: contract}, nil
}

// NewSUSDTransactor creates a new write-only instance of SUSD, bound to a specific deployed contract.
func NewSUSDTransactor(address common.Address, transactor bind.ContractTransactor) (*SUSDTransactor, error) {
	contract, err := bindSUSD(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SUSDTransactor{contract: contract}, nil
}

// NewSUSDFilterer creates a new log filterer instance of SUSD, bound to a specific deployed contract.
func NewSUSDFilterer(address common.Address, filterer bind.ContractFilterer) (*SUSDFilterer, error) {
	contract, err := bindSUSD(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SUSDFilterer{contract: contract}, nil
}

// bindSUSD binds a generic wrapper to an already deployed contract.
func bindSUSD(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SUSDMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SUSD *SUSDRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SUSD.Contract.SUSDCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SUSD *SUSDRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SUSD.Contract.SUSDTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SUSD *SUSDRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SUSD.Contract.SUSDTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SUSD *SUSDCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SUSD.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SUSD *SUSDTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SUSD.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SUSD *SUSDTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SUSD.Contract.contract.Transact(opts, method, params...)
}

// BurnFeeRate is a free data retrieval call binding the contract method 0x509bf42a.
//
// Solidity: function burnFeeRate() view returns(int256)
func (_SUSD *SUSDCaller) BurnFeeRate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "burnFeeRate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BurnFeeRate is a free data retrieval call binding the contract method 0x509bf42a.
//
// Solidity: function burnFeeRate() view returns(int256)
func (_SUSD *SUSDSession) BurnFeeRate() (*big.Int, error) {
	return _SUSD.Contract.BurnFeeRate(&_SUSD.CallOpts)
}

// BurnFeeRate is a free data retrieval call binding the contract method 0x509bf42a.
//
// Solidity: function burnFeeRate() view returns(int256)
func (_SUSD *SUSDCallerSession) BurnFeeRate() (*big.Int, error) {
	return _SUSD.Contract.BurnFeeRate(&_SUSD.CallOpts)
}

// CalculateBurnFee is a free data retrieval call binding the contract method 0x6ad88269.
//
// Solidity: function calculateBurnFee(uint256 amount) view returns(uint256, bool)
func (_SUSD *SUSDCaller) CalculateBurnFee(opts *bind.CallOpts, amount *big.Int) (*big.Int, bool, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "calculateBurnFee", amount)

	if err != nil {
		return *new(*big.Int), *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(bool)).(*bool)

	return out0, out1, err

}

// CalculateBurnFee is a free data retrieval call binding the contract method 0x6ad88269.
//
// Solidity: function calculateBurnFee(uint256 amount) view returns(uint256, bool)
func (_SUSD *SUSDSession) CalculateBurnFee(amount *big.Int) (*big.Int, bool, error) {
	return _SUSD.Contract.CalculateBurnFee(&_SUSD.CallOpts, amount)
}

// CalculateBurnFee is a free data retrieval call binding the contract method 0x6ad88269.
//
// Solidity: function calculateBurnFee(uint256 amount) view returns(uint256, bool)
func (_SUSD *SUSDCallerSession) CalculateBurnFee(amount *big.Int) (*big.Int, bool, error) {
	return _SUSD.Contract.CalculateBurnFee(&_SUSD.CallOpts, amount)
}

// CalculateMintFee is a free data retrieval call binding the contract method 0x5c095e54.
//
// Solidity: function calculateMintFee(uint256 amount) view returns(uint256, bool)
func (_SUSD *SUSDCaller) CalculateMintFee(opts *bind.CallOpts, amount *big.Int) (*big.Int, bool, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "calculateMintFee", amount)

	if err != nil {
		return *new(*big.Int), *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(bool)).(*bool)

	return out0, out1, err

}

// CalculateMintFee is a free data retrieval call binding the contract method 0x5c095e54.
//
// Solidity: function calculateMintFee(uint256 amount) view returns(uint256, bool)
func (_SUSD *SUSDSession) CalculateMintFee(amount *big.Int) (*big.Int, bool, error) {
	return _SUSD.Contract.CalculateMintFee(&_SUSD.CallOpts, amount)
}

// CalculateMintFee is a free data retrieval call binding the contract method 0x5c095e54.
//
// Solidity: function calculateMintFee(uint256 amount) view returns(uint256, bool)
func (_SUSD *SUSDCallerSession) CalculateMintFee(amount *big.Int) (*big.Int, bool, error) {
	return _SUSD.Contract.CalculateMintFee(&_SUSD.CallOpts, amount)
}

// Capacity is a free data retrieval call binding the contract method 0x5cfc1a51.
//
// Solidity: function capacity() view returns(uint256 _capacity)
func (_SUSD *SUSDCaller) Capacity(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "capacity")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Capacity is a free data retrieval call binding the contract method 0x5cfc1a51.
//
// Solidity: function capacity() view returns(uint256 _capacity)
func (_SUSD *SUSDSession) Capacity() (*big.Int, error) {
	return _SUSD.Contract.Capacity(&_SUSD.CallOpts)
}

// Capacity is a free data retrieval call binding the contract method 0x5cfc1a51.
//
// Solidity: function capacity() view returns(uint256 _capacity)
func (_SUSD *SUSDCallerSession) Capacity() (*big.Int, error) {
	return _SUSD.Contract.Capacity(&_SUSD.CallOpts)
}

// CurrencyKey is a free data retrieval call binding the contract method 0xdbd06c85.
//
// Solidity: function currencyKey() view returns(bytes32)
func (_SUSD *SUSDCaller) CurrencyKey(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "currencyKey")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// CurrencyKey is a free data retrieval call binding the contract method 0xdbd06c85.
//
// Solidity: function currencyKey() view returns(bytes32)
func (_SUSD *SUSDSession) CurrencyKey() ([32]byte, error) {
	return _SUSD.Contract.CurrencyKey(&_SUSD.CallOpts)
}

// CurrencyKey is a free data retrieval call binding the contract method 0xdbd06c85.
//
// Solidity: function currencyKey() view returns(bytes32)
func (_SUSD *SUSDCallerSession) CurrencyKey() ([32]byte, error) {
	return _SUSD.Contract.CurrencyKey(&_SUSD.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256)
func (_SUSD *SUSDCaller) GetReserves(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "getReserves")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256)
func (_SUSD *SUSDSession) GetReserves() (*big.Int, error) {
	return _SUSD.Contract.GetReserves(&_SUSD.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256)
func (_SUSD *SUSDCallerSession) GetReserves() (*big.Int, error) {
	return _SUSD.Contract.GetReserves(&_SUSD.CallOpts)
}

// IsResolverCached is a free data retrieval call binding the contract method 0x2af64bd3.
//
// Solidity: function isResolverCached() view returns(bool)
func (_SUSD *SUSDCaller) IsResolverCached(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "isResolverCached")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsResolverCached is a free data retrieval call binding the contract method 0x2af64bd3.
//
// Solidity: function isResolverCached() view returns(bool)
func (_SUSD *SUSDSession) IsResolverCached() (bool, error) {
	return _SUSD.Contract.IsResolverCached(&_SUSD.CallOpts)
}

// IsResolverCached is a free data retrieval call binding the contract method 0x2af64bd3.
//
// Solidity: function isResolverCached() view returns(bool)
func (_SUSD *SUSDCallerSession) IsResolverCached() (bool, error) {
	return _SUSD.Contract.IsResolverCached(&_SUSD.CallOpts)
}

// IssuanceSuspension is a free data retrieval call binding the contract method 0x2366245e.
//
// Solidity: function issuanceSuspension() view returns(bool suspended, uint248 reason)
func (_SUSD *SUSDCaller) IssuanceSuspension(opts *bind.CallOpts) (struct {
	Suspended bool
	Reason    *big.Int
}, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "issuanceSuspension")

	outstruct := new(struct {
		Suspended bool
		Reason    *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Suspended = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.Reason = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// IssuanceSuspension is a free data retrieval call binding the contract method 0x2366245e.
//
// Solidity: function issuanceSuspension() view returns(bool suspended, uint248 reason)
func (_SUSD *SUSDSession) IssuanceSuspension() (struct {
	Suspended bool
	Reason    *big.Int
}, error) {
	return _SUSD.Contract.IssuanceSuspension(&_SUSD.CallOpts)
}

// IssuanceSuspension is a free data retrieval call binding the contract method 0x2366245e.
//
// Solidity: function issuanceSuspension() view returns(bool suspended, uint248 reason)
func (_SUSD *SUSDCallerSession) IssuanceSuspension() (struct {
	Suspended bool
	Reason    *big.Int
}, error) {
	return _SUSD.Contract.IssuanceSuspension(&_SUSD.CallOpts)
}

// LastPauseTime is a free data retrieval call binding the contract method 0x91b4ded9.
//
// Solidity: function lastPauseTime() view returns(uint256)
func (_SUSD *SUSDCaller) LastPauseTime(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "lastPauseTime")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LastPauseTime is a free data retrieval call binding the contract method 0x91b4ded9.
//
// Solidity: function lastPauseTime() view returns(uint256)
func (_SUSD *SUSDSession) LastPauseTime() (*big.Int, error) {
	return _SUSD.Contract.LastPauseTime(&_SUSD.CallOpts)
}

// LastPauseTime is a free data retrieval call binding the contract method 0x91b4ded9.
//
// Solidity: function lastPauseTime() view returns(uint256)
func (_SUSD *SUSDCallerSession) LastPauseTime() (*big.Int, error) {
	return _SUSD.Contract.LastPauseTime(&_SUSD.CallOpts)
}

// MaxTokenAmount is a free data retrieval call binding the contract method 0x8a926d0f.
//
// Solidity: function maxTokenAmount() view returns(uint256)
func (_SUSD *SUSDCaller) MaxTokenAmount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "maxTokenAmount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxTokenAmount is a free data retrieval call binding the contract method 0x8a926d0f.
//
// Solidity: function maxTokenAmount() view returns(uint256)
func (_SUSD *SUSDSession) MaxTokenAmount() (*big.Int, error) {
	return _SUSD.Contract.MaxTokenAmount(&_SUSD.CallOpts)
}

// MaxTokenAmount is a free data retrieval call binding the contract method 0x8a926d0f.
//
// Solidity: function maxTokenAmount() view returns(uint256)
func (_SUSD *SUSDCallerSession) MaxTokenAmount() (*big.Int, error) {
	return _SUSD.Contract.MaxTokenAmount(&_SUSD.CallOpts)
}

// MintFeeRate is a free data retrieval call binding the contract method 0x18819a31.
//
// Solidity: function mintFeeRate() view returns(int256)
func (_SUSD *SUSDCaller) MintFeeRate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "mintFeeRate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MintFeeRate is a free data retrieval call binding the contract method 0x18819a31.
//
// Solidity: function mintFeeRate() view returns(int256)
func (_SUSD *SUSDSession) MintFeeRate() (*big.Int, error) {
	return _SUSD.Contract.MintFeeRate(&_SUSD.CallOpts)
}

// MintFeeRate is a free data retrieval call binding the contract method 0x18819a31.
//
// Solidity: function mintFeeRate() view returns(int256)
func (_SUSD *SUSDCallerSession) MintFeeRate() (*big.Int, error) {
	return _SUSD.Contract.MintFeeRate(&_SUSD.CallOpts)
}

// NominatedOwner is a free data retrieval call binding the contract method 0x53a47bb7.
//
// Solidity: function nominatedOwner() view returns(address)
func (_SUSD *SUSDCaller) NominatedOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "nominatedOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NominatedOwner is a free data retrieval call binding the contract method 0x53a47bb7.
//
// Solidity: function nominatedOwner() view returns(address)
func (_SUSD *SUSDSession) NominatedOwner() (common.Address, error) {
	return _SUSD.Contract.NominatedOwner(&_SUSD.CallOpts)
}

// NominatedOwner is a free data retrieval call binding the contract method 0x53a47bb7.
//
// Solidity: function nominatedOwner() view returns(address)
func (_SUSD *SUSDCallerSession) NominatedOwner() (common.Address, error) {
	return _SUSD.Contract.NominatedOwner(&_SUSD.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SUSD *SUSDCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SUSD *SUSDSession) Owner() (common.Address, error) {
	return _SUSD.Contract.Owner(&_SUSD.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SUSD *SUSDCallerSession) Owner() (common.Address, error) {
	return _SUSD.Contract.Owner(&_SUSD.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_SUSD *SUSDCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_SUSD *SUSDSession) Paused() (bool, error) {
	return _SUSD.Contract.Paused(&_SUSD.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_SUSD *SUSDCallerSession) Paused() (bool, error) {
	return _SUSD.Contract.Paused(&_SUSD.CallOpts)
}

// RateIsInvalid is a free data retrieval call binding the contract method 0x2528f0fe.
//
// Solidity: function rateIsInvalid(bytes32 currencyKey) view returns(bool)
func (_SUSD *SUSDCaller) RateIsInvalid(opts *bind.CallOpts, currencyKey [32]byte) (bool, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "rateIsInvalid", currencyKey)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// RateIsInvalid is a free data retrieval call binding the contract method 0x2528f0fe.
//
// Solidity: function rateIsInvalid(bytes32 currencyKey) view returns(bool)
func (_SUSD *SUSDSession) RateIsInvalid(currencyKey [32]byte) (bool, error) {
	return _SUSD.Contract.RateIsInvalid(&_SUSD.CallOpts, currencyKey)
}

// RateIsInvalid is a free data retrieval call binding the contract method 0x2528f0fe.
//
// Solidity: function rateIsInvalid(bytes32 currencyKey) view returns(bool)
func (_SUSD *SUSDCallerSession) RateIsInvalid(currencyKey [32]byte) (bool, error) {
	return _SUSD.Contract.RateIsInvalid(&_SUSD.CallOpts, currencyKey)
}

// Resolver is a free data retrieval call binding the contract method 0x04f3bcec.
//
// Solidity: function resolver() view returns(address)
func (_SUSD *SUSDCaller) Resolver(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "resolver")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Resolver is a free data retrieval call binding the contract method 0x04f3bcec.
//
// Solidity: function resolver() view returns(address)
func (_SUSD *SUSDSession) Resolver() (common.Address, error) {
	return _SUSD.Contract.Resolver(&_SUSD.CallOpts)
}

// Resolver is a free data retrieval call binding the contract method 0x04f3bcec.
//
// Solidity: function resolver() view returns(address)
func (_SUSD *SUSDCallerSession) Resolver() (common.Address, error) {
	return _SUSD.Contract.Resolver(&_SUSD.CallOpts)
}

// ResolverAddressesRequired is a free data retrieval call binding the contract method 0x899ffef4.
//
// Solidity: function resolverAddressesRequired() view returns(bytes32[] addresses)
func (_SUSD *SUSDCaller) ResolverAddressesRequired(opts *bind.CallOpts) ([][32]byte, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "resolverAddressesRequired")

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// ResolverAddressesRequired is a free data retrieval call binding the contract method 0x899ffef4.
//
// Solidity: function resolverAddressesRequired() view returns(bytes32[] addresses)
func (_SUSD *SUSDSession) ResolverAddressesRequired() ([][32]byte, error) {
	return _SUSD.Contract.ResolverAddressesRequired(&_SUSD.CallOpts)
}

// ResolverAddressesRequired is a free data retrieval call binding the contract method 0x899ffef4.
//
// Solidity: function resolverAddressesRequired() view returns(bytes32[] addresses)
func (_SUSD *SUSDCallerSession) ResolverAddressesRequired() ([][32]byte, error) {
	return _SUSD.Contract.ResolverAddressesRequired(&_SUSD.CallOpts)
}

// SynthContractName is a free data retrieval call binding the contract method 0x1f23a352.
//
// Solidity: function synthContractName() view returns(bytes32)
func (_SUSD *SUSDCaller) SynthContractName(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "synthContractName")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// SynthContractName is a free data retrieval call binding the contract method 0x1f23a352.
//
// Solidity: function synthContractName() view returns(bytes32)
func (_SUSD *SUSDSession) SynthContractName() ([32]byte, error) {
	return _SUSD.Contract.SynthContractName(&_SUSD.CallOpts)
}

// SynthContractName is a free data retrieval call binding the contract method 0x1f23a352.
//
// Solidity: function synthContractName() view returns(bytes32)
func (_SUSD *SUSDCallerSession) SynthContractName() ([32]byte, error) {
	return _SUSD.Contract.SynthContractName(&_SUSD.CallOpts)
}

// SystemSuspension is a free data retrieval call binding the contract method 0x2dd8afdb.
//
// Solidity: function systemSuspension() view returns(bool suspended, uint248 reason)
func (_SUSD *SUSDCaller) SystemSuspension(opts *bind.CallOpts) (struct {
	Suspended bool
	Reason    *big.Int
}, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "systemSuspension")

	outstruct := new(struct {
		Suspended bool
		Reason    *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Suspended = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.Reason = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// SystemSuspension is a free data retrieval call binding the contract method 0x2dd8afdb.
//
// Solidity: function systemSuspension() view returns(bool suspended, uint248 reason)
func (_SUSD *SUSDSession) SystemSuspension() (struct {
	Suspended bool
	Reason    *big.Int
}, error) {
	return _SUSD.Contract.SystemSuspension(&_SUSD.CallOpts)
}

// SystemSuspension is a free data retrieval call binding the contract method 0x2dd8afdb.
//
// Solidity: function systemSuspension() view returns(bool suspended, uint248 reason)
func (_SUSD *SUSDCallerSession) SystemSuspension() (struct {
	Suspended bool
	Reason    *big.Int
}, error) {
	return _SUSD.Contract.SystemSuspension(&_SUSD.CallOpts)
}

// TargetSynthIssued is a free data retrieval call binding the contract method 0x17c943bc.
//
// Solidity: function targetSynthIssued() view returns(uint256)
func (_SUSD *SUSDCaller) TargetSynthIssued(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "targetSynthIssued")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TargetSynthIssued is a free data retrieval call binding the contract method 0x17c943bc.
//
// Solidity: function targetSynthIssued() view returns(uint256)
func (_SUSD *SUSDSession) TargetSynthIssued() (*big.Int, error) {
	return _SUSD.Contract.TargetSynthIssued(&_SUSD.CallOpts)
}

// TargetSynthIssued is a free data retrieval call binding the contract method 0x17c943bc.
//
// Solidity: function targetSynthIssued() view returns(uint256)
func (_SUSD *SUSDCallerSession) TargetSynthIssued() (*big.Int, error) {
	return _SUSD.Contract.TargetSynthIssued(&_SUSD.CallOpts)
}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_SUSD *SUSDCaller) Token(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "token")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_SUSD *SUSDSession) Token() (common.Address, error) {
	return _SUSD.Contract.Token(&_SUSD.CallOpts)
}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_SUSD *SUSDCallerSession) Token() (common.Address, error) {
	return _SUSD.Contract.Token(&_SUSD.CallOpts)
}

// TotalIssuedSynths is a free data retrieval call binding the contract method 0xee5f3f5c.
//
// Solidity: function totalIssuedSynths() view returns(uint256)
func (_SUSD *SUSDCaller) TotalIssuedSynths(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SUSD.contract.Call(opts, &out, "totalIssuedSynths")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalIssuedSynths is a free data retrieval call binding the contract method 0xee5f3f5c.
//
// Solidity: function totalIssuedSynths() view returns(uint256)
func (_SUSD *SUSDSession) TotalIssuedSynths() (*big.Int, error) {
	return _SUSD.Contract.TotalIssuedSynths(&_SUSD.CallOpts)
}

// TotalIssuedSynths is a free data retrieval call binding the contract method 0xee5f3f5c.
//
// Solidity: function totalIssuedSynths() view returns(uint256)
func (_SUSD *SUSDCallerSession) TotalIssuedSynths() (*big.Int, error) {
	return _SUSD.Contract.TotalIssuedSynths(&_SUSD.CallOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_SUSD *SUSDTransactor) AcceptOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SUSD.contract.Transact(opts, "acceptOwnership")
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_SUSD *SUSDSession) AcceptOwnership() (*types.Transaction, error) {
	return _SUSD.Contract.AcceptOwnership(&_SUSD.TransactOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_SUSD *SUSDTransactorSession) AcceptOwnership() (*types.Transaction, error) {
	return _SUSD.Contract.AcceptOwnership(&_SUSD.TransactOpts)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 amountIn) returns()
func (_SUSD *SUSDTransactor) Burn(opts *bind.TransactOpts, amountIn *big.Int) (*types.Transaction, error) {
	return _SUSD.contract.Transact(opts, "burn", amountIn)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 amountIn) returns()
func (_SUSD *SUSDSession) Burn(amountIn *big.Int) (*types.Transaction, error) {
	return _SUSD.Contract.Burn(&_SUSD.TransactOpts, amountIn)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 amountIn) returns()
func (_SUSD *SUSDTransactorSession) Burn(amountIn *big.Int) (*types.Transaction, error) {
	return _SUSD.Contract.Burn(&_SUSD.TransactOpts, amountIn)
}

// Mint is a paid mutator transaction binding the contract method 0xa0712d68.
//
// Solidity: function mint(uint256 amountIn) returns()
func (_SUSD *SUSDTransactor) Mint(opts *bind.TransactOpts, amountIn *big.Int) (*types.Transaction, error) {
	return _SUSD.contract.Transact(opts, "mint", amountIn)
}

// Mint is a paid mutator transaction binding the contract method 0xa0712d68.
//
// Solidity: function mint(uint256 amountIn) returns()
func (_SUSD *SUSDSession) Mint(amountIn *big.Int) (*types.Transaction, error) {
	return _SUSD.Contract.Mint(&_SUSD.TransactOpts, amountIn)
}

// Mint is a paid mutator transaction binding the contract method 0xa0712d68.
//
// Solidity: function mint(uint256 amountIn) returns()
func (_SUSD *SUSDTransactorSession) Mint(amountIn *big.Int) (*types.Transaction, error) {
	return _SUSD.Contract.Mint(&_SUSD.TransactOpts, amountIn)
}

// NominateNewOwner is a paid mutator transaction binding the contract method 0x1627540c.
//
// Solidity: function nominateNewOwner(address _owner) returns()
func (_SUSD *SUSDTransactor) NominateNewOwner(opts *bind.TransactOpts, _owner common.Address) (*types.Transaction, error) {
	return _SUSD.contract.Transact(opts, "nominateNewOwner", _owner)
}

// NominateNewOwner is a paid mutator transaction binding the contract method 0x1627540c.
//
// Solidity: function nominateNewOwner(address _owner) returns()
func (_SUSD *SUSDSession) NominateNewOwner(_owner common.Address) (*types.Transaction, error) {
	return _SUSD.Contract.NominateNewOwner(&_SUSD.TransactOpts, _owner)
}

// NominateNewOwner is a paid mutator transaction binding the contract method 0x1627540c.
//
// Solidity: function nominateNewOwner(address _owner) returns()
func (_SUSD *SUSDTransactorSession) NominateNewOwner(_owner common.Address) (*types.Transaction, error) {
	return _SUSD.Contract.NominateNewOwner(&_SUSD.TransactOpts, _owner)
}

// RebuildCache is a paid mutator transaction binding the contract method 0x74185360.
//
// Solidity: function rebuildCache() returns()
func (_SUSD *SUSDTransactor) RebuildCache(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SUSD.contract.Transact(opts, "rebuildCache")
}

// RebuildCache is a paid mutator transaction binding the contract method 0x74185360.
//
// Solidity: function rebuildCache() returns()
func (_SUSD *SUSDSession) RebuildCache() (*types.Transaction, error) {
	return _SUSD.Contract.RebuildCache(&_SUSD.TransactOpts)
}

// RebuildCache is a paid mutator transaction binding the contract method 0x74185360.
//
// Solidity: function rebuildCache() returns()
func (_SUSD *SUSDTransactorSession) RebuildCache() (*types.Transaction, error) {
	return _SUSD.Contract.RebuildCache(&_SUSD.TransactOpts)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool _paused) returns()
func (_SUSD *SUSDTransactor) SetPaused(opts *bind.TransactOpts, _paused bool) (*types.Transaction, error) {
	return _SUSD.contract.Transact(opts, "setPaused", _paused)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool _paused) returns()
func (_SUSD *SUSDSession) SetPaused(_paused bool) (*types.Transaction, error) {
	return _SUSD.Contract.SetPaused(&_SUSD.TransactOpts, _paused)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool _paused) returns()
func (_SUSD *SUSDTransactorSession) SetPaused(_paused bool) (*types.Transaction, error) {
	return _SUSD.Contract.SetPaused(&_SUSD.TransactOpts, _paused)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_SUSD *SUSDTransactor) Fallback(opts *bind.TransactOpts, calldata []byte) (*types.Transaction, error) {
	return _SUSD.contract.RawTransact(opts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_SUSD *SUSDSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _SUSD.Contract.Fallback(&_SUSD.TransactOpts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_SUSD *SUSDTransactorSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _SUSD.Contract.Fallback(&_SUSD.TransactOpts, calldata)
}

// SUSDBurnedIterator is returned from FilterBurned and is used to iterate over the raw logs and unpacked data for Burned events raised by the SUSD contract.
type SUSDBurnedIterator struct {
	Event *SUSDBurned // Event containing the contract specifics and raw log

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
func (it *SUSDBurnedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SUSDBurned)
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
		it.Event = new(SUSDBurned)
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
func (it *SUSDBurnedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SUSDBurnedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SUSDBurned represents a Burned event raised by the SUSD contract.
type SUSDBurned struct {
	Account   common.Address
	Principal *big.Int
	Fee       *big.Int
	AmountIn  *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterBurned is a free log retrieval operation binding the contract event 0x4c60206a5c1de41f3376d1d60f0949d96cb682033c90b1c2d9d9a62d4c4120c0.
//
// Solidity: event Burned(address indexed account, uint256 principal, uint256 fee, uint256 amountIn)
func (_SUSD *SUSDFilterer) FilterBurned(opts *bind.FilterOpts, account []common.Address) (*SUSDBurnedIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _SUSD.contract.FilterLogs(opts, "Burned", accountRule)
	if err != nil {
		return nil, err
	}
	return &SUSDBurnedIterator{contract: _SUSD.contract, event: "Burned", logs: logs, sub: sub}, nil
}

// WatchBurned is a free log subscription operation binding the contract event 0x4c60206a5c1de41f3376d1d60f0949d96cb682033c90b1c2d9d9a62d4c4120c0.
//
// Solidity: event Burned(address indexed account, uint256 principal, uint256 fee, uint256 amountIn)
func (_SUSD *SUSDFilterer) WatchBurned(opts *bind.WatchOpts, sink chan<- *SUSDBurned, account []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _SUSD.contract.WatchLogs(opts, "Burned", accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SUSDBurned)
				if err := _SUSD.contract.UnpackLog(event, "Burned", log); err != nil {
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

// ParseBurned is a log parse operation binding the contract event 0x4c60206a5c1de41f3376d1d60f0949d96cb682033c90b1c2d9d9a62d4c4120c0.
//
// Solidity: event Burned(address indexed account, uint256 principal, uint256 fee, uint256 amountIn)
func (_SUSD *SUSDFilterer) ParseBurned(log types.Log) (*SUSDBurned, error) {
	event := new(SUSDBurned)
	if err := _SUSD.contract.UnpackLog(event, "Burned", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SUSDCacheUpdatedIterator is returned from FilterCacheUpdated and is used to iterate over the raw logs and unpacked data for CacheUpdated events raised by the SUSD contract.
type SUSDCacheUpdatedIterator struct {
	Event *SUSDCacheUpdated // Event containing the contract specifics and raw log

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
func (it *SUSDCacheUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SUSDCacheUpdated)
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
		it.Event = new(SUSDCacheUpdated)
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
func (it *SUSDCacheUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SUSDCacheUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SUSDCacheUpdated represents a CacheUpdated event raised by the SUSD contract.
type SUSDCacheUpdated struct {
	Name        [32]byte
	Destination common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterCacheUpdated is a free log retrieval operation binding the contract event 0x88a93678a3692f6789d9546fc621bf7234b101ddb7d4fe479455112831b8aa68.
//
// Solidity: event CacheUpdated(bytes32 name, address destination)
func (_SUSD *SUSDFilterer) FilterCacheUpdated(opts *bind.FilterOpts) (*SUSDCacheUpdatedIterator, error) {

	logs, sub, err := _SUSD.contract.FilterLogs(opts, "CacheUpdated")
	if err != nil {
		return nil, err
	}
	return &SUSDCacheUpdatedIterator{contract: _SUSD.contract, event: "CacheUpdated", logs: logs, sub: sub}, nil
}

// WatchCacheUpdated is a free log subscription operation binding the contract event 0x88a93678a3692f6789d9546fc621bf7234b101ddb7d4fe479455112831b8aa68.
//
// Solidity: event CacheUpdated(bytes32 name, address destination)
func (_SUSD *SUSDFilterer) WatchCacheUpdated(opts *bind.WatchOpts, sink chan<- *SUSDCacheUpdated) (event.Subscription, error) {

	logs, sub, err := _SUSD.contract.WatchLogs(opts, "CacheUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SUSDCacheUpdated)
				if err := _SUSD.contract.UnpackLog(event, "CacheUpdated", log); err != nil {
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

// ParseCacheUpdated is a log parse operation binding the contract event 0x88a93678a3692f6789d9546fc621bf7234b101ddb7d4fe479455112831b8aa68.
//
// Solidity: event CacheUpdated(bytes32 name, address destination)
func (_SUSD *SUSDFilterer) ParseCacheUpdated(log types.Log) (*SUSDCacheUpdated, error) {
	event := new(SUSDCacheUpdated)
	if err := _SUSD.contract.UnpackLog(event, "CacheUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SUSDMintedIterator is returned from FilterMinted and is used to iterate over the raw logs and unpacked data for Minted events raised by the SUSD contract.
type SUSDMintedIterator struct {
	Event *SUSDMinted // Event containing the contract specifics and raw log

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
func (it *SUSDMintedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SUSDMinted)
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
		it.Event = new(SUSDMinted)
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
func (it *SUSDMintedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SUSDMintedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SUSDMinted represents a Minted event raised by the SUSD contract.
type SUSDMinted struct {
	Account   common.Address
	Principal *big.Int
	Fee       *big.Int
	AmountIn  *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterMinted is a free log retrieval operation binding the contract event 0x5a3358a3d27a5373c0df2604662088d37894d56b7cfd27f315770440f4e0d919.
//
// Solidity: event Minted(address indexed account, uint256 principal, uint256 fee, uint256 amountIn)
func (_SUSD *SUSDFilterer) FilterMinted(opts *bind.FilterOpts, account []common.Address) (*SUSDMintedIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _SUSD.contract.FilterLogs(opts, "Minted", accountRule)
	if err != nil {
		return nil, err
	}
	return &SUSDMintedIterator{contract: _SUSD.contract, event: "Minted", logs: logs, sub: sub}, nil
}

// WatchMinted is a free log subscription operation binding the contract event 0x5a3358a3d27a5373c0df2604662088d37894d56b7cfd27f315770440f4e0d919.
//
// Solidity: event Minted(address indexed account, uint256 principal, uint256 fee, uint256 amountIn)
func (_SUSD *SUSDFilterer) WatchMinted(opts *bind.WatchOpts, sink chan<- *SUSDMinted, account []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _SUSD.contract.WatchLogs(opts, "Minted", accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SUSDMinted)
				if err := _SUSD.contract.UnpackLog(event, "Minted", log); err != nil {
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

// ParseMinted is a log parse operation binding the contract event 0x5a3358a3d27a5373c0df2604662088d37894d56b7cfd27f315770440f4e0d919.
//
// Solidity: event Minted(address indexed account, uint256 principal, uint256 fee, uint256 amountIn)
func (_SUSD *SUSDFilterer) ParseMinted(log types.Log) (*SUSDMinted, error) {
	event := new(SUSDMinted)
	if err := _SUSD.contract.UnpackLog(event, "Minted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SUSDOwnerChangedIterator is returned from FilterOwnerChanged and is used to iterate over the raw logs and unpacked data for OwnerChanged events raised by the SUSD contract.
type SUSDOwnerChangedIterator struct {
	Event *SUSDOwnerChanged // Event containing the contract specifics and raw log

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
func (it *SUSDOwnerChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SUSDOwnerChanged)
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
		it.Event = new(SUSDOwnerChanged)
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
func (it *SUSDOwnerChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SUSDOwnerChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SUSDOwnerChanged represents a OwnerChanged event raised by the SUSD contract.
type SUSDOwnerChanged struct {
	OldOwner common.Address
	NewOwner common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterOwnerChanged is a free log retrieval operation binding the contract event 0xb532073b38c83145e3e5135377a08bf9aab55bc0fd7c1179cd4fb995d2a5159c.
//
// Solidity: event OwnerChanged(address oldOwner, address newOwner)
func (_SUSD *SUSDFilterer) FilterOwnerChanged(opts *bind.FilterOpts) (*SUSDOwnerChangedIterator, error) {

	logs, sub, err := _SUSD.contract.FilterLogs(opts, "OwnerChanged")
	if err != nil {
		return nil, err
	}
	return &SUSDOwnerChangedIterator{contract: _SUSD.contract, event: "OwnerChanged", logs: logs, sub: sub}, nil
}

// WatchOwnerChanged is a free log subscription operation binding the contract event 0xb532073b38c83145e3e5135377a08bf9aab55bc0fd7c1179cd4fb995d2a5159c.
//
// Solidity: event OwnerChanged(address oldOwner, address newOwner)
func (_SUSD *SUSDFilterer) WatchOwnerChanged(opts *bind.WatchOpts, sink chan<- *SUSDOwnerChanged) (event.Subscription, error) {

	logs, sub, err := _SUSD.contract.WatchLogs(opts, "OwnerChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SUSDOwnerChanged)
				if err := _SUSD.contract.UnpackLog(event, "OwnerChanged", log); err != nil {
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

// ParseOwnerChanged is a log parse operation binding the contract event 0xb532073b38c83145e3e5135377a08bf9aab55bc0fd7c1179cd4fb995d2a5159c.
//
// Solidity: event OwnerChanged(address oldOwner, address newOwner)
func (_SUSD *SUSDFilterer) ParseOwnerChanged(log types.Log) (*SUSDOwnerChanged, error) {
	event := new(SUSDOwnerChanged)
	if err := _SUSD.contract.UnpackLog(event, "OwnerChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SUSDOwnerNominatedIterator is returned from FilterOwnerNominated and is used to iterate over the raw logs and unpacked data for OwnerNominated events raised by the SUSD contract.
type SUSDOwnerNominatedIterator struct {
	Event *SUSDOwnerNominated // Event containing the contract specifics and raw log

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
func (it *SUSDOwnerNominatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SUSDOwnerNominated)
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
		it.Event = new(SUSDOwnerNominated)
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
func (it *SUSDOwnerNominatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SUSDOwnerNominatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SUSDOwnerNominated represents a OwnerNominated event raised by the SUSD contract.
type SUSDOwnerNominated struct {
	NewOwner common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterOwnerNominated is a free log retrieval operation binding the contract event 0x906a1c6bd7e3091ea86693dd029a831c19049ce77f1dce2ce0bab1cacbabce22.
//
// Solidity: event OwnerNominated(address newOwner)
func (_SUSD *SUSDFilterer) FilterOwnerNominated(opts *bind.FilterOpts) (*SUSDOwnerNominatedIterator, error) {

	logs, sub, err := _SUSD.contract.FilterLogs(opts, "OwnerNominated")
	if err != nil {
		return nil, err
	}
	return &SUSDOwnerNominatedIterator{contract: _SUSD.contract, event: "OwnerNominated", logs: logs, sub: sub}, nil
}

// WatchOwnerNominated is a free log subscription operation binding the contract event 0x906a1c6bd7e3091ea86693dd029a831c19049ce77f1dce2ce0bab1cacbabce22.
//
// Solidity: event OwnerNominated(address newOwner)
func (_SUSD *SUSDFilterer) WatchOwnerNominated(opts *bind.WatchOpts, sink chan<- *SUSDOwnerNominated) (event.Subscription, error) {

	logs, sub, err := _SUSD.contract.WatchLogs(opts, "OwnerNominated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SUSDOwnerNominated)
				if err := _SUSD.contract.UnpackLog(event, "OwnerNominated", log); err != nil {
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

// ParseOwnerNominated is a log parse operation binding the contract event 0x906a1c6bd7e3091ea86693dd029a831c19049ce77f1dce2ce0bab1cacbabce22.
//
// Solidity: event OwnerNominated(address newOwner)
func (_SUSD *SUSDFilterer) ParseOwnerNominated(log types.Log) (*SUSDOwnerNominated, error) {
	event := new(SUSDOwnerNominated)
	if err := _SUSD.contract.UnpackLog(event, "OwnerNominated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SUSDPauseChangedIterator is returned from FilterPauseChanged and is used to iterate over the raw logs and unpacked data for PauseChanged events raised by the SUSD contract.
type SUSDPauseChangedIterator struct {
	Event *SUSDPauseChanged // Event containing the contract specifics and raw log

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
func (it *SUSDPauseChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SUSDPauseChanged)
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
		it.Event = new(SUSDPauseChanged)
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
func (it *SUSDPauseChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SUSDPauseChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SUSDPauseChanged represents a PauseChanged event raised by the SUSD contract.
type SUSDPauseChanged struct {
	IsPaused bool
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterPauseChanged is a free log retrieval operation binding the contract event 0x8fb6c181ee25a520cf3dd6565006ef91229fcfe5a989566c2a3b8c115570cec5.
//
// Solidity: event PauseChanged(bool isPaused)
func (_SUSD *SUSDFilterer) FilterPauseChanged(opts *bind.FilterOpts) (*SUSDPauseChangedIterator, error) {

	logs, sub, err := _SUSD.contract.FilterLogs(opts, "PauseChanged")
	if err != nil {
		return nil, err
	}
	return &SUSDPauseChangedIterator{contract: _SUSD.contract, event: "PauseChanged", logs: logs, sub: sub}, nil
}

// WatchPauseChanged is a free log subscription operation binding the contract event 0x8fb6c181ee25a520cf3dd6565006ef91229fcfe5a989566c2a3b8c115570cec5.
//
// Solidity: event PauseChanged(bool isPaused)
func (_SUSD *SUSDFilterer) WatchPauseChanged(opts *bind.WatchOpts, sink chan<- *SUSDPauseChanged) (event.Subscription, error) {

	logs, sub, err := _SUSD.contract.WatchLogs(opts, "PauseChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SUSDPauseChanged)
				if err := _SUSD.contract.UnpackLog(event, "PauseChanged", log); err != nil {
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

// ParsePauseChanged is a log parse operation binding the contract event 0x8fb6c181ee25a520cf3dd6565006ef91229fcfe5a989566c2a3b8c115570cec5.
//
// Solidity: event PauseChanged(bool isPaused)
func (_SUSD *SUSDFilterer) ParsePauseChanged(log types.Log) (*SUSDPauseChanged, error) {
	event := new(SUSDPauseChanged)
	if err := _SUSD.contract.UnpackLog(event, "PauseChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
