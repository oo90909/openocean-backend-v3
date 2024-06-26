// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package mantis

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

// LPSumHistory is an auto generated low-level Go binding around an user-defined struct.
type LPSumHistory struct {
	RunningSum *big.Int
	Duration   *big.Int
}

// MantisLPMetaData contains all meta data concerning the MantisLP contract.
var MantisLPMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newAmount\",\"type\":\"uint256\"}],\"name\":\"AssetUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Burned\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newAmount\",\"type\":\"uint256\"}],\"name\":\"LiabilityUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldMaster\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newMaster\",\"type\":\"address\"}],\"name\":\"MasterSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Minted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"status\",\"type\":\"bool\"}],\"name\":\"PoolSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"asset\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"burnFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"subtractedValue\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getEmissionWeightage\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLR\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMaxLR\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"maxLR\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"getSumHistory\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"runningSum\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"duration\",\"type\":\"uint256\"}],\"internalType\":\"structLP.SumHistory\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"symbol\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_underlier\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_masterMantis\",\"type\":\"address\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"liability\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"liabilityLimit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"masterMantis\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"periodAsset\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"periodCounter\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"pools\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"resetPeriod\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_liabilityLimit\",\"type\":\"uint256\"}],\"name\":\"setLiabilityLimit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_masterMantis\",\"type\":\"address\"}],\"name\":\"setMasterMantis\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_pool\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_status\",\"type\":\"bool\"}],\"name\":\"setPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_updateInterval\",\"type\":\"uint256\"}],\"name\":\"setUpdateInterval\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_windows\",\"type\":\"uint256\"}],\"name\":\"setWindows\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"underlier\",\"outputs\":[{\"internalType\":\"contractIERC20MetadataUpgradeable\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"assetAmount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"assetIncrease\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"liabilityAmount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"liabilityIncrease\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"checkLimit\",\"type\":\"bool\"}],\"name\":\"updateAssetLiability\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"voteManager\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"withdrawUnderlyer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// MantisLPABI is the input ABI used to generate the binding from.
// Deprecated: Use MantisLPMetaData.ABI instead.
var MantisLPABI = MantisLPMetaData.ABI

// MantisLP is an auto generated Go binding around an Ethereum contract.
type MantisLP struct {
	MantisLPCaller     // Read-only binding to the contract
	MantisLPTransactor // Write-only binding to the contract
	MantisLPFilterer   // Log filterer for contract events
}

// MantisLPCaller is an auto generated read-only Go binding around an Ethereum contract.
type MantisLPCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MantisLPTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MantisLPTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MantisLPFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MantisLPFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MantisLPSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MantisLPSession struct {
	Contract     *MantisLP         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MantisLPCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MantisLPCallerSession struct {
	Contract *MantisLPCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// MantisLPTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MantisLPTransactorSession struct {
	Contract     *MantisLPTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// MantisLPRaw is an auto generated low-level Go binding around an Ethereum contract.
type MantisLPRaw struct {
	Contract *MantisLP // Generic contract binding to access the raw methods on
}

// MantisLPCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MantisLPCallerRaw struct {
	Contract *MantisLPCaller // Generic read-only contract binding to access the raw methods on
}

// MantisLPTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MantisLPTransactorRaw struct {
	Contract *MantisLPTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMantisLP creates a new instance of MantisLP, bound to a specific deployed contract.
func NewMantisLP(address common.Address, backend bind.ContractBackend) (*MantisLP, error) {
	contract, err := bindMantisLP(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MantisLP{MantisLPCaller: MantisLPCaller{contract: contract}, MantisLPTransactor: MantisLPTransactor{contract: contract}, MantisLPFilterer: MantisLPFilterer{contract: contract}}, nil
}

// NewMantisLPCaller creates a new read-only instance of MantisLP, bound to a specific deployed contract.
func NewMantisLPCaller(address common.Address, caller bind.ContractCaller) (*MantisLPCaller, error) {
	contract, err := bindMantisLP(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MantisLPCaller{contract: contract}, nil
}

// NewMantisLPTransactor creates a new write-only instance of MantisLP, bound to a specific deployed contract.
func NewMantisLPTransactor(address common.Address, transactor bind.ContractTransactor) (*MantisLPTransactor, error) {
	contract, err := bindMantisLP(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MantisLPTransactor{contract: contract}, nil
}

// NewMantisLPFilterer creates a new log filterer instance of MantisLP, bound to a specific deployed contract.
func NewMantisLPFilterer(address common.Address, filterer bind.ContractFilterer) (*MantisLPFilterer, error) {
	contract, err := bindMantisLP(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MantisLPFilterer{contract: contract}, nil
}

// bindMantisLP binds a generic wrapper to an already deployed contract.
func bindMantisLP(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MantisLPMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MantisLP *MantisLPRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MantisLP.Contract.MantisLPCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MantisLP *MantisLPRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MantisLP.Contract.MantisLPTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MantisLP *MantisLPRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MantisLP.Contract.MantisLPTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MantisLP *MantisLPCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MantisLP.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MantisLP *MantisLPTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MantisLP.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MantisLP *MantisLPTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MantisLP.Contract.contract.Transact(opts, method, params...)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_MantisLP *MantisLPCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MantisLP.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_MantisLP *MantisLPSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _MantisLP.Contract.Allowance(&_MantisLP.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_MantisLP *MantisLPCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _MantisLP.Contract.Allowance(&_MantisLP.CallOpts, owner, spender)
}

// Asset is a free data retrieval call binding the contract method 0x38d52e0f.
//
// Solidity: function asset() view returns(uint256)
func (_MantisLP *MantisLPCaller) Asset(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MantisLP.contract.Call(opts, &out, "asset")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Asset is a free data retrieval call binding the contract method 0x38d52e0f.
//
// Solidity: function asset() view returns(uint256)
func (_MantisLP *MantisLPSession) Asset() (*big.Int, error) {
	return _MantisLP.Contract.Asset(&_MantisLP.CallOpts)
}

// Asset is a free data retrieval call binding the contract method 0x38d52e0f.
//
// Solidity: function asset() view returns(uint256)
func (_MantisLP *MantisLPCallerSession) Asset() (*big.Int, error) {
	return _MantisLP.Contract.Asset(&_MantisLP.CallOpts)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_MantisLP *MantisLPCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MantisLP.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_MantisLP *MantisLPSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _MantisLP.Contract.BalanceOf(&_MantisLP.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_MantisLP *MantisLPCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _MantisLP.Contract.BalanceOf(&_MantisLP.CallOpts, account)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_MantisLP *MantisLPCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _MantisLP.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_MantisLP *MantisLPSession) Decimals() (uint8, error) {
	return _MantisLP.Contract.Decimals(&_MantisLP.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_MantisLP *MantisLPCallerSession) Decimals() (uint8, error) {
	return _MantisLP.Contract.Decimals(&_MantisLP.CallOpts)
}

// GetEmissionWeightage is a free data retrieval call binding the contract method 0xd8ecf47b.
//
// Solidity: function getEmissionWeightage() view returns(uint256)
func (_MantisLP *MantisLPCaller) GetEmissionWeightage(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MantisLP.contract.Call(opts, &out, "getEmissionWeightage")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetEmissionWeightage is a free data retrieval call binding the contract method 0xd8ecf47b.
//
// Solidity: function getEmissionWeightage() view returns(uint256)
func (_MantisLP *MantisLPSession) GetEmissionWeightage() (*big.Int, error) {
	return _MantisLP.Contract.GetEmissionWeightage(&_MantisLP.CallOpts)
}

// GetEmissionWeightage is a free data retrieval call binding the contract method 0xd8ecf47b.
//
// Solidity: function getEmissionWeightage() view returns(uint256)
func (_MantisLP *MantisLPCallerSession) GetEmissionWeightage() (*big.Int, error) {
	return _MantisLP.Contract.GetEmissionWeightage(&_MantisLP.CallOpts)
}

// GetLR is a free data retrieval call binding the contract method 0xe6856bf9.
//
// Solidity: function getLR() view returns(uint256)
func (_MantisLP *MantisLPCaller) GetLR(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MantisLP.contract.Call(opts, &out, "getLR")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLR is a free data retrieval call binding the contract method 0xe6856bf9.
//
// Solidity: function getLR() view returns(uint256)
func (_MantisLP *MantisLPSession) GetLR() (*big.Int, error) {
	return _MantisLP.Contract.GetLR(&_MantisLP.CallOpts)
}

// GetLR is a free data retrieval call binding the contract method 0xe6856bf9.
//
// Solidity: function getLR() view returns(uint256)
func (_MantisLP *MantisLPCallerSession) GetLR() (*big.Int, error) {
	return _MantisLP.Contract.GetLR(&_MantisLP.CallOpts)
}

// GetMaxLR is a free data retrieval call binding the contract method 0xd9a8db87.
//
// Solidity: function getMaxLR() view returns(uint256 maxLR)
func (_MantisLP *MantisLPCaller) GetMaxLR(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MantisLP.contract.Call(opts, &out, "getMaxLR")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetMaxLR is a free data retrieval call binding the contract method 0xd9a8db87.
//
// Solidity: function getMaxLR() view returns(uint256 maxLR)
func (_MantisLP *MantisLPSession) GetMaxLR() (*big.Int, error) {
	return _MantisLP.Contract.GetMaxLR(&_MantisLP.CallOpts)
}

// GetMaxLR is a free data retrieval call binding the contract method 0xd9a8db87.
//
// Solidity: function getMaxLR() view returns(uint256 maxLR)
func (_MantisLP *MantisLPCallerSession) GetMaxLR() (*big.Int, error) {
	return _MantisLP.Contract.GetMaxLR(&_MantisLP.CallOpts)
}

// GetSumHistory is a free data retrieval call binding the contract method 0xbe343954.
//
// Solidity: function getSumHistory(uint256 index) view returns((uint256,uint256))
func (_MantisLP *MantisLPCaller) GetSumHistory(opts *bind.CallOpts, index *big.Int) (LPSumHistory, error) {
	var out []interface{}
	err := _MantisLP.contract.Call(opts, &out, "getSumHistory", index)

	if err != nil {
		return *new(LPSumHistory), err
	}

	out0 := *abi.ConvertType(out[0], new(LPSumHistory)).(*LPSumHistory)

	return out0, err

}

// GetSumHistory is a free data retrieval call binding the contract method 0xbe343954.
//
// Solidity: function getSumHistory(uint256 index) view returns((uint256,uint256))
func (_MantisLP *MantisLPSession) GetSumHistory(index *big.Int) (LPSumHistory, error) {
	return _MantisLP.Contract.GetSumHistory(&_MantisLP.CallOpts, index)
}

// GetSumHistory is a free data retrieval call binding the contract method 0xbe343954.
//
// Solidity: function getSumHistory(uint256 index) view returns((uint256,uint256))
func (_MantisLP *MantisLPCallerSession) GetSumHistory(index *big.Int) (LPSumHistory, error) {
	return _MantisLP.Contract.GetSumHistory(&_MantisLP.CallOpts, index)
}

// Liability is a free data retrieval call binding the contract method 0x705727b5.
//
// Solidity: function liability() view returns(uint256)
func (_MantisLP *MantisLPCaller) Liability(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MantisLP.contract.Call(opts, &out, "liability")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Liability is a free data retrieval call binding the contract method 0x705727b5.
//
// Solidity: function liability() view returns(uint256)
func (_MantisLP *MantisLPSession) Liability() (*big.Int, error) {
	return _MantisLP.Contract.Liability(&_MantisLP.CallOpts)
}

// Liability is a free data retrieval call binding the contract method 0x705727b5.
//
// Solidity: function liability() view returns(uint256)
func (_MantisLP *MantisLPCallerSession) Liability() (*big.Int, error) {
	return _MantisLP.Contract.Liability(&_MantisLP.CallOpts)
}

// LiabilityLimit is a free data retrieval call binding the contract method 0x61dfca17.
//
// Solidity: function liabilityLimit() view returns(uint256)
func (_MantisLP *MantisLPCaller) LiabilityLimit(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MantisLP.contract.Call(opts, &out, "liabilityLimit")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LiabilityLimit is a free data retrieval call binding the contract method 0x61dfca17.
//
// Solidity: function liabilityLimit() view returns(uint256)
func (_MantisLP *MantisLPSession) LiabilityLimit() (*big.Int, error) {
	return _MantisLP.Contract.LiabilityLimit(&_MantisLP.CallOpts)
}

// LiabilityLimit is a free data retrieval call binding the contract method 0x61dfca17.
//
// Solidity: function liabilityLimit() view returns(uint256)
func (_MantisLP *MantisLPCallerSession) LiabilityLimit() (*big.Int, error) {
	return _MantisLP.Contract.LiabilityLimit(&_MantisLP.CallOpts)
}

// MasterMantis is a free data retrieval call binding the contract method 0x29c6634f.
//
// Solidity: function masterMantis() view returns(address)
func (_MantisLP *MantisLPCaller) MasterMantis(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MantisLP.contract.Call(opts, &out, "masterMantis")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MasterMantis is a free data retrieval call binding the contract method 0x29c6634f.
//
// Solidity: function masterMantis() view returns(address)
func (_MantisLP *MantisLPSession) MasterMantis() (common.Address, error) {
	return _MantisLP.Contract.MasterMantis(&_MantisLP.CallOpts)
}

// MasterMantis is a free data retrieval call binding the contract method 0x29c6634f.
//
// Solidity: function masterMantis() view returns(address)
func (_MantisLP *MantisLPCallerSession) MasterMantis() (common.Address, error) {
	return _MantisLP.Contract.MasterMantis(&_MantisLP.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_MantisLP *MantisLPCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _MantisLP.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_MantisLP *MantisLPSession) Name() (string, error) {
	return _MantisLP.Contract.Name(&_MantisLP.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_MantisLP *MantisLPCallerSession) Name() (string, error) {
	return _MantisLP.Contract.Name(&_MantisLP.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MantisLP *MantisLPCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MantisLP.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MantisLP *MantisLPSession) Owner() (common.Address, error) {
	return _MantisLP.Contract.Owner(&_MantisLP.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MantisLP *MantisLPCallerSession) Owner() (common.Address, error) {
	return _MantisLP.Contract.Owner(&_MantisLP.CallOpts)
}

// PeriodAsset is a free data retrieval call binding the contract method 0x0bf58cc0.
//
// Solidity: function periodAsset() view returns(uint256)
func (_MantisLP *MantisLPCaller) PeriodAsset(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MantisLP.contract.Call(opts, &out, "periodAsset")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PeriodAsset is a free data retrieval call binding the contract method 0x0bf58cc0.
//
// Solidity: function periodAsset() view returns(uint256)
func (_MantisLP *MantisLPSession) PeriodAsset() (*big.Int, error) {
	return _MantisLP.Contract.PeriodAsset(&_MantisLP.CallOpts)
}

// PeriodAsset is a free data retrieval call binding the contract method 0x0bf58cc0.
//
// Solidity: function periodAsset() view returns(uint256)
func (_MantisLP *MantisLPCallerSession) PeriodAsset() (*big.Int, error) {
	return _MantisLP.Contract.PeriodAsset(&_MantisLP.CallOpts)
}

// PeriodCounter is a free data retrieval call binding the contract method 0xfe168477.
//
// Solidity: function periodCounter() view returns(uint256)
func (_MantisLP *MantisLPCaller) PeriodCounter(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MantisLP.contract.Call(opts, &out, "periodCounter")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PeriodCounter is a free data retrieval call binding the contract method 0xfe168477.
//
// Solidity: function periodCounter() view returns(uint256)
func (_MantisLP *MantisLPSession) PeriodCounter() (*big.Int, error) {
	return _MantisLP.Contract.PeriodCounter(&_MantisLP.CallOpts)
}

// PeriodCounter is a free data retrieval call binding the contract method 0xfe168477.
//
// Solidity: function periodCounter() view returns(uint256)
func (_MantisLP *MantisLPCallerSession) PeriodCounter() (*big.Int, error) {
	return _MantisLP.Contract.PeriodCounter(&_MantisLP.CallOpts)
}

// Pools is a free data retrieval call binding the contract method 0xa4063dbc.
//
// Solidity: function pools(address ) view returns(bool)
func (_MantisLP *MantisLPCaller) Pools(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _MantisLP.contract.Call(opts, &out, "pools", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Pools is a free data retrieval call binding the contract method 0xa4063dbc.
//
// Solidity: function pools(address ) view returns(bool)
func (_MantisLP *MantisLPSession) Pools(arg0 common.Address) (bool, error) {
	return _MantisLP.Contract.Pools(&_MantisLP.CallOpts, arg0)
}

// Pools is a free data retrieval call binding the contract method 0xa4063dbc.
//
// Solidity: function pools(address ) view returns(bool)
func (_MantisLP *MantisLPCallerSession) Pools(arg0 common.Address) (bool, error) {
	return _MantisLP.Contract.Pools(&_MantisLP.CallOpts, arg0)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_MantisLP *MantisLPCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _MantisLP.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_MantisLP *MantisLPSession) Symbol() (string, error) {
	return _MantisLP.Contract.Symbol(&_MantisLP.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_MantisLP *MantisLPCallerSession) Symbol() (string, error) {
	return _MantisLP.Contract.Symbol(&_MantisLP.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_MantisLP *MantisLPCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MantisLP.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_MantisLP *MantisLPSession) TotalSupply() (*big.Int, error) {
	return _MantisLP.Contract.TotalSupply(&_MantisLP.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_MantisLP *MantisLPCallerSession) TotalSupply() (*big.Int, error) {
	return _MantisLP.Contract.TotalSupply(&_MantisLP.CallOpts)
}

// Underlier is a free data retrieval call binding the contract method 0x91cfad5a.
//
// Solidity: function underlier() view returns(address)
func (_MantisLP *MantisLPCaller) Underlier(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MantisLP.contract.Call(opts, &out, "underlier")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Underlier is a free data retrieval call binding the contract method 0x91cfad5a.
//
// Solidity: function underlier() view returns(address)
func (_MantisLP *MantisLPSession) Underlier() (common.Address, error) {
	return _MantisLP.Contract.Underlier(&_MantisLP.CallOpts)
}

// Underlier is a free data retrieval call binding the contract method 0x91cfad5a.
//
// Solidity: function underlier() view returns(address)
func (_MantisLP *MantisLPCallerSession) Underlier() (common.Address, error) {
	return _MantisLP.Contract.Underlier(&_MantisLP.CallOpts)
}

// VoteManager is a free data retrieval call binding the contract method 0x42c1e587.
//
// Solidity: function voteManager() view returns(address)
func (_MantisLP *MantisLPCaller) VoteManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MantisLP.contract.Call(opts, &out, "voteManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// VoteManager is a free data retrieval call binding the contract method 0x42c1e587.
//
// Solidity: function voteManager() view returns(address)
func (_MantisLP *MantisLPSession) VoteManager() (common.Address, error) {
	return _MantisLP.Contract.VoteManager(&_MantisLP.CallOpts)
}

// VoteManager is a free data retrieval call binding the contract method 0x42c1e587.
//
// Solidity: function voteManager() view returns(address)
func (_MantisLP *MantisLPCallerSession) VoteManager() (common.Address, error) {
	return _MantisLP.Contract.VoteManager(&_MantisLP.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_MantisLP *MantisLPTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MantisLP.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_MantisLP *MantisLPSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.Approve(&_MantisLP.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_MantisLP *MantisLPTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.Approve(&_MantisLP.TransactOpts, spender, amount)
}

// BurnFrom is a paid mutator transaction binding the contract method 0xec60bcf3.
//
// Solidity: function burnFrom(address account, address user, uint256 amount) returns()
func (_MantisLP *MantisLPTransactor) BurnFrom(opts *bind.TransactOpts, account common.Address, user common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MantisLP.contract.Transact(opts, "burnFrom", account, user, amount)
}

// BurnFrom is a paid mutator transaction binding the contract method 0xec60bcf3.
//
// Solidity: function burnFrom(address account, address user, uint256 amount) returns()
func (_MantisLP *MantisLPSession) BurnFrom(account common.Address, user common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.BurnFrom(&_MantisLP.TransactOpts, account, user, amount)
}

// BurnFrom is a paid mutator transaction binding the contract method 0xec60bcf3.
//
// Solidity: function burnFrom(address account, address user, uint256 amount) returns()
func (_MantisLP *MantisLPTransactorSession) BurnFrom(account common.Address, user common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.BurnFrom(&_MantisLP.TransactOpts, account, user, amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_MantisLP *MantisLPTransactor) DecreaseAllowance(opts *bind.TransactOpts, spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _MantisLP.contract.Transact(opts, "decreaseAllowance", spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_MantisLP *MantisLPSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.DecreaseAllowance(&_MantisLP.TransactOpts, spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_MantisLP *MantisLPTransactorSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.DecreaseAllowance(&_MantisLP.TransactOpts, spender, subtractedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_MantisLP *MantisLPTransactor) IncreaseAllowance(opts *bind.TransactOpts, spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _MantisLP.contract.Transact(opts, "increaseAllowance", spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_MantisLP *MantisLPSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.IncreaseAllowance(&_MantisLP.TransactOpts, spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_MantisLP *MantisLPTransactorSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.IncreaseAllowance(&_MantisLP.TransactOpts, spender, addedValue)
}

// Initialize is a paid mutator transaction binding the contract method 0xdb0ed6a0.
//
// Solidity: function initialize(string name, string symbol, address _underlier, address _pool, address _masterMantis) returns()
func (_MantisLP *MantisLPTransactor) Initialize(opts *bind.TransactOpts, name string, symbol string, _underlier common.Address, _pool common.Address, _masterMantis common.Address) (*types.Transaction, error) {
	return _MantisLP.contract.Transact(opts, "initialize", name, symbol, _underlier, _pool, _masterMantis)
}

// Initialize is a paid mutator transaction binding the contract method 0xdb0ed6a0.
//
// Solidity: function initialize(string name, string symbol, address _underlier, address _pool, address _masterMantis) returns()
func (_MantisLP *MantisLPSession) Initialize(name string, symbol string, _underlier common.Address, _pool common.Address, _masterMantis common.Address) (*types.Transaction, error) {
	return _MantisLP.Contract.Initialize(&_MantisLP.TransactOpts, name, symbol, _underlier, _pool, _masterMantis)
}

// Initialize is a paid mutator transaction binding the contract method 0xdb0ed6a0.
//
// Solidity: function initialize(string name, string symbol, address _underlier, address _pool, address _masterMantis) returns()
func (_MantisLP *MantisLPTransactorSession) Initialize(name string, symbol string, _underlier common.Address, _pool common.Address, _masterMantis common.Address) (*types.Transaction, error) {
	return _MantisLP.Contract.Initialize(&_MantisLP.TransactOpts, name, symbol, _underlier, _pool, _masterMantis)
}

// Mint is a paid mutator transaction binding the contract method 0xc6c3bbe6.
//
// Solidity: function mint(address recipient, address user, uint256 amount) returns()
func (_MantisLP *MantisLPTransactor) Mint(opts *bind.TransactOpts, recipient common.Address, user common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MantisLP.contract.Transact(opts, "mint", recipient, user, amount)
}

// Mint is a paid mutator transaction binding the contract method 0xc6c3bbe6.
//
// Solidity: function mint(address recipient, address user, uint256 amount) returns()
func (_MantisLP *MantisLPSession) Mint(recipient common.Address, user common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.Mint(&_MantisLP.TransactOpts, recipient, user, amount)
}

// Mint is a paid mutator transaction binding the contract method 0xc6c3bbe6.
//
// Solidity: function mint(address recipient, address user, uint256 amount) returns()
func (_MantisLP *MantisLPTransactorSession) Mint(recipient common.Address, user common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.Mint(&_MantisLP.TransactOpts, recipient, user, amount)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_MantisLP *MantisLPTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MantisLP.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_MantisLP *MantisLPSession) RenounceOwnership() (*types.Transaction, error) {
	return _MantisLP.Contract.RenounceOwnership(&_MantisLP.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_MantisLP *MantisLPTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _MantisLP.Contract.RenounceOwnership(&_MantisLP.TransactOpts)
}

// ResetPeriod is a paid mutator transaction binding the contract method 0x944c1d97.
//
// Solidity: function resetPeriod() returns()
func (_MantisLP *MantisLPTransactor) ResetPeriod(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MantisLP.contract.Transact(opts, "resetPeriod")
}

// ResetPeriod is a paid mutator transaction binding the contract method 0x944c1d97.
//
// Solidity: function resetPeriod() returns()
func (_MantisLP *MantisLPSession) ResetPeriod() (*types.Transaction, error) {
	return _MantisLP.Contract.ResetPeriod(&_MantisLP.TransactOpts)
}

// ResetPeriod is a paid mutator transaction binding the contract method 0x944c1d97.
//
// Solidity: function resetPeriod() returns()
func (_MantisLP *MantisLPTransactorSession) ResetPeriod() (*types.Transaction, error) {
	return _MantisLP.Contract.ResetPeriod(&_MantisLP.TransactOpts)
}

// SetLiabilityLimit is a paid mutator transaction binding the contract method 0xff93a218.
//
// Solidity: function setLiabilityLimit(uint256 _liabilityLimit) returns()
func (_MantisLP *MantisLPTransactor) SetLiabilityLimit(opts *bind.TransactOpts, _liabilityLimit *big.Int) (*types.Transaction, error) {
	return _MantisLP.contract.Transact(opts, "setLiabilityLimit", _liabilityLimit)
}

// SetLiabilityLimit is a paid mutator transaction binding the contract method 0xff93a218.
//
// Solidity: function setLiabilityLimit(uint256 _liabilityLimit) returns()
func (_MantisLP *MantisLPSession) SetLiabilityLimit(_liabilityLimit *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.SetLiabilityLimit(&_MantisLP.TransactOpts, _liabilityLimit)
}

// SetLiabilityLimit is a paid mutator transaction binding the contract method 0xff93a218.
//
// Solidity: function setLiabilityLimit(uint256 _liabilityLimit) returns()
func (_MantisLP *MantisLPTransactorSession) SetLiabilityLimit(_liabilityLimit *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.SetLiabilityLimit(&_MantisLP.TransactOpts, _liabilityLimit)
}

// SetMasterMantis is a paid mutator transaction binding the contract method 0x919249c1.
//
// Solidity: function setMasterMantis(address _masterMantis) returns()
func (_MantisLP *MantisLPTransactor) SetMasterMantis(opts *bind.TransactOpts, _masterMantis common.Address) (*types.Transaction, error) {
	return _MantisLP.contract.Transact(opts, "setMasterMantis", _masterMantis)
}

// SetMasterMantis is a paid mutator transaction binding the contract method 0x919249c1.
//
// Solidity: function setMasterMantis(address _masterMantis) returns()
func (_MantisLP *MantisLPSession) SetMasterMantis(_masterMantis common.Address) (*types.Transaction, error) {
	return _MantisLP.Contract.SetMasterMantis(&_MantisLP.TransactOpts, _masterMantis)
}

// SetMasterMantis is a paid mutator transaction binding the contract method 0x919249c1.
//
// Solidity: function setMasterMantis(address _masterMantis) returns()
func (_MantisLP *MantisLPTransactorSession) SetMasterMantis(_masterMantis common.Address) (*types.Transaction, error) {
	return _MantisLP.Contract.SetMasterMantis(&_MantisLP.TransactOpts, _masterMantis)
}

// SetPool is a paid mutator transaction binding the contract method 0x20bec12c.
//
// Solidity: function setPool(address _pool, bool _status) returns()
func (_MantisLP *MantisLPTransactor) SetPool(opts *bind.TransactOpts, _pool common.Address, _status bool) (*types.Transaction, error) {
	return _MantisLP.contract.Transact(opts, "setPool", _pool, _status)
}

// SetPool is a paid mutator transaction binding the contract method 0x20bec12c.
//
// Solidity: function setPool(address _pool, bool _status) returns()
func (_MantisLP *MantisLPSession) SetPool(_pool common.Address, _status bool) (*types.Transaction, error) {
	return _MantisLP.Contract.SetPool(&_MantisLP.TransactOpts, _pool, _status)
}

// SetPool is a paid mutator transaction binding the contract method 0x20bec12c.
//
// Solidity: function setPool(address _pool, bool _status) returns()
func (_MantisLP *MantisLPTransactorSession) SetPool(_pool common.Address, _status bool) (*types.Transaction, error) {
	return _MantisLP.Contract.SetPool(&_MantisLP.TransactOpts, _pool, _status)
}

// SetUpdateInterval is a paid mutator transaction binding the contract method 0x7124c683.
//
// Solidity: function setUpdateInterval(uint256 _updateInterval) returns()
func (_MantisLP *MantisLPTransactor) SetUpdateInterval(opts *bind.TransactOpts, _updateInterval *big.Int) (*types.Transaction, error) {
	return _MantisLP.contract.Transact(opts, "setUpdateInterval", _updateInterval)
}

// SetUpdateInterval is a paid mutator transaction binding the contract method 0x7124c683.
//
// Solidity: function setUpdateInterval(uint256 _updateInterval) returns()
func (_MantisLP *MantisLPSession) SetUpdateInterval(_updateInterval *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.SetUpdateInterval(&_MantisLP.TransactOpts, _updateInterval)
}

// SetUpdateInterval is a paid mutator transaction binding the contract method 0x7124c683.
//
// Solidity: function setUpdateInterval(uint256 _updateInterval) returns()
func (_MantisLP *MantisLPTransactorSession) SetUpdateInterval(_updateInterval *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.SetUpdateInterval(&_MantisLP.TransactOpts, _updateInterval)
}

// SetWindows is a paid mutator transaction binding the contract method 0xb8cfb257.
//
// Solidity: function setWindows(uint256 _windows) returns()
func (_MantisLP *MantisLPTransactor) SetWindows(opts *bind.TransactOpts, _windows *big.Int) (*types.Transaction, error) {
	return _MantisLP.contract.Transact(opts, "setWindows", _windows)
}

// SetWindows is a paid mutator transaction binding the contract method 0xb8cfb257.
//
// Solidity: function setWindows(uint256 _windows) returns()
func (_MantisLP *MantisLPSession) SetWindows(_windows *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.SetWindows(&_MantisLP.TransactOpts, _windows)
}

// SetWindows is a paid mutator transaction binding the contract method 0xb8cfb257.
//
// Solidity: function setWindows(uint256 _windows) returns()
func (_MantisLP *MantisLPTransactorSession) SetWindows(_windows *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.SetWindows(&_MantisLP.TransactOpts, _windows)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_MantisLP *MantisLPTransactor) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MantisLP.contract.Transact(opts, "transfer", to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_MantisLP *MantisLPSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.Transfer(&_MantisLP.TransactOpts, to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_MantisLP *MantisLPTransactorSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.Transfer(&_MantisLP.TransactOpts, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_MantisLP *MantisLPTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MantisLP.contract.Transact(opts, "transferFrom", from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_MantisLP *MantisLPSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.TransferFrom(&_MantisLP.TransactOpts, from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_MantisLP *MantisLPTransactorSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.TransferFrom(&_MantisLP.TransactOpts, from, to, amount)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_MantisLP *MantisLPTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _MantisLP.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_MantisLP *MantisLPSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _MantisLP.Contract.TransferOwnership(&_MantisLP.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_MantisLP *MantisLPTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _MantisLP.Contract.TransferOwnership(&_MantisLP.TransactOpts, newOwner)
}

// UpdateAssetLiability is a paid mutator transaction binding the contract method 0x12bef9f6.
//
// Solidity: function updateAssetLiability(uint256 assetAmount, bool assetIncrease, uint256 liabilityAmount, bool liabilityIncrease, bool checkLimit) returns()
func (_MantisLP *MantisLPTransactor) UpdateAssetLiability(opts *bind.TransactOpts, assetAmount *big.Int, assetIncrease bool, liabilityAmount *big.Int, liabilityIncrease bool, checkLimit bool) (*types.Transaction, error) {
	return _MantisLP.contract.Transact(opts, "updateAssetLiability", assetAmount, assetIncrease, liabilityAmount, liabilityIncrease, checkLimit)
}

// UpdateAssetLiability is a paid mutator transaction binding the contract method 0x12bef9f6.
//
// Solidity: function updateAssetLiability(uint256 assetAmount, bool assetIncrease, uint256 liabilityAmount, bool liabilityIncrease, bool checkLimit) returns()
func (_MantisLP *MantisLPSession) UpdateAssetLiability(assetAmount *big.Int, assetIncrease bool, liabilityAmount *big.Int, liabilityIncrease bool, checkLimit bool) (*types.Transaction, error) {
	return _MantisLP.Contract.UpdateAssetLiability(&_MantisLP.TransactOpts, assetAmount, assetIncrease, liabilityAmount, liabilityIncrease, checkLimit)
}

// UpdateAssetLiability is a paid mutator transaction binding the contract method 0x12bef9f6.
//
// Solidity: function updateAssetLiability(uint256 assetAmount, bool assetIncrease, uint256 liabilityAmount, bool liabilityIncrease, bool checkLimit) returns()
func (_MantisLP *MantisLPTransactorSession) UpdateAssetLiability(assetAmount *big.Int, assetIncrease bool, liabilityAmount *big.Int, liabilityIncrease bool, checkLimit bool) (*types.Transaction, error) {
	return _MantisLP.Contract.UpdateAssetLiability(&_MantisLP.TransactOpts, assetAmount, assetIncrease, liabilityAmount, liabilityIncrease, checkLimit)
}

// WithdrawUnderlyer is a paid mutator transaction binding the contract method 0x140100f4.
//
// Solidity: function withdrawUnderlyer(address recipient, uint256 amount) returns()
func (_MantisLP *MantisLPTransactor) WithdrawUnderlyer(opts *bind.TransactOpts, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MantisLP.contract.Transact(opts, "withdrawUnderlyer", recipient, amount)
}

// WithdrawUnderlyer is a paid mutator transaction binding the contract method 0x140100f4.
//
// Solidity: function withdrawUnderlyer(address recipient, uint256 amount) returns()
func (_MantisLP *MantisLPSession) WithdrawUnderlyer(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.WithdrawUnderlyer(&_MantisLP.TransactOpts, recipient, amount)
}

// WithdrawUnderlyer is a paid mutator transaction binding the contract method 0x140100f4.
//
// Solidity: function withdrawUnderlyer(address recipient, uint256 amount) returns()
func (_MantisLP *MantisLPTransactorSession) WithdrawUnderlyer(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MantisLP.Contract.WithdrawUnderlyer(&_MantisLP.TransactOpts, recipient, amount)
}

// MantisLPApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the MantisLP contract.
type MantisLPApprovalIterator struct {
	Event *MantisLPApproval // Event containing the contract specifics and raw log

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
func (it *MantisLPApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisLPApproval)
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
		it.Event = new(MantisLPApproval)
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
func (it *MantisLPApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisLPApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisLPApproval represents a Approval event raised by the MantisLP contract.
type MantisLPApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_MantisLP *MantisLPFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*MantisLPApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _MantisLP.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &MantisLPApprovalIterator{contract: _MantisLP.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_MantisLP *MantisLPFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *MantisLPApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _MantisLP.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisLPApproval)
				if err := _MantisLP.contract.UnpackLog(event, "Approval", log); err != nil {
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

// ParseApproval is a log parse operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_MantisLP *MantisLPFilterer) ParseApproval(log types.Log) (*MantisLPApproval, error) {
	event := new(MantisLPApproval)
	if err := _MantisLP.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MantisLPAssetUpdatedIterator is returned from FilterAssetUpdated and is used to iterate over the raw logs and unpacked data for AssetUpdated events raised by the MantisLP contract.
type MantisLPAssetUpdatedIterator struct {
	Event *MantisLPAssetUpdated // Event containing the contract specifics and raw log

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
func (it *MantisLPAssetUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisLPAssetUpdated)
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
		it.Event = new(MantisLPAssetUpdated)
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
func (it *MantisLPAssetUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisLPAssetUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisLPAssetUpdated represents a AssetUpdated event raised by the MantisLP contract.
type MantisLPAssetUpdated struct {
	OldAmount *big.Int
	NewAmount *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterAssetUpdated is a free log retrieval operation binding the contract event 0x314fa82f40c9e1ea2150ffdfe35d573ea4663cf019f4945ea8130a2df4454cdf.
//
// Solidity: event AssetUpdated(uint256 oldAmount, uint256 newAmount)
func (_MantisLP *MantisLPFilterer) FilterAssetUpdated(opts *bind.FilterOpts) (*MantisLPAssetUpdatedIterator, error) {

	logs, sub, err := _MantisLP.contract.FilterLogs(opts, "AssetUpdated")
	if err != nil {
		return nil, err
	}
	return &MantisLPAssetUpdatedIterator{contract: _MantisLP.contract, event: "AssetUpdated", logs: logs, sub: sub}, nil
}

// WatchAssetUpdated is a free log subscription operation binding the contract event 0x314fa82f40c9e1ea2150ffdfe35d573ea4663cf019f4945ea8130a2df4454cdf.
//
// Solidity: event AssetUpdated(uint256 oldAmount, uint256 newAmount)
func (_MantisLP *MantisLPFilterer) WatchAssetUpdated(opts *bind.WatchOpts, sink chan<- *MantisLPAssetUpdated) (event.Subscription, error) {

	logs, sub, err := _MantisLP.contract.WatchLogs(opts, "AssetUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisLPAssetUpdated)
				if err := _MantisLP.contract.UnpackLog(event, "AssetUpdated", log); err != nil {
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

// ParseAssetUpdated is a log parse operation binding the contract event 0x314fa82f40c9e1ea2150ffdfe35d573ea4663cf019f4945ea8130a2df4454cdf.
//
// Solidity: event AssetUpdated(uint256 oldAmount, uint256 newAmount)
func (_MantisLP *MantisLPFilterer) ParseAssetUpdated(log types.Log) (*MantisLPAssetUpdated, error) {
	event := new(MantisLPAssetUpdated)
	if err := _MantisLP.contract.UnpackLog(event, "AssetUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MantisLPBurnedIterator is returned from FilterBurned and is used to iterate over the raw logs and unpacked data for Burned events raised by the MantisLP contract.
type MantisLPBurnedIterator struct {
	Event *MantisLPBurned // Event containing the contract specifics and raw log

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
func (it *MantisLPBurnedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisLPBurned)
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
		it.Event = new(MantisLPBurned)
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
func (it *MantisLPBurnedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisLPBurnedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisLPBurned represents a Burned event raised by the MantisLP contract.
type MantisLPBurned struct {
	Account common.Address
	User    common.Address
	Amount  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterBurned is a free log retrieval operation binding the contract event 0x6ab368f832c266c8eb942b84fbcaa20aedc24a699d2a05fae2568028733b1d09.
//
// Solidity: event Burned(address indexed account, address indexed user, uint256 amount)
func (_MantisLP *MantisLPFilterer) FilterBurned(opts *bind.FilterOpts, account []common.Address, user []common.Address) (*MantisLPBurnedIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _MantisLP.contract.FilterLogs(opts, "Burned", accountRule, userRule)
	if err != nil {
		return nil, err
	}
	return &MantisLPBurnedIterator{contract: _MantisLP.contract, event: "Burned", logs: logs, sub: sub}, nil
}

// WatchBurned is a free log subscription operation binding the contract event 0x6ab368f832c266c8eb942b84fbcaa20aedc24a699d2a05fae2568028733b1d09.
//
// Solidity: event Burned(address indexed account, address indexed user, uint256 amount)
func (_MantisLP *MantisLPFilterer) WatchBurned(opts *bind.WatchOpts, sink chan<- *MantisLPBurned, account []common.Address, user []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _MantisLP.contract.WatchLogs(opts, "Burned", accountRule, userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisLPBurned)
				if err := _MantisLP.contract.UnpackLog(event, "Burned", log); err != nil {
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

// ParseBurned is a log parse operation binding the contract event 0x6ab368f832c266c8eb942b84fbcaa20aedc24a699d2a05fae2568028733b1d09.
//
// Solidity: event Burned(address indexed account, address indexed user, uint256 amount)
func (_MantisLP *MantisLPFilterer) ParseBurned(log types.Log) (*MantisLPBurned, error) {
	event := new(MantisLPBurned)
	if err := _MantisLP.contract.UnpackLog(event, "Burned", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MantisLPLiabilityUpdatedIterator is returned from FilterLiabilityUpdated and is used to iterate over the raw logs and unpacked data for LiabilityUpdated events raised by the MantisLP contract.
type MantisLPLiabilityUpdatedIterator struct {
	Event *MantisLPLiabilityUpdated // Event containing the contract specifics and raw log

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
func (it *MantisLPLiabilityUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisLPLiabilityUpdated)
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
		it.Event = new(MantisLPLiabilityUpdated)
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
func (it *MantisLPLiabilityUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisLPLiabilityUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisLPLiabilityUpdated represents a LiabilityUpdated event raised by the MantisLP contract.
type MantisLPLiabilityUpdated struct {
	OldAmount *big.Int
	NewAmount *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterLiabilityUpdated is a free log retrieval operation binding the contract event 0x16edf7eec78c4c1c00ceaa5de6d5ffbcecc44660544222364bbb93921c9d7888.
//
// Solidity: event LiabilityUpdated(uint256 oldAmount, uint256 newAmount)
func (_MantisLP *MantisLPFilterer) FilterLiabilityUpdated(opts *bind.FilterOpts) (*MantisLPLiabilityUpdatedIterator, error) {

	logs, sub, err := _MantisLP.contract.FilterLogs(opts, "LiabilityUpdated")
	if err != nil {
		return nil, err
	}
	return &MantisLPLiabilityUpdatedIterator{contract: _MantisLP.contract, event: "LiabilityUpdated", logs: logs, sub: sub}, nil
}

// WatchLiabilityUpdated is a free log subscription operation binding the contract event 0x16edf7eec78c4c1c00ceaa5de6d5ffbcecc44660544222364bbb93921c9d7888.
//
// Solidity: event LiabilityUpdated(uint256 oldAmount, uint256 newAmount)
func (_MantisLP *MantisLPFilterer) WatchLiabilityUpdated(opts *bind.WatchOpts, sink chan<- *MantisLPLiabilityUpdated) (event.Subscription, error) {

	logs, sub, err := _MantisLP.contract.WatchLogs(opts, "LiabilityUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisLPLiabilityUpdated)
				if err := _MantisLP.contract.UnpackLog(event, "LiabilityUpdated", log); err != nil {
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

// ParseLiabilityUpdated is a log parse operation binding the contract event 0x16edf7eec78c4c1c00ceaa5de6d5ffbcecc44660544222364bbb93921c9d7888.
//
// Solidity: event LiabilityUpdated(uint256 oldAmount, uint256 newAmount)
func (_MantisLP *MantisLPFilterer) ParseLiabilityUpdated(log types.Log) (*MantisLPLiabilityUpdated, error) {
	event := new(MantisLPLiabilityUpdated)
	if err := _MantisLP.contract.UnpackLog(event, "LiabilityUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MantisLPMasterSetIterator is returned from FilterMasterSet and is used to iterate over the raw logs and unpacked data for MasterSet events raised by the MantisLP contract.
type MantisLPMasterSetIterator struct {
	Event *MantisLPMasterSet // Event containing the contract specifics and raw log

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
func (it *MantisLPMasterSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisLPMasterSet)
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
		it.Event = new(MantisLPMasterSet)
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
func (it *MantisLPMasterSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisLPMasterSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisLPMasterSet represents a MasterSet event raised by the MantisLP contract.
type MantisLPMasterSet struct {
	OldMaster common.Address
	NewMaster common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterMasterSet is a free log retrieval operation binding the contract event 0x403d702fddb5bd8f7ee0ced676e720a118df74b8c93944830ad95471814896c2.
//
// Solidity: event MasterSet(address indexed oldMaster, address indexed newMaster)
func (_MantisLP *MantisLPFilterer) FilterMasterSet(opts *bind.FilterOpts, oldMaster []common.Address, newMaster []common.Address) (*MantisLPMasterSetIterator, error) {

	var oldMasterRule []interface{}
	for _, oldMasterItem := range oldMaster {
		oldMasterRule = append(oldMasterRule, oldMasterItem)
	}
	var newMasterRule []interface{}
	for _, newMasterItem := range newMaster {
		newMasterRule = append(newMasterRule, newMasterItem)
	}

	logs, sub, err := _MantisLP.contract.FilterLogs(opts, "MasterSet", oldMasterRule, newMasterRule)
	if err != nil {
		return nil, err
	}
	return &MantisLPMasterSetIterator{contract: _MantisLP.contract, event: "MasterSet", logs: logs, sub: sub}, nil
}

// WatchMasterSet is a free log subscription operation binding the contract event 0x403d702fddb5bd8f7ee0ced676e720a118df74b8c93944830ad95471814896c2.
//
// Solidity: event MasterSet(address indexed oldMaster, address indexed newMaster)
func (_MantisLP *MantisLPFilterer) WatchMasterSet(opts *bind.WatchOpts, sink chan<- *MantisLPMasterSet, oldMaster []common.Address, newMaster []common.Address) (event.Subscription, error) {

	var oldMasterRule []interface{}
	for _, oldMasterItem := range oldMaster {
		oldMasterRule = append(oldMasterRule, oldMasterItem)
	}
	var newMasterRule []interface{}
	for _, newMasterItem := range newMaster {
		newMasterRule = append(newMasterRule, newMasterItem)
	}

	logs, sub, err := _MantisLP.contract.WatchLogs(opts, "MasterSet", oldMasterRule, newMasterRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisLPMasterSet)
				if err := _MantisLP.contract.UnpackLog(event, "MasterSet", log); err != nil {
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

// ParseMasterSet is a log parse operation binding the contract event 0x403d702fddb5bd8f7ee0ced676e720a118df74b8c93944830ad95471814896c2.
//
// Solidity: event MasterSet(address indexed oldMaster, address indexed newMaster)
func (_MantisLP *MantisLPFilterer) ParseMasterSet(log types.Log) (*MantisLPMasterSet, error) {
	event := new(MantisLPMasterSet)
	if err := _MantisLP.contract.UnpackLog(event, "MasterSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MantisLPMintedIterator is returned from FilterMinted and is used to iterate over the raw logs and unpacked data for Minted events raised by the MantisLP contract.
type MantisLPMintedIterator struct {
	Event *MantisLPMinted // Event containing the contract specifics and raw log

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
func (it *MantisLPMintedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisLPMinted)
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
		it.Event = new(MantisLPMinted)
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
func (it *MantisLPMintedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisLPMintedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisLPMinted represents a Minted event raised by the MantisLP contract.
type MantisLPMinted struct {
	Recipient common.Address
	User      common.Address
	Amount    *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterMinted is a free log retrieval operation binding the contract event 0x9d228d69b5fdb8d273a2336f8fb8612d039631024ea9bf09c424a9503aa078f0.
//
// Solidity: event Minted(address indexed recipient, address indexed user, uint256 amount)
func (_MantisLP *MantisLPFilterer) FilterMinted(opts *bind.FilterOpts, recipient []common.Address, user []common.Address) (*MantisLPMintedIterator, error) {

	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _MantisLP.contract.FilterLogs(opts, "Minted", recipientRule, userRule)
	if err != nil {
		return nil, err
	}
	return &MantisLPMintedIterator{contract: _MantisLP.contract, event: "Minted", logs: logs, sub: sub}, nil
}

// WatchMinted is a free log subscription operation binding the contract event 0x9d228d69b5fdb8d273a2336f8fb8612d039631024ea9bf09c424a9503aa078f0.
//
// Solidity: event Minted(address indexed recipient, address indexed user, uint256 amount)
func (_MantisLP *MantisLPFilterer) WatchMinted(opts *bind.WatchOpts, sink chan<- *MantisLPMinted, recipient []common.Address, user []common.Address) (event.Subscription, error) {

	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _MantisLP.contract.WatchLogs(opts, "Minted", recipientRule, userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisLPMinted)
				if err := _MantisLP.contract.UnpackLog(event, "Minted", log); err != nil {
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

// ParseMinted is a log parse operation binding the contract event 0x9d228d69b5fdb8d273a2336f8fb8612d039631024ea9bf09c424a9503aa078f0.
//
// Solidity: event Minted(address indexed recipient, address indexed user, uint256 amount)
func (_MantisLP *MantisLPFilterer) ParseMinted(log types.Log) (*MantisLPMinted, error) {
	event := new(MantisLPMinted)
	if err := _MantisLP.contract.UnpackLog(event, "Minted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MantisLPOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the MantisLP contract.
type MantisLPOwnershipTransferredIterator struct {
	Event *MantisLPOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *MantisLPOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisLPOwnershipTransferred)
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
		it.Event = new(MantisLPOwnershipTransferred)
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
func (it *MantisLPOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisLPOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisLPOwnershipTransferred represents a OwnershipTransferred event raised by the MantisLP contract.
type MantisLPOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_MantisLP *MantisLPFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*MantisLPOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _MantisLP.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &MantisLPOwnershipTransferredIterator{contract: _MantisLP.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_MantisLP *MantisLPFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *MantisLPOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _MantisLP.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisLPOwnershipTransferred)
				if err := _MantisLP.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_MantisLP *MantisLPFilterer) ParseOwnershipTransferred(log types.Log) (*MantisLPOwnershipTransferred, error) {
	event := new(MantisLPOwnershipTransferred)
	if err := _MantisLP.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MantisLPPoolSetIterator is returned from FilterPoolSet and is used to iterate over the raw logs and unpacked data for PoolSet events raised by the MantisLP contract.
type MantisLPPoolSetIterator struct {
	Event *MantisLPPoolSet // Event containing the contract specifics and raw log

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
func (it *MantisLPPoolSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisLPPoolSet)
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
		it.Event = new(MantisLPPoolSet)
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
func (it *MantisLPPoolSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisLPPoolSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisLPPoolSet represents a PoolSet event raised by the MantisLP contract.
type MantisLPPoolSet struct {
	Pool   common.Address
	Status bool
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPoolSet is a free log retrieval operation binding the contract event 0xbcdb576d64c4678982245c04cc666ba25083e99a4a1dfbcf19275b037abc06f5.
//
// Solidity: event PoolSet(address indexed pool, bool status)
func (_MantisLP *MantisLPFilterer) FilterPoolSet(opts *bind.FilterOpts, pool []common.Address) (*MantisLPPoolSetIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _MantisLP.contract.FilterLogs(opts, "PoolSet", poolRule)
	if err != nil {
		return nil, err
	}
	return &MantisLPPoolSetIterator{contract: _MantisLP.contract, event: "PoolSet", logs: logs, sub: sub}, nil
}

// WatchPoolSet is a free log subscription operation binding the contract event 0xbcdb576d64c4678982245c04cc666ba25083e99a4a1dfbcf19275b037abc06f5.
//
// Solidity: event PoolSet(address indexed pool, bool status)
func (_MantisLP *MantisLPFilterer) WatchPoolSet(opts *bind.WatchOpts, sink chan<- *MantisLPPoolSet, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _MantisLP.contract.WatchLogs(opts, "PoolSet", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisLPPoolSet)
				if err := _MantisLP.contract.UnpackLog(event, "PoolSet", log); err != nil {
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

// ParsePoolSet is a log parse operation binding the contract event 0xbcdb576d64c4678982245c04cc666ba25083e99a4a1dfbcf19275b037abc06f5.
//
// Solidity: event PoolSet(address indexed pool, bool status)
func (_MantisLP *MantisLPFilterer) ParsePoolSet(log types.Log) (*MantisLPPoolSet, error) {
	event := new(MantisLPPoolSet)
	if err := _MantisLP.contract.UnpackLog(event, "PoolSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MantisLPTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the MantisLP contract.
type MantisLPTransferIterator struct {
	Event *MantisLPTransfer // Event containing the contract specifics and raw log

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
func (it *MantisLPTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MantisLPTransfer)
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
		it.Event = new(MantisLPTransfer)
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
func (it *MantisLPTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MantisLPTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MantisLPTransfer represents a Transfer event raised by the MantisLP contract.
type MantisLPTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_MantisLP *MantisLPFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*MantisLPTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _MantisLP.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &MantisLPTransferIterator{contract: _MantisLP.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_MantisLP *MantisLPFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *MantisLPTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _MantisLP.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MantisLPTransfer)
				if err := _MantisLP.contract.UnpackLog(event, "Transfer", log); err != nil {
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

// ParseTransfer is a log parse operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_MantisLP *MantisLPFilterer) ParseTransfer(log types.Log) (*MantisLPTransfer, error) {
	event := new(MantisLPTransfer)
	if err := _MantisLP.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
