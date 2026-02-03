// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package uniswap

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

// IFeeControllerBaseFee is an auto generated low-level Go binding around an user-defined struct.
type IFeeControllerBaseFee struct {
	BaseFeeBps *big.Int
	WToken0In  *big.Int
	WToken1In  *big.Int
}

// IFeeControllerDynamicFeeState is an auto generated low-level Go binding around an user-defined struct.
type IFeeControllerDynamicFeeState struct {
	CurrentBps  *big.Int
	Initialized uint8
}

// FeePoolMetaData contains all meta data concerning the FeePool contract.
var FeePoolMetaData = &bind.MetaData{
	ABI: "[{\"constant\":true,\"inputs\":[],\"name\":\"swapFee\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"feeAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getSwapFee\",\"outputs\":[{\"internalType\":\"uint16\",\"name\":\"\",\"type\":\"uint16\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"name\":\"LpFeeUpdated\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"poolFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeBP\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fee\",\"outputs\":[{\"components\":[{\"internalType\":\"uint24\",\"name\":\"baseFeeBps\",\"type\":\"uint24\"},{\"internalType\":\"uint256\",\"name\":\"wToken0In\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"wToken1In\",\"type\":\"uint256\"}],\"internalType\":\"structIFeeController.BaseFee\",\"name\":\"baseFee\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint24\",\"name\":\"currentBps\",\"type\":\"uint24\"},{\"internalType\":\"uint8\",\"name\":\"initialized\",\"type\":\"uint8\"}],\"internalType\":\"structIFeeController.DynamicFeeState\",\"name\":\"dynamicFee\",\"type\":\"tuple\"},{\"internalType\":\"uint24\",\"name\":\"protocolShareBps\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// FeePoolABI is the input ABI used to generate the binding from.
// Deprecated: Use FeePoolMetaData.ABI instead.
var FeePoolABI = FeePoolMetaData.ABI

// FeePool is an auto generated Go binding around an Ethereum contract.
type FeePool struct {
	FeePoolCaller     // Read-only binding to the contract
	FeePoolTransactor // Write-only binding to the contract
	FeePoolFilterer   // Log filterer for contract events
}

// FeePoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type FeePoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FeePoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type FeePoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FeePoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type FeePoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FeePoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type FeePoolSession struct {
	Contract     *FeePool          // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// FeePoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type FeePoolCallerSession struct {
	Contract *FeePoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts  // Call options to use throughout this session
}

// FeePoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type FeePoolTransactorSession struct {
	Contract     *FeePoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// FeePoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type FeePoolRaw struct {
	Contract *FeePool // Generic contract binding to access the raw methods on
}

// FeePoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type FeePoolCallerRaw struct {
	Contract *FeePoolCaller // Generic read-only contract binding to access the raw methods on
}

// FeePoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type FeePoolTransactorRaw struct {
	Contract *FeePoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewFeePool creates a new instance of FeePool, bound to a specific deployed contract.
func NewFeePool(address common.Address, backend bind.ContractBackend) (*FeePool, error) {
	contract, err := bindFeePool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &FeePool{FeePoolCaller: FeePoolCaller{contract: contract}, FeePoolTransactor: FeePoolTransactor{contract: contract}, FeePoolFilterer: FeePoolFilterer{contract: contract}}, nil
}

// NewFeePoolCaller creates a new read-only instance of FeePool, bound to a specific deployed contract.
func NewFeePoolCaller(address common.Address, caller bind.ContractCaller) (*FeePoolCaller, error) {
	contract, err := bindFeePool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &FeePoolCaller{contract: contract}, nil
}

// NewFeePoolTransactor creates a new write-only instance of FeePool, bound to a specific deployed contract.
func NewFeePoolTransactor(address common.Address, transactor bind.ContractTransactor) (*FeePoolTransactor, error) {
	contract, err := bindFeePool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &FeePoolTransactor{contract: contract}, nil
}

// NewFeePoolFilterer creates a new log filterer instance of FeePool, bound to a specific deployed contract.
func NewFeePoolFilterer(address common.Address, filterer bind.ContractFilterer) (*FeePoolFilterer, error) {
	contract, err := bindFeePool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &FeePoolFilterer{contract: contract}, nil
}

// bindFeePool binds a generic wrapper to an already deployed contract.
func bindFeePool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := FeePoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FeePool *FeePoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FeePool.Contract.FeePoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FeePool *FeePoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FeePool.Contract.FeePoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FeePool *FeePoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FeePool.Contract.FeePoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FeePool *FeePoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FeePool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FeePool *FeePoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FeePool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FeePool *FeePoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FeePool.Contract.contract.Transact(opts, method, params...)
}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint256)
func (_FeePool *FeePoolCaller) Fee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _FeePool.contract.Call(opts, &out, "fee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint256)
func (_FeePool *FeePoolSession) Fee() (*big.Int, error) {
	return _FeePool.Contract.Fee(&_FeePool.CallOpts)
}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint256)
func (_FeePool *FeePoolCallerSession) Fee() (*big.Int, error) {
	return _FeePool.Contract.Fee(&_FeePool.CallOpts)
}

// Fee0 is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns((uint24,uint256,uint256) baseFee, (uint24,uint8) dynamicFee, uint24 protocolShareBps)
func (_FeePool *FeePoolCaller) Fee0(opts *bind.CallOpts) (struct {
	BaseFee          IFeeControllerBaseFee
	DynamicFee       IFeeControllerDynamicFeeState
	ProtocolShareBps *big.Int
}, error) {
	var out []interface{}
	err := _FeePool.contract.Call(opts, &out, "fee0")

	outstruct := new(struct {
		BaseFee          IFeeControllerBaseFee
		DynamicFee       IFeeControllerDynamicFeeState
		ProtocolShareBps *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.BaseFee = *abi.ConvertType(out[0], new(IFeeControllerBaseFee)).(*IFeeControllerBaseFee)
	outstruct.DynamicFee = *abi.ConvertType(out[1], new(IFeeControllerDynamicFeeState)).(*IFeeControllerDynamicFeeState)
	outstruct.ProtocolShareBps = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Fee0 is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns((uint24,uint256,uint256) baseFee, (uint24,uint8) dynamicFee, uint24 protocolShareBps)
func (_FeePool *FeePoolSession) Fee0() (struct {
	BaseFee          IFeeControllerBaseFee
	DynamicFee       IFeeControllerDynamicFeeState
	ProtocolShareBps *big.Int
}, error) {
	return _FeePool.Contract.Fee0(&_FeePool.CallOpts)
}

// Fee0 is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns((uint24,uint256,uint256) baseFee, (uint24,uint8) dynamicFee, uint24 protocolShareBps)
func (_FeePool *FeePoolCallerSession) Fee0() (struct {
	BaseFee          IFeeControllerBaseFee
	DynamicFee       IFeeControllerDynamicFeeState
	ProtocolShareBps *big.Int
}, error) {
	return _FeePool.Contract.Fee0(&_FeePool.CallOpts)
}

// FeeAmount is a free data retrieval call binding the contract method 0x69e15404.
//
// Solidity: function feeAmount() view returns(uint256)
func (_FeePool *FeePoolCaller) FeeAmount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _FeePool.contract.Call(opts, &out, "feeAmount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FeeAmount is a free data retrieval call binding the contract method 0x69e15404.
//
// Solidity: function feeAmount() view returns(uint256)
func (_FeePool *FeePoolSession) FeeAmount() (*big.Int, error) {
	return _FeePool.Contract.FeeAmount(&_FeePool.CallOpts)
}

// FeeAmount is a free data retrieval call binding the contract method 0x69e15404.
//
// Solidity: function feeAmount() view returns(uint256)
func (_FeePool *FeePoolCallerSession) FeeAmount() (*big.Int, error) {
	return _FeePool.Contract.FeeAmount(&_FeePool.CallOpts)
}

// FeeBP is a free data retrieval call binding the contract method 0x017f6fae.
//
// Solidity: function feeBP() view returns(uint256)
func (_FeePool *FeePoolCaller) FeeBP(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _FeePool.contract.Call(opts, &out, "feeBP")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FeeBP is a free data retrieval call binding the contract method 0x017f6fae.
//
// Solidity: function feeBP() view returns(uint256)
func (_FeePool *FeePoolSession) FeeBP() (*big.Int, error) {
	return _FeePool.Contract.FeeBP(&_FeePool.CallOpts)
}

// FeeBP is a free data retrieval call binding the contract method 0x017f6fae.
//
// Solidity: function feeBP() view returns(uint256)
func (_FeePool *FeePoolCallerSession) FeeBP() (*big.Int, error) {
	return _FeePool.Contract.FeeBP(&_FeePool.CallOpts)
}

// FeeId is a free data retrieval call binding the contract method 0x3f853902.
//
// Solidity: function feeId() view returns(bytes32)
func (_FeePool *FeePoolCaller) FeeId(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _FeePool.contract.Call(opts, &out, "feeId")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// FeeId is a free data retrieval call binding the contract method 0x3f853902.
//
// Solidity: function feeId() view returns(bytes32)
func (_FeePool *FeePoolSession) FeeId() ([32]byte, error) {
	return _FeePool.Contract.FeeId(&_FeePool.CallOpts)
}

// FeeId is a free data retrieval call binding the contract method 0x3f853902.
//
// Solidity: function feeId() view returns(bytes32)
func (_FeePool *FeePoolCallerSession) FeeId() ([32]byte, error) {
	return _FeePool.Contract.FeeId(&_FeePool.CallOpts)
}

// GetFee is a free data retrieval call binding the contract method 0xced72f87.
//
// Solidity: function getFee() view returns(uint256 fee)
func (_FeePool *FeePoolCaller) GetFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _FeePool.contract.Call(opts, &out, "getFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetFee is a free data retrieval call binding the contract method 0xced72f87.
//
// Solidity: function getFee() view returns(uint256 fee)
func (_FeePool *FeePoolSession) GetFee() (*big.Int, error) {
	return _FeePool.Contract.GetFee(&_FeePool.CallOpts)
}

// GetFee is a free data retrieval call binding the contract method 0xced72f87.
//
// Solidity: function getFee() view returns(uint256 fee)
func (_FeePool *FeePoolCallerSession) GetFee() (*big.Int, error) {
	return _FeePool.Contract.GetFee(&_FeePool.CallOpts)
}

// GetSwapFee is a free data retrieval call binding the contract method 0xd4cadf68.
//
// Solidity: function getSwapFee() view returns(uint16)
func (_FeePool *FeePoolCaller) GetSwapFee(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _FeePool.contract.Call(opts, &out, "getSwapFee")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// GetSwapFee is a free data retrieval call binding the contract method 0xd4cadf68.
//
// Solidity: function getSwapFee() view returns(uint16)
func (_FeePool *FeePoolSession) GetSwapFee() (uint16, error) {
	return _FeePool.Contract.GetSwapFee(&_FeePool.CallOpts)
}

// GetSwapFee is a free data retrieval call binding the contract method 0xd4cadf68.
//
// Solidity: function getSwapFee() view returns(uint16)
func (_FeePool *FeePoolCallerSession) GetSwapFee() (uint16, error) {
	return _FeePool.Contract.GetSwapFee(&_FeePool.CallOpts)
}

// PoolFee is a free data retrieval call binding the contract method 0x089fe6aa.
//
// Solidity: function poolFee() view returns(uint256)
func (_FeePool *FeePoolCaller) PoolFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _FeePool.contract.Call(opts, &out, "poolFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PoolFee is a free data retrieval call binding the contract method 0x089fe6aa.
//
// Solidity: function poolFee() view returns(uint256)
func (_FeePool *FeePoolSession) PoolFee() (*big.Int, error) {
	return _FeePool.Contract.PoolFee(&_FeePool.CallOpts)
}

// PoolFee is a free data retrieval call binding the contract method 0x089fe6aa.
//
// Solidity: function poolFee() view returns(uint256)
func (_FeePool *FeePoolCallerSession) PoolFee() (*big.Int, error) {
	return _FeePool.Contract.PoolFee(&_FeePool.CallOpts)
}

// SwapFee is a free data retrieval call binding the contract method 0x54cf2aeb.
//
// Solidity: function swapFee() view returns(uint32)
func (_FeePool *FeePoolCaller) SwapFee(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _FeePool.contract.Call(opts, &out, "swapFee")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// SwapFee is a free data retrieval call binding the contract method 0x54cf2aeb.
//
// Solidity: function swapFee() view returns(uint32)
func (_FeePool *FeePoolSession) SwapFee() (uint32, error) {
	return _FeePool.Contract.SwapFee(&_FeePool.CallOpts)
}

// SwapFee is a free data retrieval call binding the contract method 0x54cf2aeb.
//
// Solidity: function swapFee() view returns(uint32)
func (_FeePool *FeePoolCallerSession) SwapFee() (uint32, error) {
	return _FeePool.Contract.SwapFee(&_FeePool.CallOpts)
}

// TotalFee is a free data retrieval call binding the contract method 0x1df4ccfc.
//
// Solidity: function totalFee() view returns(uint256)
func (_FeePool *FeePoolCaller) TotalFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _FeePool.contract.Call(opts, &out, "totalFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalFee is a free data retrieval call binding the contract method 0x1df4ccfc.
//
// Solidity: function totalFee() view returns(uint256)
func (_FeePool *FeePoolSession) TotalFee() (*big.Int, error) {
	return _FeePool.Contract.TotalFee(&_FeePool.CallOpts)
}

// TotalFee is a free data retrieval call binding the contract method 0x1df4ccfc.
//
// Solidity: function totalFee() view returns(uint256)
func (_FeePool *FeePoolCallerSession) TotalFee() (*big.Int, error) {
	return _FeePool.Contract.TotalFee(&_FeePool.CallOpts)
}

// FeePoolLpFeeUpdatedIterator is returned from FilterLpFeeUpdated and is used to iterate over the raw logs and unpacked data for LpFeeUpdated events raised by the FeePool contract.
type FeePoolLpFeeUpdatedIterator struct {
	Event *FeePoolLpFeeUpdated // Event containing the contract specifics and raw log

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
func (it *FeePoolLpFeeUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FeePoolLpFeeUpdated)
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
		it.Event = new(FeePoolLpFeeUpdated)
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
func (it *FeePoolLpFeeUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FeePoolLpFeeUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FeePoolLpFeeUpdated represents a LpFeeUpdated event raised by the FeePool contract.
type FeePoolLpFeeUpdated struct {
	Fee *big.Int
	Raw types.Log // Blockchain specific contextual infos
}

// FilterLpFeeUpdated is a free log retrieval operation binding the contract event 0x2ade3fe6cec488ed9b13e36f5179edfbca9998fecc5926cf57335558671d5f95.
//
// Solidity: event LpFeeUpdated(uint256 fee)
func (_FeePool *FeePoolFilterer) FilterLpFeeUpdated(opts *bind.FilterOpts) (*FeePoolLpFeeUpdatedIterator, error) {

	logs, sub, err := _FeePool.contract.FilterLogs(opts, "LpFeeUpdated")
	if err != nil {
		return nil, err
	}
	return &FeePoolLpFeeUpdatedIterator{contract: _FeePool.contract, event: "LpFeeUpdated", logs: logs, sub: sub}, nil
}

// WatchLpFeeUpdated is a free log subscription operation binding the contract event 0x2ade3fe6cec488ed9b13e36f5179edfbca9998fecc5926cf57335558671d5f95.
//
// Solidity: event LpFeeUpdated(uint256 fee)
func (_FeePool *FeePoolFilterer) WatchLpFeeUpdated(opts *bind.WatchOpts, sink chan<- *FeePoolLpFeeUpdated) (event.Subscription, error) {

	logs, sub, err := _FeePool.contract.WatchLogs(opts, "LpFeeUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FeePoolLpFeeUpdated)
				if err := _FeePool.contract.UnpackLog(event, "LpFeeUpdated", log); err != nil {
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

// ParseLpFeeUpdated is a log parse operation binding the contract event 0x2ade3fe6cec488ed9b13e36f5179edfbca9998fecc5926cf57335558671d5f95.
//
// Solidity: event LpFeeUpdated(uint256 fee)
func (_FeePool *FeePoolFilterer) ParseLpFeeUpdated(log types.Log) (*FeePoolLpFeeUpdated, error) {
	event := new(FeePoolLpFeeUpdated)
	if err := _FeePool.contract.UnpackLog(event, "LpFeeUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
