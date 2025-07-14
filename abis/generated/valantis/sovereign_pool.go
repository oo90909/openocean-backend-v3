// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package valantis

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

// SovereignPoolSwapContextData is an auto generated low-level Go binding around an user-defined struct.
type SovereignPoolSwapContextData struct {
	ExternalContext      []byte
	VerifierContext      []byte
	SwapCallbackContext  []byte
	SwapFeeModuleContext []byte
}

// SovereignPoolSwapParams is an auto generated low-level Go binding around an user-defined struct.
type SovereignPoolSwapParams struct {
	IsSwapCallback bool
	IsZeroToOne    bool
	AmountIn       *big.Int
	AmountOutMin   *big.Int
	Deadline       *big.Int
	Recipient      common.Address
	SwapTokenOut   common.Address
	SwapContext    SovereignPoolSwapContextData
}

// SovereignPoolMetaData contains all meta data concerning the SovereignPool contract.
var SovereignPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"alm\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"swapFeeModule\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getReserves\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"alm\",\"type\":\"address\"}],\"name\":\"ALMSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"swapFeeModule\",\"type\":\"address\"}],\"name\":\"SwapFeeModuleSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"withdrawalModule\",\"type\":\"address\"}],\"name\":\"WithdrawalModuleSet\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"withdrawalModule\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bool\",\"name\":\"isSwapCallback\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"isZeroToOne\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMin\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"swapTokenOut\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"bytes\",\"name\":\"externalContext\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"verifierContext\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"swapCallbackContext\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"swapFeeModuleContext\",\"type\":\"bytes\"}],\"internalType\":\"structSovereignPoolSwapContextData\",\"name\":\"swapContext\",\"type\":\"tuple\"}],\"internalType\":\"structSovereignPoolSwapParams\",\"name\":\"_swapParams\",\"type\":\"tuple\"}],\"name\":\"swap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountInUsed\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"amountToken1LendingPool\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getToken0FeeInBips\",\"outputs\":[{\"internalType\":\"uint32[]\",\"name\":\"\",\"type\":\"uint32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"maxThresholdToken1\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"minThresholdToken1\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"numStepsToken0FeeCurve\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// SovereignPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use SovereignPoolMetaData.ABI instead.
var SovereignPoolABI = SovereignPoolMetaData.ABI

// SovereignPool is an auto generated Go binding around an Ethereum contract.
type SovereignPool struct {
	SovereignPoolCaller     // Read-only binding to the contract
	SovereignPoolTransactor // Write-only binding to the contract
	SovereignPoolFilterer   // Log filterer for contract events
}

// SovereignPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type SovereignPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SovereignPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type SovereignPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SovereignPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SovereignPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SovereignPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SovereignPoolSession struct {
	Contract     *SovereignPool    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// SovereignPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SovereignPoolCallerSession struct {
	Contract *SovereignPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// SovereignPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SovereignPoolTransactorSession struct {
	Contract     *SovereignPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// SovereignPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type SovereignPoolRaw struct {
	Contract *SovereignPool // Generic contract binding to access the raw methods on
}

// SovereignPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SovereignPoolCallerRaw struct {
	Contract *SovereignPoolCaller // Generic read-only contract binding to access the raw methods on
}

// SovereignPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SovereignPoolTransactorRaw struct {
	Contract *SovereignPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewSovereignPool creates a new instance of SovereignPool, bound to a specific deployed contract.
func NewSovereignPool(address common.Address, backend bind.ContractBackend) (*SovereignPool, error) {
	contract, err := bindSovereignPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SovereignPool{SovereignPoolCaller: SovereignPoolCaller{contract: contract}, SovereignPoolTransactor: SovereignPoolTransactor{contract: contract}, SovereignPoolFilterer: SovereignPoolFilterer{contract: contract}}, nil
}

// NewSovereignPoolCaller creates a new read-only instance of SovereignPool, bound to a specific deployed contract.
func NewSovereignPoolCaller(address common.Address, caller bind.ContractCaller) (*SovereignPoolCaller, error) {
	contract, err := bindSovereignPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SovereignPoolCaller{contract: contract}, nil
}

// NewSovereignPoolTransactor creates a new write-only instance of SovereignPool, bound to a specific deployed contract.
func NewSovereignPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*SovereignPoolTransactor, error) {
	contract, err := bindSovereignPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SovereignPoolTransactor{contract: contract}, nil
}

// NewSovereignPoolFilterer creates a new log filterer instance of SovereignPool, bound to a specific deployed contract.
func NewSovereignPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*SovereignPoolFilterer, error) {
	contract, err := bindSovereignPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SovereignPoolFilterer{contract: contract}, nil
}

// bindSovereignPool binds a generic wrapper to an already deployed contract.
func bindSovereignPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SovereignPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SovereignPool *SovereignPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SovereignPool.Contract.SovereignPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SovereignPool *SovereignPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SovereignPool.Contract.SovereignPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SovereignPool *SovereignPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SovereignPool.Contract.SovereignPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SovereignPool *SovereignPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SovereignPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SovereignPool *SovereignPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SovereignPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SovereignPool *SovereignPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SovereignPool.Contract.contract.Transact(opts, method, params...)
}

// Alm is a free data retrieval call binding the contract method 0xb8f6eb8a.
//
// Solidity: function alm() view returns(address)
func (_SovereignPool *SovereignPoolCaller) Alm(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SovereignPool.contract.Call(opts, &out, "alm")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Alm is a free data retrieval call binding the contract method 0xb8f6eb8a.
//
// Solidity: function alm() view returns(address)
func (_SovereignPool *SovereignPoolSession) Alm() (common.Address, error) {
	return _SovereignPool.Contract.Alm(&_SovereignPool.CallOpts)
}

// Alm is a free data retrieval call binding the contract method 0xb8f6eb8a.
//
// Solidity: function alm() view returns(address)
func (_SovereignPool *SovereignPoolCallerSession) Alm() (common.Address, error) {
	return _SovereignPool.Contract.Alm(&_SovereignPool.CallOpts)
}

// AmountToken1LendingPool is a free data retrieval call binding the contract method 0x4083902e.
//
// Solidity: function amountToken1LendingPool() view returns(uint256)
func (_SovereignPool *SovereignPoolCaller) AmountToken1LendingPool(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SovereignPool.contract.Call(opts, &out, "amountToken1LendingPool")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AmountToken1LendingPool is a free data retrieval call binding the contract method 0x4083902e.
//
// Solidity: function amountToken1LendingPool() view returns(uint256)
func (_SovereignPool *SovereignPoolSession) AmountToken1LendingPool() (*big.Int, error) {
	return _SovereignPool.Contract.AmountToken1LendingPool(&_SovereignPool.CallOpts)
}

// AmountToken1LendingPool is a free data retrieval call binding the contract method 0x4083902e.
//
// Solidity: function amountToken1LendingPool() view returns(uint256)
func (_SovereignPool *SovereignPoolCallerSession) AmountToken1LendingPool() (*big.Int, error) {
	return _SovereignPool.Contract.AmountToken1LendingPool(&_SovereignPool.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256, uint256)
func (_SovereignPool *SovereignPoolCaller) GetReserves(opts *bind.CallOpts) (*big.Int, *big.Int, error) {
	var out []interface{}
	err := _SovereignPool.contract.Call(opts, &out, "getReserves")

	if err != nil {
		return *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return out0, out1, err

}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256, uint256)
func (_SovereignPool *SovereignPoolSession) GetReserves() (*big.Int, *big.Int, error) {
	return _SovereignPool.Contract.GetReserves(&_SovereignPool.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256, uint256)
func (_SovereignPool *SovereignPoolCallerSession) GetReserves() (*big.Int, *big.Int, error) {
	return _SovereignPool.Contract.GetReserves(&_SovereignPool.CallOpts)
}

// GetToken0FeeInBips is a free data retrieval call binding the contract method 0xc60c4500.
//
// Solidity: function getToken0FeeInBips() view returns(uint32[])
func (_SovereignPool *SovereignPoolCaller) GetToken0FeeInBips(opts *bind.CallOpts) ([]uint32, error) {
	var out []interface{}
	err := _SovereignPool.contract.Call(opts, &out, "getToken0FeeInBips")

	if err != nil {
		return *new([]uint32), err
	}

	out0 := *abi.ConvertType(out[0], new([]uint32)).(*[]uint32)

	return out0, err

}

// GetToken0FeeInBips is a free data retrieval call binding the contract method 0xc60c4500.
//
// Solidity: function getToken0FeeInBips() view returns(uint32[])
func (_SovereignPool *SovereignPoolSession) GetToken0FeeInBips() ([]uint32, error) {
	return _SovereignPool.Contract.GetToken0FeeInBips(&_SovereignPool.CallOpts)
}

// GetToken0FeeInBips is a free data retrieval call binding the contract method 0xc60c4500.
//
// Solidity: function getToken0FeeInBips() view returns(uint32[])
func (_SovereignPool *SovereignPoolCallerSession) GetToken0FeeInBips() ([]uint32, error) {
	return _SovereignPool.Contract.GetToken0FeeInBips(&_SovereignPool.CallOpts)
}

// MaxThresholdToken1 is a free data retrieval call binding the contract method 0x2cb25443.
//
// Solidity: function maxThresholdToken1() view returns(uint256)
func (_SovereignPool *SovereignPoolCaller) MaxThresholdToken1(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SovereignPool.contract.Call(opts, &out, "maxThresholdToken1")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxThresholdToken1 is a free data retrieval call binding the contract method 0x2cb25443.
//
// Solidity: function maxThresholdToken1() view returns(uint256)
func (_SovereignPool *SovereignPoolSession) MaxThresholdToken1() (*big.Int, error) {
	return _SovereignPool.Contract.MaxThresholdToken1(&_SovereignPool.CallOpts)
}

// MaxThresholdToken1 is a free data retrieval call binding the contract method 0x2cb25443.
//
// Solidity: function maxThresholdToken1() view returns(uint256)
func (_SovereignPool *SovereignPoolCallerSession) MaxThresholdToken1() (*big.Int, error) {
	return _SovereignPool.Contract.MaxThresholdToken1(&_SovereignPool.CallOpts)
}

// MinThresholdToken1 is a free data retrieval call binding the contract method 0xae8967ed.
//
// Solidity: function minThresholdToken1() view returns(uint256)
func (_SovereignPool *SovereignPoolCaller) MinThresholdToken1(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SovereignPool.contract.Call(opts, &out, "minThresholdToken1")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MinThresholdToken1 is a free data retrieval call binding the contract method 0xae8967ed.
//
// Solidity: function minThresholdToken1() view returns(uint256)
func (_SovereignPool *SovereignPoolSession) MinThresholdToken1() (*big.Int, error) {
	return _SovereignPool.Contract.MinThresholdToken1(&_SovereignPool.CallOpts)
}

// MinThresholdToken1 is a free data retrieval call binding the contract method 0xae8967ed.
//
// Solidity: function minThresholdToken1() view returns(uint256)
func (_SovereignPool *SovereignPoolCallerSession) MinThresholdToken1() (*big.Int, error) {
	return _SovereignPool.Contract.MinThresholdToken1(&_SovereignPool.CallOpts)
}

// NumStepsToken0FeeCurve is a free data retrieval call binding the contract method 0xf57e13fd.
//
// Solidity: function numStepsToken0FeeCurve() view returns(uint256)
func (_SovereignPool *SovereignPoolCaller) NumStepsToken0FeeCurve(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SovereignPool.contract.Call(opts, &out, "numStepsToken0FeeCurve")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// NumStepsToken0FeeCurve is a free data retrieval call binding the contract method 0xf57e13fd.
//
// Solidity: function numStepsToken0FeeCurve() view returns(uint256)
func (_SovereignPool *SovereignPoolSession) NumStepsToken0FeeCurve() (*big.Int, error) {
	return _SovereignPool.Contract.NumStepsToken0FeeCurve(&_SovereignPool.CallOpts)
}

// NumStepsToken0FeeCurve is a free data retrieval call binding the contract method 0xf57e13fd.
//
// Solidity: function numStepsToken0FeeCurve() view returns(uint256)
func (_SovereignPool *SovereignPoolCallerSession) NumStepsToken0FeeCurve() (*big.Int, error) {
	return _SovereignPool.Contract.NumStepsToken0FeeCurve(&_SovereignPool.CallOpts)
}

// SwapFeeModule is a free data retrieval call binding the contract method 0x23c43a51.
//
// Solidity: function swapFeeModule() view returns(address)
func (_SovereignPool *SovereignPoolCaller) SwapFeeModule(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SovereignPool.contract.Call(opts, &out, "swapFeeModule")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SwapFeeModule is a free data retrieval call binding the contract method 0x23c43a51.
//
// Solidity: function swapFeeModule() view returns(address)
func (_SovereignPool *SovereignPoolSession) SwapFeeModule() (common.Address, error) {
	return _SovereignPool.Contract.SwapFeeModule(&_SovereignPool.CallOpts)
}

// SwapFeeModule is a free data retrieval call binding the contract method 0x23c43a51.
//
// Solidity: function swapFeeModule() view returns(address)
func (_SovereignPool *SovereignPoolCallerSession) SwapFeeModule() (common.Address, error) {
	return _SovereignPool.Contract.SwapFeeModule(&_SovereignPool.CallOpts)
}

// WithdrawalModule is a free data retrieval call binding the contract method 0xef223816.
//
// Solidity: function withdrawalModule() view returns(address)
func (_SovereignPool *SovereignPoolCaller) WithdrawalModule(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SovereignPool.contract.Call(opts, &out, "withdrawalModule")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WithdrawalModule is a free data retrieval call binding the contract method 0xef223816.
//
// Solidity: function withdrawalModule() view returns(address)
func (_SovereignPool *SovereignPoolSession) WithdrawalModule() (common.Address, error) {
	return _SovereignPool.Contract.WithdrawalModule(&_SovereignPool.CallOpts)
}

// WithdrawalModule is a free data retrieval call binding the contract method 0xef223816.
//
// Solidity: function withdrawalModule() view returns(address)
func (_SovereignPool *SovereignPoolCallerSession) WithdrawalModule() (common.Address, error) {
	return _SovereignPool.Contract.WithdrawalModule(&_SovereignPool.CallOpts)
}

// Swap is a paid mutator transaction binding the contract method 0x37329009.
//
// Solidity: function swap((bool,bool,uint256,uint256,uint256,address,address,(bytes,bytes,bytes,bytes)) _swapParams) returns(uint256 amountInUsed, uint256 amountOut)
func (_SovereignPool *SovereignPoolTransactor) Swap(opts *bind.TransactOpts, _swapParams SovereignPoolSwapParams) (*types.Transaction, error) {
	return _SovereignPool.contract.Transact(opts, "swap", _swapParams)
}

// Swap is a paid mutator transaction binding the contract method 0x37329009.
//
// Solidity: function swap((bool,bool,uint256,uint256,uint256,address,address,(bytes,bytes,bytes,bytes)) _swapParams) returns(uint256 amountInUsed, uint256 amountOut)
func (_SovereignPool *SovereignPoolSession) Swap(_swapParams SovereignPoolSwapParams) (*types.Transaction, error) {
	return _SovereignPool.Contract.Swap(&_SovereignPool.TransactOpts, _swapParams)
}

// Swap is a paid mutator transaction binding the contract method 0x37329009.
//
// Solidity: function swap((bool,bool,uint256,uint256,uint256,address,address,(bytes,bytes,bytes,bytes)) _swapParams) returns(uint256 amountInUsed, uint256 amountOut)
func (_SovereignPool *SovereignPoolTransactorSession) Swap(_swapParams SovereignPoolSwapParams) (*types.Transaction, error) {
	return _SovereignPool.Contract.Swap(&_SovereignPool.TransactOpts, _swapParams)
}

// SovereignPoolALMSetIterator is returned from FilterALMSet and is used to iterate over the raw logs and unpacked data for ALMSet events raised by the SovereignPool contract.
type SovereignPoolALMSetIterator struct {
	Event *SovereignPoolALMSet // Event containing the contract specifics and raw log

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
func (it *SovereignPoolALMSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SovereignPoolALMSet)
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
		it.Event = new(SovereignPoolALMSet)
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
func (it *SovereignPoolALMSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SovereignPoolALMSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SovereignPoolALMSet represents a ALMSet event raised by the SovereignPool contract.
type SovereignPoolALMSet struct {
	Alm common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterALMSet is a free log retrieval operation binding the contract event 0x1d56850f49455a17df2bb41dd638797cdd462d3b4034b169d7979c2df1413554.
//
// Solidity: event ALMSet(address alm)
func (_SovereignPool *SovereignPoolFilterer) FilterALMSet(opts *bind.FilterOpts) (*SovereignPoolALMSetIterator, error) {

	logs, sub, err := _SovereignPool.contract.FilterLogs(opts, "ALMSet")
	if err != nil {
		return nil, err
	}
	return &SovereignPoolALMSetIterator{contract: _SovereignPool.contract, event: "ALMSet", logs: logs, sub: sub}, nil
}

// WatchALMSet is a free log subscription operation binding the contract event 0x1d56850f49455a17df2bb41dd638797cdd462d3b4034b169d7979c2df1413554.
//
// Solidity: event ALMSet(address alm)
func (_SovereignPool *SovereignPoolFilterer) WatchALMSet(opts *bind.WatchOpts, sink chan<- *SovereignPoolALMSet) (event.Subscription, error) {

	logs, sub, err := _SovereignPool.contract.WatchLogs(opts, "ALMSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SovereignPoolALMSet)
				if err := _SovereignPool.contract.UnpackLog(event, "ALMSet", log); err != nil {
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

// ParseALMSet is a log parse operation binding the contract event 0x1d56850f49455a17df2bb41dd638797cdd462d3b4034b169d7979c2df1413554.
//
// Solidity: event ALMSet(address alm)
func (_SovereignPool *SovereignPoolFilterer) ParseALMSet(log types.Log) (*SovereignPoolALMSet, error) {
	event := new(SovereignPoolALMSet)
	if err := _SovereignPool.contract.UnpackLog(event, "ALMSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SovereignPoolSwapFeeModuleSetIterator is returned from FilterSwapFeeModuleSet and is used to iterate over the raw logs and unpacked data for SwapFeeModuleSet events raised by the SovereignPool contract.
type SovereignPoolSwapFeeModuleSetIterator struct {
	Event *SovereignPoolSwapFeeModuleSet // Event containing the contract specifics and raw log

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
func (it *SovereignPoolSwapFeeModuleSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SovereignPoolSwapFeeModuleSet)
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
		it.Event = new(SovereignPoolSwapFeeModuleSet)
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
func (it *SovereignPoolSwapFeeModuleSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SovereignPoolSwapFeeModuleSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SovereignPoolSwapFeeModuleSet represents a SwapFeeModuleSet event raised by the SovereignPool contract.
type SovereignPoolSwapFeeModuleSet struct {
	SwapFeeModule common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterSwapFeeModuleSet is a free log retrieval operation binding the contract event 0xe0d3edb906e9f17a6c8342bada5bdd7051f42bbed87eec9af9e69cd75ad98bd2.
//
// Solidity: event SwapFeeModuleSet(address swapFeeModule)
func (_SovereignPool *SovereignPoolFilterer) FilterSwapFeeModuleSet(opts *bind.FilterOpts) (*SovereignPoolSwapFeeModuleSetIterator, error) {

	logs, sub, err := _SovereignPool.contract.FilterLogs(opts, "SwapFeeModuleSet")
	if err != nil {
		return nil, err
	}
	return &SovereignPoolSwapFeeModuleSetIterator{contract: _SovereignPool.contract, event: "SwapFeeModuleSet", logs: logs, sub: sub}, nil
}

// WatchSwapFeeModuleSet is a free log subscription operation binding the contract event 0xe0d3edb906e9f17a6c8342bada5bdd7051f42bbed87eec9af9e69cd75ad98bd2.
//
// Solidity: event SwapFeeModuleSet(address swapFeeModule)
func (_SovereignPool *SovereignPoolFilterer) WatchSwapFeeModuleSet(opts *bind.WatchOpts, sink chan<- *SovereignPoolSwapFeeModuleSet) (event.Subscription, error) {

	logs, sub, err := _SovereignPool.contract.WatchLogs(opts, "SwapFeeModuleSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SovereignPoolSwapFeeModuleSet)
				if err := _SovereignPool.contract.UnpackLog(event, "SwapFeeModuleSet", log); err != nil {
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

// ParseSwapFeeModuleSet is a log parse operation binding the contract event 0xe0d3edb906e9f17a6c8342bada5bdd7051f42bbed87eec9af9e69cd75ad98bd2.
//
// Solidity: event SwapFeeModuleSet(address swapFeeModule)
func (_SovereignPool *SovereignPoolFilterer) ParseSwapFeeModuleSet(log types.Log) (*SovereignPoolSwapFeeModuleSet, error) {
	event := new(SovereignPoolSwapFeeModuleSet)
	if err := _SovereignPool.contract.UnpackLog(event, "SwapFeeModuleSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SovereignPoolWithdrawalModuleSetIterator is returned from FilterWithdrawalModuleSet and is used to iterate over the raw logs and unpacked data for WithdrawalModuleSet events raised by the SovereignPool contract.
type SovereignPoolWithdrawalModuleSetIterator struct {
	Event *SovereignPoolWithdrawalModuleSet // Event containing the contract specifics and raw log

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
func (it *SovereignPoolWithdrawalModuleSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SovereignPoolWithdrawalModuleSet)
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
		it.Event = new(SovereignPoolWithdrawalModuleSet)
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
func (it *SovereignPoolWithdrawalModuleSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SovereignPoolWithdrawalModuleSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SovereignPoolWithdrawalModuleSet represents a WithdrawalModuleSet event raised by the SovereignPool contract.
type SovereignPoolWithdrawalModuleSet struct {
	WithdrawalModule common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterWithdrawalModuleSet is a free log retrieval operation binding the contract event 0xc72ef4a33852d89759748795117fe25697e0f54943b7d6796cafab7ec16e8dfb.
//
// Solidity: event WithdrawalModuleSet(address withdrawalModule)
func (_SovereignPool *SovereignPoolFilterer) FilterWithdrawalModuleSet(opts *bind.FilterOpts) (*SovereignPoolWithdrawalModuleSetIterator, error) {

	logs, sub, err := _SovereignPool.contract.FilterLogs(opts, "WithdrawalModuleSet")
	if err != nil {
		return nil, err
	}
	return &SovereignPoolWithdrawalModuleSetIterator{contract: _SovereignPool.contract, event: "WithdrawalModuleSet", logs: logs, sub: sub}, nil
}

// WatchWithdrawalModuleSet is a free log subscription operation binding the contract event 0xc72ef4a33852d89759748795117fe25697e0f54943b7d6796cafab7ec16e8dfb.
//
// Solidity: event WithdrawalModuleSet(address withdrawalModule)
func (_SovereignPool *SovereignPoolFilterer) WatchWithdrawalModuleSet(opts *bind.WatchOpts, sink chan<- *SovereignPoolWithdrawalModuleSet) (event.Subscription, error) {

	logs, sub, err := _SovereignPool.contract.WatchLogs(opts, "WithdrawalModuleSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SovereignPoolWithdrawalModuleSet)
				if err := _SovereignPool.contract.UnpackLog(event, "WithdrawalModuleSet", log); err != nil {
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

// ParseWithdrawalModuleSet is a log parse operation binding the contract event 0xc72ef4a33852d89759748795117fe25697e0f54943b7d6796cafab7ec16e8dfb.
//
// Solidity: event WithdrawalModuleSet(address withdrawalModule)
func (_SovereignPool *SovereignPoolFilterer) ParseWithdrawalModuleSet(log types.Log) (*SovereignPoolWithdrawalModuleSet, error) {
	event := new(SovereignPoolWithdrawalModuleSet)
	if err := _SovereignPool.contract.UnpackLog(event, "WithdrawalModuleSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
