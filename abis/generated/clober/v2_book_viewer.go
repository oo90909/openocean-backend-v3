// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package clober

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

// IBookViewerLiquidity is an auto generated low-level Go binding around an user-defined struct.
type IBookViewerLiquidity struct {
	Tick  *big.Int
	Depth uint64
}

// // IControllerSpendOrderParams is an auto generated low-level Go binding around an user-defined struct.
// type IControllerSpendOrderParams struct {
// 	Id             *big.Int
// 	LimitPrice     *big.Int
// 	BaseAmount     *big.Int
// 	MinQuoteAmount *big.Int
// 	HookData       []byte
// }

// // IControllerTakeOrderParams is an auto generated low-level Go binding around an user-defined struct.
// type IControllerTakeOrderParams struct {
// 	Id            *big.Int
// 	LimitPrice    *big.Int
// 	QuoteAmount   *big.Int
// 	MaxBaseAmount *big.Int
// 	HookData      []byte
// }

// CloberV2BookViewerMetaData contains all meta data concerning the CloberV2BookViewer contract.
var CloberV2BookViewerMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousImplementation\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newImplementation\",\"type\":\"address\"}],\"name\":\"ProxyImplementationUpdated\",\"type\":\"event\"},{\"stateMutability\":\"payable\",\"type\":\"fallback\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"id\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newImplementation\",\"type\":\"address\"}],\"name\":\"upgradeTo\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newImplementation\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"upgradeToAndCall\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"},{\"inputs\":[],\"name\":\"InvalidTick\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"SafeCastOverflowedUintToInt\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"bookManager\",\"outputs\":[{\"internalType\":\"contractIBookManager\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"BookId\",\"name\":\"id\",\"type\":\"uint192\"},{\"internalType\":\"uint256\",\"name\":\"limitPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"quoteAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxBaseAmount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"internalType\":\"structIController.TakeOrderParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"getExpectedInput\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"takenQuoteAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"spentBaseAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"BookId\",\"name\":\"id\",\"type\":\"uint192\"},{\"internalType\":\"uint256\",\"name\":\"limitPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"baseAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minQuoteAmount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"internalType\":\"structIController.SpendOrderParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"getExpectedOutput\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"takenQuoteAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"spentBaseAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"BookId\",\"name\":\"id\",\"type\":\"uint192\"},{\"internalType\":\"Tick\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint256\",\"name\":\"n\",\"type\":\"uint256\"}],\"name\":\"getLiquidity\",\"outputs\":[{\"components\":[{\"internalType\":\"Tick\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint64\",\"name\":\"depth\",\"type\":\"uint64\"}],\"internalType\":\"structIBookViewer.Liquidity[]\",\"name\":\"liquidity\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"implementationAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ownerAddress\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"stateMutability\":\"payable\",\"type\":\"constructor\"}]",
}

// CloberV2BookViewerABI is the input ABI used to generate the binding from.
// Deprecated: Use CloberV2BookViewerMetaData.ABI instead.
var CloberV2BookViewerABI = CloberV2BookViewerMetaData.ABI

// CloberV2BookViewer is an auto generated Go binding around an Ethereum contract.
type CloberV2BookViewer struct {
	CloberV2BookViewerCaller     // Read-only binding to the contract
	CloberV2BookViewerTransactor // Write-only binding to the contract
	CloberV2BookViewerFilterer   // Log filterer for contract events
}

// CloberV2BookViewerCaller is an auto generated read-only Go binding around an Ethereum contract.
type CloberV2BookViewerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CloberV2BookViewerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type CloberV2BookViewerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CloberV2BookViewerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type CloberV2BookViewerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CloberV2BookViewerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type CloberV2BookViewerSession struct {
	Contract     *CloberV2BookViewer // Generic contract binding to set the session for
	CallOpts     bind.CallOpts       // Call options to use throughout this session
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// CloberV2BookViewerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type CloberV2BookViewerCallerSession struct {
	Contract *CloberV2BookViewerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts             // Call options to use throughout this session
}

// CloberV2BookViewerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type CloberV2BookViewerTransactorSession struct {
	Contract     *CloberV2BookViewerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts             // Transaction auth options to use throughout this session
}

// CloberV2BookViewerRaw is an auto generated low-level Go binding around an Ethereum contract.
type CloberV2BookViewerRaw struct {
	Contract *CloberV2BookViewer // Generic contract binding to access the raw methods on
}

// CloberV2BookViewerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type CloberV2BookViewerCallerRaw struct {
	Contract *CloberV2BookViewerCaller // Generic read-only contract binding to access the raw methods on
}

// CloberV2BookViewerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type CloberV2BookViewerTransactorRaw struct {
	Contract *CloberV2BookViewerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewCloberV2BookViewer creates a new instance of CloberV2BookViewer, bound to a specific deployed contract.
func NewCloberV2BookViewer(address common.Address, backend bind.ContractBackend) (*CloberV2BookViewer, error) {
	contract, err := bindCloberV2BookViewer(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookViewer{CloberV2BookViewerCaller: CloberV2BookViewerCaller{contract: contract}, CloberV2BookViewerTransactor: CloberV2BookViewerTransactor{contract: contract}, CloberV2BookViewerFilterer: CloberV2BookViewerFilterer{contract: contract}}, nil
}

// NewCloberV2BookViewerCaller creates a new read-only instance of CloberV2BookViewer, bound to a specific deployed contract.
func NewCloberV2BookViewerCaller(address common.Address, caller bind.ContractCaller) (*CloberV2BookViewerCaller, error) {
	contract, err := bindCloberV2BookViewer(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookViewerCaller{contract: contract}, nil
}

// NewCloberV2BookViewerTransactor creates a new write-only instance of CloberV2BookViewer, bound to a specific deployed contract.
func NewCloberV2BookViewerTransactor(address common.Address, transactor bind.ContractTransactor) (*CloberV2BookViewerTransactor, error) {
	contract, err := bindCloberV2BookViewer(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookViewerTransactor{contract: contract}, nil
}

// NewCloberV2BookViewerFilterer creates a new log filterer instance of CloberV2BookViewer, bound to a specific deployed contract.
func NewCloberV2BookViewerFilterer(address common.Address, filterer bind.ContractFilterer) (*CloberV2BookViewerFilterer, error) {
	contract, err := bindCloberV2BookViewer(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookViewerFilterer{contract: contract}, nil
}

// bindCloberV2BookViewer binds a generic wrapper to an already deployed contract.
func bindCloberV2BookViewer(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := CloberV2BookViewerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CloberV2BookViewer *CloberV2BookViewerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CloberV2BookViewer.Contract.CloberV2BookViewerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CloberV2BookViewer *CloberV2BookViewerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CloberV2BookViewer.Contract.CloberV2BookViewerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CloberV2BookViewer *CloberV2BookViewerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CloberV2BookViewer.Contract.CloberV2BookViewerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CloberV2BookViewer *CloberV2BookViewerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CloberV2BookViewer.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CloberV2BookViewer *CloberV2BookViewerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CloberV2BookViewer.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CloberV2BookViewer *CloberV2BookViewerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CloberV2BookViewer.Contract.contract.Transact(opts, method, params...)
}

// BookManager is a free data retrieval call binding the contract method 0x3f322bc9.
//
// Solidity: function bookManager() view returns(address)
func (_CloberV2BookViewer *CloberV2BookViewerCaller) BookManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CloberV2BookViewer.contract.Call(opts, &out, "bookManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BookManager is a free data retrieval call binding the contract method 0x3f322bc9.
//
// Solidity: function bookManager() view returns(address)
func (_CloberV2BookViewer *CloberV2BookViewerSession) BookManager() (common.Address, error) {
	return _CloberV2BookViewer.Contract.BookManager(&_CloberV2BookViewer.CallOpts)
}

// BookManager is a free data retrieval call binding the contract method 0x3f322bc9.
//
// Solidity: function bookManager() view returns(address)
func (_CloberV2BookViewer *CloberV2BookViewerCallerSession) BookManager() (common.Address, error) {
	return _CloberV2BookViewer.Contract.BookManager(&_CloberV2BookViewer.CallOpts)
}

// GetExpectedInput is a free data retrieval call binding the contract method 0x130391b6.
//
// Solidity: function getExpectedInput((uint192,uint256,uint256,uint256,bytes) params) view returns(uint256 takenQuoteAmount, uint256 spentBaseAmount)
func (_CloberV2BookViewer *CloberV2BookViewerCaller) GetExpectedInput(opts *bind.CallOpts, params IControllerTakeOrderParams) (struct {
	TakenQuoteAmount *big.Int
	SpentBaseAmount  *big.Int
}, error) {
	var out []interface{}
	err := _CloberV2BookViewer.contract.Call(opts, &out, "getExpectedInput", params)

	outstruct := new(struct {
		TakenQuoteAmount *big.Int
		SpentBaseAmount  *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.TakenQuoteAmount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.SpentBaseAmount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetExpectedInput is a free data retrieval call binding the contract method 0x130391b6.
//
// Solidity: function getExpectedInput((uint192,uint256,uint256,uint256,bytes) params) view returns(uint256 takenQuoteAmount, uint256 spentBaseAmount)
func (_CloberV2BookViewer *CloberV2BookViewerSession) GetExpectedInput(params IControllerTakeOrderParams) (struct {
	TakenQuoteAmount *big.Int
	SpentBaseAmount  *big.Int
}, error) {
	return _CloberV2BookViewer.Contract.GetExpectedInput(&_CloberV2BookViewer.CallOpts, params)
}

// GetExpectedInput is a free data retrieval call binding the contract method 0x130391b6.
//
// Solidity: function getExpectedInput((uint192,uint256,uint256,uint256,bytes) params) view returns(uint256 takenQuoteAmount, uint256 spentBaseAmount)
func (_CloberV2BookViewer *CloberV2BookViewerCallerSession) GetExpectedInput(params IControllerTakeOrderParams) (struct {
	TakenQuoteAmount *big.Int
	SpentBaseAmount  *big.Int
}, error) {
	return _CloberV2BookViewer.Contract.GetExpectedInput(&_CloberV2BookViewer.CallOpts, params)
}

// GetExpectedOutput is a free data retrieval call binding the contract method 0x0202121a.
//
// Solidity: function getExpectedOutput((uint192,uint256,uint256,uint256,bytes) params) view returns(uint256 takenQuoteAmount, uint256 spentBaseAmount)
func (_CloberV2BookViewer *CloberV2BookViewerCaller) GetExpectedOutput(opts *bind.CallOpts, params IControllerSpendOrderParams) (struct {
	TakenQuoteAmount *big.Int
	SpentBaseAmount  *big.Int
}, error) {
	var out []interface{}
	err := _CloberV2BookViewer.contract.Call(opts, &out, "getExpectedOutput", params)

	outstruct := new(struct {
		TakenQuoteAmount *big.Int
		SpentBaseAmount  *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.TakenQuoteAmount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.SpentBaseAmount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetExpectedOutput is a free data retrieval call binding the contract method 0x0202121a.
//
// Solidity: function getExpectedOutput((uint192,uint256,uint256,uint256,bytes) params) view returns(uint256 takenQuoteAmount, uint256 spentBaseAmount)
func (_CloberV2BookViewer *CloberV2BookViewerSession) GetExpectedOutput(params IControllerSpendOrderParams) (struct {
	TakenQuoteAmount *big.Int
	SpentBaseAmount  *big.Int
}, error) {
	return _CloberV2BookViewer.Contract.GetExpectedOutput(&_CloberV2BookViewer.CallOpts, params)
}

// GetExpectedOutput is a free data retrieval call binding the contract method 0x0202121a.
//
// Solidity: function getExpectedOutput((uint192,uint256,uint256,uint256,bytes) params) view returns(uint256 takenQuoteAmount, uint256 spentBaseAmount)
func (_CloberV2BookViewer *CloberV2BookViewerCallerSession) GetExpectedOutput(params IControllerSpendOrderParams) (struct {
	TakenQuoteAmount *big.Int
	SpentBaseAmount  *big.Int
}, error) {
	return _CloberV2BookViewer.Contract.GetExpectedOutput(&_CloberV2BookViewer.CallOpts, params)
}

// GetLiquidity is a free data retrieval call binding the contract method 0x694d8a29.
//
// Solidity: function getLiquidity(uint192 id, int24 tick, uint256 n) view returns((int24,uint64)[] liquidity)
func (_CloberV2BookViewer *CloberV2BookViewerCaller) GetLiquidity(opts *bind.CallOpts, id *big.Int, tick *big.Int, n *big.Int) ([]IBookViewerLiquidity, error) {
	var out []interface{}
	err := _CloberV2BookViewer.contract.Call(opts, &out, "getLiquidity", id, tick, n)

	if err != nil {
		return *new([]IBookViewerLiquidity), err
	}

	out0 := *abi.ConvertType(out[0], new([]IBookViewerLiquidity)).(*[]IBookViewerLiquidity)

	return out0, err

}

// GetLiquidity is a free data retrieval call binding the contract method 0x694d8a29.
//
// Solidity: function getLiquidity(uint192 id, int24 tick, uint256 n) view returns((int24,uint64)[] liquidity)
func (_CloberV2BookViewer *CloberV2BookViewerSession) GetLiquidity(id *big.Int, tick *big.Int, n *big.Int) ([]IBookViewerLiquidity, error) {
	return _CloberV2BookViewer.Contract.GetLiquidity(&_CloberV2BookViewer.CallOpts, id, tick, n)
}

// GetLiquidity is a free data retrieval call binding the contract method 0x694d8a29.
//
// Solidity: function getLiquidity(uint192 id, int24 tick, uint256 n) view returns((int24,uint64)[] liquidity)
func (_CloberV2BookViewer *CloberV2BookViewerCallerSession) GetLiquidity(id *big.Int, tick *big.Int, n *big.Int) ([]IBookViewerLiquidity, error) {
	return _CloberV2BookViewer.Contract.GetLiquidity(&_CloberV2BookViewer.CallOpts, id, tick, n)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CloberV2BookViewer *CloberV2BookViewerCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CloberV2BookViewer.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CloberV2BookViewer *CloberV2BookViewerSession) Owner() (common.Address, error) {
	return _CloberV2BookViewer.Contract.Owner(&_CloberV2BookViewer.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CloberV2BookViewer *CloberV2BookViewerCallerSession) Owner() (common.Address, error) {
	return _CloberV2BookViewer.Contract.Owner(&_CloberV2BookViewer.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) view returns(bool)
func (_CloberV2BookViewer *CloberV2BookViewerCaller) SupportsInterface(opts *bind.CallOpts, id [4]byte) (bool, error) {
	var out []interface{}
	err := _CloberV2BookViewer.contract.Call(opts, &out, "supportsInterface", id)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) view returns(bool)
func (_CloberV2BookViewer *CloberV2BookViewerSession) SupportsInterface(id [4]byte) (bool, error) {
	return _CloberV2BookViewer.Contract.SupportsInterface(&_CloberV2BookViewer.CallOpts, id)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) view returns(bool)
func (_CloberV2BookViewer *CloberV2BookViewerCallerSession) SupportsInterface(id [4]byte) (bool, error) {
	return _CloberV2BookViewer.Contract.SupportsInterface(&_CloberV2BookViewer.CallOpts, id)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_CloberV2BookViewer *CloberV2BookViewerTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _CloberV2BookViewer.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_CloberV2BookViewer *CloberV2BookViewerSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _CloberV2BookViewer.Contract.TransferOwnership(&_CloberV2BookViewer.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_CloberV2BookViewer *CloberV2BookViewerTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _CloberV2BookViewer.Contract.TransferOwnership(&_CloberV2BookViewer.TransactOpts, newOwner)
}

// UpgradeTo is a paid mutator transaction binding the contract method 0x3659cfe6.
//
// Solidity: function upgradeTo(address newImplementation) returns()
func (_CloberV2BookViewer *CloberV2BookViewerTransactor) UpgradeTo(opts *bind.TransactOpts, newImplementation common.Address) (*types.Transaction, error) {
	return _CloberV2BookViewer.contract.Transact(opts, "upgradeTo", newImplementation)
}

// UpgradeTo is a paid mutator transaction binding the contract method 0x3659cfe6.
//
// Solidity: function upgradeTo(address newImplementation) returns()
func (_CloberV2BookViewer *CloberV2BookViewerSession) UpgradeTo(newImplementation common.Address) (*types.Transaction, error) {
	return _CloberV2BookViewer.Contract.UpgradeTo(&_CloberV2BookViewer.TransactOpts, newImplementation)
}

// UpgradeTo is a paid mutator transaction binding the contract method 0x3659cfe6.
//
// Solidity: function upgradeTo(address newImplementation) returns()
func (_CloberV2BookViewer *CloberV2BookViewerTransactorSession) UpgradeTo(newImplementation common.Address) (*types.Transaction, error) {
	return _CloberV2BookViewer.Contract.UpgradeTo(&_CloberV2BookViewer.TransactOpts, newImplementation)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_CloberV2BookViewer *CloberV2BookViewerTransactor) UpgradeToAndCall(opts *bind.TransactOpts, newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _CloberV2BookViewer.contract.Transact(opts, "upgradeToAndCall", newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_CloberV2BookViewer *CloberV2BookViewerSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _CloberV2BookViewer.Contract.UpgradeToAndCall(&_CloberV2BookViewer.TransactOpts, newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_CloberV2BookViewer *CloberV2BookViewerTransactorSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _CloberV2BookViewer.Contract.UpgradeToAndCall(&_CloberV2BookViewer.TransactOpts, newImplementation, data)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_CloberV2BookViewer *CloberV2BookViewerTransactor) Fallback(opts *bind.TransactOpts, calldata []byte) (*types.Transaction, error) {
	return _CloberV2BookViewer.contract.RawTransact(opts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_CloberV2BookViewer *CloberV2BookViewerSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _CloberV2BookViewer.Contract.Fallback(&_CloberV2BookViewer.TransactOpts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_CloberV2BookViewer *CloberV2BookViewerTransactorSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _CloberV2BookViewer.Contract.Fallback(&_CloberV2BookViewer.TransactOpts, calldata)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_CloberV2BookViewer *CloberV2BookViewerTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CloberV2BookViewer.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_CloberV2BookViewer *CloberV2BookViewerSession) Receive() (*types.Transaction, error) {
	return _CloberV2BookViewer.Contract.Receive(&_CloberV2BookViewer.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_CloberV2BookViewer *CloberV2BookViewerTransactorSession) Receive() (*types.Transaction, error) {
	return _CloberV2BookViewer.Contract.Receive(&_CloberV2BookViewer.TransactOpts)
}

// CloberV2BookViewerOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the CloberV2BookViewer contract.
type CloberV2BookViewerOwnershipTransferredIterator struct {
	Event *CloberV2BookViewerOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *CloberV2BookViewerOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CloberV2BookViewerOwnershipTransferred)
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
		it.Event = new(CloberV2BookViewerOwnershipTransferred)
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
func (it *CloberV2BookViewerOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CloberV2BookViewerOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CloberV2BookViewerOwnershipTransferred represents a OwnershipTransferred event raised by the CloberV2BookViewer contract.
type CloberV2BookViewerOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_CloberV2BookViewer *CloberV2BookViewerFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*CloberV2BookViewerOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CloberV2BookViewer.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookViewerOwnershipTransferredIterator{contract: _CloberV2BookViewer.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_CloberV2BookViewer *CloberV2BookViewerFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *CloberV2BookViewerOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CloberV2BookViewer.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CloberV2BookViewerOwnershipTransferred)
				if err := _CloberV2BookViewer.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_CloberV2BookViewer *CloberV2BookViewerFilterer) ParseOwnershipTransferred(log types.Log) (*CloberV2BookViewerOwnershipTransferred, error) {
	event := new(CloberV2BookViewerOwnershipTransferred)
	if err := _CloberV2BookViewer.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CloberV2BookViewerProxyImplementationUpdatedIterator is returned from FilterProxyImplementationUpdated and is used to iterate over the raw logs and unpacked data for ProxyImplementationUpdated events raised by the CloberV2BookViewer contract.
type CloberV2BookViewerProxyImplementationUpdatedIterator struct {
	Event *CloberV2BookViewerProxyImplementationUpdated // Event containing the contract specifics and raw log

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
func (it *CloberV2BookViewerProxyImplementationUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CloberV2BookViewerProxyImplementationUpdated)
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
		it.Event = new(CloberV2BookViewerProxyImplementationUpdated)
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
func (it *CloberV2BookViewerProxyImplementationUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CloberV2BookViewerProxyImplementationUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CloberV2BookViewerProxyImplementationUpdated represents a ProxyImplementationUpdated event raised by the CloberV2BookViewer contract.
type CloberV2BookViewerProxyImplementationUpdated struct {
	PreviousImplementation common.Address
	NewImplementation      common.Address
	Raw                    types.Log // Blockchain specific contextual infos
}

// FilterProxyImplementationUpdated is a free log retrieval operation binding the contract event 0x5570d70a002632a7b0b3c9304cc89efb62d8da9eca0dbd7752c83b7379068296.
//
// Solidity: event ProxyImplementationUpdated(address indexed previousImplementation, address indexed newImplementation)
func (_CloberV2BookViewer *CloberV2BookViewerFilterer) FilterProxyImplementationUpdated(opts *bind.FilterOpts, previousImplementation []common.Address, newImplementation []common.Address) (*CloberV2BookViewerProxyImplementationUpdatedIterator, error) {

	var previousImplementationRule []interface{}
	for _, previousImplementationItem := range previousImplementation {
		previousImplementationRule = append(previousImplementationRule, previousImplementationItem)
	}
	var newImplementationRule []interface{}
	for _, newImplementationItem := range newImplementation {
		newImplementationRule = append(newImplementationRule, newImplementationItem)
	}

	logs, sub, err := _CloberV2BookViewer.contract.FilterLogs(opts, "ProxyImplementationUpdated", previousImplementationRule, newImplementationRule)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookViewerProxyImplementationUpdatedIterator{contract: _CloberV2BookViewer.contract, event: "ProxyImplementationUpdated", logs: logs, sub: sub}, nil
}

// WatchProxyImplementationUpdated is a free log subscription operation binding the contract event 0x5570d70a002632a7b0b3c9304cc89efb62d8da9eca0dbd7752c83b7379068296.
//
// Solidity: event ProxyImplementationUpdated(address indexed previousImplementation, address indexed newImplementation)
func (_CloberV2BookViewer *CloberV2BookViewerFilterer) WatchProxyImplementationUpdated(opts *bind.WatchOpts, sink chan<- *CloberV2BookViewerProxyImplementationUpdated, previousImplementation []common.Address, newImplementation []common.Address) (event.Subscription, error) {

	var previousImplementationRule []interface{}
	for _, previousImplementationItem := range previousImplementation {
		previousImplementationRule = append(previousImplementationRule, previousImplementationItem)
	}
	var newImplementationRule []interface{}
	for _, newImplementationItem := range newImplementation {
		newImplementationRule = append(newImplementationRule, newImplementationItem)
	}

	logs, sub, err := _CloberV2BookViewer.contract.WatchLogs(opts, "ProxyImplementationUpdated", previousImplementationRule, newImplementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CloberV2BookViewerProxyImplementationUpdated)
				if err := _CloberV2BookViewer.contract.UnpackLog(event, "ProxyImplementationUpdated", log); err != nil {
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

// ParseProxyImplementationUpdated is a log parse operation binding the contract event 0x5570d70a002632a7b0b3c9304cc89efb62d8da9eca0dbd7752c83b7379068296.
//
// Solidity: event ProxyImplementationUpdated(address indexed previousImplementation, address indexed newImplementation)
func (_CloberV2BookViewer *CloberV2BookViewerFilterer) ParseProxyImplementationUpdated(log types.Log) (*CloberV2BookViewerProxyImplementationUpdated, error) {
	event := new(CloberV2BookViewerProxyImplementationUpdated)
	if err := _CloberV2BookViewer.contract.UnpackLog(event, "ProxyImplementationUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
