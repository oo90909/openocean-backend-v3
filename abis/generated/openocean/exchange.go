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

// IOpenOceanCaller0CallDescription is an auto generated low-level Go binding around an user-defined struct.
type IOpenOceanCaller0CallDescription struct {
	Target   *big.Int
	GasLimit *big.Int
	Value    *big.Int
	Data     []byte
}

// OpenOceanExchangeSimpleSwapDescription is an auto generated low-level Go binding around an user-defined struct.
type OpenOceanExchangeSimpleSwapDescription struct {
	SrcToken        common.Address
	DstToken        common.Address
	SrcReceiver     common.Address
	DstReceiver     common.Address
	Amount          *big.Int
	MinReturnAmount *big.Int
	Flags           *big.Int
	Referrer        common.Address
	Permit          []byte
}

// OpenOceanExchangeSwapDescription is an auto generated low-level Go binding around an user-defined struct.
type OpenOceanExchangeSwapDescription struct {
	SrcToken         common.Address
	DstToken         common.Address
	SrcReceiver      common.Address
	DstReceiver      common.Address
	Amount           *big.Int
	MinReturnAmount  *big.Int
	GuaranteedAmount *big.Int
	Flags            *big.Int
	Referrer         common.Address
	Permit           []byte
}

// OpenOceanExchangeMetaData contains all meta data concerning the OpenOceanExchange contract.
var OpenOceanExchangeMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"srcToken\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"dstToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"referrer\",\"type\":\"address\"}],\"name\":\"SimpleSwapped\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"srcToken\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"dstToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"dstReceiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"spentAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"minReturnAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"guaranteedAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"referrer\",\"type\":\"address\"}],\"name\":\"Swapped\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"srcToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minReturn\",\"type\":\"uint256\"},{\"internalType\":\"bytes32[]\",\"name\":\"pools\",\"type\":\"bytes32[]\"}],\"name\":\"callUniswap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"srcToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minReturn\",\"type\":\"uint256\"},{\"internalType\":\"bytes32[]\",\"name\":\"\",\"type\":\"bytes32[]\"},{\"internalType\":\"addresspayable\",\"name\":\"recipient\",\"type\":\"address\"}],\"name\":\"callUniswapTo\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"srcToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minReturn\",\"type\":\"uint256\"},{\"internalType\":\"bytes32[]\",\"name\":\"pools\",\"type\":\"bytes32[]\"},{\"internalType\":\"bytes\",\"name\":\"permit\",\"type\":\"bytes\"},{\"internalType\":\"addresspayable\",\"name\":\"recipient\",\"type\":\"address\"}],\"name\":\"callUniswapToWithPermit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"srcToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minReturn\",\"type\":\"uint256\"},{\"internalType\":\"bytes32[]\",\"name\":\"pools\",\"type\":\"bytes32[]\"},{\"internalType\":\"bytes\",\"name\":\"permit\",\"type\":\"bytes\"}],\"name\":\"callUniswapWithPermit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"rescueFunds\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIOpenOceanCaller\",\"name\":\"caller\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"contractIERC20\",\"name\":\"srcToken\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"dstToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"srcReceiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"dstReceiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minReturnAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"referrer\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"permit\",\"type\":\"bytes\"}],\"internalType\":\"structOpenOceanExchange.SimpleSwapDescription\",\"name\":\"desc\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"target\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"gasLimit\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"internalType\":\"structIOpenOceanCaller0.CallDescription[]\",\"name\":\"calls\",\"type\":\"tuple[]\"}],\"name\":\"simpleSwap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIOpenOceanCaller0\",\"name\":\"caller\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"contractIERC20\",\"name\":\"srcToken\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"dstToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"srcReceiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"dstReceiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minReturnAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"guaranteedAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"referrer\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"permit\",\"type\":\"bytes\"}],\"internalType\":\"structOpenOceanExchange.SwapDescription\",\"name\":\"desc\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"target\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"gasLimit\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"internalType\":\"structIOpenOceanCaller0.CallDescription[]\",\"name\":\"calls\",\"type\":\"tuple[]\"}],\"name\":\"swap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIOpenOceanCaller0\",\"name\":\"caller\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"contractIERC20\",\"name\":\"srcToken\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"dstToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"srcReceiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"dstReceiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minReturnAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"guaranteedAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"referrer\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"permit\",\"type\":\"bytes\"}],\"internalType\":\"structOpenOceanExchange.SwapDescription\",\"name\":\"desc\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"target\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"gasLimit\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"internalType\":\"structIOpenOceanCaller0.CallDescription[]\",\"name\":\"calls\",\"type\":\"tuple[]\"}],\"name\":\"swapGmxV2\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minReturn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"pools\",\"type\":\"uint256[]\"}],\"name\":\"uniswapV3Swap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"amount0Delta\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"amount1Delta\",\"type\":\"int256\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"name\":\"uniswapV3SwapCallback\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"addresspayable\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minReturn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"pools\",\"type\":\"uint256[]\"}],\"name\":\"uniswapV3SwapTo\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"addresspayable\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minReturn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"pools\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes\",\"name\":\"permit\",\"type\":\"bytes\"},{\"internalType\":\"contractIERC20\",\"name\":\"srcToken\",\"type\":\"address\"}],\"name\":\"uniswapV3SwapToWithPermit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// OpenOceanExchangeABI is the input ABI used to generate the binding from.
// Deprecated: Use OpenOceanExchangeMetaData.ABI instead.
var OpenOceanExchangeABI = OpenOceanExchangeMetaData.ABI

// OpenOceanExchange is an auto generated Go binding around an Ethereum contract.
type OpenOceanExchange struct {
	OpenOceanExchangeCaller     // Read-only binding to the contract
	OpenOceanExchangeTransactor // Write-only binding to the contract
	OpenOceanExchangeFilterer   // Log filterer for contract events
}

// OpenOceanExchangeCaller is an auto generated read-only Go binding around an Ethereum contract.
type OpenOceanExchangeCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OpenOceanExchangeTransactor is an auto generated write-only Go binding around an Ethereum contract.
type OpenOceanExchangeTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OpenOceanExchangeFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type OpenOceanExchangeFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OpenOceanExchangeSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type OpenOceanExchangeSession struct {
	Contract     *OpenOceanExchange // Generic contract binding to set the session for
	CallOpts     bind.CallOpts      // Call options to use throughout this session
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// OpenOceanExchangeCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type OpenOceanExchangeCallerSession struct {
	Contract *OpenOceanExchangeCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts            // Call options to use throughout this session
}

// OpenOceanExchangeTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type OpenOceanExchangeTransactorSession struct {
	Contract     *OpenOceanExchangeTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts            // Transaction auth options to use throughout this session
}

// OpenOceanExchangeRaw is an auto generated low-level Go binding around an Ethereum contract.
type OpenOceanExchangeRaw struct {
	Contract *OpenOceanExchange // Generic contract binding to access the raw methods on
}

// OpenOceanExchangeCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type OpenOceanExchangeCallerRaw struct {
	Contract *OpenOceanExchangeCaller // Generic read-only contract binding to access the raw methods on
}

// OpenOceanExchangeTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type OpenOceanExchangeTransactorRaw struct {
	Contract *OpenOceanExchangeTransactor // Generic write-only contract binding to access the raw methods on
}

// NewOpenOceanExchange creates a new instance of OpenOceanExchange, bound to a specific deployed contract.
func NewOpenOceanExchange(address common.Address, backend bind.ContractBackend) (*OpenOceanExchange, error) {
	contract, err := bindOpenOceanExchange(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &OpenOceanExchange{OpenOceanExchangeCaller: OpenOceanExchangeCaller{contract: contract}, OpenOceanExchangeTransactor: OpenOceanExchangeTransactor{contract: contract}, OpenOceanExchangeFilterer: OpenOceanExchangeFilterer{contract: contract}}, nil
}

// NewOpenOceanExchangeCaller creates a new read-only instance of OpenOceanExchange, bound to a specific deployed contract.
func NewOpenOceanExchangeCaller(address common.Address, caller bind.ContractCaller) (*OpenOceanExchangeCaller, error) {
	contract, err := bindOpenOceanExchange(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &OpenOceanExchangeCaller{contract: contract}, nil
}

// NewOpenOceanExchangeTransactor creates a new write-only instance of OpenOceanExchange, bound to a specific deployed contract.
func NewOpenOceanExchangeTransactor(address common.Address, transactor bind.ContractTransactor) (*OpenOceanExchangeTransactor, error) {
	contract, err := bindOpenOceanExchange(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &OpenOceanExchangeTransactor{contract: contract}, nil
}

// NewOpenOceanExchangeFilterer creates a new log filterer instance of OpenOceanExchange, bound to a specific deployed contract.
func NewOpenOceanExchangeFilterer(address common.Address, filterer bind.ContractFilterer) (*OpenOceanExchangeFilterer, error) {
	contract, err := bindOpenOceanExchange(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &OpenOceanExchangeFilterer{contract: contract}, nil
}

// bindOpenOceanExchange binds a generic wrapper to an already deployed contract.
func bindOpenOceanExchange(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := OpenOceanExchangeMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_OpenOceanExchange *OpenOceanExchangeRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _OpenOceanExchange.Contract.OpenOceanExchangeCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_OpenOceanExchange *OpenOceanExchangeRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.OpenOceanExchangeTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_OpenOceanExchange *OpenOceanExchangeRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.OpenOceanExchangeTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_OpenOceanExchange *OpenOceanExchangeCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _OpenOceanExchange.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_OpenOceanExchange *OpenOceanExchangeTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_OpenOceanExchange *OpenOceanExchangeTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.contract.Transact(opts, method, params...)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_OpenOceanExchange *OpenOceanExchangeCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _OpenOceanExchange.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_OpenOceanExchange *OpenOceanExchangeSession) Owner() (common.Address, error) {
	return _OpenOceanExchange.Contract.Owner(&_OpenOceanExchange.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_OpenOceanExchange *OpenOceanExchangeCallerSession) Owner() (common.Address, error) {
	return _OpenOceanExchange.Contract.Owner(&_OpenOceanExchange.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_OpenOceanExchange *OpenOceanExchangeCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _OpenOceanExchange.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_OpenOceanExchange *OpenOceanExchangeSession) Paused() (bool, error) {
	return _OpenOceanExchange.Contract.Paused(&_OpenOceanExchange.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_OpenOceanExchange *OpenOceanExchangeCallerSession) Paused() (bool, error) {
	return _OpenOceanExchange.Contract.Paused(&_OpenOceanExchange.CallOpts)
}

// CallUniswap is a paid mutator transaction binding the contract method 0x8980041a.
//
// Solidity: function callUniswap(address srcToken, uint256 amount, uint256 minReturn, bytes32[] pools) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeTransactor) CallUniswap(opts *bind.TransactOpts, srcToken common.Address, amount *big.Int, minReturn *big.Int, pools [][32]byte) (*types.Transaction, error) {
	return _OpenOceanExchange.contract.Transact(opts, "callUniswap", srcToken, amount, minReturn, pools)
}

// CallUniswap is a paid mutator transaction binding the contract method 0x8980041a.
//
// Solidity: function callUniswap(address srcToken, uint256 amount, uint256 minReturn, bytes32[] pools) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeSession) CallUniswap(srcToken common.Address, amount *big.Int, minReturn *big.Int, pools [][32]byte) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.CallUniswap(&_OpenOceanExchange.TransactOpts, srcToken, amount, minReturn, pools)
}

// CallUniswap is a paid mutator transaction binding the contract method 0x8980041a.
//
// Solidity: function callUniswap(address srcToken, uint256 amount, uint256 minReturn, bytes32[] pools) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeTransactorSession) CallUniswap(srcToken common.Address, amount *big.Int, minReturn *big.Int, pools [][32]byte) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.CallUniswap(&_OpenOceanExchange.TransactOpts, srcToken, amount, minReturn, pools)
}

// CallUniswapTo is a paid mutator transaction binding the contract method 0x6b58f2f0.
//
// Solidity: function callUniswapTo(address srcToken, uint256 amount, uint256 minReturn, bytes32[] , address recipient) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeTransactor) CallUniswapTo(opts *bind.TransactOpts, srcToken common.Address, amount *big.Int, minReturn *big.Int, arg3 [][32]byte, recipient common.Address) (*types.Transaction, error) {
	return _OpenOceanExchange.contract.Transact(opts, "callUniswapTo", srcToken, amount, minReturn, arg3, recipient)
}

// CallUniswapTo is a paid mutator transaction binding the contract method 0x6b58f2f0.
//
// Solidity: function callUniswapTo(address srcToken, uint256 amount, uint256 minReturn, bytes32[] , address recipient) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeSession) CallUniswapTo(srcToken common.Address, amount *big.Int, minReturn *big.Int, arg3 [][32]byte, recipient common.Address) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.CallUniswapTo(&_OpenOceanExchange.TransactOpts, srcToken, amount, minReturn, arg3, recipient)
}

// CallUniswapTo is a paid mutator transaction binding the contract method 0x6b58f2f0.
//
// Solidity: function callUniswapTo(address srcToken, uint256 amount, uint256 minReturn, bytes32[] , address recipient) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeTransactorSession) CallUniswapTo(srcToken common.Address, amount *big.Int, minReturn *big.Int, arg3 [][32]byte, recipient common.Address) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.CallUniswapTo(&_OpenOceanExchange.TransactOpts, srcToken, amount, minReturn, arg3, recipient)
}

// CallUniswapToWithPermit is a paid mutator transaction binding the contract method 0x22dca3d7.
//
// Solidity: function callUniswapToWithPermit(address srcToken, uint256 amount, uint256 minReturn, bytes32[] pools, bytes permit, address recipient) returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeTransactor) CallUniswapToWithPermit(opts *bind.TransactOpts, srcToken common.Address, amount *big.Int, minReturn *big.Int, pools [][32]byte, permit []byte, recipient common.Address) (*types.Transaction, error) {
	return _OpenOceanExchange.contract.Transact(opts, "callUniswapToWithPermit", srcToken, amount, minReturn, pools, permit, recipient)
}

// CallUniswapToWithPermit is a paid mutator transaction binding the contract method 0x22dca3d7.
//
// Solidity: function callUniswapToWithPermit(address srcToken, uint256 amount, uint256 minReturn, bytes32[] pools, bytes permit, address recipient) returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeSession) CallUniswapToWithPermit(srcToken common.Address, amount *big.Int, minReturn *big.Int, pools [][32]byte, permit []byte, recipient common.Address) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.CallUniswapToWithPermit(&_OpenOceanExchange.TransactOpts, srcToken, amount, minReturn, pools, permit, recipient)
}

// CallUniswapToWithPermit is a paid mutator transaction binding the contract method 0x22dca3d7.
//
// Solidity: function callUniswapToWithPermit(address srcToken, uint256 amount, uint256 minReturn, bytes32[] pools, bytes permit, address recipient) returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeTransactorSession) CallUniswapToWithPermit(srcToken common.Address, amount *big.Int, minReturn *big.Int, pools [][32]byte, permit []byte, recipient common.Address) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.CallUniswapToWithPermit(&_OpenOceanExchange.TransactOpts, srcToken, amount, minReturn, pools, permit, recipient)
}

// CallUniswapWithPermit is a paid mutator transaction binding the contract method 0xd57360fc.
//
// Solidity: function callUniswapWithPermit(address srcToken, uint256 amount, uint256 minReturn, bytes32[] pools, bytes permit) returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeTransactor) CallUniswapWithPermit(opts *bind.TransactOpts, srcToken common.Address, amount *big.Int, minReturn *big.Int, pools [][32]byte, permit []byte) (*types.Transaction, error) {
	return _OpenOceanExchange.contract.Transact(opts, "callUniswapWithPermit", srcToken, amount, minReturn, pools, permit)
}

// CallUniswapWithPermit is a paid mutator transaction binding the contract method 0xd57360fc.
//
// Solidity: function callUniswapWithPermit(address srcToken, uint256 amount, uint256 minReturn, bytes32[] pools, bytes permit) returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeSession) CallUniswapWithPermit(srcToken common.Address, amount *big.Int, minReturn *big.Int, pools [][32]byte, permit []byte) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.CallUniswapWithPermit(&_OpenOceanExchange.TransactOpts, srcToken, amount, minReturn, pools, permit)
}

// CallUniswapWithPermit is a paid mutator transaction binding the contract method 0xd57360fc.
//
// Solidity: function callUniswapWithPermit(address srcToken, uint256 amount, uint256 minReturn, bytes32[] pools, bytes permit) returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeTransactorSession) CallUniswapWithPermit(srcToken common.Address, amount *big.Int, minReturn *big.Int, pools [][32]byte, permit []byte) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.CallUniswapWithPermit(&_OpenOceanExchange.TransactOpts, srcToken, amount, minReturn, pools, permit)
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_OpenOceanExchange *OpenOceanExchangeTransactor) Initialize(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OpenOceanExchange.contract.Transact(opts, "initialize")
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_OpenOceanExchange *OpenOceanExchangeSession) Initialize() (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.Initialize(&_OpenOceanExchange.TransactOpts)
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_OpenOceanExchange *OpenOceanExchangeTransactorSession) Initialize() (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.Initialize(&_OpenOceanExchange.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_OpenOceanExchange *OpenOceanExchangeTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OpenOceanExchange.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_OpenOceanExchange *OpenOceanExchangeSession) Pause() (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.Pause(&_OpenOceanExchange.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_OpenOceanExchange *OpenOceanExchangeTransactorSession) Pause() (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.Pause(&_OpenOceanExchange.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_OpenOceanExchange *OpenOceanExchangeTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OpenOceanExchange.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_OpenOceanExchange *OpenOceanExchangeSession) RenounceOwnership() (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.RenounceOwnership(&_OpenOceanExchange.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_OpenOceanExchange *OpenOceanExchangeTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.RenounceOwnership(&_OpenOceanExchange.TransactOpts)
}

// RescueFunds is a paid mutator transaction binding the contract method 0x78e3214f.
//
// Solidity: function rescueFunds(address token, uint256 amount) returns()
func (_OpenOceanExchange *OpenOceanExchangeTransactor) RescueFunds(opts *bind.TransactOpts, token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _OpenOceanExchange.contract.Transact(opts, "rescueFunds", token, amount)
}

// RescueFunds is a paid mutator transaction binding the contract method 0x78e3214f.
//
// Solidity: function rescueFunds(address token, uint256 amount) returns()
func (_OpenOceanExchange *OpenOceanExchangeSession) RescueFunds(token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.RescueFunds(&_OpenOceanExchange.TransactOpts, token, amount)
}

// RescueFunds is a paid mutator transaction binding the contract method 0x78e3214f.
//
// Solidity: function rescueFunds(address token, uint256 amount) returns()
func (_OpenOceanExchange *OpenOceanExchangeTransactorSession) RescueFunds(token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.RescueFunds(&_OpenOceanExchange.TransactOpts, token, amount)
}

// SimpleSwap is a paid mutator transaction binding the contract method 0x0a9704d5.
//
// Solidity: function simpleSwap(address caller, (address,address,address,address,uint256,uint256,uint256,address,bytes) desc, (uint256,uint256,uint256,bytes)[] calls) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeTransactor) SimpleSwap(opts *bind.TransactOpts, caller common.Address, desc OpenOceanExchangeSimpleSwapDescription, calls []IOpenOceanCaller0CallDescription) (*types.Transaction, error) {
	return _OpenOceanExchange.contract.Transact(opts, "simpleSwap", caller, desc, calls)
}

// SimpleSwap is a paid mutator transaction binding the contract method 0x0a9704d5.
//
// Solidity: function simpleSwap(address caller, (address,address,address,address,uint256,uint256,uint256,address,bytes) desc, (uint256,uint256,uint256,bytes)[] calls) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeSession) SimpleSwap(caller common.Address, desc OpenOceanExchangeSimpleSwapDescription, calls []IOpenOceanCaller0CallDescription) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.SimpleSwap(&_OpenOceanExchange.TransactOpts, caller, desc, calls)
}

// SimpleSwap is a paid mutator transaction binding the contract method 0x0a9704d5.
//
// Solidity: function simpleSwap(address caller, (address,address,address,address,uint256,uint256,uint256,address,bytes) desc, (uint256,uint256,uint256,bytes)[] calls) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeTransactorSession) SimpleSwap(caller common.Address, desc OpenOceanExchangeSimpleSwapDescription, calls []IOpenOceanCaller0CallDescription) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.SimpleSwap(&_OpenOceanExchange.TransactOpts, caller, desc, calls)
}

// Swap is a paid mutator transaction binding the contract method 0x90411a32.
//
// Solidity: function swap(address caller, (address,address,address,address,uint256,uint256,uint256,uint256,address,bytes) desc, (uint256,uint256,uint256,bytes)[] calls) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeTransactor) Swap(opts *bind.TransactOpts, caller common.Address, desc OpenOceanExchangeSwapDescription, calls []IOpenOceanCaller0CallDescription) (*types.Transaction, error) {
	return _OpenOceanExchange.contract.Transact(opts, "swap", caller, desc, calls)
}

// Swap is a paid mutator transaction binding the contract method 0x90411a32.
//
// Solidity: function swap(address caller, (address,address,address,address,uint256,uint256,uint256,uint256,address,bytes) desc, (uint256,uint256,uint256,bytes)[] calls) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeSession) Swap(caller common.Address, desc OpenOceanExchangeSwapDescription, calls []IOpenOceanCaller0CallDescription) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.Swap(&_OpenOceanExchange.TransactOpts, caller, desc, calls)
}

// Swap is a paid mutator transaction binding the contract method 0x90411a32.
//
// Solidity: function swap(address caller, (address,address,address,address,uint256,uint256,uint256,uint256,address,bytes) desc, (uint256,uint256,uint256,bytes)[] calls) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeTransactorSession) Swap(caller common.Address, desc OpenOceanExchangeSwapDescription, calls []IOpenOceanCaller0CallDescription) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.Swap(&_OpenOceanExchange.TransactOpts, caller, desc, calls)
}

// SwapGmxV2 is a paid mutator transaction binding the contract method 0x30eef8bd.
//
// Solidity: function swapGmxV2(address caller, (address,address,address,address,uint256,uint256,uint256,uint256,address,bytes) desc, (uint256,uint256,uint256,bytes)[] calls) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeTransactor) SwapGmxV2(opts *bind.TransactOpts, caller common.Address, desc OpenOceanExchangeSwapDescription, calls []IOpenOceanCaller0CallDescription) (*types.Transaction, error) {
	return _OpenOceanExchange.contract.Transact(opts, "swapGmxV2", caller, desc, calls)
}

// SwapGmxV2 is a paid mutator transaction binding the contract method 0x30eef8bd.
//
// Solidity: function swapGmxV2(address caller, (address,address,address,address,uint256,uint256,uint256,uint256,address,bytes) desc, (uint256,uint256,uint256,bytes)[] calls) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeSession) SwapGmxV2(caller common.Address, desc OpenOceanExchangeSwapDescription, calls []IOpenOceanCaller0CallDescription) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.SwapGmxV2(&_OpenOceanExchange.TransactOpts, caller, desc, calls)
}

// SwapGmxV2 is a paid mutator transaction binding the contract method 0x30eef8bd.
//
// Solidity: function swapGmxV2(address caller, (address,address,address,address,uint256,uint256,uint256,uint256,address,bytes) desc, (uint256,uint256,uint256,bytes)[] calls) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeTransactorSession) SwapGmxV2(caller common.Address, desc OpenOceanExchangeSwapDescription, calls []IOpenOceanCaller0CallDescription) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.SwapGmxV2(&_OpenOceanExchange.TransactOpts, caller, desc, calls)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_OpenOceanExchange *OpenOceanExchangeTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _OpenOceanExchange.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_OpenOceanExchange *OpenOceanExchangeSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.TransferOwnership(&_OpenOceanExchange.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_OpenOceanExchange *OpenOceanExchangeTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.TransferOwnership(&_OpenOceanExchange.TransactOpts, newOwner)
}

// UniswapV3Swap is a paid mutator transaction binding the contract method 0xe449022e.
//
// Solidity: function uniswapV3Swap(uint256 amount, uint256 minReturn, uint256[] pools) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeTransactor) UniswapV3Swap(opts *bind.TransactOpts, amount *big.Int, minReturn *big.Int, pools []*big.Int) (*types.Transaction, error) {
	return _OpenOceanExchange.contract.Transact(opts, "uniswapV3Swap", amount, minReturn, pools)
}

// UniswapV3Swap is a paid mutator transaction binding the contract method 0xe449022e.
//
// Solidity: function uniswapV3Swap(uint256 amount, uint256 minReturn, uint256[] pools) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeSession) UniswapV3Swap(amount *big.Int, minReturn *big.Int, pools []*big.Int) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.UniswapV3Swap(&_OpenOceanExchange.TransactOpts, amount, minReturn, pools)
}

// UniswapV3Swap is a paid mutator transaction binding the contract method 0xe449022e.
//
// Solidity: function uniswapV3Swap(uint256 amount, uint256 minReturn, uint256[] pools) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeTransactorSession) UniswapV3Swap(amount *big.Int, minReturn *big.Int, pools []*big.Int) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.UniswapV3Swap(&_OpenOceanExchange.TransactOpts, amount, minReturn, pools)
}

// UniswapV3SwapCallback is a paid mutator transaction binding the contract method 0xfa461e33.
//
// Solidity: function uniswapV3SwapCallback(int256 amount0Delta, int256 amount1Delta, bytes ) returns()
func (_OpenOceanExchange *OpenOceanExchangeTransactor) UniswapV3SwapCallback(opts *bind.TransactOpts, amount0Delta *big.Int, amount1Delta *big.Int, arg2 []byte) (*types.Transaction, error) {
	return _OpenOceanExchange.contract.Transact(opts, "uniswapV3SwapCallback", amount0Delta, amount1Delta, arg2)
}

// UniswapV3SwapCallback is a paid mutator transaction binding the contract method 0xfa461e33.
//
// Solidity: function uniswapV3SwapCallback(int256 amount0Delta, int256 amount1Delta, bytes ) returns()
func (_OpenOceanExchange *OpenOceanExchangeSession) UniswapV3SwapCallback(amount0Delta *big.Int, amount1Delta *big.Int, arg2 []byte) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.UniswapV3SwapCallback(&_OpenOceanExchange.TransactOpts, amount0Delta, amount1Delta, arg2)
}

// UniswapV3SwapCallback is a paid mutator transaction binding the contract method 0xfa461e33.
//
// Solidity: function uniswapV3SwapCallback(int256 amount0Delta, int256 amount1Delta, bytes ) returns()
func (_OpenOceanExchange *OpenOceanExchangeTransactorSession) UniswapV3SwapCallback(amount0Delta *big.Int, amount1Delta *big.Int, arg2 []byte) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.UniswapV3SwapCallback(&_OpenOceanExchange.TransactOpts, amount0Delta, amount1Delta, arg2)
}

// UniswapV3SwapTo is a paid mutator transaction binding the contract method 0xbc80f1a8.
//
// Solidity: function uniswapV3SwapTo(address recipient, uint256 amount, uint256 minReturn, uint256[] pools) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeTransactor) UniswapV3SwapTo(opts *bind.TransactOpts, recipient common.Address, amount *big.Int, minReturn *big.Int, pools []*big.Int) (*types.Transaction, error) {
	return _OpenOceanExchange.contract.Transact(opts, "uniswapV3SwapTo", recipient, amount, minReturn, pools)
}

// UniswapV3SwapTo is a paid mutator transaction binding the contract method 0xbc80f1a8.
//
// Solidity: function uniswapV3SwapTo(address recipient, uint256 amount, uint256 minReturn, uint256[] pools) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeSession) UniswapV3SwapTo(recipient common.Address, amount *big.Int, minReturn *big.Int, pools []*big.Int) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.UniswapV3SwapTo(&_OpenOceanExchange.TransactOpts, recipient, amount, minReturn, pools)
}

// UniswapV3SwapTo is a paid mutator transaction binding the contract method 0xbc80f1a8.
//
// Solidity: function uniswapV3SwapTo(address recipient, uint256 amount, uint256 minReturn, uint256[] pools) payable returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeTransactorSession) UniswapV3SwapTo(recipient common.Address, amount *big.Int, minReturn *big.Int, pools []*big.Int) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.UniswapV3SwapTo(&_OpenOceanExchange.TransactOpts, recipient, amount, minReturn, pools)
}

// UniswapV3SwapToWithPermit is a paid mutator transaction binding the contract method 0xe52d01be.
//
// Solidity: function uniswapV3SwapToWithPermit(address recipient, uint256 amount, uint256 minReturn, uint256[] pools, bytes permit, address srcToken) returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeTransactor) UniswapV3SwapToWithPermit(opts *bind.TransactOpts, recipient common.Address, amount *big.Int, minReturn *big.Int, pools []*big.Int, permit []byte, srcToken common.Address) (*types.Transaction, error) {
	return _OpenOceanExchange.contract.Transact(opts, "uniswapV3SwapToWithPermit", recipient, amount, minReturn, pools, permit, srcToken)
}

// UniswapV3SwapToWithPermit is a paid mutator transaction binding the contract method 0xe52d01be.
//
// Solidity: function uniswapV3SwapToWithPermit(address recipient, uint256 amount, uint256 minReturn, uint256[] pools, bytes permit, address srcToken) returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeSession) UniswapV3SwapToWithPermit(recipient common.Address, amount *big.Int, minReturn *big.Int, pools []*big.Int, permit []byte, srcToken common.Address) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.UniswapV3SwapToWithPermit(&_OpenOceanExchange.TransactOpts, recipient, amount, minReturn, pools, permit, srcToken)
}

// UniswapV3SwapToWithPermit is a paid mutator transaction binding the contract method 0xe52d01be.
//
// Solidity: function uniswapV3SwapToWithPermit(address recipient, uint256 amount, uint256 minReturn, uint256[] pools, bytes permit, address srcToken) returns(uint256 returnAmount)
func (_OpenOceanExchange *OpenOceanExchangeTransactorSession) UniswapV3SwapToWithPermit(recipient common.Address, amount *big.Int, minReturn *big.Int, pools []*big.Int, permit []byte, srcToken common.Address) (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.UniswapV3SwapToWithPermit(&_OpenOceanExchange.TransactOpts, recipient, amount, minReturn, pools, permit, srcToken)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_OpenOceanExchange *OpenOceanExchangeTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OpenOceanExchange.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_OpenOceanExchange *OpenOceanExchangeSession) Receive() (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.Receive(&_OpenOceanExchange.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_OpenOceanExchange *OpenOceanExchangeTransactorSession) Receive() (*types.Transaction, error) {
	return _OpenOceanExchange.Contract.Receive(&_OpenOceanExchange.TransactOpts)
}

// OpenOceanExchangeInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the OpenOceanExchange contract.
type OpenOceanExchangeInitializedIterator struct {
	Event *OpenOceanExchangeInitialized // Event containing the contract specifics and raw log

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
func (it *OpenOceanExchangeInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OpenOceanExchangeInitialized)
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
		it.Event = new(OpenOceanExchangeInitialized)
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
func (it *OpenOceanExchangeInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OpenOceanExchangeInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OpenOceanExchangeInitialized represents a Initialized event raised by the OpenOceanExchange contract.
type OpenOceanExchangeInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_OpenOceanExchange *OpenOceanExchangeFilterer) FilterInitialized(opts *bind.FilterOpts) (*OpenOceanExchangeInitializedIterator, error) {

	logs, sub, err := _OpenOceanExchange.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &OpenOceanExchangeInitializedIterator{contract: _OpenOceanExchange.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_OpenOceanExchange *OpenOceanExchangeFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *OpenOceanExchangeInitialized) (event.Subscription, error) {

	logs, sub, err := _OpenOceanExchange.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OpenOceanExchangeInitialized)
				if err := _OpenOceanExchange.contract.UnpackLog(event, "Initialized", log); err != nil {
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

// ParseInitialized is a log parse operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_OpenOceanExchange *OpenOceanExchangeFilterer) ParseInitialized(log types.Log) (*OpenOceanExchangeInitialized, error) {
	event := new(OpenOceanExchangeInitialized)
	if err := _OpenOceanExchange.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OpenOceanExchangeOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the OpenOceanExchange contract.
type OpenOceanExchangeOwnershipTransferredIterator struct {
	Event *OpenOceanExchangeOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *OpenOceanExchangeOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OpenOceanExchangeOwnershipTransferred)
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
		it.Event = new(OpenOceanExchangeOwnershipTransferred)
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
func (it *OpenOceanExchangeOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OpenOceanExchangeOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OpenOceanExchangeOwnershipTransferred represents a OwnershipTransferred event raised by the OpenOceanExchange contract.
type OpenOceanExchangeOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_OpenOceanExchange *OpenOceanExchangeFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*OpenOceanExchangeOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _OpenOceanExchange.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &OpenOceanExchangeOwnershipTransferredIterator{contract: _OpenOceanExchange.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_OpenOceanExchange *OpenOceanExchangeFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *OpenOceanExchangeOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _OpenOceanExchange.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OpenOceanExchangeOwnershipTransferred)
				if err := _OpenOceanExchange.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_OpenOceanExchange *OpenOceanExchangeFilterer) ParseOwnershipTransferred(log types.Log) (*OpenOceanExchangeOwnershipTransferred, error) {
	event := new(OpenOceanExchangeOwnershipTransferred)
	if err := _OpenOceanExchange.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OpenOceanExchangePausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the OpenOceanExchange contract.
type OpenOceanExchangePausedIterator struct {
	Event *OpenOceanExchangePaused // Event containing the contract specifics and raw log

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
func (it *OpenOceanExchangePausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OpenOceanExchangePaused)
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
		it.Event = new(OpenOceanExchangePaused)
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
func (it *OpenOceanExchangePausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OpenOceanExchangePausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OpenOceanExchangePaused represents a Paused event raised by the OpenOceanExchange contract.
type OpenOceanExchangePaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_OpenOceanExchange *OpenOceanExchangeFilterer) FilterPaused(opts *bind.FilterOpts) (*OpenOceanExchangePausedIterator, error) {

	logs, sub, err := _OpenOceanExchange.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &OpenOceanExchangePausedIterator{contract: _OpenOceanExchange.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_OpenOceanExchange *OpenOceanExchangeFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *OpenOceanExchangePaused) (event.Subscription, error) {

	logs, sub, err := _OpenOceanExchange.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OpenOceanExchangePaused)
				if err := _OpenOceanExchange.contract.UnpackLog(event, "Paused", log); err != nil {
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

// ParsePaused is a log parse operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_OpenOceanExchange *OpenOceanExchangeFilterer) ParsePaused(log types.Log) (*OpenOceanExchangePaused, error) {
	event := new(OpenOceanExchangePaused)
	if err := _OpenOceanExchange.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OpenOceanExchangeSimpleSwappedIterator is returned from FilterSimpleSwapped and is used to iterate over the raw logs and unpacked data for SimpleSwapped events raised by the OpenOceanExchange contract.
type OpenOceanExchangeSimpleSwappedIterator struct {
	Event *OpenOceanExchangeSimpleSwapped // Event containing the contract specifics and raw log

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
func (it *OpenOceanExchangeSimpleSwappedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OpenOceanExchangeSimpleSwapped)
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
		it.Event = new(OpenOceanExchangeSimpleSwapped)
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
func (it *OpenOceanExchangeSimpleSwappedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OpenOceanExchangeSimpleSwappedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OpenOceanExchangeSimpleSwapped represents a SimpleSwapped event raised by the OpenOceanExchange contract.
type OpenOceanExchangeSimpleSwapped struct {
	Sender       common.Address
	SrcToken     common.Address
	DstToken     common.Address
	Amount       *big.Int
	ReturnAmount *big.Int
	Referrer     common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterSimpleSwapped is a free log retrieval operation binding the contract event 0xab5ce61cc1108f6c770a3f1c268c5be3f795d9d805e8a5445a4b480323f5612f.
//
// Solidity: event SimpleSwapped(address indexed sender, address indexed srcToken, address indexed dstToken, uint256 amount, uint256 returnAmount, address referrer)
func (_OpenOceanExchange *OpenOceanExchangeFilterer) FilterSimpleSwapped(opts *bind.FilterOpts, sender []common.Address, srcToken []common.Address, dstToken []common.Address) (*OpenOceanExchangeSimpleSwappedIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var srcTokenRule []interface{}
	for _, srcTokenItem := range srcToken {
		srcTokenRule = append(srcTokenRule, srcTokenItem)
	}
	var dstTokenRule []interface{}
	for _, dstTokenItem := range dstToken {
		dstTokenRule = append(dstTokenRule, dstTokenItem)
	}

	logs, sub, err := _OpenOceanExchange.contract.FilterLogs(opts, "SimpleSwapped", senderRule, srcTokenRule, dstTokenRule)
	if err != nil {
		return nil, err
	}
	return &OpenOceanExchangeSimpleSwappedIterator{contract: _OpenOceanExchange.contract, event: "SimpleSwapped", logs: logs, sub: sub}, nil
}

// WatchSimpleSwapped is a free log subscription operation binding the contract event 0xab5ce61cc1108f6c770a3f1c268c5be3f795d9d805e8a5445a4b480323f5612f.
//
// Solidity: event SimpleSwapped(address indexed sender, address indexed srcToken, address indexed dstToken, uint256 amount, uint256 returnAmount, address referrer)
func (_OpenOceanExchange *OpenOceanExchangeFilterer) WatchSimpleSwapped(opts *bind.WatchOpts, sink chan<- *OpenOceanExchangeSimpleSwapped, sender []common.Address, srcToken []common.Address, dstToken []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var srcTokenRule []interface{}
	for _, srcTokenItem := range srcToken {
		srcTokenRule = append(srcTokenRule, srcTokenItem)
	}
	var dstTokenRule []interface{}
	for _, dstTokenItem := range dstToken {
		dstTokenRule = append(dstTokenRule, dstTokenItem)
	}

	logs, sub, err := _OpenOceanExchange.contract.WatchLogs(opts, "SimpleSwapped", senderRule, srcTokenRule, dstTokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OpenOceanExchangeSimpleSwapped)
				if err := _OpenOceanExchange.contract.UnpackLog(event, "SimpleSwapped", log); err != nil {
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

// ParseSimpleSwapped is a log parse operation binding the contract event 0xab5ce61cc1108f6c770a3f1c268c5be3f795d9d805e8a5445a4b480323f5612f.
//
// Solidity: event SimpleSwapped(address indexed sender, address indexed srcToken, address indexed dstToken, uint256 amount, uint256 returnAmount, address referrer)
func (_OpenOceanExchange *OpenOceanExchangeFilterer) ParseSimpleSwapped(log types.Log) (*OpenOceanExchangeSimpleSwapped, error) {
	event := new(OpenOceanExchangeSimpleSwapped)
	if err := _OpenOceanExchange.contract.UnpackLog(event, "SimpleSwapped", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OpenOceanExchangeSwappedIterator is returned from FilterSwapped and is used to iterate over the raw logs and unpacked data for Swapped events raised by the OpenOceanExchange contract.
type OpenOceanExchangeSwappedIterator struct {
	Event *OpenOceanExchangeSwapped // Event containing the contract specifics and raw log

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
func (it *OpenOceanExchangeSwappedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OpenOceanExchangeSwapped)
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
		it.Event = new(OpenOceanExchangeSwapped)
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
func (it *OpenOceanExchangeSwappedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OpenOceanExchangeSwappedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OpenOceanExchangeSwapped represents a Swapped event raised by the OpenOceanExchange contract.
type OpenOceanExchangeSwapped struct {
	Sender           common.Address
	SrcToken         common.Address
	DstToken         common.Address
	DstReceiver      common.Address
	Amount           *big.Int
	SpentAmount      *big.Int
	ReturnAmount     *big.Int
	MinReturnAmount  *big.Int
	GuaranteedAmount *big.Int
	Referrer         common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterSwapped is a free log retrieval operation binding the contract event 0x76af224a143865a50b41496e1a73622698692c565c1214bc862f18e22d829c5e.
//
// Solidity: event Swapped(address indexed sender, address indexed srcToken, address indexed dstToken, address dstReceiver, uint256 amount, uint256 spentAmount, uint256 returnAmount, uint256 minReturnAmount, uint256 guaranteedAmount, address referrer)
func (_OpenOceanExchange *OpenOceanExchangeFilterer) FilterSwapped(opts *bind.FilterOpts, sender []common.Address, srcToken []common.Address, dstToken []common.Address) (*OpenOceanExchangeSwappedIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var srcTokenRule []interface{}
	for _, srcTokenItem := range srcToken {
		srcTokenRule = append(srcTokenRule, srcTokenItem)
	}
	var dstTokenRule []interface{}
	for _, dstTokenItem := range dstToken {
		dstTokenRule = append(dstTokenRule, dstTokenItem)
	}

	logs, sub, err := _OpenOceanExchange.contract.FilterLogs(opts, "Swapped", senderRule, srcTokenRule, dstTokenRule)
	if err != nil {
		return nil, err
	}
	return &OpenOceanExchangeSwappedIterator{contract: _OpenOceanExchange.contract, event: "Swapped", logs: logs, sub: sub}, nil
}

// WatchSwapped is a free log subscription operation binding the contract event 0x76af224a143865a50b41496e1a73622698692c565c1214bc862f18e22d829c5e.
//
// Solidity: event Swapped(address indexed sender, address indexed srcToken, address indexed dstToken, address dstReceiver, uint256 amount, uint256 spentAmount, uint256 returnAmount, uint256 minReturnAmount, uint256 guaranteedAmount, address referrer)
func (_OpenOceanExchange *OpenOceanExchangeFilterer) WatchSwapped(opts *bind.WatchOpts, sink chan<- *OpenOceanExchangeSwapped, sender []common.Address, srcToken []common.Address, dstToken []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var srcTokenRule []interface{}
	for _, srcTokenItem := range srcToken {
		srcTokenRule = append(srcTokenRule, srcTokenItem)
	}
	var dstTokenRule []interface{}
	for _, dstTokenItem := range dstToken {
		dstTokenRule = append(dstTokenRule, dstTokenItem)
	}

	logs, sub, err := _OpenOceanExchange.contract.WatchLogs(opts, "Swapped", senderRule, srcTokenRule, dstTokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OpenOceanExchangeSwapped)
				if err := _OpenOceanExchange.contract.UnpackLog(event, "Swapped", log); err != nil {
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

// ParseSwapped is a log parse operation binding the contract event 0x76af224a143865a50b41496e1a73622698692c565c1214bc862f18e22d829c5e.
//
// Solidity: event Swapped(address indexed sender, address indexed srcToken, address indexed dstToken, address dstReceiver, uint256 amount, uint256 spentAmount, uint256 returnAmount, uint256 minReturnAmount, uint256 guaranteedAmount, address referrer)
func (_OpenOceanExchange *OpenOceanExchangeFilterer) ParseSwapped(log types.Log) (*OpenOceanExchangeSwapped, error) {
	event := new(OpenOceanExchangeSwapped)
	if err := _OpenOceanExchange.contract.UnpackLog(event, "Swapped", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OpenOceanExchangeUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the OpenOceanExchange contract.
type OpenOceanExchangeUnpausedIterator struct {
	Event *OpenOceanExchangeUnpaused // Event containing the contract specifics and raw log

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
func (it *OpenOceanExchangeUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OpenOceanExchangeUnpaused)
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
		it.Event = new(OpenOceanExchangeUnpaused)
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
func (it *OpenOceanExchangeUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OpenOceanExchangeUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OpenOceanExchangeUnpaused represents a Unpaused event raised by the OpenOceanExchange contract.
type OpenOceanExchangeUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_OpenOceanExchange *OpenOceanExchangeFilterer) FilterUnpaused(opts *bind.FilterOpts) (*OpenOceanExchangeUnpausedIterator, error) {

	logs, sub, err := _OpenOceanExchange.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &OpenOceanExchangeUnpausedIterator{contract: _OpenOceanExchange.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_OpenOceanExchange *OpenOceanExchangeFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *OpenOceanExchangeUnpaused) (event.Subscription, error) {

	logs, sub, err := _OpenOceanExchange.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OpenOceanExchangeUnpaused)
				if err := _OpenOceanExchange.contract.UnpackLog(event, "Unpaused", log); err != nil {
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

// ParseUnpaused is a log parse operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_OpenOceanExchange *OpenOceanExchangeFilterer) ParseUnpaused(log types.Log) (*OpenOceanExchangeUnpaused, error) {
	event := new(OpenOceanExchangeUnpaused)
	if err := _OpenOceanExchange.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
