// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package openocean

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

// ArbitrageExchangeArbitrageDescription is an auto generated low-level Go binding around an user-defined struct.
type ArbitrageExchangeArbitrageDescription struct {
	SrcToken    common.Address
	SrcReceiver common.Address
	DstReceiver common.Address
	Amount      *big.Int
	Flags       *big.Int
	Permit      []byte
}

// IOpenOceanCaller1CallDescription is an auto generated low-level Go binding around an user-defined struct.
type IOpenOceanCaller1CallDescription struct {
	Target   *big.Int
	GasLimit *big.Int
	Value    *big.Int
	Data     []byte
}

// ArbitrageExchangeMetaData contains all meta data concerning the ArbitrageExchange contract.
var ArbitrageExchangeMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIOpenOceanCaller1\",\"name\":\"caller\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"contractIERC20\",\"name\":\"srcToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"srcReceiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"dstReceiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"permit\",\"type\":\"bytes\"}],\"internalType\":\"structArbitrageExchange.ArbitrageDescription\",\"name\":\"desc\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"target\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"gasLimit\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"internalType\":\"structIOpenOceanCaller1.CallDescription[]\",\"name\":\"calls\",\"type\":\"tuple[]\"}],\"name\":\"execute\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"profit\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"}]",
}

// ArbitrageExchangeABI is the input ABI used to generate the binding from.
// Deprecated: Use ArbitrageExchangeMetaData.ABI instead.
var ArbitrageExchangeABI = ArbitrageExchangeMetaData.ABI

// ArbitrageExchange is an auto generated Go binding around an Ethereum contract.
type ArbitrageExchange struct {
	ArbitrageExchangeCaller     // Read-only binding to the contract
	ArbitrageExchangeTransactor // Write-only binding to the contract
	ArbitrageExchangeFilterer   // Log filterer for contract events
}

// ArbitrageExchangeCaller is an auto generated read-only Go binding around an Ethereum contract.
type ArbitrageExchangeCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ArbitrageExchangeTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ArbitrageExchangeTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ArbitrageExchangeFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ArbitrageExchangeFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ArbitrageExchangeSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ArbitrageExchangeSession struct {
	Contract     *ArbitrageExchange // Generic contract binding to set the session for
	CallOpts     bind.CallOpts      // Call options to use throughout this session
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// ArbitrageExchangeCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ArbitrageExchangeCallerSession struct {
	Contract *ArbitrageExchangeCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts            // Call options to use throughout this session
}

// ArbitrageExchangeTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ArbitrageExchangeTransactorSession struct {
	Contract     *ArbitrageExchangeTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts            // Transaction auth options to use throughout this session
}

// ArbitrageExchangeRaw is an auto generated low-level Go binding around an Ethereum contract.
type ArbitrageExchangeRaw struct {
	Contract *ArbitrageExchange // Generic contract binding to access the raw methods on
}

// ArbitrageExchangeCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ArbitrageExchangeCallerRaw struct {
	Contract *ArbitrageExchangeCaller // Generic read-only contract binding to access the raw methods on
}

// ArbitrageExchangeTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ArbitrageExchangeTransactorRaw struct {
	Contract *ArbitrageExchangeTransactor // Generic write-only contract binding to access the raw methods on
}

// NewArbitrageExchange creates a new instance of ArbitrageExchange, bound to a specific deployed contract.
func NewArbitrageExchange(address common.Address, backend bind.ContractBackend) (*ArbitrageExchange, error) {
	contract, err := bindArbitrageExchange(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ArbitrageExchange{ArbitrageExchangeCaller: ArbitrageExchangeCaller{contract: contract}, ArbitrageExchangeTransactor: ArbitrageExchangeTransactor{contract: contract}, ArbitrageExchangeFilterer: ArbitrageExchangeFilterer{contract: contract}}, nil
}

// NewArbitrageExchangeCaller creates a new read-only instance of ArbitrageExchange, bound to a specific deployed contract.
func NewArbitrageExchangeCaller(address common.Address, caller bind.ContractCaller) (*ArbitrageExchangeCaller, error) {
	contract, err := bindArbitrageExchange(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ArbitrageExchangeCaller{contract: contract}, nil
}

// NewArbitrageExchangeTransactor creates a new write-only instance of ArbitrageExchange, bound to a specific deployed contract.
func NewArbitrageExchangeTransactor(address common.Address, transactor bind.ContractTransactor) (*ArbitrageExchangeTransactor, error) {
	contract, err := bindArbitrageExchange(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ArbitrageExchangeTransactor{contract: contract}, nil
}

// NewArbitrageExchangeFilterer creates a new log filterer instance of ArbitrageExchange, bound to a specific deployed contract.
func NewArbitrageExchangeFilterer(address common.Address, filterer bind.ContractFilterer) (*ArbitrageExchangeFilterer, error) {
	contract, err := bindArbitrageExchange(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ArbitrageExchangeFilterer{contract: contract}, nil
}

// bindArbitrageExchange binds a generic wrapper to an already deployed contract.
func bindArbitrageExchange(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ArbitrageExchangeMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ArbitrageExchange *ArbitrageExchangeRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ArbitrageExchange.Contract.ArbitrageExchangeCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ArbitrageExchange *ArbitrageExchangeRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ArbitrageExchange.Contract.ArbitrageExchangeTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ArbitrageExchange *ArbitrageExchangeRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ArbitrageExchange.Contract.ArbitrageExchangeTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ArbitrageExchange *ArbitrageExchangeCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ArbitrageExchange.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ArbitrageExchange *ArbitrageExchangeTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ArbitrageExchange.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ArbitrageExchange *ArbitrageExchangeTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ArbitrageExchange.Contract.contract.Transact(opts, method, params...)
}

// Execute is a paid mutator transaction binding the contract method 0xd758da04.
//
// Solidity: function execute(address caller, (address,address,address,uint256,uint256,bytes) desc, (uint256,uint256,uint256,bytes)[] calls) payable returns(uint256 profit)
func (_ArbitrageExchange *ArbitrageExchangeTransactor) Execute(opts *bind.TransactOpts, caller common.Address, desc ArbitrageExchangeArbitrageDescription, calls []IOpenOceanCaller1CallDescription) (*types.Transaction, error) {
	return _ArbitrageExchange.contract.Transact(opts, "execute", caller, desc, calls)
}

// Execute is a paid mutator transaction binding the contract method 0xd758da04.
//
// Solidity: function execute(address caller, (address,address,address,uint256,uint256,bytes) desc, (uint256,uint256,uint256,bytes)[] calls) payable returns(uint256 profit)
func (_ArbitrageExchange *ArbitrageExchangeSession) Execute(caller common.Address, desc ArbitrageExchangeArbitrageDescription, calls []IOpenOceanCaller1CallDescription) (*types.Transaction, error) {
	return _ArbitrageExchange.Contract.Execute(&_ArbitrageExchange.TransactOpts, caller, desc, calls)
}

// Execute is a paid mutator transaction binding the contract method 0xd758da04.
//
// Solidity: function execute(address caller, (address,address,address,uint256,uint256,bytes) desc, (uint256,uint256,uint256,bytes)[] calls) payable returns(uint256 profit)
func (_ArbitrageExchange *ArbitrageExchangeTransactorSession) Execute(caller common.Address, desc ArbitrageExchangeArbitrageDescription, calls []IOpenOceanCaller1CallDescription) (*types.Transaction, error) {
	return _ArbitrageExchange.Contract.Execute(&_ArbitrageExchange.TransactOpts, caller, desc, calls)
}
