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

// VirtualFPairMetaData contains all meta data concerning the VirtualFPair contract.
var VirtualFPairMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"router_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"ReentrancyGuardReentrantCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"SafeERC20FailedOperation\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reserve0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reserve1\",\"type\":\"uint256\"}],\"name\":\"Mint\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0In\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0Out\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1In\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1Out\",\"type\":\"uint256\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_user\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approval\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"assetBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"balance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getReserves\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"kLast\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"reserve0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"reserve1\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"priceALast\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"priceBLast\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"router\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount0In\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount0Out\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount1In\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount1Out\",\"type\":\"uint256\"}],\"name\":\"swap\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenA\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenB\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferAsset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferTo\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// VirtualFPairABI is the input ABI used to generate the binding from.
// Deprecated: Use VirtualFPairMetaData.ABI instead.
var VirtualFPairABI = VirtualFPairMetaData.ABI

// VirtualFPair is an auto generated Go binding around an Ethereum contract.
type VirtualFPair struct {
	VirtualFPairCaller     // Read-only binding to the contract
	VirtualFPairTransactor // Write-only binding to the contract
	VirtualFPairFilterer   // Log filterer for contract events
}

// VirtualFPairCaller is an auto generated read-only Go binding around an Ethereum contract.
type VirtualFPairCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtualFPairTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VirtualFPairTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtualFPairFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VirtualFPairFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtualFPairSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VirtualFPairSession struct {
	Contract     *VirtualFPair     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VirtualFPairCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VirtualFPairCallerSession struct {
	Contract *VirtualFPairCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// VirtualFPairTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VirtualFPairTransactorSession struct {
	Contract     *VirtualFPairTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// VirtualFPairRaw is an auto generated low-level Go binding around an Ethereum contract.
type VirtualFPairRaw struct {
	Contract *VirtualFPair // Generic contract binding to access the raw methods on
}

// VirtualFPairCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VirtualFPairCallerRaw struct {
	Contract *VirtualFPairCaller // Generic read-only contract binding to access the raw methods on
}

// VirtualFPairTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VirtualFPairTransactorRaw struct {
	Contract *VirtualFPairTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVirtualFPair creates a new instance of VirtualFPair, bound to a specific deployed contract.
func NewVirtualFPair(address common.Address, backend bind.ContractBackend) (*VirtualFPair, error) {
	contract, err := bindVirtualFPair(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VirtualFPair{VirtualFPairCaller: VirtualFPairCaller{contract: contract}, VirtualFPairTransactor: VirtualFPairTransactor{contract: contract}, VirtualFPairFilterer: VirtualFPairFilterer{contract: contract}}, nil
}

// NewVirtualFPairCaller creates a new read-only instance of VirtualFPair, bound to a specific deployed contract.
func NewVirtualFPairCaller(address common.Address, caller bind.ContractCaller) (*VirtualFPairCaller, error) {
	contract, err := bindVirtualFPair(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VirtualFPairCaller{contract: contract}, nil
}

// NewVirtualFPairTransactor creates a new write-only instance of VirtualFPair, bound to a specific deployed contract.
func NewVirtualFPairTransactor(address common.Address, transactor bind.ContractTransactor) (*VirtualFPairTransactor, error) {
	contract, err := bindVirtualFPair(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VirtualFPairTransactor{contract: contract}, nil
}

// NewVirtualFPairFilterer creates a new log filterer instance of VirtualFPair, bound to a specific deployed contract.
func NewVirtualFPairFilterer(address common.Address, filterer bind.ContractFilterer) (*VirtualFPairFilterer, error) {
	contract, err := bindVirtualFPair(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VirtualFPairFilterer{contract: contract}, nil
}

// bindVirtualFPair binds a generic wrapper to an already deployed contract.
func bindVirtualFPair(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VirtualFPairMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VirtualFPair *VirtualFPairRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VirtualFPair.Contract.VirtualFPairCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VirtualFPair *VirtualFPairRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtualFPair.Contract.VirtualFPairTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VirtualFPair *VirtualFPairRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VirtualFPair.Contract.VirtualFPairTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VirtualFPair *VirtualFPairCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VirtualFPair.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VirtualFPair *VirtualFPairTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtualFPair.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VirtualFPair *VirtualFPairTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VirtualFPair.Contract.contract.Transact(opts, method, params...)
}

// AssetBalance is a free data retrieval call binding the contract method 0xc66f2455.
//
// Solidity: function assetBalance() view returns(uint256)
func (_VirtualFPair *VirtualFPairCaller) AssetBalance(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtualFPair.contract.Call(opts, &out, "assetBalance")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AssetBalance is a free data retrieval call binding the contract method 0xc66f2455.
//
// Solidity: function assetBalance() view returns(uint256)
func (_VirtualFPair *VirtualFPairSession) AssetBalance() (*big.Int, error) {
	return _VirtualFPair.Contract.AssetBalance(&_VirtualFPair.CallOpts)
}

// AssetBalance is a free data retrieval call binding the contract method 0xc66f2455.
//
// Solidity: function assetBalance() view returns(uint256)
func (_VirtualFPair *VirtualFPairCallerSession) AssetBalance() (*big.Int, error) {
	return _VirtualFPair.Contract.AssetBalance(&_VirtualFPair.CallOpts)
}

// Balance is a free data retrieval call binding the contract method 0xb69ef8a8.
//
// Solidity: function balance() view returns(uint256)
func (_VirtualFPair *VirtualFPairCaller) Balance(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtualFPair.contract.Call(opts, &out, "balance")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Balance is a free data retrieval call binding the contract method 0xb69ef8a8.
//
// Solidity: function balance() view returns(uint256)
func (_VirtualFPair *VirtualFPairSession) Balance() (*big.Int, error) {
	return _VirtualFPair.Contract.Balance(&_VirtualFPair.CallOpts)
}

// Balance is a free data retrieval call binding the contract method 0xb69ef8a8.
//
// Solidity: function balance() view returns(uint256)
func (_VirtualFPair *VirtualFPairCallerSession) Balance() (*big.Int, error) {
	return _VirtualFPair.Contract.Balance(&_VirtualFPair.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256, uint256)
func (_VirtualFPair *VirtualFPairCaller) GetReserves(opts *bind.CallOpts) (*big.Int, *big.Int, error) {
	var out []interface{}
	err := _VirtualFPair.contract.Call(opts, &out, "getReserves")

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
func (_VirtualFPair *VirtualFPairSession) GetReserves() (*big.Int, *big.Int, error) {
	return _VirtualFPair.Contract.GetReserves(&_VirtualFPair.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256, uint256)
func (_VirtualFPair *VirtualFPairCallerSession) GetReserves() (*big.Int, *big.Int, error) {
	return _VirtualFPair.Contract.GetReserves(&_VirtualFPair.CallOpts)
}

// KLast is a free data retrieval call binding the contract method 0x7464fc3d.
//
// Solidity: function kLast() view returns(uint256)
func (_VirtualFPair *VirtualFPairCaller) KLast(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtualFPair.contract.Call(opts, &out, "kLast")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// KLast is a free data retrieval call binding the contract method 0x7464fc3d.
//
// Solidity: function kLast() view returns(uint256)
func (_VirtualFPair *VirtualFPairSession) KLast() (*big.Int, error) {
	return _VirtualFPair.Contract.KLast(&_VirtualFPair.CallOpts)
}

// KLast is a free data retrieval call binding the contract method 0x7464fc3d.
//
// Solidity: function kLast() view returns(uint256)
func (_VirtualFPair *VirtualFPairCallerSession) KLast() (*big.Int, error) {
	return _VirtualFPair.Contract.KLast(&_VirtualFPair.CallOpts)
}

// PriceALast is a free data retrieval call binding the contract method 0x5c9d6938.
//
// Solidity: function priceALast() view returns(uint256)
func (_VirtualFPair *VirtualFPairCaller) PriceALast(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtualFPair.contract.Call(opts, &out, "priceALast")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PriceALast is a free data retrieval call binding the contract method 0x5c9d6938.
//
// Solidity: function priceALast() view returns(uint256)
func (_VirtualFPair *VirtualFPairSession) PriceALast() (*big.Int, error) {
	return _VirtualFPair.Contract.PriceALast(&_VirtualFPair.CallOpts)
}

// PriceALast is a free data retrieval call binding the contract method 0x5c9d6938.
//
// Solidity: function priceALast() view returns(uint256)
func (_VirtualFPair *VirtualFPairCallerSession) PriceALast() (*big.Int, error) {
	return _VirtualFPair.Contract.PriceALast(&_VirtualFPair.CallOpts)
}

// PriceBLast is a free data retrieval call binding the contract method 0x0e06dfc9.
//
// Solidity: function priceBLast() view returns(uint256)
func (_VirtualFPair *VirtualFPairCaller) PriceBLast(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtualFPair.contract.Call(opts, &out, "priceBLast")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PriceBLast is a free data retrieval call binding the contract method 0x0e06dfc9.
//
// Solidity: function priceBLast() view returns(uint256)
func (_VirtualFPair *VirtualFPairSession) PriceBLast() (*big.Int, error) {
	return _VirtualFPair.Contract.PriceBLast(&_VirtualFPair.CallOpts)
}

// PriceBLast is a free data retrieval call binding the contract method 0x0e06dfc9.
//
// Solidity: function priceBLast() view returns(uint256)
func (_VirtualFPair *VirtualFPairCallerSession) PriceBLast() (*big.Int, error) {
	return _VirtualFPair.Contract.PriceBLast(&_VirtualFPair.CallOpts)
}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_VirtualFPair *VirtualFPairCaller) Router(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtualFPair.contract.Call(opts, &out, "router")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_VirtualFPair *VirtualFPairSession) Router() (common.Address, error) {
	return _VirtualFPair.Contract.Router(&_VirtualFPair.CallOpts)
}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_VirtualFPair *VirtualFPairCallerSession) Router() (common.Address, error) {
	return _VirtualFPair.Contract.Router(&_VirtualFPair.CallOpts)
}

// TokenA is a free data retrieval call binding the contract method 0x0fc63d10.
//
// Solidity: function tokenA() view returns(address)
func (_VirtualFPair *VirtualFPairCaller) TokenA(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtualFPair.contract.Call(opts, &out, "tokenA")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenA is a free data retrieval call binding the contract method 0x0fc63d10.
//
// Solidity: function tokenA() view returns(address)
func (_VirtualFPair *VirtualFPairSession) TokenA() (common.Address, error) {
	return _VirtualFPair.Contract.TokenA(&_VirtualFPair.CallOpts)
}

// TokenA is a free data retrieval call binding the contract method 0x0fc63d10.
//
// Solidity: function tokenA() view returns(address)
func (_VirtualFPair *VirtualFPairCallerSession) TokenA() (common.Address, error) {
	return _VirtualFPair.Contract.TokenA(&_VirtualFPair.CallOpts)
}

// TokenB is a free data retrieval call binding the contract method 0x5f64b55b.
//
// Solidity: function tokenB() view returns(address)
func (_VirtualFPair *VirtualFPairCaller) TokenB(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtualFPair.contract.Call(opts, &out, "tokenB")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenB is a free data retrieval call binding the contract method 0x5f64b55b.
//
// Solidity: function tokenB() view returns(address)
func (_VirtualFPair *VirtualFPairSession) TokenB() (common.Address, error) {
	return _VirtualFPair.Contract.TokenB(&_VirtualFPair.CallOpts)
}

// TokenB is a free data retrieval call binding the contract method 0x5f64b55b.
//
// Solidity: function tokenB() view returns(address)
func (_VirtualFPair *VirtualFPairCallerSession) TokenB() (common.Address, error) {
	return _VirtualFPair.Contract.TokenB(&_VirtualFPair.CallOpts)
}

// Approval is a paid mutator transaction binding the contract method 0x5c52a5f2.
//
// Solidity: function approval(address _user, address _token, uint256 amount) returns(bool)
func (_VirtualFPair *VirtualFPairTransactor) Approval(opts *bind.TransactOpts, _user common.Address, _token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtualFPair.contract.Transact(opts, "approval", _user, _token, amount)
}

// Approval is a paid mutator transaction binding the contract method 0x5c52a5f2.
//
// Solidity: function approval(address _user, address _token, uint256 amount) returns(bool)
func (_VirtualFPair *VirtualFPairSession) Approval(_user common.Address, _token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtualFPair.Contract.Approval(&_VirtualFPair.TransactOpts, _user, _token, amount)
}

// Approval is a paid mutator transaction binding the contract method 0x5c52a5f2.
//
// Solidity: function approval(address _user, address _token, uint256 amount) returns(bool)
func (_VirtualFPair *VirtualFPairTransactorSession) Approval(_user common.Address, _token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtualFPair.Contract.Approval(&_VirtualFPair.TransactOpts, _user, _token, amount)
}

// Mint is a paid mutator transaction binding the contract method 0x1b2ef1ca.
//
// Solidity: function mint(uint256 reserve0, uint256 reserve1) returns(bool)
func (_VirtualFPair *VirtualFPairTransactor) Mint(opts *bind.TransactOpts, reserve0 *big.Int, reserve1 *big.Int) (*types.Transaction, error) {
	return _VirtualFPair.contract.Transact(opts, "mint", reserve0, reserve1)
}

// Mint is a paid mutator transaction binding the contract method 0x1b2ef1ca.
//
// Solidity: function mint(uint256 reserve0, uint256 reserve1) returns(bool)
func (_VirtualFPair *VirtualFPairSession) Mint(reserve0 *big.Int, reserve1 *big.Int) (*types.Transaction, error) {
	return _VirtualFPair.Contract.Mint(&_VirtualFPair.TransactOpts, reserve0, reserve1)
}

// Mint is a paid mutator transaction binding the contract method 0x1b2ef1ca.
//
// Solidity: function mint(uint256 reserve0, uint256 reserve1) returns(bool)
func (_VirtualFPair *VirtualFPairTransactorSession) Mint(reserve0 *big.Int, reserve1 *big.Int) (*types.Transaction, error) {
	return _VirtualFPair.Contract.Mint(&_VirtualFPair.TransactOpts, reserve0, reserve1)
}

// Swap is a paid mutator transaction binding the contract method 0x5673b02d.
//
// Solidity: function swap(uint256 amount0In, uint256 amount0Out, uint256 amount1In, uint256 amount1Out) returns(bool)
func (_VirtualFPair *VirtualFPairTransactor) Swap(opts *bind.TransactOpts, amount0In *big.Int, amount0Out *big.Int, amount1In *big.Int, amount1Out *big.Int) (*types.Transaction, error) {
	return _VirtualFPair.contract.Transact(opts, "swap", amount0In, amount0Out, amount1In, amount1Out)
}

// Swap is a paid mutator transaction binding the contract method 0x5673b02d.
//
// Solidity: function swap(uint256 amount0In, uint256 amount0Out, uint256 amount1In, uint256 amount1Out) returns(bool)
func (_VirtualFPair *VirtualFPairSession) Swap(amount0In *big.Int, amount0Out *big.Int, amount1In *big.Int, amount1Out *big.Int) (*types.Transaction, error) {
	return _VirtualFPair.Contract.Swap(&_VirtualFPair.TransactOpts, amount0In, amount0Out, amount1In, amount1Out)
}

// Swap is a paid mutator transaction binding the contract method 0x5673b02d.
//
// Solidity: function swap(uint256 amount0In, uint256 amount0Out, uint256 amount1In, uint256 amount1Out) returns(bool)
func (_VirtualFPair *VirtualFPairTransactorSession) Swap(amount0In *big.Int, amount0Out *big.Int, amount1In *big.Int, amount1Out *big.Int) (*types.Transaction, error) {
	return _VirtualFPair.Contract.Swap(&_VirtualFPair.TransactOpts, amount0In, amount0Out, amount1In, amount1Out)
}

// TransferAsset is a paid mutator transaction binding the contract method 0x5c921eb9.
//
// Solidity: function transferAsset(address recipient, uint256 amount) returns()
func (_VirtualFPair *VirtualFPairTransactor) TransferAsset(opts *bind.TransactOpts, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtualFPair.contract.Transact(opts, "transferAsset", recipient, amount)
}

// TransferAsset is a paid mutator transaction binding the contract method 0x5c921eb9.
//
// Solidity: function transferAsset(address recipient, uint256 amount) returns()
func (_VirtualFPair *VirtualFPairSession) TransferAsset(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtualFPair.Contract.TransferAsset(&_VirtualFPair.TransactOpts, recipient, amount)
}

// TransferAsset is a paid mutator transaction binding the contract method 0x5c921eb9.
//
// Solidity: function transferAsset(address recipient, uint256 amount) returns()
func (_VirtualFPair *VirtualFPairTransactorSession) TransferAsset(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtualFPair.Contract.TransferAsset(&_VirtualFPair.TransactOpts, recipient, amount)
}

// TransferTo is a paid mutator transaction binding the contract method 0x2ccb1b30.
//
// Solidity: function transferTo(address recipient, uint256 amount) returns()
func (_VirtualFPair *VirtualFPairTransactor) TransferTo(opts *bind.TransactOpts, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtualFPair.contract.Transact(opts, "transferTo", recipient, amount)
}

// TransferTo is a paid mutator transaction binding the contract method 0x2ccb1b30.
//
// Solidity: function transferTo(address recipient, uint256 amount) returns()
func (_VirtualFPair *VirtualFPairSession) TransferTo(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtualFPair.Contract.TransferTo(&_VirtualFPair.TransactOpts, recipient, amount)
}

// TransferTo is a paid mutator transaction binding the contract method 0x2ccb1b30.
//
// Solidity: function transferTo(address recipient, uint256 amount) returns()
func (_VirtualFPair *VirtualFPairTransactorSession) TransferTo(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtualFPair.Contract.TransferTo(&_VirtualFPair.TransactOpts, recipient, amount)
}

// VirtualFPairMintIterator is returned from FilterMint and is used to iterate over the raw logs and unpacked data for Mint events raised by the VirtualFPair contract.
type VirtualFPairMintIterator struct {
	Event *VirtualFPairMint // Event containing the contract specifics and raw log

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
func (it *VirtualFPairMintIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualFPairMint)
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
		it.Event = new(VirtualFPairMint)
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
func (it *VirtualFPairMintIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualFPairMintIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualFPairMint represents a Mint event raised by the VirtualFPair contract.
type VirtualFPairMint struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterMint is a free log retrieval operation binding the contract event 0xcc9c58b575eabd3f6a1ee653e91fcea3ff546867ffc3782a3bbca1f9b6dbb8df.
//
// Solidity: event Mint(uint256 reserve0, uint256 reserve1)
func (_VirtualFPair *VirtualFPairFilterer) FilterMint(opts *bind.FilterOpts) (*VirtualFPairMintIterator, error) {

	logs, sub, err := _VirtualFPair.contract.FilterLogs(opts, "Mint")
	if err != nil {
		return nil, err
	}
	return &VirtualFPairMintIterator{contract: _VirtualFPair.contract, event: "Mint", logs: logs, sub: sub}, nil
}

// WatchMint is a free log subscription operation binding the contract event 0xcc9c58b575eabd3f6a1ee653e91fcea3ff546867ffc3782a3bbca1f9b6dbb8df.
//
// Solidity: event Mint(uint256 reserve0, uint256 reserve1)
func (_VirtualFPair *VirtualFPairFilterer) WatchMint(opts *bind.WatchOpts, sink chan<- *VirtualFPairMint) (event.Subscription, error) {

	logs, sub, err := _VirtualFPair.contract.WatchLogs(opts, "Mint")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualFPairMint)
				if err := _VirtualFPair.contract.UnpackLog(event, "Mint", log); err != nil {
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

// ParseMint is a log parse operation binding the contract event 0xcc9c58b575eabd3f6a1ee653e91fcea3ff546867ffc3782a3bbca1f9b6dbb8df.
//
// Solidity: event Mint(uint256 reserve0, uint256 reserve1)
func (_VirtualFPair *VirtualFPairFilterer) ParseMint(log types.Log) (*VirtualFPairMint, error) {
	event := new(VirtualFPairMint)
	if err := _VirtualFPair.contract.UnpackLog(event, "Mint", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualFPairSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the VirtualFPair contract.
type VirtualFPairSwapIterator struct {
	Event *VirtualFPairSwap // Event containing the contract specifics and raw log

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
func (it *VirtualFPairSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualFPairSwap)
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
		it.Event = new(VirtualFPairSwap)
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
func (it *VirtualFPairSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualFPairSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualFPairSwap represents a Swap event raised by the VirtualFPair contract.
type VirtualFPairSwap struct {
	Amount0In  *big.Int
	Amount0Out *big.Int
	Amount1In  *big.Int
	Amount1Out *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0x298c349c742327269dc8de6ad66687767310c948ea309df826f5bd103e19d207.
//
// Solidity: event Swap(uint256 amount0In, uint256 amount0Out, uint256 amount1In, uint256 amount1Out)
func (_VirtualFPair *VirtualFPairFilterer) FilterSwap(opts *bind.FilterOpts) (*VirtualFPairSwapIterator, error) {

	logs, sub, err := _VirtualFPair.contract.FilterLogs(opts, "Swap")
	if err != nil {
		return nil, err
	}
	return &VirtualFPairSwapIterator{contract: _VirtualFPair.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0x298c349c742327269dc8de6ad66687767310c948ea309df826f5bd103e19d207.
//
// Solidity: event Swap(uint256 amount0In, uint256 amount0Out, uint256 amount1In, uint256 amount1Out)
func (_VirtualFPair *VirtualFPairFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *VirtualFPairSwap) (event.Subscription, error) {

	logs, sub, err := _VirtualFPair.contract.WatchLogs(opts, "Swap")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualFPairSwap)
				if err := _VirtualFPair.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0x298c349c742327269dc8de6ad66687767310c948ea309df826f5bd103e19d207.
//
// Solidity: event Swap(uint256 amount0In, uint256 amount0Out, uint256 amount1In, uint256 amount1Out)
func (_VirtualFPair *VirtualFPairFilterer) ParseSwap(log types.Log) (*VirtualFPairSwap, error) {
	event := new(VirtualFPairSwap)
	if err := _VirtualFPair.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
