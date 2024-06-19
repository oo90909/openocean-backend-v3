// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package velocore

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

// VelocoreStablePoolMetaData contains all meta data concerning the VelocoreStablePool contract.
var VelocoreStablePoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"contractIVault\",\"name\":\"vault_\",\"type\":\"address\"},{\"internalType\":\"uint96\",\"name\":\"fee1e18_\",\"type\":\"uint96\"},{\"internalType\":\"int256\",\"name\":\"amp_\",\"type\":\"int256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"ApprovalForAll\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"decay\",\"type\":\"uint256\"}],\"name\":\"DecayChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee1e18\",\"type\":\"uint256\"}],\"name\":\"FeeChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"values\",\"type\":\"uint256[]\"}],\"name\":\"TransferBatch\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"TransferSingle\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"value\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"URI\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"t\",\"type\":\"bytes32\"},{\"internalType\":\"uint8\",\"name\":\"decimal\",\"type\":\"uint8\"}],\"name\":\"addToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"accounts\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"}],\"name\":\"balanceOfBatch\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIGauge\",\"name\":\"gauge\",\"type\":\"address\"}],\"name\":\"bribeRates\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"ret\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIGauge\",\"name\":\"gauge\",\"type\":\"address\"}],\"name\":\"bribeTokens\",\"outputs\":[{\"internalType\":\"Token[]\",\"name\":\"bribeTokens\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decayRate\",\"outputs\":[{\"internalType\":\"uint96\",\"name\":\"\",\"type\":\"uint96\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fee1e18\",\"outputs\":[{\"internalType\":\"uint96\",\"name\":\"\",\"type\":\"uint96\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"t\",\"type\":\"bytes32\"}],\"name\":\"gauges\",\"outputs\":[{\"internalType\":\"contractIGauge\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTokenList\",\"outputs\":[{\"internalType\":\"Token[]\",\"name\":\"ret\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"isApprovedForAll\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"listedTokens\",\"outputs\":[{\"internalType\":\"Token[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lpTokens\",\"outputs\":[{\"internalType\":\"Token[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolParams\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amounts\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"safeBatchTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"safeTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"setApprovalForAll\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint96\",\"name\":\"decayRate_\",\"type\":\"uint96\"}],\"name\":\"setDecayRate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint96\",\"name\":\"fee1e18_\",\"type\":\"uint96\"}],\"name\":\"setFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"setFeeToZero\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"swapType\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"tokenInfo\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"indexPlus1\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"scale\",\"type\":\"uint8\"},{\"internalType\":\"contractIGauge\",\"name\":\"gauge\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"tokenList\",\"outputs\":[{\"internalType\":\"Token\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenListLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"i\",\"type\":\"uint256\"}],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"tok\",\"type\":\"bytes32\"}],\"name\":\"underlyingTokens\",\"outputs\":[{\"internalType\":\"Token[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"uri\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIGauge\",\"name\":\"gauge\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"elapsed\",\"type\":\"uint256\"}],\"name\":\"velocore__bribe\",\"outputs\":[{\"internalType\":\"Token[]\",\"name\":\"bribeTokens\",\"type\":\"bytes32[]\"},{\"internalType\":\"int128[]\",\"name\":\"deltaGauge\",\"type\":\"int128[]\"},{\"internalType\":\"int128[]\",\"name\":\"deltaPool\",\"type\":\"int128[]\"},{\"internalType\":\"int128[]\",\"name\":\"deltaExternal\",\"type\":\"int128[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"Token[]\",\"name\":\"t\",\"type\":\"bytes32[]\"},{\"internalType\":\"int128[]\",\"name\":\"r\",\"type\":\"int128[]\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"velocore__execute\",\"outputs\":[{\"internalType\":\"int128[]\",\"name\":\"deltaGauge\",\"type\":\"int128[]\"},{\"internalType\":\"int128[]\",\"name\":\"deltaPool\",\"type\":\"int128[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// VelocoreStablePoolABI is the input ABI used to generate the binding from.
// Deprecated: Use VelocoreStablePoolMetaData.ABI instead.
var VelocoreStablePoolABI = VelocoreStablePoolMetaData.ABI

// VelocoreStablePool is an auto generated Go binding around an Ethereum contract.
type VelocoreStablePool struct {
	VelocoreStablePoolCaller     // Read-only binding to the contract
	VelocoreStablePoolTransactor // Write-only binding to the contract
	VelocoreStablePoolFilterer   // Log filterer for contract events
}

// VelocoreStablePoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type VelocoreStablePoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VelocoreStablePoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VelocoreStablePoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VelocoreStablePoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VelocoreStablePoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VelocoreStablePoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VelocoreStablePoolSession struct {
	Contract     *VelocoreStablePool // Generic contract binding to set the session for
	CallOpts     bind.CallOpts       // Call options to use throughout this session
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// VelocoreStablePoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VelocoreStablePoolCallerSession struct {
	Contract *VelocoreStablePoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts             // Call options to use throughout this session
}

// VelocoreStablePoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VelocoreStablePoolTransactorSession struct {
	Contract     *VelocoreStablePoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts             // Transaction auth options to use throughout this session
}

// VelocoreStablePoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type VelocoreStablePoolRaw struct {
	Contract *VelocoreStablePool // Generic contract binding to access the raw methods on
}

// VelocoreStablePoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VelocoreStablePoolCallerRaw struct {
	Contract *VelocoreStablePoolCaller // Generic read-only contract binding to access the raw methods on
}

// VelocoreStablePoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VelocoreStablePoolTransactorRaw struct {
	Contract *VelocoreStablePoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVelocoreStablePool creates a new instance of VelocoreStablePool, bound to a specific deployed contract.
func NewVelocoreStablePool(address common.Address, backend bind.ContractBackend) (*VelocoreStablePool, error) {
	contract, err := bindVelocoreStablePool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VelocoreStablePool{VelocoreStablePoolCaller: VelocoreStablePoolCaller{contract: contract}, VelocoreStablePoolTransactor: VelocoreStablePoolTransactor{contract: contract}, VelocoreStablePoolFilterer: VelocoreStablePoolFilterer{contract: contract}}, nil
}

// NewVelocoreStablePoolCaller creates a new read-only instance of VelocoreStablePool, bound to a specific deployed contract.
func NewVelocoreStablePoolCaller(address common.Address, caller bind.ContractCaller) (*VelocoreStablePoolCaller, error) {
	contract, err := bindVelocoreStablePool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VelocoreStablePoolCaller{contract: contract}, nil
}

// NewVelocoreStablePoolTransactor creates a new write-only instance of VelocoreStablePool, bound to a specific deployed contract.
func NewVelocoreStablePoolTransactor(address common.Address, transactor bind.ContractTransactor) (*VelocoreStablePoolTransactor, error) {
	contract, err := bindVelocoreStablePool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VelocoreStablePoolTransactor{contract: contract}, nil
}

// NewVelocoreStablePoolFilterer creates a new log filterer instance of VelocoreStablePool, bound to a specific deployed contract.
func NewVelocoreStablePoolFilterer(address common.Address, filterer bind.ContractFilterer) (*VelocoreStablePoolFilterer, error) {
	contract, err := bindVelocoreStablePool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VelocoreStablePoolFilterer{contract: contract}, nil
}

// bindVelocoreStablePool binds a generic wrapper to an already deployed contract.
func bindVelocoreStablePool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VelocoreStablePoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VelocoreStablePool *VelocoreStablePoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VelocoreStablePool.Contract.VelocoreStablePoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VelocoreStablePool *VelocoreStablePoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.VelocoreStablePoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VelocoreStablePool *VelocoreStablePoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.VelocoreStablePoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VelocoreStablePool *VelocoreStablePoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VelocoreStablePool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VelocoreStablePool *VelocoreStablePoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VelocoreStablePool *VelocoreStablePoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.contract.Transact(opts, method, params...)
}

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address account, uint256 id) view returns(uint256)
func (_VelocoreStablePool *VelocoreStablePoolCaller) BalanceOf(opts *bind.CallOpts, account common.Address, id *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _VelocoreStablePool.contract.Call(opts, &out, "balanceOf", account, id)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address account, uint256 id) view returns(uint256)
func (_VelocoreStablePool *VelocoreStablePoolSession) BalanceOf(account common.Address, id *big.Int) (*big.Int, error) {
	return _VelocoreStablePool.Contract.BalanceOf(&_VelocoreStablePool.CallOpts, account, id)
}

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address account, uint256 id) view returns(uint256)
func (_VelocoreStablePool *VelocoreStablePoolCallerSession) BalanceOf(account common.Address, id *big.Int) (*big.Int, error) {
	return _VelocoreStablePool.Contract.BalanceOf(&_VelocoreStablePool.CallOpts, account, id)
}

// BalanceOfBatch is a free data retrieval call binding the contract method 0x4e1273f4.
//
// Solidity: function balanceOfBatch(address[] accounts, uint256[] ids) view returns(uint256[])
func (_VelocoreStablePool *VelocoreStablePoolCaller) BalanceOfBatch(opts *bind.CallOpts, accounts []common.Address, ids []*big.Int) ([]*big.Int, error) {
	var out []interface{}
	err := _VelocoreStablePool.contract.Call(opts, &out, "balanceOfBatch", accounts, ids)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// BalanceOfBatch is a free data retrieval call binding the contract method 0x4e1273f4.
//
// Solidity: function balanceOfBatch(address[] accounts, uint256[] ids) view returns(uint256[])
func (_VelocoreStablePool *VelocoreStablePoolSession) BalanceOfBatch(accounts []common.Address, ids []*big.Int) ([]*big.Int, error) {
	return _VelocoreStablePool.Contract.BalanceOfBatch(&_VelocoreStablePool.CallOpts, accounts, ids)
}

// BalanceOfBatch is a free data retrieval call binding the contract method 0x4e1273f4.
//
// Solidity: function balanceOfBatch(address[] accounts, uint256[] ids) view returns(uint256[])
func (_VelocoreStablePool *VelocoreStablePoolCallerSession) BalanceOfBatch(accounts []common.Address, ids []*big.Int) ([]*big.Int, error) {
	return _VelocoreStablePool.Contract.BalanceOfBatch(&_VelocoreStablePool.CallOpts, accounts, ids)
}

// BribeRates is a free data retrieval call binding the contract method 0x9acaa0f4.
//
// Solidity: function bribeRates(address gauge) view returns(uint256[] ret)
func (_VelocoreStablePool *VelocoreStablePoolCaller) BribeRates(opts *bind.CallOpts, gauge common.Address) ([]*big.Int, error) {
	var out []interface{}
	err := _VelocoreStablePool.contract.Call(opts, &out, "bribeRates", gauge)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// BribeRates is a free data retrieval call binding the contract method 0x9acaa0f4.
//
// Solidity: function bribeRates(address gauge) view returns(uint256[] ret)
func (_VelocoreStablePool *VelocoreStablePoolSession) BribeRates(gauge common.Address) ([]*big.Int, error) {
	return _VelocoreStablePool.Contract.BribeRates(&_VelocoreStablePool.CallOpts, gauge)
}

// BribeRates is a free data retrieval call binding the contract method 0x9acaa0f4.
//
// Solidity: function bribeRates(address gauge) view returns(uint256[] ret)
func (_VelocoreStablePool *VelocoreStablePoolCallerSession) BribeRates(gauge common.Address) ([]*big.Int, error) {
	return _VelocoreStablePool.Contract.BribeRates(&_VelocoreStablePool.CallOpts, gauge)
}

// BribeTokens is a free data retrieval call binding the contract method 0xce98f8aa.
//
// Solidity: function bribeTokens(address gauge) view returns(bytes32[] bribeTokens)
func (_VelocoreStablePool *VelocoreStablePoolCaller) BribeTokens(opts *bind.CallOpts, gauge common.Address) ([][32]byte, error) {
	var out []interface{}
	err := _VelocoreStablePool.contract.Call(opts, &out, "bribeTokens", gauge)

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// BribeTokens is a free data retrieval call binding the contract method 0xce98f8aa.
//
// Solidity: function bribeTokens(address gauge) view returns(bytes32[] bribeTokens)
func (_VelocoreStablePool *VelocoreStablePoolSession) BribeTokens(gauge common.Address) ([][32]byte, error) {
	return _VelocoreStablePool.Contract.BribeTokens(&_VelocoreStablePool.CallOpts, gauge)
}

// BribeTokens is a free data retrieval call binding the contract method 0xce98f8aa.
//
// Solidity: function bribeTokens(address gauge) view returns(bytes32[] bribeTokens)
func (_VelocoreStablePool *VelocoreStablePoolCallerSession) BribeTokens(gauge common.Address) ([][32]byte, error) {
	return _VelocoreStablePool.Contract.BribeTokens(&_VelocoreStablePool.CallOpts, gauge)
}

// DecayRate is a free data retrieval call binding the contract method 0xa9c1f2f1.
//
// Solidity: function decayRate() view returns(uint96)
func (_VelocoreStablePool *VelocoreStablePoolCaller) DecayRate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VelocoreStablePool.contract.Call(opts, &out, "decayRate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DecayRate is a free data retrieval call binding the contract method 0xa9c1f2f1.
//
// Solidity: function decayRate() view returns(uint96)
func (_VelocoreStablePool *VelocoreStablePoolSession) DecayRate() (*big.Int, error) {
	return _VelocoreStablePool.Contract.DecayRate(&_VelocoreStablePool.CallOpts)
}

// DecayRate is a free data retrieval call binding the contract method 0xa9c1f2f1.
//
// Solidity: function decayRate() view returns(uint96)
func (_VelocoreStablePool *VelocoreStablePoolCallerSession) DecayRate() (*big.Int, error) {
	return _VelocoreStablePool.Contract.DecayRate(&_VelocoreStablePool.CallOpts)
}

// Fee1e18 is a free data retrieval call binding the contract method 0x21ee6d9e.
//
// Solidity: function fee1e18() view returns(uint96)
func (_VelocoreStablePool *VelocoreStablePoolCaller) Fee1e18(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VelocoreStablePool.contract.Call(opts, &out, "fee1e18")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Fee1e18 is a free data retrieval call binding the contract method 0x21ee6d9e.
//
// Solidity: function fee1e18() view returns(uint96)
func (_VelocoreStablePool *VelocoreStablePoolSession) Fee1e18() (*big.Int, error) {
	return _VelocoreStablePool.Contract.Fee1e18(&_VelocoreStablePool.CallOpts)
}

// Fee1e18 is a free data retrieval call binding the contract method 0x21ee6d9e.
//
// Solidity: function fee1e18() view returns(uint96)
func (_VelocoreStablePool *VelocoreStablePoolCallerSession) Fee1e18() (*big.Int, error) {
	return _VelocoreStablePool.Contract.Fee1e18(&_VelocoreStablePool.CallOpts)
}

// Gauges is a free data retrieval call binding the contract method 0x88c0b957.
//
// Solidity: function gauges(bytes32 t) view returns(address)
func (_VelocoreStablePool *VelocoreStablePoolCaller) Gauges(opts *bind.CallOpts, t [32]byte) (common.Address, error) {
	var out []interface{}
	err := _VelocoreStablePool.contract.Call(opts, &out, "gauges", t)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Gauges is a free data retrieval call binding the contract method 0x88c0b957.
//
// Solidity: function gauges(bytes32 t) view returns(address)
func (_VelocoreStablePool *VelocoreStablePoolSession) Gauges(t [32]byte) (common.Address, error) {
	return _VelocoreStablePool.Contract.Gauges(&_VelocoreStablePool.CallOpts, t)
}

// Gauges is a free data retrieval call binding the contract method 0x88c0b957.
//
// Solidity: function gauges(bytes32 t) view returns(address)
func (_VelocoreStablePool *VelocoreStablePoolCallerSession) Gauges(t [32]byte) (common.Address, error) {
	return _VelocoreStablePool.Contract.Gauges(&_VelocoreStablePool.CallOpts, t)
}

// GetTokenList is a free data retrieval call binding the contract method 0x273cbaa0.
//
// Solidity: function getTokenList() view returns(bytes32[] ret)
func (_VelocoreStablePool *VelocoreStablePoolCaller) GetTokenList(opts *bind.CallOpts) ([][32]byte, error) {
	var out []interface{}
	err := _VelocoreStablePool.contract.Call(opts, &out, "getTokenList")

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// GetTokenList is a free data retrieval call binding the contract method 0x273cbaa0.
//
// Solidity: function getTokenList() view returns(bytes32[] ret)
func (_VelocoreStablePool *VelocoreStablePoolSession) GetTokenList() ([][32]byte, error) {
	return _VelocoreStablePool.Contract.GetTokenList(&_VelocoreStablePool.CallOpts)
}

// GetTokenList is a free data retrieval call binding the contract method 0x273cbaa0.
//
// Solidity: function getTokenList() view returns(bytes32[] ret)
func (_VelocoreStablePool *VelocoreStablePoolCallerSession) GetTokenList() ([][32]byte, error) {
	return _VelocoreStablePool.Contract.GetTokenList(&_VelocoreStablePool.CallOpts)
}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address account, address operator) view returns(bool)
func (_VelocoreStablePool *VelocoreStablePoolCaller) IsApprovedForAll(opts *bind.CallOpts, account common.Address, operator common.Address) (bool, error) {
	var out []interface{}
	err := _VelocoreStablePool.contract.Call(opts, &out, "isApprovedForAll", account, operator)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address account, address operator) view returns(bool)
func (_VelocoreStablePool *VelocoreStablePoolSession) IsApprovedForAll(account common.Address, operator common.Address) (bool, error) {
	return _VelocoreStablePool.Contract.IsApprovedForAll(&_VelocoreStablePool.CallOpts, account, operator)
}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address account, address operator) view returns(bool)
func (_VelocoreStablePool *VelocoreStablePoolCallerSession) IsApprovedForAll(account common.Address, operator common.Address) (bool, error) {
	return _VelocoreStablePool.Contract.IsApprovedForAll(&_VelocoreStablePool.CallOpts, account, operator)
}

// ListedTokens is a free data retrieval call binding the contract method 0x4a3d6bda.
//
// Solidity: function listedTokens() view returns(bytes32[])
func (_VelocoreStablePool *VelocoreStablePoolCaller) ListedTokens(opts *bind.CallOpts) ([][32]byte, error) {
	var out []interface{}
	err := _VelocoreStablePool.contract.Call(opts, &out, "listedTokens")

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// ListedTokens is a free data retrieval call binding the contract method 0x4a3d6bda.
//
// Solidity: function listedTokens() view returns(bytes32[])
func (_VelocoreStablePool *VelocoreStablePoolSession) ListedTokens() ([][32]byte, error) {
	return _VelocoreStablePool.Contract.ListedTokens(&_VelocoreStablePool.CallOpts)
}

// ListedTokens is a free data retrieval call binding the contract method 0x4a3d6bda.
//
// Solidity: function listedTokens() view returns(bytes32[])
func (_VelocoreStablePool *VelocoreStablePoolCallerSession) ListedTokens() ([][32]byte, error) {
	return _VelocoreStablePool.Contract.ListedTokens(&_VelocoreStablePool.CallOpts)
}

// LpTokens is a free data retrieval call binding the contract method 0x34c0b46b.
//
// Solidity: function lpTokens() view returns(bytes32[])
func (_VelocoreStablePool *VelocoreStablePoolCaller) LpTokens(opts *bind.CallOpts) ([][32]byte, error) {
	var out []interface{}
	err := _VelocoreStablePool.contract.Call(opts, &out, "lpTokens")

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// LpTokens is a free data retrieval call binding the contract method 0x34c0b46b.
//
// Solidity: function lpTokens() view returns(bytes32[])
func (_VelocoreStablePool *VelocoreStablePoolSession) LpTokens() ([][32]byte, error) {
	return _VelocoreStablePool.Contract.LpTokens(&_VelocoreStablePool.CallOpts)
}

// LpTokens is a free data retrieval call binding the contract method 0x34c0b46b.
//
// Solidity: function lpTokens() view returns(bytes32[])
func (_VelocoreStablePool *VelocoreStablePoolCallerSession) LpTokens() ([][32]byte, error) {
	return _VelocoreStablePool.Contract.LpTokens(&_VelocoreStablePool.CallOpts)
}

// PoolParams is a free data retrieval call binding the contract method 0x19706b38.
//
// Solidity: function poolParams() view returns(bytes)
func (_VelocoreStablePool *VelocoreStablePoolCaller) PoolParams(opts *bind.CallOpts) ([]byte, error) {
	var out []interface{}
	err := _VelocoreStablePool.contract.Call(opts, &out, "poolParams")

	if err != nil {
		return *new([]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)

	return out0, err

}

// PoolParams is a free data retrieval call binding the contract method 0x19706b38.
//
// Solidity: function poolParams() view returns(bytes)
func (_VelocoreStablePool *VelocoreStablePoolSession) PoolParams() ([]byte, error) {
	return _VelocoreStablePool.Contract.PoolParams(&_VelocoreStablePool.CallOpts)
}

// PoolParams is a free data retrieval call binding the contract method 0x19706b38.
//
// Solidity: function poolParams() view returns(bytes)
func (_VelocoreStablePool *VelocoreStablePoolCallerSession) PoolParams() ([]byte, error) {
	return _VelocoreStablePool.Contract.PoolParams(&_VelocoreStablePool.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_VelocoreStablePool *VelocoreStablePoolCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _VelocoreStablePool.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_VelocoreStablePool *VelocoreStablePoolSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _VelocoreStablePool.Contract.SupportsInterface(&_VelocoreStablePool.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_VelocoreStablePool *VelocoreStablePoolCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _VelocoreStablePool.Contract.SupportsInterface(&_VelocoreStablePool.CallOpts, interfaceId)
}

// SwapType is a free data retrieval call binding the contract method 0xf38a02d0.
//
// Solidity: function swapType() view returns(string)
func (_VelocoreStablePool *VelocoreStablePoolCaller) SwapType(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _VelocoreStablePool.contract.Call(opts, &out, "swapType")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// SwapType is a free data retrieval call binding the contract method 0xf38a02d0.
//
// Solidity: function swapType() view returns(string)
func (_VelocoreStablePool *VelocoreStablePoolSession) SwapType() (string, error) {
	return _VelocoreStablePool.Contract.SwapType(&_VelocoreStablePool.CallOpts)
}

// SwapType is a free data retrieval call binding the contract method 0xf38a02d0.
//
// Solidity: function swapType() view returns(string)
func (_VelocoreStablePool *VelocoreStablePoolCallerSession) SwapType() (string, error) {
	return _VelocoreStablePool.Contract.SwapType(&_VelocoreStablePool.CallOpts)
}

// TokenInfo is a free data retrieval call binding the contract method 0x03565ea1.
//
// Solidity: function tokenInfo(bytes32 ) view returns(uint8 indexPlus1, uint8 scale, address gauge)
func (_VelocoreStablePool *VelocoreStablePoolCaller) TokenInfo(opts *bind.CallOpts, arg0 [32]byte) (struct {
	IndexPlus1 uint8
	Scale      uint8
	Gauge      common.Address
}, error) {
	var out []interface{}
	err := _VelocoreStablePool.contract.Call(opts, &out, "tokenInfo", arg0)

	outstruct := new(struct {
		IndexPlus1 uint8
		Scale      uint8
		Gauge      common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.IndexPlus1 = *abi.ConvertType(out[0], new(uint8)).(*uint8)
	outstruct.Scale = *abi.ConvertType(out[1], new(uint8)).(*uint8)
	outstruct.Gauge = *abi.ConvertType(out[2], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// TokenInfo is a free data retrieval call binding the contract method 0x03565ea1.
//
// Solidity: function tokenInfo(bytes32 ) view returns(uint8 indexPlus1, uint8 scale, address gauge)
func (_VelocoreStablePool *VelocoreStablePoolSession) TokenInfo(arg0 [32]byte) (struct {
	IndexPlus1 uint8
	Scale      uint8
	Gauge      common.Address
}, error) {
	return _VelocoreStablePool.Contract.TokenInfo(&_VelocoreStablePool.CallOpts, arg0)
}

// TokenInfo is a free data retrieval call binding the contract method 0x03565ea1.
//
// Solidity: function tokenInfo(bytes32 ) view returns(uint8 indexPlus1, uint8 scale, address gauge)
func (_VelocoreStablePool *VelocoreStablePoolCallerSession) TokenInfo(arg0 [32]byte) (struct {
	IndexPlus1 uint8
	Scale      uint8
	Gauge      common.Address
}, error) {
	return _VelocoreStablePool.Contract.TokenInfo(&_VelocoreStablePool.CallOpts, arg0)
}

// TokenList is a free data retrieval call binding the contract method 0x9ead7222.
//
// Solidity: function tokenList(uint256 ) view returns(bytes32)
func (_VelocoreStablePool *VelocoreStablePoolCaller) TokenList(opts *bind.CallOpts, arg0 *big.Int) ([32]byte, error) {
	var out []interface{}
	err := _VelocoreStablePool.contract.Call(opts, &out, "tokenList", arg0)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// TokenList is a free data retrieval call binding the contract method 0x9ead7222.
//
// Solidity: function tokenList(uint256 ) view returns(bytes32)
func (_VelocoreStablePool *VelocoreStablePoolSession) TokenList(arg0 *big.Int) ([32]byte, error) {
	return _VelocoreStablePool.Contract.TokenList(&_VelocoreStablePool.CallOpts, arg0)
}

// TokenList is a free data retrieval call binding the contract method 0x9ead7222.
//
// Solidity: function tokenList(uint256 ) view returns(bytes32)
func (_VelocoreStablePool *VelocoreStablePoolCallerSession) TokenList(arg0 *big.Int) ([32]byte, error) {
	return _VelocoreStablePool.Contract.TokenList(&_VelocoreStablePool.CallOpts, arg0)
}

// TokenListLength is a free data retrieval call binding the contract method 0x9a552a29.
//
// Solidity: function tokenListLength() view returns(uint256)
func (_VelocoreStablePool *VelocoreStablePoolCaller) TokenListLength(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VelocoreStablePool.contract.Call(opts, &out, "tokenListLength")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TokenListLength is a free data retrieval call binding the contract method 0x9a552a29.
//
// Solidity: function tokenListLength() view returns(uint256)
func (_VelocoreStablePool *VelocoreStablePoolSession) TokenListLength() (*big.Int, error) {
	return _VelocoreStablePool.Contract.TokenListLength(&_VelocoreStablePool.CallOpts)
}

// TokenListLength is a free data retrieval call binding the contract method 0x9a552a29.
//
// Solidity: function tokenListLength() view returns(uint256)
func (_VelocoreStablePool *VelocoreStablePoolCallerSession) TokenListLength() (*big.Int, error) {
	return _VelocoreStablePool.Contract.TokenListLength(&_VelocoreStablePool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0xbd85b039.
//
// Solidity: function totalSupply(uint256 i) view returns(uint256)
func (_VelocoreStablePool *VelocoreStablePoolCaller) TotalSupply(opts *bind.CallOpts, i *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _VelocoreStablePool.contract.Call(opts, &out, "totalSupply", i)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0xbd85b039.
//
// Solidity: function totalSupply(uint256 i) view returns(uint256)
func (_VelocoreStablePool *VelocoreStablePoolSession) TotalSupply(i *big.Int) (*big.Int, error) {
	return _VelocoreStablePool.Contract.TotalSupply(&_VelocoreStablePool.CallOpts, i)
}

// TotalSupply is a free data retrieval call binding the contract method 0xbd85b039.
//
// Solidity: function totalSupply(uint256 i) view returns(uint256)
func (_VelocoreStablePool *VelocoreStablePoolCallerSession) TotalSupply(i *big.Int) (*big.Int, error) {
	return _VelocoreStablePool.Contract.TotalSupply(&_VelocoreStablePool.CallOpts, i)
}

// UnderlyingTokens is a free data retrieval call binding the contract method 0x0b1150de.
//
// Solidity: function underlyingTokens(bytes32 tok) view returns(bytes32[])
func (_VelocoreStablePool *VelocoreStablePoolCaller) UnderlyingTokens(opts *bind.CallOpts, tok [32]byte) ([][32]byte, error) {
	var out []interface{}
	err := _VelocoreStablePool.contract.Call(opts, &out, "underlyingTokens", tok)

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// UnderlyingTokens is a free data retrieval call binding the contract method 0x0b1150de.
//
// Solidity: function underlyingTokens(bytes32 tok) view returns(bytes32[])
func (_VelocoreStablePool *VelocoreStablePoolSession) UnderlyingTokens(tok [32]byte) ([][32]byte, error) {
	return _VelocoreStablePool.Contract.UnderlyingTokens(&_VelocoreStablePool.CallOpts, tok)
}

// UnderlyingTokens is a free data retrieval call binding the contract method 0x0b1150de.
//
// Solidity: function underlyingTokens(bytes32 tok) view returns(bytes32[])
func (_VelocoreStablePool *VelocoreStablePoolCallerSession) UnderlyingTokens(tok [32]byte) ([][32]byte, error) {
	return _VelocoreStablePool.Contract.UnderlyingTokens(&_VelocoreStablePool.CallOpts, tok)
}

// Uri is a free data retrieval call binding the contract method 0x0e89341c.
//
// Solidity: function uri(uint256 ) view returns(string)
func (_VelocoreStablePool *VelocoreStablePoolCaller) Uri(opts *bind.CallOpts, arg0 *big.Int) (string, error) {
	var out []interface{}
	err := _VelocoreStablePool.contract.Call(opts, &out, "uri", arg0)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Uri is a free data retrieval call binding the contract method 0x0e89341c.
//
// Solidity: function uri(uint256 ) view returns(string)
func (_VelocoreStablePool *VelocoreStablePoolSession) Uri(arg0 *big.Int) (string, error) {
	return _VelocoreStablePool.Contract.Uri(&_VelocoreStablePool.CallOpts, arg0)
}

// Uri is a free data retrieval call binding the contract method 0x0e89341c.
//
// Solidity: function uri(uint256 ) view returns(string)
func (_VelocoreStablePool *VelocoreStablePoolCallerSession) Uri(arg0 *big.Int) (string, error) {
	return _VelocoreStablePool.Contract.Uri(&_VelocoreStablePool.CallOpts, arg0)
}

// AddToken is a paid mutator transaction binding the contract method 0x1fe8df10.
//
// Solidity: function addToken(bytes32 t, uint8 decimal) returns()
func (_VelocoreStablePool *VelocoreStablePoolTransactor) AddToken(opts *bind.TransactOpts, t [32]byte, decimal uint8) (*types.Transaction, error) {
	return _VelocoreStablePool.contract.Transact(opts, "addToken", t, decimal)
}

// AddToken is a paid mutator transaction binding the contract method 0x1fe8df10.
//
// Solidity: function addToken(bytes32 t, uint8 decimal) returns()
func (_VelocoreStablePool *VelocoreStablePoolSession) AddToken(t [32]byte, decimal uint8) (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.AddToken(&_VelocoreStablePool.TransactOpts, t, decimal)
}

// AddToken is a paid mutator transaction binding the contract method 0x1fe8df10.
//
// Solidity: function addToken(bytes32 t, uint8 decimal) returns()
func (_VelocoreStablePool *VelocoreStablePoolTransactorSession) AddToken(t [32]byte, decimal uint8) (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.AddToken(&_VelocoreStablePool.TransactOpts, t, decimal)
}

// SafeBatchTransferFrom is a paid mutator transaction binding the contract method 0x2eb2c2d6.
//
// Solidity: function safeBatchTransferFrom(address from, address to, uint256[] ids, uint256[] amounts, bytes data) returns()
func (_VelocoreStablePool *VelocoreStablePoolTransactor) SafeBatchTransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, ids []*big.Int, amounts []*big.Int, data []byte) (*types.Transaction, error) {
	return _VelocoreStablePool.contract.Transact(opts, "safeBatchTransferFrom", from, to, ids, amounts, data)
}

// SafeBatchTransferFrom is a paid mutator transaction binding the contract method 0x2eb2c2d6.
//
// Solidity: function safeBatchTransferFrom(address from, address to, uint256[] ids, uint256[] amounts, bytes data) returns()
func (_VelocoreStablePool *VelocoreStablePoolSession) SafeBatchTransferFrom(from common.Address, to common.Address, ids []*big.Int, amounts []*big.Int, data []byte) (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.SafeBatchTransferFrom(&_VelocoreStablePool.TransactOpts, from, to, ids, amounts, data)
}

// SafeBatchTransferFrom is a paid mutator transaction binding the contract method 0x2eb2c2d6.
//
// Solidity: function safeBatchTransferFrom(address from, address to, uint256[] ids, uint256[] amounts, bytes data) returns()
func (_VelocoreStablePool *VelocoreStablePoolTransactorSession) SafeBatchTransferFrom(from common.Address, to common.Address, ids []*big.Int, amounts []*big.Int, data []byte) (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.SafeBatchTransferFrom(&_VelocoreStablePool.TransactOpts, from, to, ids, amounts, data)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0xf242432a.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 id, uint256 amount, bytes data) returns()
func (_VelocoreStablePool *VelocoreStablePoolTransactor) SafeTransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, id *big.Int, amount *big.Int, data []byte) (*types.Transaction, error) {
	return _VelocoreStablePool.contract.Transact(opts, "safeTransferFrom", from, to, id, amount, data)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0xf242432a.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 id, uint256 amount, bytes data) returns()
func (_VelocoreStablePool *VelocoreStablePoolSession) SafeTransferFrom(from common.Address, to common.Address, id *big.Int, amount *big.Int, data []byte) (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.SafeTransferFrom(&_VelocoreStablePool.TransactOpts, from, to, id, amount, data)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0xf242432a.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 id, uint256 amount, bytes data) returns()
func (_VelocoreStablePool *VelocoreStablePoolTransactorSession) SafeTransferFrom(from common.Address, to common.Address, id *big.Int, amount *big.Int, data []byte) (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.SafeTransferFrom(&_VelocoreStablePool.TransactOpts, from, to, id, amount, data)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_VelocoreStablePool *VelocoreStablePoolTransactor) SetApprovalForAll(opts *bind.TransactOpts, operator common.Address, approved bool) (*types.Transaction, error) {
	return _VelocoreStablePool.contract.Transact(opts, "setApprovalForAll", operator, approved)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_VelocoreStablePool *VelocoreStablePoolSession) SetApprovalForAll(operator common.Address, approved bool) (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.SetApprovalForAll(&_VelocoreStablePool.TransactOpts, operator, approved)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_VelocoreStablePool *VelocoreStablePoolTransactorSession) SetApprovalForAll(operator common.Address, approved bool) (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.SetApprovalForAll(&_VelocoreStablePool.TransactOpts, operator, approved)
}

// SetDecayRate is a paid mutator transaction binding the contract method 0xdc691333.
//
// Solidity: function setDecayRate(uint96 decayRate_) returns()
func (_VelocoreStablePool *VelocoreStablePoolTransactor) SetDecayRate(opts *bind.TransactOpts, decayRate_ *big.Int) (*types.Transaction, error) {
	return _VelocoreStablePool.contract.Transact(opts, "setDecayRate", decayRate_)
}

// SetDecayRate is a paid mutator transaction binding the contract method 0xdc691333.
//
// Solidity: function setDecayRate(uint96 decayRate_) returns()
func (_VelocoreStablePool *VelocoreStablePoolSession) SetDecayRate(decayRate_ *big.Int) (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.SetDecayRate(&_VelocoreStablePool.TransactOpts, decayRate_)
}

// SetDecayRate is a paid mutator transaction binding the contract method 0xdc691333.
//
// Solidity: function setDecayRate(uint96 decayRate_) returns()
func (_VelocoreStablePool *VelocoreStablePoolTransactorSession) SetDecayRate(decayRate_ *big.Int) (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.SetDecayRate(&_VelocoreStablePool.TransactOpts, decayRate_)
}

// SetFee is a paid mutator transaction binding the contract method 0xae275dce.
//
// Solidity: function setFee(uint96 fee1e18_) returns()
func (_VelocoreStablePool *VelocoreStablePoolTransactor) SetFee(opts *bind.TransactOpts, fee1e18_ *big.Int) (*types.Transaction, error) {
	return _VelocoreStablePool.contract.Transact(opts, "setFee", fee1e18_)
}

// SetFee is a paid mutator transaction binding the contract method 0xae275dce.
//
// Solidity: function setFee(uint96 fee1e18_) returns()
func (_VelocoreStablePool *VelocoreStablePoolSession) SetFee(fee1e18_ *big.Int) (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.SetFee(&_VelocoreStablePool.TransactOpts, fee1e18_)
}

// SetFee is a paid mutator transaction binding the contract method 0xae275dce.
//
// Solidity: function setFee(uint96 fee1e18_) returns()
func (_VelocoreStablePool *VelocoreStablePoolTransactorSession) SetFee(fee1e18_ *big.Int) (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.SetFee(&_VelocoreStablePool.TransactOpts, fee1e18_)
}

// SetFeeToZero is a paid mutator transaction binding the contract method 0x6b35b93d.
//
// Solidity: function setFeeToZero() returns()
func (_VelocoreStablePool *VelocoreStablePoolTransactor) SetFeeToZero(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VelocoreStablePool.contract.Transact(opts, "setFeeToZero")
}

// SetFeeToZero is a paid mutator transaction binding the contract method 0x6b35b93d.
//
// Solidity: function setFeeToZero() returns()
func (_VelocoreStablePool *VelocoreStablePoolSession) SetFeeToZero() (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.SetFeeToZero(&_VelocoreStablePool.TransactOpts)
}

// SetFeeToZero is a paid mutator transaction binding the contract method 0x6b35b93d.
//
// Solidity: function setFeeToZero() returns()
func (_VelocoreStablePool *VelocoreStablePoolTransactorSession) SetFeeToZero() (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.SetFeeToZero(&_VelocoreStablePool.TransactOpts)
}

// VelocoreBribe is a paid mutator transaction binding the contract method 0x376fc5bf.
//
// Solidity: function velocore__bribe(address gauge, uint256 elapsed) returns(bytes32[] bribeTokens, int128[] deltaGauge, int128[] deltaPool, int128[] deltaExternal)
func (_VelocoreStablePool *VelocoreStablePoolTransactor) VelocoreBribe(opts *bind.TransactOpts, gauge common.Address, elapsed *big.Int) (*types.Transaction, error) {
	return _VelocoreStablePool.contract.Transact(opts, "velocore__bribe", gauge, elapsed)
}

// VelocoreBribe is a paid mutator transaction binding the contract method 0x376fc5bf.
//
// Solidity: function velocore__bribe(address gauge, uint256 elapsed) returns(bytes32[] bribeTokens, int128[] deltaGauge, int128[] deltaPool, int128[] deltaExternal)
func (_VelocoreStablePool *VelocoreStablePoolSession) VelocoreBribe(gauge common.Address, elapsed *big.Int) (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.VelocoreBribe(&_VelocoreStablePool.TransactOpts, gauge, elapsed)
}

// VelocoreBribe is a paid mutator transaction binding the contract method 0x376fc5bf.
//
// Solidity: function velocore__bribe(address gauge, uint256 elapsed) returns(bytes32[] bribeTokens, int128[] deltaGauge, int128[] deltaPool, int128[] deltaExternal)
func (_VelocoreStablePool *VelocoreStablePoolTransactorSession) VelocoreBribe(gauge common.Address, elapsed *big.Int) (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.VelocoreBribe(&_VelocoreStablePool.TransactOpts, gauge, elapsed)
}

// VelocoreExecute is a paid mutator transaction binding the contract method 0xec378808.
//
// Solidity: function velocore__execute(address , bytes32[] t, int128[] r, bytes data) returns(int128[] deltaGauge, int128[] deltaPool)
func (_VelocoreStablePool *VelocoreStablePoolTransactor) VelocoreExecute(opts *bind.TransactOpts, arg0 common.Address, t [][32]byte, r []*big.Int, data []byte) (*types.Transaction, error) {
	return _VelocoreStablePool.contract.Transact(opts, "velocore__execute", arg0, t, r, data)
}

// VelocoreExecute is a paid mutator transaction binding the contract method 0xec378808.
//
// Solidity: function velocore__execute(address , bytes32[] t, int128[] r, bytes data) returns(int128[] deltaGauge, int128[] deltaPool)
func (_VelocoreStablePool *VelocoreStablePoolSession) VelocoreExecute(arg0 common.Address, t [][32]byte, r []*big.Int, data []byte) (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.VelocoreExecute(&_VelocoreStablePool.TransactOpts, arg0, t, r, data)
}

// VelocoreExecute is a paid mutator transaction binding the contract method 0xec378808.
//
// Solidity: function velocore__execute(address , bytes32[] t, int128[] r, bytes data) returns(int128[] deltaGauge, int128[] deltaPool)
func (_VelocoreStablePool *VelocoreStablePoolTransactorSession) VelocoreExecute(arg0 common.Address, t [][32]byte, r []*big.Int, data []byte) (*types.Transaction, error) {
	return _VelocoreStablePool.Contract.VelocoreExecute(&_VelocoreStablePool.TransactOpts, arg0, t, r, data)
}

// VelocoreStablePoolApprovalForAllIterator is returned from FilterApprovalForAll and is used to iterate over the raw logs and unpacked data for ApprovalForAll events raised by the VelocoreStablePool contract.
type VelocoreStablePoolApprovalForAllIterator struct {
	Event *VelocoreStablePoolApprovalForAll // Event containing the contract specifics and raw log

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
func (it *VelocoreStablePoolApprovalForAllIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VelocoreStablePoolApprovalForAll)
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
		it.Event = new(VelocoreStablePoolApprovalForAll)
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
func (it *VelocoreStablePoolApprovalForAllIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VelocoreStablePoolApprovalForAllIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VelocoreStablePoolApprovalForAll represents a ApprovalForAll event raised by the VelocoreStablePool contract.
type VelocoreStablePoolApprovalForAll struct {
	Account  common.Address
	Operator common.Address
	Approved bool
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterApprovalForAll is a free log retrieval operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed account, address indexed operator, bool approved)
func (_VelocoreStablePool *VelocoreStablePoolFilterer) FilterApprovalForAll(opts *bind.FilterOpts, account []common.Address, operator []common.Address) (*VelocoreStablePoolApprovalForAllIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _VelocoreStablePool.contract.FilterLogs(opts, "ApprovalForAll", accountRule, operatorRule)
	if err != nil {
		return nil, err
	}
	return &VelocoreStablePoolApprovalForAllIterator{contract: _VelocoreStablePool.contract, event: "ApprovalForAll", logs: logs, sub: sub}, nil
}

// WatchApprovalForAll is a free log subscription operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed account, address indexed operator, bool approved)
func (_VelocoreStablePool *VelocoreStablePoolFilterer) WatchApprovalForAll(opts *bind.WatchOpts, sink chan<- *VelocoreStablePoolApprovalForAll, account []common.Address, operator []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _VelocoreStablePool.contract.WatchLogs(opts, "ApprovalForAll", accountRule, operatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VelocoreStablePoolApprovalForAll)
				if err := _VelocoreStablePool.contract.UnpackLog(event, "ApprovalForAll", log); err != nil {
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

// ParseApprovalForAll is a log parse operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed account, address indexed operator, bool approved)
func (_VelocoreStablePool *VelocoreStablePoolFilterer) ParseApprovalForAll(log types.Log) (*VelocoreStablePoolApprovalForAll, error) {
	event := new(VelocoreStablePoolApprovalForAll)
	if err := _VelocoreStablePool.contract.UnpackLog(event, "ApprovalForAll", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VelocoreStablePoolDecayChangedIterator is returned from FilterDecayChanged and is used to iterate over the raw logs and unpacked data for DecayChanged events raised by the VelocoreStablePool contract.
type VelocoreStablePoolDecayChangedIterator struct {
	Event *VelocoreStablePoolDecayChanged // Event containing the contract specifics and raw log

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
func (it *VelocoreStablePoolDecayChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VelocoreStablePoolDecayChanged)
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
		it.Event = new(VelocoreStablePoolDecayChanged)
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
func (it *VelocoreStablePoolDecayChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VelocoreStablePoolDecayChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VelocoreStablePoolDecayChanged represents a DecayChanged event raised by the VelocoreStablePool contract.
type VelocoreStablePoolDecayChanged struct {
	Decay *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterDecayChanged is a free log retrieval operation binding the contract event 0x78e0b45656b8fb6065c79a36aeaf92fbf473dc06966bb96e5fe995247e887503.
//
// Solidity: event DecayChanged(uint256 decay)
func (_VelocoreStablePool *VelocoreStablePoolFilterer) FilterDecayChanged(opts *bind.FilterOpts) (*VelocoreStablePoolDecayChangedIterator, error) {

	logs, sub, err := _VelocoreStablePool.contract.FilterLogs(opts, "DecayChanged")
	if err != nil {
		return nil, err
	}
	return &VelocoreStablePoolDecayChangedIterator{contract: _VelocoreStablePool.contract, event: "DecayChanged", logs: logs, sub: sub}, nil
}

// WatchDecayChanged is a free log subscription operation binding the contract event 0x78e0b45656b8fb6065c79a36aeaf92fbf473dc06966bb96e5fe995247e887503.
//
// Solidity: event DecayChanged(uint256 decay)
func (_VelocoreStablePool *VelocoreStablePoolFilterer) WatchDecayChanged(opts *bind.WatchOpts, sink chan<- *VelocoreStablePoolDecayChanged) (event.Subscription, error) {

	logs, sub, err := _VelocoreStablePool.contract.WatchLogs(opts, "DecayChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VelocoreStablePoolDecayChanged)
				if err := _VelocoreStablePool.contract.UnpackLog(event, "DecayChanged", log); err != nil {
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

// ParseDecayChanged is a log parse operation binding the contract event 0x78e0b45656b8fb6065c79a36aeaf92fbf473dc06966bb96e5fe995247e887503.
//
// Solidity: event DecayChanged(uint256 decay)
func (_VelocoreStablePool *VelocoreStablePoolFilterer) ParseDecayChanged(log types.Log) (*VelocoreStablePoolDecayChanged, error) {
	event := new(VelocoreStablePoolDecayChanged)
	if err := _VelocoreStablePool.contract.UnpackLog(event, "DecayChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VelocoreStablePoolFeeChangedIterator is returned from FilterFeeChanged and is used to iterate over the raw logs and unpacked data for FeeChanged events raised by the VelocoreStablePool contract.
type VelocoreStablePoolFeeChangedIterator struct {
	Event *VelocoreStablePoolFeeChanged // Event containing the contract specifics and raw log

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
func (it *VelocoreStablePoolFeeChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VelocoreStablePoolFeeChanged)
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
		it.Event = new(VelocoreStablePoolFeeChanged)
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
func (it *VelocoreStablePoolFeeChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VelocoreStablePoolFeeChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VelocoreStablePoolFeeChanged represents a FeeChanged event raised by the VelocoreStablePool contract.
type VelocoreStablePoolFeeChanged struct {
	Fee1e18 *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterFeeChanged is a free log retrieval operation binding the contract event 0x6bbc57480a46553fa4d156ce702beef5f3ad66303b0ed1a5d4cb44966c6584c3.
//
// Solidity: event FeeChanged(uint256 fee1e18)
func (_VelocoreStablePool *VelocoreStablePoolFilterer) FilterFeeChanged(opts *bind.FilterOpts) (*VelocoreStablePoolFeeChangedIterator, error) {

	logs, sub, err := _VelocoreStablePool.contract.FilterLogs(opts, "FeeChanged")
	if err != nil {
		return nil, err
	}
	return &VelocoreStablePoolFeeChangedIterator{contract: _VelocoreStablePool.contract, event: "FeeChanged", logs: logs, sub: sub}, nil
}

// WatchFeeChanged is a free log subscription operation binding the contract event 0x6bbc57480a46553fa4d156ce702beef5f3ad66303b0ed1a5d4cb44966c6584c3.
//
// Solidity: event FeeChanged(uint256 fee1e18)
func (_VelocoreStablePool *VelocoreStablePoolFilterer) WatchFeeChanged(opts *bind.WatchOpts, sink chan<- *VelocoreStablePoolFeeChanged) (event.Subscription, error) {

	logs, sub, err := _VelocoreStablePool.contract.WatchLogs(opts, "FeeChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VelocoreStablePoolFeeChanged)
				if err := _VelocoreStablePool.contract.UnpackLog(event, "FeeChanged", log); err != nil {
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

// ParseFeeChanged is a log parse operation binding the contract event 0x6bbc57480a46553fa4d156ce702beef5f3ad66303b0ed1a5d4cb44966c6584c3.
//
// Solidity: event FeeChanged(uint256 fee1e18)
func (_VelocoreStablePool *VelocoreStablePoolFilterer) ParseFeeChanged(log types.Log) (*VelocoreStablePoolFeeChanged, error) {
	event := new(VelocoreStablePoolFeeChanged)
	if err := _VelocoreStablePool.contract.UnpackLog(event, "FeeChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VelocoreStablePoolTransferBatchIterator is returned from FilterTransferBatch and is used to iterate over the raw logs and unpacked data for TransferBatch events raised by the VelocoreStablePool contract.
type VelocoreStablePoolTransferBatchIterator struct {
	Event *VelocoreStablePoolTransferBatch // Event containing the contract specifics and raw log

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
func (it *VelocoreStablePoolTransferBatchIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VelocoreStablePoolTransferBatch)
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
		it.Event = new(VelocoreStablePoolTransferBatch)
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
func (it *VelocoreStablePoolTransferBatchIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VelocoreStablePoolTransferBatchIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VelocoreStablePoolTransferBatch represents a TransferBatch event raised by the VelocoreStablePool contract.
type VelocoreStablePoolTransferBatch struct {
	Operator common.Address
	From     common.Address
	To       common.Address
	Ids      []*big.Int
	Values   []*big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterTransferBatch is a free log retrieval operation binding the contract event 0x4a39dc06d4c0dbc64b70af90fd698a233a518aa5d07e595d983b8c0526c8f7fb.
//
// Solidity: event TransferBatch(address indexed operator, address indexed from, address indexed to, uint256[] ids, uint256[] values)
func (_VelocoreStablePool *VelocoreStablePoolFilterer) FilterTransferBatch(opts *bind.FilterOpts, operator []common.Address, from []common.Address, to []common.Address) (*VelocoreStablePoolTransferBatchIterator, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VelocoreStablePool.contract.FilterLogs(opts, "TransferBatch", operatorRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &VelocoreStablePoolTransferBatchIterator{contract: _VelocoreStablePool.contract, event: "TransferBatch", logs: logs, sub: sub}, nil
}

// WatchTransferBatch is a free log subscription operation binding the contract event 0x4a39dc06d4c0dbc64b70af90fd698a233a518aa5d07e595d983b8c0526c8f7fb.
//
// Solidity: event TransferBatch(address indexed operator, address indexed from, address indexed to, uint256[] ids, uint256[] values)
func (_VelocoreStablePool *VelocoreStablePoolFilterer) WatchTransferBatch(opts *bind.WatchOpts, sink chan<- *VelocoreStablePoolTransferBatch, operator []common.Address, from []common.Address, to []common.Address) (event.Subscription, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VelocoreStablePool.contract.WatchLogs(opts, "TransferBatch", operatorRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VelocoreStablePoolTransferBatch)
				if err := _VelocoreStablePool.contract.UnpackLog(event, "TransferBatch", log); err != nil {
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

// ParseTransferBatch is a log parse operation binding the contract event 0x4a39dc06d4c0dbc64b70af90fd698a233a518aa5d07e595d983b8c0526c8f7fb.
//
// Solidity: event TransferBatch(address indexed operator, address indexed from, address indexed to, uint256[] ids, uint256[] values)
func (_VelocoreStablePool *VelocoreStablePoolFilterer) ParseTransferBatch(log types.Log) (*VelocoreStablePoolTransferBatch, error) {
	event := new(VelocoreStablePoolTransferBatch)
	if err := _VelocoreStablePool.contract.UnpackLog(event, "TransferBatch", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VelocoreStablePoolTransferSingleIterator is returned from FilterTransferSingle and is used to iterate over the raw logs and unpacked data for TransferSingle events raised by the VelocoreStablePool contract.
type VelocoreStablePoolTransferSingleIterator struct {
	Event *VelocoreStablePoolTransferSingle // Event containing the contract specifics and raw log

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
func (it *VelocoreStablePoolTransferSingleIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VelocoreStablePoolTransferSingle)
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
		it.Event = new(VelocoreStablePoolTransferSingle)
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
func (it *VelocoreStablePoolTransferSingleIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VelocoreStablePoolTransferSingleIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VelocoreStablePoolTransferSingle represents a TransferSingle event raised by the VelocoreStablePool contract.
type VelocoreStablePoolTransferSingle struct {
	Operator common.Address
	From     common.Address
	To       common.Address
	Id       *big.Int
	Value    *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterTransferSingle is a free log retrieval operation binding the contract event 0xc3d58168c5ae7397731d063d5bbf3d657854427343f4c083240f7aacaa2d0f62.
//
// Solidity: event TransferSingle(address indexed operator, address indexed from, address indexed to, uint256 id, uint256 value)
func (_VelocoreStablePool *VelocoreStablePoolFilterer) FilterTransferSingle(opts *bind.FilterOpts, operator []common.Address, from []common.Address, to []common.Address) (*VelocoreStablePoolTransferSingleIterator, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VelocoreStablePool.contract.FilterLogs(opts, "TransferSingle", operatorRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &VelocoreStablePoolTransferSingleIterator{contract: _VelocoreStablePool.contract, event: "TransferSingle", logs: logs, sub: sub}, nil
}

// WatchTransferSingle is a free log subscription operation binding the contract event 0xc3d58168c5ae7397731d063d5bbf3d657854427343f4c083240f7aacaa2d0f62.
//
// Solidity: event TransferSingle(address indexed operator, address indexed from, address indexed to, uint256 id, uint256 value)
func (_VelocoreStablePool *VelocoreStablePoolFilterer) WatchTransferSingle(opts *bind.WatchOpts, sink chan<- *VelocoreStablePoolTransferSingle, operator []common.Address, from []common.Address, to []common.Address) (event.Subscription, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VelocoreStablePool.contract.WatchLogs(opts, "TransferSingle", operatorRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VelocoreStablePoolTransferSingle)
				if err := _VelocoreStablePool.contract.UnpackLog(event, "TransferSingle", log); err != nil {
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

// ParseTransferSingle is a log parse operation binding the contract event 0xc3d58168c5ae7397731d063d5bbf3d657854427343f4c083240f7aacaa2d0f62.
//
// Solidity: event TransferSingle(address indexed operator, address indexed from, address indexed to, uint256 id, uint256 value)
func (_VelocoreStablePool *VelocoreStablePoolFilterer) ParseTransferSingle(log types.Log) (*VelocoreStablePoolTransferSingle, error) {
	event := new(VelocoreStablePoolTransferSingle)
	if err := _VelocoreStablePool.contract.UnpackLog(event, "TransferSingle", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VelocoreStablePoolURIIterator is returned from FilterURI and is used to iterate over the raw logs and unpacked data for URI events raised by the VelocoreStablePool contract.
type VelocoreStablePoolURIIterator struct {
	Event *VelocoreStablePoolURI // Event containing the contract specifics and raw log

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
func (it *VelocoreStablePoolURIIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VelocoreStablePoolURI)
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
		it.Event = new(VelocoreStablePoolURI)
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
func (it *VelocoreStablePoolURIIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VelocoreStablePoolURIIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VelocoreStablePoolURI represents a URI event raised by the VelocoreStablePool contract.
type VelocoreStablePoolURI struct {
	Value string
	Id    *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterURI is a free log retrieval operation binding the contract event 0x6bb7ff708619ba0610cba295a58592e0451dee2622938c8755667688daf3529b.
//
// Solidity: event URI(string value, uint256 indexed id)
func (_VelocoreStablePool *VelocoreStablePoolFilterer) FilterURI(opts *bind.FilterOpts, id []*big.Int) (*VelocoreStablePoolURIIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _VelocoreStablePool.contract.FilterLogs(opts, "URI", idRule)
	if err != nil {
		return nil, err
	}
	return &VelocoreStablePoolURIIterator{contract: _VelocoreStablePool.contract, event: "URI", logs: logs, sub: sub}, nil
}

// WatchURI is a free log subscription operation binding the contract event 0x6bb7ff708619ba0610cba295a58592e0451dee2622938c8755667688daf3529b.
//
// Solidity: event URI(string value, uint256 indexed id)
func (_VelocoreStablePool *VelocoreStablePoolFilterer) WatchURI(opts *bind.WatchOpts, sink chan<- *VelocoreStablePoolURI, id []*big.Int) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _VelocoreStablePool.contract.WatchLogs(opts, "URI", idRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VelocoreStablePoolURI)
				if err := _VelocoreStablePool.contract.UnpackLog(event, "URI", log); err != nil {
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

// ParseURI is a log parse operation binding the contract event 0x6bb7ff708619ba0610cba295a58592e0451dee2622938c8755667688daf3529b.
//
// Solidity: event URI(string value, uint256 indexed id)
func (_VelocoreStablePool *VelocoreStablePoolFilterer) ParseURI(log types.Log) (*VelocoreStablePoolURI, error) {
	event := new(VelocoreStablePoolURI)
	if err := _VelocoreStablePool.contract.UnpackLog(event, "URI", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
