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

// MeshPoolMetaData contains all meta data concerning the MeshPool contract.
var MeshPoolMetaData = &bind.MetaData{
	ABI: "[{\"constant\":true,\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"name\":\"\",\"type\":\"string\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[],\"name\":\"initPool\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getReserves\",\"outputs\":[{\"name\":\"_reserve0\",\"type\":\"uint112\"},{\"name\":\"_reserve1\",\"type\":\"uint112\"},{\"name\":\"_blockTimestampLast\",\"type\":\"uint32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_spender\",\"type\":\"address\"},{\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"token0\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getCurrentPool\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"},{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_from\",\"type\":\"address\"},{\"name\":\"_to\",\"type\":\"address\"},{\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"amount0\",\"type\":\"uint256\"},{\"name\":\"amount1\",\"type\":\"uint256\"},{\"name\":\"minAmount0\",\"type\":\"uint256\"},{\"name\":\"minAmount1\",\"type\":\"uint256\"},{\"name\":\"user\",\"type\":\"address\"}],\"name\":\"addTokenLiquidityWithLimit\",\"outputs\":[{\"name\":\"real0\",\"type\":\"uint256\"},{\"name\":\"real1\",\"type\":\"uint256\"},{\"name\":\"amountLP\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"PERMIT_TYPEHASH\",\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"name\":\"\",\"type\":\"uint8\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getTreasury\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"reserve0\",\"outputs\":[{\"name\":\"\",\"type\":\"uint112\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"name\":\"\",\"type\":\"string\"}],\"payable\":false,\"stateMutability\":\"pure\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"price0CumulativeLast\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"price1CumulativeLast\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"reserve1\",\"outputs\":[{\"name\":\"\",\"type\":\"uint112\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"\",\"type\":\"address\"}],\"name\":\"userRewardSum\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"token\",\"type\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"exchangeNeg\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"mining\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_fee\",\"type\":\"uint256\"}],\"name\":\"changeFee\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"kLast\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"miningIndex\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"name\":\"\",\"type\":\"string\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"entered\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_to\",\"type\":\"address\"},{\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"WETH\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"lastMined\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[],\"name\":\"claimReward\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"to\",\"type\":\"address\"}],\"name\":\"skim\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"token\",\"type\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"estimateNeg\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[],\"name\":\"updateMiningIndex\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"factory\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"blockTimestampLast\",\"outputs\":[{\"name\":\"\",\"type\":\"uint32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"token\",\"type\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"exchangePos\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"token1\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"user\",\"type\":\"address\"}],\"name\":\"claimReward\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"owner\",\"type\":\"address\"},{\"name\":\"spender\",\"type\":\"address\"},{\"name\":\"value\",\"type\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\"},{\"name\":\"v\",\"type\":\"uint8\"},{\"name\":\"r\",\"type\":\"bytes32\"},{\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"\",\"type\":\"address\"},{\"name\":\"\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"amount\",\"type\":\"uint256\"},{\"name\":\"minAmount0\",\"type\":\"uint256\"},{\"name\":\"minAmount1\",\"type\":\"uint256\"},{\"name\":\"user\",\"type\":\"address\"}],\"name\":\"removeLiquidityWithLimit\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"},{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"fee\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"token\",\"type\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"estimatePos\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"\",\"type\":\"address\"}],\"name\":\"userLastIndex\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"mesh\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"router\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[],\"name\":\"sync\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"payable\":true,\"stateMutability\":\"payable\",\"type\":\"fallback\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"reserveA\",\"type\":\"uint112\"},{\"indexed\":false,\"name\":\"reserveB\",\"type\":\"uint112\"}],\"name\":\"Sync\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"_mining\",\"type\":\"uint256\"}],\"name\":\"ChangeMiningRate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"_fee\",\"type\":\"uint256\"}],\"name\":\"ChangeFee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"rateNumerator\",\"type\":\"uint256\"}],\"name\":\"ChangeRateNumerator\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"lastMined\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"miningIndex\",\"type\":\"uint256\"}],\"name\":\"UpdateMiningIndex\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"lastIndex\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"rewardSum\",\"type\":\"uint256\"}],\"name\":\"GiveReward\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"token1\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"amount1\",\"type\":\"uint256\"}],\"name\":\"ExchangePos\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"token1\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"amount1\",\"type\":\"uint256\"}],\"name\":\"ExchangeNeg\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"token1\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"amount1\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"liquidity\",\"type\":\"uint256\"}],\"name\":\"AddLiquidity\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"token1\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"amount1\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"liquidity\",\"type\":\"uint256\"}],\"name\":\"RemoveLiquidity\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"holder\",\"type\":\"address\"},{\"indexed\":true,\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"}]",
}

// MeshPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use MeshPoolMetaData.ABI instead.
var MeshPoolABI = MeshPoolMetaData.ABI

// MeshPool is an auto generated Go binding around an Ethereum contract.
type MeshPool struct {
	MeshPoolCaller     // Read-only binding to the contract
	MeshPoolTransactor // Write-only binding to the contract
	MeshPoolFilterer   // Log filterer for contract events
}

// MeshPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type MeshPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MeshPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MeshPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MeshPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MeshPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MeshPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MeshPoolSession struct {
	Contract     *MeshPool         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MeshPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MeshPoolCallerSession struct {
	Contract *MeshPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// MeshPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MeshPoolTransactorSession struct {
	Contract     *MeshPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// MeshPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type MeshPoolRaw struct {
	Contract *MeshPool // Generic contract binding to access the raw methods on
}

// MeshPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MeshPoolCallerRaw struct {
	Contract *MeshPoolCaller // Generic read-only contract binding to access the raw methods on
}

// MeshPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MeshPoolTransactorRaw struct {
	Contract *MeshPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMeshPool creates a new instance of MeshPool, bound to a specific deployed contract.
func NewMeshPool(address common.Address, backend bind.ContractBackend) (*MeshPool, error) {
	contract, err := bindMeshPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MeshPool{MeshPoolCaller: MeshPoolCaller{contract: contract}, MeshPoolTransactor: MeshPoolTransactor{contract: contract}, MeshPoolFilterer: MeshPoolFilterer{contract: contract}}, nil
}

// NewMeshPoolCaller creates a new read-only instance of MeshPool, bound to a specific deployed contract.
func NewMeshPoolCaller(address common.Address, caller bind.ContractCaller) (*MeshPoolCaller, error) {
	contract, err := bindMeshPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MeshPoolCaller{contract: contract}, nil
}

// NewMeshPoolTransactor creates a new write-only instance of MeshPool, bound to a specific deployed contract.
func NewMeshPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*MeshPoolTransactor, error) {
	contract, err := bindMeshPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MeshPoolTransactor{contract: contract}, nil
}

// NewMeshPoolFilterer creates a new log filterer instance of MeshPool, bound to a specific deployed contract.
func NewMeshPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*MeshPoolFilterer, error) {
	contract, err := bindMeshPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MeshPoolFilterer{contract: contract}, nil
}

// bindMeshPool binds a generic wrapper to an already deployed contract.
func bindMeshPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MeshPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MeshPool *MeshPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MeshPool.Contract.MeshPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MeshPool *MeshPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MeshPool.Contract.MeshPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MeshPool *MeshPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MeshPool.Contract.MeshPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MeshPool *MeshPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MeshPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MeshPool *MeshPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MeshPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MeshPool *MeshPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MeshPool.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_MeshPool *MeshPoolCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_MeshPool *MeshPoolSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _MeshPool.Contract.DOMAINSEPARATOR(&_MeshPool.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_MeshPool *MeshPoolCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _MeshPool.Contract.DOMAINSEPARATOR(&_MeshPool.CallOpts)
}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_MeshPool *MeshPoolCaller) PERMITTYPEHASH(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "PERMIT_TYPEHASH")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_MeshPool *MeshPoolSession) PERMITTYPEHASH() ([32]byte, error) {
	return _MeshPool.Contract.PERMITTYPEHASH(&_MeshPool.CallOpts)
}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_MeshPool *MeshPoolCallerSession) PERMITTYPEHASH() ([32]byte, error) {
	return _MeshPool.Contract.PERMITTYPEHASH(&_MeshPool.CallOpts)
}

// WETH is a free data retrieval call binding the contract method 0xad5c4648.
//
// Solidity: function WETH() view returns(address)
func (_MeshPool *MeshPoolCaller) WETH(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "WETH")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WETH is a free data retrieval call binding the contract method 0xad5c4648.
//
// Solidity: function WETH() view returns(address)
func (_MeshPool *MeshPoolSession) WETH() (common.Address, error) {
	return _MeshPool.Contract.WETH(&_MeshPool.CallOpts)
}

// WETH is a free data retrieval call binding the contract method 0xad5c4648.
//
// Solidity: function WETH() view returns(address)
func (_MeshPool *MeshPoolCallerSession) WETH() (common.Address, error) {
	return _MeshPool.Contract.WETH(&_MeshPool.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_MeshPool *MeshPoolCaller) Allowance(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "allowance", arg0, arg1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_MeshPool *MeshPoolSession) Allowance(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _MeshPool.Contract.Allowance(&_MeshPool.CallOpts, arg0, arg1)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_MeshPool *MeshPoolCallerSession) Allowance(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _MeshPool.Contract.Allowance(&_MeshPool.CallOpts, arg0, arg1)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_MeshPool *MeshPoolCaller) BalanceOf(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "balanceOf", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_MeshPool *MeshPoolSession) BalanceOf(arg0 common.Address) (*big.Int, error) {
	return _MeshPool.Contract.BalanceOf(&_MeshPool.CallOpts, arg0)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_MeshPool *MeshPoolCallerSession) BalanceOf(arg0 common.Address) (*big.Int, error) {
	return _MeshPool.Contract.BalanceOf(&_MeshPool.CallOpts, arg0)
}

// BlockTimestampLast is a free data retrieval call binding the contract method 0xc5700a02.
//
// Solidity: function blockTimestampLast() view returns(uint32)
func (_MeshPool *MeshPoolCaller) BlockTimestampLast(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "blockTimestampLast")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// BlockTimestampLast is a free data retrieval call binding the contract method 0xc5700a02.
//
// Solidity: function blockTimestampLast() view returns(uint32)
func (_MeshPool *MeshPoolSession) BlockTimestampLast() (uint32, error) {
	return _MeshPool.Contract.BlockTimestampLast(&_MeshPool.CallOpts)
}

// BlockTimestampLast is a free data retrieval call binding the contract method 0xc5700a02.
//
// Solidity: function blockTimestampLast() view returns(uint32)
func (_MeshPool *MeshPoolCallerSession) BlockTimestampLast() (uint32, error) {
	return _MeshPool.Contract.BlockTimestampLast(&_MeshPool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_MeshPool *MeshPoolCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_MeshPool *MeshPoolSession) Decimals() (uint8, error) {
	return _MeshPool.Contract.Decimals(&_MeshPool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_MeshPool *MeshPoolCallerSession) Decimals() (uint8, error) {
	return _MeshPool.Contract.Decimals(&_MeshPool.CallOpts)
}

// Entered is a free data retrieval call binding the contract method 0xa77f05e9.
//
// Solidity: function entered() view returns(bool)
func (_MeshPool *MeshPoolCaller) Entered(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "entered")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Entered is a free data retrieval call binding the contract method 0xa77f05e9.
//
// Solidity: function entered() view returns(bool)
func (_MeshPool *MeshPoolSession) Entered() (bool, error) {
	return _MeshPool.Contract.Entered(&_MeshPool.CallOpts)
}

// Entered is a free data retrieval call binding the contract method 0xa77f05e9.
//
// Solidity: function entered() view returns(bool)
func (_MeshPool *MeshPoolCallerSession) Entered() (bool, error) {
	return _MeshPool.Contract.Entered(&_MeshPool.CallOpts)
}

// EstimateNeg is a free data retrieval call binding the contract method 0xc0759842.
//
// Solidity: function estimateNeg(address token, uint256 amount) view returns(uint256)
func (_MeshPool *MeshPoolCaller) EstimateNeg(opts *bind.CallOpts, token common.Address, amount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "estimateNeg", token, amount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// EstimateNeg is a free data retrieval call binding the contract method 0xc0759842.
//
// Solidity: function estimateNeg(address token, uint256 amount) view returns(uint256)
func (_MeshPool *MeshPoolSession) EstimateNeg(token common.Address, amount *big.Int) (*big.Int, error) {
	return _MeshPool.Contract.EstimateNeg(&_MeshPool.CallOpts, token, amount)
}

// EstimateNeg is a free data retrieval call binding the contract method 0xc0759842.
//
// Solidity: function estimateNeg(address token, uint256 amount) view returns(uint256)
func (_MeshPool *MeshPoolCallerSession) EstimateNeg(token common.Address, amount *big.Int) (*big.Int, error) {
	return _MeshPool.Contract.EstimateNeg(&_MeshPool.CallOpts, token, amount)
}

// EstimatePos is a free data retrieval call binding the contract method 0xe4161181.
//
// Solidity: function estimatePos(address token, uint256 amount) view returns(uint256)
func (_MeshPool *MeshPoolCaller) EstimatePos(opts *bind.CallOpts, token common.Address, amount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "estimatePos", token, amount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// EstimatePos is a free data retrieval call binding the contract method 0xe4161181.
//
// Solidity: function estimatePos(address token, uint256 amount) view returns(uint256)
func (_MeshPool *MeshPoolSession) EstimatePos(token common.Address, amount *big.Int) (*big.Int, error) {
	return _MeshPool.Contract.EstimatePos(&_MeshPool.CallOpts, token, amount)
}

// EstimatePos is a free data retrieval call binding the contract method 0xe4161181.
//
// Solidity: function estimatePos(address token, uint256 amount) view returns(uint256)
func (_MeshPool *MeshPoolCallerSession) EstimatePos(token common.Address, amount *big.Int) (*big.Int, error) {
	return _MeshPool.Contract.EstimatePos(&_MeshPool.CallOpts, token, amount)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_MeshPool *MeshPoolCaller) Factory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "factory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_MeshPool *MeshPoolSession) Factory() (common.Address, error) {
	return _MeshPool.Contract.Factory(&_MeshPool.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_MeshPool *MeshPoolCallerSession) Factory() (common.Address, error) {
	return _MeshPool.Contract.Factory(&_MeshPool.CallOpts)
}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint256)
func (_MeshPool *MeshPoolCaller) Fee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "fee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint256)
func (_MeshPool *MeshPoolSession) Fee() (*big.Int, error) {
	return _MeshPool.Contract.Fee(&_MeshPool.CallOpts)
}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint256)
func (_MeshPool *MeshPoolCallerSession) Fee() (*big.Int, error) {
	return _MeshPool.Contract.Fee(&_MeshPool.CallOpts)
}

// GetCurrentPool is a free data retrieval call binding the contract method 0x1a595f65.
//
// Solidity: function getCurrentPool() view returns(uint256, uint256)
func (_MeshPool *MeshPoolCaller) GetCurrentPool(opts *bind.CallOpts) (*big.Int, *big.Int, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "getCurrentPool")

	if err != nil {
		return *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return out0, out1, err

}

// GetCurrentPool is a free data retrieval call binding the contract method 0x1a595f65.
//
// Solidity: function getCurrentPool() view returns(uint256, uint256)
func (_MeshPool *MeshPoolSession) GetCurrentPool() (*big.Int, *big.Int, error) {
	return _MeshPool.Contract.GetCurrentPool(&_MeshPool.CallOpts)
}

// GetCurrentPool is a free data retrieval call binding the contract method 0x1a595f65.
//
// Solidity: function getCurrentPool() view returns(uint256, uint256)
func (_MeshPool *MeshPoolCallerSession) GetCurrentPool() (*big.Int, *big.Int, error) {
	return _MeshPool.Contract.GetCurrentPool(&_MeshPool.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint112 _reserve0, uint112 _reserve1, uint32 _blockTimestampLast)
func (_MeshPool *MeshPoolCaller) GetReserves(opts *bind.CallOpts) (struct {
	Reserve0           *big.Int
	Reserve1           *big.Int
	BlockTimestampLast uint32
}, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "getReserves")

	outstruct := new(struct {
		Reserve0           *big.Int
		Reserve1           *big.Int
		BlockTimestampLast uint32
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Reserve0 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Reserve1 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.BlockTimestampLast = *abi.ConvertType(out[2], new(uint32)).(*uint32)

	return *outstruct, err

}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint112 _reserve0, uint112 _reserve1, uint32 _blockTimestampLast)
func (_MeshPool *MeshPoolSession) GetReserves() (struct {
	Reserve0           *big.Int
	Reserve1           *big.Int
	BlockTimestampLast uint32
}, error) {
	return _MeshPool.Contract.GetReserves(&_MeshPool.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint112 _reserve0, uint112 _reserve1, uint32 _blockTimestampLast)
func (_MeshPool *MeshPoolCallerSession) GetReserves() (struct {
	Reserve0           *big.Int
	Reserve1           *big.Int
	BlockTimestampLast uint32
}, error) {
	return _MeshPool.Contract.GetReserves(&_MeshPool.CallOpts)
}

// GetTreasury is a free data retrieval call binding the contract method 0x3b19e84a.
//
// Solidity: function getTreasury() view returns(address)
func (_MeshPool *MeshPoolCaller) GetTreasury(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "getTreasury")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetTreasury is a free data retrieval call binding the contract method 0x3b19e84a.
//
// Solidity: function getTreasury() view returns(address)
func (_MeshPool *MeshPoolSession) GetTreasury() (common.Address, error) {
	return _MeshPool.Contract.GetTreasury(&_MeshPool.CallOpts)
}

// GetTreasury is a free data retrieval call binding the contract method 0x3b19e84a.
//
// Solidity: function getTreasury() view returns(address)
func (_MeshPool *MeshPoolCallerSession) GetTreasury() (common.Address, error) {
	return _MeshPool.Contract.GetTreasury(&_MeshPool.CallOpts)
}

// KLast is a free data retrieval call binding the contract method 0x7464fc3d.
//
// Solidity: function kLast() view returns(uint256)
func (_MeshPool *MeshPoolCaller) KLast(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "kLast")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// KLast is a free data retrieval call binding the contract method 0x7464fc3d.
//
// Solidity: function kLast() view returns(uint256)
func (_MeshPool *MeshPoolSession) KLast() (*big.Int, error) {
	return _MeshPool.Contract.KLast(&_MeshPool.CallOpts)
}

// KLast is a free data retrieval call binding the contract method 0x7464fc3d.
//
// Solidity: function kLast() view returns(uint256)
func (_MeshPool *MeshPoolCallerSession) KLast() (*big.Int, error) {
	return _MeshPool.Contract.KLast(&_MeshPool.CallOpts)
}

// LastMined is a free data retrieval call binding the contract method 0xb5afac5d.
//
// Solidity: function lastMined() view returns(uint256)
func (_MeshPool *MeshPoolCaller) LastMined(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "lastMined")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LastMined is a free data retrieval call binding the contract method 0xb5afac5d.
//
// Solidity: function lastMined() view returns(uint256)
func (_MeshPool *MeshPoolSession) LastMined() (*big.Int, error) {
	return _MeshPool.Contract.LastMined(&_MeshPool.CallOpts)
}

// LastMined is a free data retrieval call binding the contract method 0xb5afac5d.
//
// Solidity: function lastMined() view returns(uint256)
func (_MeshPool *MeshPoolCallerSession) LastMined() (*big.Int, error) {
	return _MeshPool.Contract.LastMined(&_MeshPool.CallOpts)
}

// Mesh is a free data retrieval call binding the contract method 0xf76baee0.
//
// Solidity: function mesh() view returns(address)
func (_MeshPool *MeshPoolCaller) Mesh(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "mesh")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Mesh is a free data retrieval call binding the contract method 0xf76baee0.
//
// Solidity: function mesh() view returns(address)
func (_MeshPool *MeshPoolSession) Mesh() (common.Address, error) {
	return _MeshPool.Contract.Mesh(&_MeshPool.CallOpts)
}

// Mesh is a free data retrieval call binding the contract method 0xf76baee0.
//
// Solidity: function mesh() view returns(address)
func (_MeshPool *MeshPoolCallerSession) Mesh() (common.Address, error) {
	return _MeshPool.Contract.Mesh(&_MeshPool.CallOpts)
}

// Mining is a free data retrieval call binding the contract method 0x662fac39.
//
// Solidity: function mining() view returns(uint256)
func (_MeshPool *MeshPoolCaller) Mining(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "mining")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Mining is a free data retrieval call binding the contract method 0x662fac39.
//
// Solidity: function mining() view returns(uint256)
func (_MeshPool *MeshPoolSession) Mining() (*big.Int, error) {
	return _MeshPool.Contract.Mining(&_MeshPool.CallOpts)
}

// Mining is a free data retrieval call binding the contract method 0x662fac39.
//
// Solidity: function mining() view returns(uint256)
func (_MeshPool *MeshPoolCallerSession) Mining() (*big.Int, error) {
	return _MeshPool.Contract.Mining(&_MeshPool.CallOpts)
}

// MiningIndex is a free data retrieval call binding the contract method 0x8d80fc0c.
//
// Solidity: function miningIndex() view returns(uint256)
func (_MeshPool *MeshPoolCaller) MiningIndex(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "miningIndex")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MiningIndex is a free data retrieval call binding the contract method 0x8d80fc0c.
//
// Solidity: function miningIndex() view returns(uint256)
func (_MeshPool *MeshPoolSession) MiningIndex() (*big.Int, error) {
	return _MeshPool.Contract.MiningIndex(&_MeshPool.CallOpts)
}

// MiningIndex is a free data retrieval call binding the contract method 0x8d80fc0c.
//
// Solidity: function miningIndex() view returns(uint256)
func (_MeshPool *MeshPoolCallerSession) MiningIndex() (*big.Int, error) {
	return _MeshPool.Contract.MiningIndex(&_MeshPool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_MeshPool *MeshPoolCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_MeshPool *MeshPoolSession) Name() (string, error) {
	return _MeshPool.Contract.Name(&_MeshPool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_MeshPool *MeshPoolCallerSession) Name() (string, error) {
	return _MeshPool.Contract.Name(&_MeshPool.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_MeshPool *MeshPoolCaller) Nonces(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "nonces", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_MeshPool *MeshPoolSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _MeshPool.Contract.Nonces(&_MeshPool.CallOpts, arg0)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_MeshPool *MeshPoolCallerSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _MeshPool.Contract.Nonces(&_MeshPool.CallOpts, arg0)
}

// Price0CumulativeLast is a free data retrieval call binding the contract method 0x5909c0d5.
//
// Solidity: function price0CumulativeLast() view returns(uint256)
func (_MeshPool *MeshPoolCaller) Price0CumulativeLast(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "price0CumulativeLast")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Price0CumulativeLast is a free data retrieval call binding the contract method 0x5909c0d5.
//
// Solidity: function price0CumulativeLast() view returns(uint256)
func (_MeshPool *MeshPoolSession) Price0CumulativeLast() (*big.Int, error) {
	return _MeshPool.Contract.Price0CumulativeLast(&_MeshPool.CallOpts)
}

// Price0CumulativeLast is a free data retrieval call binding the contract method 0x5909c0d5.
//
// Solidity: function price0CumulativeLast() view returns(uint256)
func (_MeshPool *MeshPoolCallerSession) Price0CumulativeLast() (*big.Int, error) {
	return _MeshPool.Contract.Price0CumulativeLast(&_MeshPool.CallOpts)
}

// Price1CumulativeLast is a free data retrieval call binding the contract method 0x5a3d5493.
//
// Solidity: function price1CumulativeLast() view returns(uint256)
func (_MeshPool *MeshPoolCaller) Price1CumulativeLast(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "price1CumulativeLast")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Price1CumulativeLast is a free data retrieval call binding the contract method 0x5a3d5493.
//
// Solidity: function price1CumulativeLast() view returns(uint256)
func (_MeshPool *MeshPoolSession) Price1CumulativeLast() (*big.Int, error) {
	return _MeshPool.Contract.Price1CumulativeLast(&_MeshPool.CallOpts)
}

// Price1CumulativeLast is a free data retrieval call binding the contract method 0x5a3d5493.
//
// Solidity: function price1CumulativeLast() view returns(uint256)
func (_MeshPool *MeshPoolCallerSession) Price1CumulativeLast() (*big.Int, error) {
	return _MeshPool.Contract.Price1CumulativeLast(&_MeshPool.CallOpts)
}

// Reserve0 is a free data retrieval call binding the contract method 0x443cb4bc.
//
// Solidity: function reserve0() view returns(uint112)
func (_MeshPool *MeshPoolCaller) Reserve0(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "reserve0")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Reserve0 is a free data retrieval call binding the contract method 0x443cb4bc.
//
// Solidity: function reserve0() view returns(uint112)
func (_MeshPool *MeshPoolSession) Reserve0() (*big.Int, error) {
	return _MeshPool.Contract.Reserve0(&_MeshPool.CallOpts)
}

// Reserve0 is a free data retrieval call binding the contract method 0x443cb4bc.
//
// Solidity: function reserve0() view returns(uint112)
func (_MeshPool *MeshPoolCallerSession) Reserve0() (*big.Int, error) {
	return _MeshPool.Contract.Reserve0(&_MeshPool.CallOpts)
}

// Reserve1 is a free data retrieval call binding the contract method 0x5a76f25e.
//
// Solidity: function reserve1() view returns(uint112)
func (_MeshPool *MeshPoolCaller) Reserve1(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "reserve1")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Reserve1 is a free data retrieval call binding the contract method 0x5a76f25e.
//
// Solidity: function reserve1() view returns(uint112)
func (_MeshPool *MeshPoolSession) Reserve1() (*big.Int, error) {
	return _MeshPool.Contract.Reserve1(&_MeshPool.CallOpts)
}

// Reserve1 is a free data retrieval call binding the contract method 0x5a76f25e.
//
// Solidity: function reserve1() view returns(uint112)
func (_MeshPool *MeshPoolCallerSession) Reserve1() (*big.Int, error) {
	return _MeshPool.Contract.Reserve1(&_MeshPool.CallOpts)
}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_MeshPool *MeshPoolCaller) Router(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "router")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_MeshPool *MeshPoolSession) Router() (common.Address, error) {
	return _MeshPool.Contract.Router(&_MeshPool.CallOpts)
}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_MeshPool *MeshPoolCallerSession) Router() (common.Address, error) {
	return _MeshPool.Contract.Router(&_MeshPool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_MeshPool *MeshPoolCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_MeshPool *MeshPoolSession) Symbol() (string, error) {
	return _MeshPool.Contract.Symbol(&_MeshPool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_MeshPool *MeshPoolCallerSession) Symbol() (string, error) {
	return _MeshPool.Contract.Symbol(&_MeshPool.CallOpts)
}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_MeshPool *MeshPoolCaller) Token0(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "token0")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_MeshPool *MeshPoolSession) Token0() (common.Address, error) {
	return _MeshPool.Contract.Token0(&_MeshPool.CallOpts)
}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_MeshPool *MeshPoolCallerSession) Token0() (common.Address, error) {
	return _MeshPool.Contract.Token0(&_MeshPool.CallOpts)
}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_MeshPool *MeshPoolCaller) Token1(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "token1")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_MeshPool *MeshPoolSession) Token1() (common.Address, error) {
	return _MeshPool.Contract.Token1(&_MeshPool.CallOpts)
}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_MeshPool *MeshPoolCallerSession) Token1() (common.Address, error) {
	return _MeshPool.Contract.Token1(&_MeshPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_MeshPool *MeshPoolCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_MeshPool *MeshPoolSession) TotalSupply() (*big.Int, error) {
	return _MeshPool.Contract.TotalSupply(&_MeshPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_MeshPool *MeshPoolCallerSession) TotalSupply() (*big.Int, error) {
	return _MeshPool.Contract.TotalSupply(&_MeshPool.CallOpts)
}

// UserLastIndex is a free data retrieval call binding the contract method 0xe7180f9a.
//
// Solidity: function userLastIndex(address ) view returns(uint256)
func (_MeshPool *MeshPoolCaller) UserLastIndex(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "userLastIndex", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// UserLastIndex is a free data retrieval call binding the contract method 0xe7180f9a.
//
// Solidity: function userLastIndex(address ) view returns(uint256)
func (_MeshPool *MeshPoolSession) UserLastIndex(arg0 common.Address) (*big.Int, error) {
	return _MeshPool.Contract.UserLastIndex(&_MeshPool.CallOpts, arg0)
}

// UserLastIndex is a free data retrieval call binding the contract method 0xe7180f9a.
//
// Solidity: function userLastIndex(address ) view returns(uint256)
func (_MeshPool *MeshPoolCallerSession) UserLastIndex(arg0 common.Address) (*big.Int, error) {
	return _MeshPool.Contract.UserLastIndex(&_MeshPool.CallOpts, arg0)
}

// UserRewardSum is a free data retrieval call binding the contract method 0x5c307085.
//
// Solidity: function userRewardSum(address ) view returns(uint256)
func (_MeshPool *MeshPoolCaller) UserRewardSum(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "userRewardSum", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// UserRewardSum is a free data retrieval call binding the contract method 0x5c307085.
//
// Solidity: function userRewardSum(address ) view returns(uint256)
func (_MeshPool *MeshPoolSession) UserRewardSum(arg0 common.Address) (*big.Int, error) {
	return _MeshPool.Contract.UserRewardSum(&_MeshPool.CallOpts, arg0)
}

// UserRewardSum is a free data retrieval call binding the contract method 0x5c307085.
//
// Solidity: function userRewardSum(address ) view returns(uint256)
func (_MeshPool *MeshPoolCallerSession) UserRewardSum(arg0 common.Address) (*big.Int, error) {
	return _MeshPool.Contract.UserRewardSum(&_MeshPool.CallOpts, arg0)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_MeshPool *MeshPoolCaller) Version(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _MeshPool.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_MeshPool *MeshPoolSession) Version() (string, error) {
	return _MeshPool.Contract.Version(&_MeshPool.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_MeshPool *MeshPoolCallerSession) Version() (string, error) {
	return _MeshPool.Contract.Version(&_MeshPool.CallOpts)
}

// AddTokenLiquidityWithLimit is a paid mutator transaction binding the contract method 0x2d0968e3.
//
// Solidity: function addTokenLiquidityWithLimit(uint256 amount0, uint256 amount1, uint256 minAmount0, uint256 minAmount1, address user) returns(uint256 real0, uint256 real1, uint256 amountLP)
func (_MeshPool *MeshPoolTransactor) AddTokenLiquidityWithLimit(opts *bind.TransactOpts, amount0 *big.Int, amount1 *big.Int, minAmount0 *big.Int, minAmount1 *big.Int, user common.Address) (*types.Transaction, error) {
	return _MeshPool.contract.Transact(opts, "addTokenLiquidityWithLimit", amount0, amount1, minAmount0, minAmount1, user)
}

// AddTokenLiquidityWithLimit is a paid mutator transaction binding the contract method 0x2d0968e3.
//
// Solidity: function addTokenLiquidityWithLimit(uint256 amount0, uint256 amount1, uint256 minAmount0, uint256 minAmount1, address user) returns(uint256 real0, uint256 real1, uint256 amountLP)
func (_MeshPool *MeshPoolSession) AddTokenLiquidityWithLimit(amount0 *big.Int, amount1 *big.Int, minAmount0 *big.Int, minAmount1 *big.Int, user common.Address) (*types.Transaction, error) {
	return _MeshPool.Contract.AddTokenLiquidityWithLimit(&_MeshPool.TransactOpts, amount0, amount1, minAmount0, minAmount1, user)
}

// AddTokenLiquidityWithLimit is a paid mutator transaction binding the contract method 0x2d0968e3.
//
// Solidity: function addTokenLiquidityWithLimit(uint256 amount0, uint256 amount1, uint256 minAmount0, uint256 minAmount1, address user) returns(uint256 real0, uint256 real1, uint256 amountLP)
func (_MeshPool *MeshPoolTransactorSession) AddTokenLiquidityWithLimit(amount0 *big.Int, amount1 *big.Int, minAmount0 *big.Int, minAmount1 *big.Int, user common.Address) (*types.Transaction, error) {
	return _MeshPool.Contract.AddTokenLiquidityWithLimit(&_MeshPool.TransactOpts, amount0, amount1, minAmount0, minAmount1, user)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address _spender, uint256 _value) returns(bool)
func (_MeshPool *MeshPoolTransactor) Approve(opts *bind.TransactOpts, _spender common.Address, _value *big.Int) (*types.Transaction, error) {
	return _MeshPool.contract.Transact(opts, "approve", _spender, _value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address _spender, uint256 _value) returns(bool)
func (_MeshPool *MeshPoolSession) Approve(_spender common.Address, _value *big.Int) (*types.Transaction, error) {
	return _MeshPool.Contract.Approve(&_MeshPool.TransactOpts, _spender, _value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address _spender, uint256 _value) returns(bool)
func (_MeshPool *MeshPoolTransactorSession) Approve(_spender common.Address, _value *big.Int) (*types.Transaction, error) {
	return _MeshPool.Contract.Approve(&_MeshPool.TransactOpts, _spender, _value)
}

// ChangeFee is a paid mutator transaction binding the contract method 0x6a1db1bf.
//
// Solidity: function changeFee(uint256 _fee) returns()
func (_MeshPool *MeshPoolTransactor) ChangeFee(opts *bind.TransactOpts, _fee *big.Int) (*types.Transaction, error) {
	return _MeshPool.contract.Transact(opts, "changeFee", _fee)
}

// ChangeFee is a paid mutator transaction binding the contract method 0x6a1db1bf.
//
// Solidity: function changeFee(uint256 _fee) returns()
func (_MeshPool *MeshPoolSession) ChangeFee(_fee *big.Int) (*types.Transaction, error) {
	return _MeshPool.Contract.ChangeFee(&_MeshPool.TransactOpts, _fee)
}

// ChangeFee is a paid mutator transaction binding the contract method 0x6a1db1bf.
//
// Solidity: function changeFee(uint256 _fee) returns()
func (_MeshPool *MeshPoolTransactorSession) ChangeFee(_fee *big.Int) (*types.Transaction, error) {
	return _MeshPool.Contract.ChangeFee(&_MeshPool.TransactOpts, _fee)
}

// ClaimReward is a paid mutator transaction binding the contract method 0xb88a802f.
//
// Solidity: function claimReward() returns()
func (_MeshPool *MeshPoolTransactor) ClaimReward(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MeshPool.contract.Transact(opts, "claimReward")
}

// ClaimReward is a paid mutator transaction binding the contract method 0xb88a802f.
//
// Solidity: function claimReward() returns()
func (_MeshPool *MeshPoolSession) ClaimReward() (*types.Transaction, error) {
	return _MeshPool.Contract.ClaimReward(&_MeshPool.TransactOpts)
}

// ClaimReward is a paid mutator transaction binding the contract method 0xb88a802f.
//
// Solidity: function claimReward() returns()
func (_MeshPool *MeshPoolTransactorSession) ClaimReward() (*types.Transaction, error) {
	return _MeshPool.Contract.ClaimReward(&_MeshPool.TransactOpts)
}

// ClaimReward0 is a paid mutator transaction binding the contract method 0xd279c191.
//
// Solidity: function claimReward(address user) returns()
func (_MeshPool *MeshPoolTransactor) ClaimReward0(opts *bind.TransactOpts, user common.Address) (*types.Transaction, error) {
	return _MeshPool.contract.Transact(opts, "claimReward0", user)
}

// ClaimReward0 is a paid mutator transaction binding the contract method 0xd279c191.
//
// Solidity: function claimReward(address user) returns()
func (_MeshPool *MeshPoolSession) ClaimReward0(user common.Address) (*types.Transaction, error) {
	return _MeshPool.Contract.ClaimReward0(&_MeshPool.TransactOpts, user)
}

// ClaimReward0 is a paid mutator transaction binding the contract method 0xd279c191.
//
// Solidity: function claimReward(address user) returns()
func (_MeshPool *MeshPoolTransactorSession) ClaimReward0(user common.Address) (*types.Transaction, error) {
	return _MeshPool.Contract.ClaimReward0(&_MeshPool.TransactOpts, user)
}

// ExchangeNeg is a paid mutator transaction binding the contract method 0x6029746c.
//
// Solidity: function exchangeNeg(address token, uint256 amount) returns(uint256)
func (_MeshPool *MeshPoolTransactor) ExchangeNeg(opts *bind.TransactOpts, token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MeshPool.contract.Transact(opts, "exchangeNeg", token, amount)
}

// ExchangeNeg is a paid mutator transaction binding the contract method 0x6029746c.
//
// Solidity: function exchangeNeg(address token, uint256 amount) returns(uint256)
func (_MeshPool *MeshPoolSession) ExchangeNeg(token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MeshPool.Contract.ExchangeNeg(&_MeshPool.TransactOpts, token, amount)
}

// ExchangeNeg is a paid mutator transaction binding the contract method 0x6029746c.
//
// Solidity: function exchangeNeg(address token, uint256 amount) returns(uint256)
func (_MeshPool *MeshPoolTransactorSession) ExchangeNeg(token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MeshPool.Contract.ExchangeNeg(&_MeshPool.TransactOpts, token, amount)
}

// ExchangePos is a paid mutator transaction binding the contract method 0xd013070c.
//
// Solidity: function exchangePos(address token, uint256 amount) returns(uint256)
func (_MeshPool *MeshPoolTransactor) ExchangePos(opts *bind.TransactOpts, token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MeshPool.contract.Transact(opts, "exchangePos", token, amount)
}

// ExchangePos is a paid mutator transaction binding the contract method 0xd013070c.
//
// Solidity: function exchangePos(address token, uint256 amount) returns(uint256)
func (_MeshPool *MeshPoolSession) ExchangePos(token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MeshPool.Contract.ExchangePos(&_MeshPool.TransactOpts, token, amount)
}

// ExchangePos is a paid mutator transaction binding the contract method 0xd013070c.
//
// Solidity: function exchangePos(address token, uint256 amount) returns(uint256)
func (_MeshPool *MeshPoolTransactorSession) ExchangePos(token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MeshPool.Contract.ExchangePos(&_MeshPool.TransactOpts, token, amount)
}

// InitPool is a paid mutator transaction binding the contract method 0x080ce2eb.
//
// Solidity: function initPool() returns()
func (_MeshPool *MeshPoolTransactor) InitPool(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MeshPool.contract.Transact(opts, "initPool")
}

// InitPool is a paid mutator transaction binding the contract method 0x080ce2eb.
//
// Solidity: function initPool() returns()
func (_MeshPool *MeshPoolSession) InitPool() (*types.Transaction, error) {
	return _MeshPool.Contract.InitPool(&_MeshPool.TransactOpts)
}

// InitPool is a paid mutator transaction binding the contract method 0x080ce2eb.
//
// Solidity: function initPool() returns()
func (_MeshPool *MeshPoolTransactorSession) InitPool() (*types.Transaction, error) {
	return _MeshPool.Contract.InitPool(&_MeshPool.TransactOpts)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_MeshPool *MeshPoolTransactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _MeshPool.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_MeshPool *MeshPoolSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _MeshPool.Contract.Permit(&_MeshPool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_MeshPool *MeshPoolTransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _MeshPool.Contract.Permit(&_MeshPool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// RemoveLiquidityWithLimit is a paid mutator transaction binding the contract method 0xdd8d7509.
//
// Solidity: function removeLiquidityWithLimit(uint256 amount, uint256 minAmount0, uint256 minAmount1, address user) returns(uint256, uint256)
func (_MeshPool *MeshPoolTransactor) RemoveLiquidityWithLimit(opts *bind.TransactOpts, amount *big.Int, minAmount0 *big.Int, minAmount1 *big.Int, user common.Address) (*types.Transaction, error) {
	return _MeshPool.contract.Transact(opts, "removeLiquidityWithLimit", amount, minAmount0, minAmount1, user)
}

// RemoveLiquidityWithLimit is a paid mutator transaction binding the contract method 0xdd8d7509.
//
// Solidity: function removeLiquidityWithLimit(uint256 amount, uint256 minAmount0, uint256 minAmount1, address user) returns(uint256, uint256)
func (_MeshPool *MeshPoolSession) RemoveLiquidityWithLimit(amount *big.Int, minAmount0 *big.Int, minAmount1 *big.Int, user common.Address) (*types.Transaction, error) {
	return _MeshPool.Contract.RemoveLiquidityWithLimit(&_MeshPool.TransactOpts, amount, minAmount0, minAmount1, user)
}

// RemoveLiquidityWithLimit is a paid mutator transaction binding the contract method 0xdd8d7509.
//
// Solidity: function removeLiquidityWithLimit(uint256 amount, uint256 minAmount0, uint256 minAmount1, address user) returns(uint256, uint256)
func (_MeshPool *MeshPoolTransactorSession) RemoveLiquidityWithLimit(amount *big.Int, minAmount0 *big.Int, minAmount1 *big.Int, user common.Address) (*types.Transaction, error) {
	return _MeshPool.Contract.RemoveLiquidityWithLimit(&_MeshPool.TransactOpts, amount, minAmount0, minAmount1, user)
}

// Skim is a paid mutator transaction binding the contract method 0xbc25cf77.
//
// Solidity: function skim(address to) returns()
func (_MeshPool *MeshPoolTransactor) Skim(opts *bind.TransactOpts, to common.Address) (*types.Transaction, error) {
	return _MeshPool.contract.Transact(opts, "skim", to)
}

// Skim is a paid mutator transaction binding the contract method 0xbc25cf77.
//
// Solidity: function skim(address to) returns()
func (_MeshPool *MeshPoolSession) Skim(to common.Address) (*types.Transaction, error) {
	return _MeshPool.Contract.Skim(&_MeshPool.TransactOpts, to)
}

// Skim is a paid mutator transaction binding the contract method 0xbc25cf77.
//
// Solidity: function skim(address to) returns()
func (_MeshPool *MeshPoolTransactorSession) Skim(to common.Address) (*types.Transaction, error) {
	return _MeshPool.Contract.Skim(&_MeshPool.TransactOpts, to)
}

// Sync is a paid mutator transaction binding the contract method 0xfff6cae9.
//
// Solidity: function sync() returns()
func (_MeshPool *MeshPoolTransactor) Sync(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MeshPool.contract.Transact(opts, "sync")
}

// Sync is a paid mutator transaction binding the contract method 0xfff6cae9.
//
// Solidity: function sync() returns()
func (_MeshPool *MeshPoolSession) Sync() (*types.Transaction, error) {
	return _MeshPool.Contract.Sync(&_MeshPool.TransactOpts)
}

// Sync is a paid mutator transaction binding the contract method 0xfff6cae9.
//
// Solidity: function sync() returns()
func (_MeshPool *MeshPoolTransactorSession) Sync() (*types.Transaction, error) {
	return _MeshPool.Contract.Sync(&_MeshPool.TransactOpts)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _to, uint256 _value) returns(bool)
func (_MeshPool *MeshPoolTransactor) Transfer(opts *bind.TransactOpts, _to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _MeshPool.contract.Transact(opts, "transfer", _to, _value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _to, uint256 _value) returns(bool)
func (_MeshPool *MeshPoolSession) Transfer(_to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _MeshPool.Contract.Transfer(&_MeshPool.TransactOpts, _to, _value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _to, uint256 _value) returns(bool)
func (_MeshPool *MeshPoolTransactorSession) Transfer(_to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _MeshPool.Contract.Transfer(&_MeshPool.TransactOpts, _to, _value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _from, address _to, uint256 _value) returns(bool)
func (_MeshPool *MeshPoolTransactor) TransferFrom(opts *bind.TransactOpts, _from common.Address, _to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _MeshPool.contract.Transact(opts, "transferFrom", _from, _to, _value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _from, address _to, uint256 _value) returns(bool)
func (_MeshPool *MeshPoolSession) TransferFrom(_from common.Address, _to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _MeshPool.Contract.TransferFrom(&_MeshPool.TransactOpts, _from, _to, _value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _from, address _to, uint256 _value) returns(bool)
func (_MeshPool *MeshPoolTransactorSession) TransferFrom(_from common.Address, _to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _MeshPool.Contract.TransferFrom(&_MeshPool.TransactOpts, _from, _to, _value)
}

// UpdateMiningIndex is a paid mutator transaction binding the contract method 0xc1fac1d8.
//
// Solidity: function updateMiningIndex() returns(uint256)
func (_MeshPool *MeshPoolTransactor) UpdateMiningIndex(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MeshPool.contract.Transact(opts, "updateMiningIndex")
}

// UpdateMiningIndex is a paid mutator transaction binding the contract method 0xc1fac1d8.
//
// Solidity: function updateMiningIndex() returns(uint256)
func (_MeshPool *MeshPoolSession) UpdateMiningIndex() (*types.Transaction, error) {
	return _MeshPool.Contract.UpdateMiningIndex(&_MeshPool.TransactOpts)
}

// UpdateMiningIndex is a paid mutator transaction binding the contract method 0xc1fac1d8.
//
// Solidity: function updateMiningIndex() returns(uint256)
func (_MeshPool *MeshPoolTransactorSession) UpdateMiningIndex() (*types.Transaction, error) {
	return _MeshPool.Contract.UpdateMiningIndex(&_MeshPool.TransactOpts)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_MeshPool *MeshPoolTransactor) Fallback(opts *bind.TransactOpts, calldata []byte) (*types.Transaction, error) {
	return _MeshPool.contract.RawTransact(opts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_MeshPool *MeshPoolSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _MeshPool.Contract.Fallback(&_MeshPool.TransactOpts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_MeshPool *MeshPoolTransactorSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _MeshPool.Contract.Fallback(&_MeshPool.TransactOpts, calldata)
}

// MeshPoolAddLiquidityIterator is returned from FilterAddLiquidity and is used to iterate over the raw logs and unpacked data for AddLiquidity events raised by the MeshPool contract.
type MeshPoolAddLiquidityIterator struct {
	Event *MeshPoolAddLiquidity // Event containing the contract specifics and raw log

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
func (it *MeshPoolAddLiquidityIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MeshPoolAddLiquidity)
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
		it.Event = new(MeshPoolAddLiquidity)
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
func (it *MeshPoolAddLiquidityIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MeshPoolAddLiquidityIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MeshPoolAddLiquidity represents a AddLiquidity event raised by the MeshPool contract.
type MeshPoolAddLiquidity struct {
	User      common.Address
	Token0    common.Address
	Amount0   *big.Int
	Token1    common.Address
	Amount1   *big.Int
	Liquidity *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterAddLiquidity is a free log retrieval operation binding the contract event 0xcfc390ea13b09661b205e48ee692d38f6798b0e0992a868008f841929b0e03d2.
//
// Solidity: event AddLiquidity(address user, address token0, uint256 amount0, address token1, uint256 amount1, uint256 liquidity)
func (_MeshPool *MeshPoolFilterer) FilterAddLiquidity(opts *bind.FilterOpts) (*MeshPoolAddLiquidityIterator, error) {

	logs, sub, err := _MeshPool.contract.FilterLogs(opts, "AddLiquidity")
	if err != nil {
		return nil, err
	}
	return &MeshPoolAddLiquidityIterator{contract: _MeshPool.contract, event: "AddLiquidity", logs: logs, sub: sub}, nil
}

// WatchAddLiquidity is a free log subscription operation binding the contract event 0xcfc390ea13b09661b205e48ee692d38f6798b0e0992a868008f841929b0e03d2.
//
// Solidity: event AddLiquidity(address user, address token0, uint256 amount0, address token1, uint256 amount1, uint256 liquidity)
func (_MeshPool *MeshPoolFilterer) WatchAddLiquidity(opts *bind.WatchOpts, sink chan<- *MeshPoolAddLiquidity) (event.Subscription, error) {

	logs, sub, err := _MeshPool.contract.WatchLogs(opts, "AddLiquidity")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MeshPoolAddLiquidity)
				if err := _MeshPool.contract.UnpackLog(event, "AddLiquidity", log); err != nil {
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

// ParseAddLiquidity is a log parse operation binding the contract event 0xcfc390ea13b09661b205e48ee692d38f6798b0e0992a868008f841929b0e03d2.
//
// Solidity: event AddLiquidity(address user, address token0, uint256 amount0, address token1, uint256 amount1, uint256 liquidity)
func (_MeshPool *MeshPoolFilterer) ParseAddLiquidity(log types.Log) (*MeshPoolAddLiquidity, error) {
	event := new(MeshPoolAddLiquidity)
	if err := _MeshPool.contract.UnpackLog(event, "AddLiquidity", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MeshPoolApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the MeshPool contract.
type MeshPoolApprovalIterator struct {
	Event *MeshPoolApproval // Event containing the contract specifics and raw log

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
func (it *MeshPoolApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MeshPoolApproval)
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
		it.Event = new(MeshPoolApproval)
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
func (it *MeshPoolApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MeshPoolApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MeshPoolApproval represents a Approval event raised by the MeshPool contract.
type MeshPoolApproval struct {
	Holder  common.Address
	Spender common.Address
	Amount  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed holder, address indexed spender, uint256 amount)
func (_MeshPool *MeshPoolFilterer) FilterApproval(opts *bind.FilterOpts, holder []common.Address, spender []common.Address) (*MeshPoolApprovalIterator, error) {

	var holderRule []interface{}
	for _, holderItem := range holder {
		holderRule = append(holderRule, holderItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _MeshPool.contract.FilterLogs(opts, "Approval", holderRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &MeshPoolApprovalIterator{contract: _MeshPool.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed holder, address indexed spender, uint256 amount)
func (_MeshPool *MeshPoolFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *MeshPoolApproval, holder []common.Address, spender []common.Address) (event.Subscription, error) {

	var holderRule []interface{}
	for _, holderItem := range holder {
		holderRule = append(holderRule, holderItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _MeshPool.contract.WatchLogs(opts, "Approval", holderRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MeshPoolApproval)
				if err := _MeshPool.contract.UnpackLog(event, "Approval", log); err != nil {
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
// Solidity: event Approval(address indexed holder, address indexed spender, uint256 amount)
func (_MeshPool *MeshPoolFilterer) ParseApproval(log types.Log) (*MeshPoolApproval, error) {
	event := new(MeshPoolApproval)
	if err := _MeshPool.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MeshPoolChangeFeeIterator is returned from FilterChangeFee and is used to iterate over the raw logs and unpacked data for ChangeFee events raised by the MeshPool contract.
type MeshPoolChangeFeeIterator struct {
	Event *MeshPoolChangeFee // Event containing the contract specifics and raw log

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
func (it *MeshPoolChangeFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MeshPoolChangeFee)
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
		it.Event = new(MeshPoolChangeFee)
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
func (it *MeshPoolChangeFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MeshPoolChangeFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MeshPoolChangeFee represents a ChangeFee event raised by the MeshPool contract.
type MeshPoolChangeFee struct {
	Fee *big.Int
	Raw types.Log // Blockchain specific contextual infos
}

// FilterChangeFee is a free log retrieval operation binding the contract event 0xfba1d84f2e30311f1380f2355f294fbedd53264c2504378e2c4b2133dea16670.
//
// Solidity: event ChangeFee(uint256 _fee)
func (_MeshPool *MeshPoolFilterer) FilterChangeFee(opts *bind.FilterOpts) (*MeshPoolChangeFeeIterator, error) {

	logs, sub, err := _MeshPool.contract.FilterLogs(opts, "ChangeFee")
	if err != nil {
		return nil, err
	}
	return &MeshPoolChangeFeeIterator{contract: _MeshPool.contract, event: "ChangeFee", logs: logs, sub: sub}, nil
}

// WatchChangeFee is a free log subscription operation binding the contract event 0xfba1d84f2e30311f1380f2355f294fbedd53264c2504378e2c4b2133dea16670.
//
// Solidity: event ChangeFee(uint256 _fee)
func (_MeshPool *MeshPoolFilterer) WatchChangeFee(opts *bind.WatchOpts, sink chan<- *MeshPoolChangeFee) (event.Subscription, error) {

	logs, sub, err := _MeshPool.contract.WatchLogs(opts, "ChangeFee")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MeshPoolChangeFee)
				if err := _MeshPool.contract.UnpackLog(event, "ChangeFee", log); err != nil {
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

// ParseChangeFee is a log parse operation binding the contract event 0xfba1d84f2e30311f1380f2355f294fbedd53264c2504378e2c4b2133dea16670.
//
// Solidity: event ChangeFee(uint256 _fee)
func (_MeshPool *MeshPoolFilterer) ParseChangeFee(log types.Log) (*MeshPoolChangeFee, error) {
	event := new(MeshPoolChangeFee)
	if err := _MeshPool.contract.UnpackLog(event, "ChangeFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MeshPoolChangeMiningRateIterator is returned from FilterChangeMiningRate and is used to iterate over the raw logs and unpacked data for ChangeMiningRate events raised by the MeshPool contract.
type MeshPoolChangeMiningRateIterator struct {
	Event *MeshPoolChangeMiningRate // Event containing the contract specifics and raw log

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
func (it *MeshPoolChangeMiningRateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MeshPoolChangeMiningRate)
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
		it.Event = new(MeshPoolChangeMiningRate)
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
func (it *MeshPoolChangeMiningRateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MeshPoolChangeMiningRateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MeshPoolChangeMiningRate represents a ChangeMiningRate event raised by the MeshPool contract.
type MeshPoolChangeMiningRate struct {
	Mining *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterChangeMiningRate is a free log retrieval operation binding the contract event 0xbbe8b2527b3f8a4889631c97b9a60cdf1affe7ae3f6216a8a4547e7d99021446.
//
// Solidity: event ChangeMiningRate(uint256 _mining)
func (_MeshPool *MeshPoolFilterer) FilterChangeMiningRate(opts *bind.FilterOpts) (*MeshPoolChangeMiningRateIterator, error) {

	logs, sub, err := _MeshPool.contract.FilterLogs(opts, "ChangeMiningRate")
	if err != nil {
		return nil, err
	}
	return &MeshPoolChangeMiningRateIterator{contract: _MeshPool.contract, event: "ChangeMiningRate", logs: logs, sub: sub}, nil
}

// WatchChangeMiningRate is a free log subscription operation binding the contract event 0xbbe8b2527b3f8a4889631c97b9a60cdf1affe7ae3f6216a8a4547e7d99021446.
//
// Solidity: event ChangeMiningRate(uint256 _mining)
func (_MeshPool *MeshPoolFilterer) WatchChangeMiningRate(opts *bind.WatchOpts, sink chan<- *MeshPoolChangeMiningRate) (event.Subscription, error) {

	logs, sub, err := _MeshPool.contract.WatchLogs(opts, "ChangeMiningRate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MeshPoolChangeMiningRate)
				if err := _MeshPool.contract.UnpackLog(event, "ChangeMiningRate", log); err != nil {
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

// ParseChangeMiningRate is a log parse operation binding the contract event 0xbbe8b2527b3f8a4889631c97b9a60cdf1affe7ae3f6216a8a4547e7d99021446.
//
// Solidity: event ChangeMiningRate(uint256 _mining)
func (_MeshPool *MeshPoolFilterer) ParseChangeMiningRate(log types.Log) (*MeshPoolChangeMiningRate, error) {
	event := new(MeshPoolChangeMiningRate)
	if err := _MeshPool.contract.UnpackLog(event, "ChangeMiningRate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MeshPoolChangeRateNumeratorIterator is returned from FilterChangeRateNumerator and is used to iterate over the raw logs and unpacked data for ChangeRateNumerator events raised by the MeshPool contract.
type MeshPoolChangeRateNumeratorIterator struct {
	Event *MeshPoolChangeRateNumerator // Event containing the contract specifics and raw log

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
func (it *MeshPoolChangeRateNumeratorIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MeshPoolChangeRateNumerator)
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
		it.Event = new(MeshPoolChangeRateNumerator)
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
func (it *MeshPoolChangeRateNumeratorIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MeshPoolChangeRateNumeratorIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MeshPoolChangeRateNumerator represents a ChangeRateNumerator event raised by the MeshPool contract.
type MeshPoolChangeRateNumerator struct {
	RateNumerator *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterChangeRateNumerator is a free log retrieval operation binding the contract event 0x57e2ac323d99b049b53bb93734ba1d0bf24f8b118f33a7c75b0b8386ac929d0e.
//
// Solidity: event ChangeRateNumerator(uint256 rateNumerator)
func (_MeshPool *MeshPoolFilterer) FilterChangeRateNumerator(opts *bind.FilterOpts) (*MeshPoolChangeRateNumeratorIterator, error) {

	logs, sub, err := _MeshPool.contract.FilterLogs(opts, "ChangeRateNumerator")
	if err != nil {
		return nil, err
	}
	return &MeshPoolChangeRateNumeratorIterator{contract: _MeshPool.contract, event: "ChangeRateNumerator", logs: logs, sub: sub}, nil
}

// WatchChangeRateNumerator is a free log subscription operation binding the contract event 0x57e2ac323d99b049b53bb93734ba1d0bf24f8b118f33a7c75b0b8386ac929d0e.
//
// Solidity: event ChangeRateNumerator(uint256 rateNumerator)
func (_MeshPool *MeshPoolFilterer) WatchChangeRateNumerator(opts *bind.WatchOpts, sink chan<- *MeshPoolChangeRateNumerator) (event.Subscription, error) {

	logs, sub, err := _MeshPool.contract.WatchLogs(opts, "ChangeRateNumerator")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MeshPoolChangeRateNumerator)
				if err := _MeshPool.contract.UnpackLog(event, "ChangeRateNumerator", log); err != nil {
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

// ParseChangeRateNumerator is a log parse operation binding the contract event 0x57e2ac323d99b049b53bb93734ba1d0bf24f8b118f33a7c75b0b8386ac929d0e.
//
// Solidity: event ChangeRateNumerator(uint256 rateNumerator)
func (_MeshPool *MeshPoolFilterer) ParseChangeRateNumerator(log types.Log) (*MeshPoolChangeRateNumerator, error) {
	event := new(MeshPoolChangeRateNumerator)
	if err := _MeshPool.contract.UnpackLog(event, "ChangeRateNumerator", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MeshPoolExchangeNegIterator is returned from FilterExchangeNeg and is used to iterate over the raw logs and unpacked data for ExchangeNeg events raised by the MeshPool contract.
type MeshPoolExchangeNegIterator struct {
	Event *MeshPoolExchangeNeg // Event containing the contract specifics and raw log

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
func (it *MeshPoolExchangeNegIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MeshPoolExchangeNeg)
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
		it.Event = new(MeshPoolExchangeNeg)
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
func (it *MeshPoolExchangeNegIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MeshPoolExchangeNegIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MeshPoolExchangeNeg represents a ExchangeNeg event raised by the MeshPool contract.
type MeshPoolExchangeNeg struct {
	Token0  common.Address
	Amount0 *big.Int
	Token1  common.Address
	Amount1 *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterExchangeNeg is a free log retrieval operation binding the contract event 0x941b04a0d2854767c6f795fa84b0a74f4f95c1fffac9cbdf66d7b3fddba60dfd.
//
// Solidity: event ExchangeNeg(address token0, uint256 amount0, address token1, uint256 amount1)
func (_MeshPool *MeshPoolFilterer) FilterExchangeNeg(opts *bind.FilterOpts) (*MeshPoolExchangeNegIterator, error) {

	logs, sub, err := _MeshPool.contract.FilterLogs(opts, "ExchangeNeg")
	if err != nil {
		return nil, err
	}
	return &MeshPoolExchangeNegIterator{contract: _MeshPool.contract, event: "ExchangeNeg", logs: logs, sub: sub}, nil
}

// WatchExchangeNeg is a free log subscription operation binding the contract event 0x941b04a0d2854767c6f795fa84b0a74f4f95c1fffac9cbdf66d7b3fddba60dfd.
//
// Solidity: event ExchangeNeg(address token0, uint256 amount0, address token1, uint256 amount1)
func (_MeshPool *MeshPoolFilterer) WatchExchangeNeg(opts *bind.WatchOpts, sink chan<- *MeshPoolExchangeNeg) (event.Subscription, error) {

	logs, sub, err := _MeshPool.contract.WatchLogs(opts, "ExchangeNeg")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MeshPoolExchangeNeg)
				if err := _MeshPool.contract.UnpackLog(event, "ExchangeNeg", log); err != nil {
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

// ParseExchangeNeg is a log parse operation binding the contract event 0x941b04a0d2854767c6f795fa84b0a74f4f95c1fffac9cbdf66d7b3fddba60dfd.
//
// Solidity: event ExchangeNeg(address token0, uint256 amount0, address token1, uint256 amount1)
func (_MeshPool *MeshPoolFilterer) ParseExchangeNeg(log types.Log) (*MeshPoolExchangeNeg, error) {
	event := new(MeshPoolExchangeNeg)
	if err := _MeshPool.contract.UnpackLog(event, "ExchangeNeg", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MeshPoolExchangePosIterator is returned from FilterExchangePos and is used to iterate over the raw logs and unpacked data for ExchangePos events raised by the MeshPool contract.
type MeshPoolExchangePosIterator struct {
	Event *MeshPoolExchangePos // Event containing the contract specifics and raw log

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
func (it *MeshPoolExchangePosIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MeshPoolExchangePos)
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
		it.Event = new(MeshPoolExchangePos)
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
func (it *MeshPoolExchangePosIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MeshPoolExchangePosIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MeshPoolExchangePos represents a ExchangePos event raised by the MeshPool contract.
type MeshPoolExchangePos struct {
	Token0  common.Address
	Amount0 *big.Int
	Token1  common.Address
	Amount1 *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterExchangePos is a free log retrieval operation binding the contract event 0x022d176d604c15661a2acf52f28fd69bdd2c755884c08a67132ffeb8098330e0.
//
// Solidity: event ExchangePos(address token0, uint256 amount0, address token1, uint256 amount1)
func (_MeshPool *MeshPoolFilterer) FilterExchangePos(opts *bind.FilterOpts) (*MeshPoolExchangePosIterator, error) {

	logs, sub, err := _MeshPool.contract.FilterLogs(opts, "ExchangePos")
	if err != nil {
		return nil, err
	}
	return &MeshPoolExchangePosIterator{contract: _MeshPool.contract, event: "ExchangePos", logs: logs, sub: sub}, nil
}

// WatchExchangePos is a free log subscription operation binding the contract event 0x022d176d604c15661a2acf52f28fd69bdd2c755884c08a67132ffeb8098330e0.
//
// Solidity: event ExchangePos(address token0, uint256 amount0, address token1, uint256 amount1)
func (_MeshPool *MeshPoolFilterer) WatchExchangePos(opts *bind.WatchOpts, sink chan<- *MeshPoolExchangePos) (event.Subscription, error) {

	logs, sub, err := _MeshPool.contract.WatchLogs(opts, "ExchangePos")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MeshPoolExchangePos)
				if err := _MeshPool.contract.UnpackLog(event, "ExchangePos", log); err != nil {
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

// ParseExchangePos is a log parse operation binding the contract event 0x022d176d604c15661a2acf52f28fd69bdd2c755884c08a67132ffeb8098330e0.
//
// Solidity: event ExchangePos(address token0, uint256 amount0, address token1, uint256 amount1)
func (_MeshPool *MeshPoolFilterer) ParseExchangePos(log types.Log) (*MeshPoolExchangePos, error) {
	event := new(MeshPoolExchangePos)
	if err := _MeshPool.contract.UnpackLog(event, "ExchangePos", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MeshPoolGiveRewardIterator is returned from FilterGiveReward and is used to iterate over the raw logs and unpacked data for GiveReward events raised by the MeshPool contract.
type MeshPoolGiveRewardIterator struct {
	Event *MeshPoolGiveReward // Event containing the contract specifics and raw log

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
func (it *MeshPoolGiveRewardIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MeshPoolGiveReward)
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
		it.Event = new(MeshPoolGiveReward)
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
func (it *MeshPoolGiveRewardIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MeshPoolGiveRewardIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MeshPoolGiveReward represents a GiveReward event raised by the MeshPool contract.
type MeshPoolGiveReward struct {
	User      common.Address
	Amount    *big.Int
	LastIndex *big.Int
	RewardSum *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterGiveReward is a free log retrieval operation binding the contract event 0x5665ebb50e1da7888dabf11997217c5f8d9019c1d10dc7fed8a300556e7c5de4.
//
// Solidity: event GiveReward(address user, uint256 amount, uint256 lastIndex, uint256 rewardSum)
func (_MeshPool *MeshPoolFilterer) FilterGiveReward(opts *bind.FilterOpts) (*MeshPoolGiveRewardIterator, error) {

	logs, sub, err := _MeshPool.contract.FilterLogs(opts, "GiveReward")
	if err != nil {
		return nil, err
	}
	return &MeshPoolGiveRewardIterator{contract: _MeshPool.contract, event: "GiveReward", logs: logs, sub: sub}, nil
}

// WatchGiveReward is a free log subscription operation binding the contract event 0x5665ebb50e1da7888dabf11997217c5f8d9019c1d10dc7fed8a300556e7c5de4.
//
// Solidity: event GiveReward(address user, uint256 amount, uint256 lastIndex, uint256 rewardSum)
func (_MeshPool *MeshPoolFilterer) WatchGiveReward(opts *bind.WatchOpts, sink chan<- *MeshPoolGiveReward) (event.Subscription, error) {

	logs, sub, err := _MeshPool.contract.WatchLogs(opts, "GiveReward")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MeshPoolGiveReward)
				if err := _MeshPool.contract.UnpackLog(event, "GiveReward", log); err != nil {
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

// ParseGiveReward is a log parse operation binding the contract event 0x5665ebb50e1da7888dabf11997217c5f8d9019c1d10dc7fed8a300556e7c5de4.
//
// Solidity: event GiveReward(address user, uint256 amount, uint256 lastIndex, uint256 rewardSum)
func (_MeshPool *MeshPoolFilterer) ParseGiveReward(log types.Log) (*MeshPoolGiveReward, error) {
	event := new(MeshPoolGiveReward)
	if err := _MeshPool.contract.UnpackLog(event, "GiveReward", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MeshPoolRemoveLiquidityIterator is returned from FilterRemoveLiquidity and is used to iterate over the raw logs and unpacked data for RemoveLiquidity events raised by the MeshPool contract.
type MeshPoolRemoveLiquidityIterator struct {
	Event *MeshPoolRemoveLiquidity // Event containing the contract specifics and raw log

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
func (it *MeshPoolRemoveLiquidityIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MeshPoolRemoveLiquidity)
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
		it.Event = new(MeshPoolRemoveLiquidity)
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
func (it *MeshPoolRemoveLiquidityIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MeshPoolRemoveLiquidityIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MeshPoolRemoveLiquidity represents a RemoveLiquidity event raised by the MeshPool contract.
type MeshPoolRemoveLiquidity struct {
	User      common.Address
	Token0    common.Address
	Amount0   *big.Int
	Token1    common.Address
	Amount1   *big.Int
	Liquidity *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterRemoveLiquidity is a free log retrieval operation binding the contract event 0x31a83f5720229e02936f2f1b2260a050bbd8377dce85422763735b783106deb1.
//
// Solidity: event RemoveLiquidity(address user, address token0, uint256 amount0, address token1, uint256 amount1, uint256 liquidity)
func (_MeshPool *MeshPoolFilterer) FilterRemoveLiquidity(opts *bind.FilterOpts) (*MeshPoolRemoveLiquidityIterator, error) {

	logs, sub, err := _MeshPool.contract.FilterLogs(opts, "RemoveLiquidity")
	if err != nil {
		return nil, err
	}
	return &MeshPoolRemoveLiquidityIterator{contract: _MeshPool.contract, event: "RemoveLiquidity", logs: logs, sub: sub}, nil
}

// WatchRemoveLiquidity is a free log subscription operation binding the contract event 0x31a83f5720229e02936f2f1b2260a050bbd8377dce85422763735b783106deb1.
//
// Solidity: event RemoveLiquidity(address user, address token0, uint256 amount0, address token1, uint256 amount1, uint256 liquidity)
func (_MeshPool *MeshPoolFilterer) WatchRemoveLiquidity(opts *bind.WatchOpts, sink chan<- *MeshPoolRemoveLiquidity) (event.Subscription, error) {

	logs, sub, err := _MeshPool.contract.WatchLogs(opts, "RemoveLiquidity")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MeshPoolRemoveLiquidity)
				if err := _MeshPool.contract.UnpackLog(event, "RemoveLiquidity", log); err != nil {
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

// ParseRemoveLiquidity is a log parse operation binding the contract event 0x31a83f5720229e02936f2f1b2260a050bbd8377dce85422763735b783106deb1.
//
// Solidity: event RemoveLiquidity(address user, address token0, uint256 amount0, address token1, uint256 amount1, uint256 liquidity)
func (_MeshPool *MeshPoolFilterer) ParseRemoveLiquidity(log types.Log) (*MeshPoolRemoveLiquidity, error) {
	event := new(MeshPoolRemoveLiquidity)
	if err := _MeshPool.contract.UnpackLog(event, "RemoveLiquidity", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MeshPoolSyncIterator is returned from FilterSync and is used to iterate over the raw logs and unpacked data for Sync events raised by the MeshPool contract.
type MeshPoolSyncIterator struct {
	Event *MeshPoolSync // Event containing the contract specifics and raw log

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
func (it *MeshPoolSyncIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MeshPoolSync)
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
		it.Event = new(MeshPoolSync)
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
func (it *MeshPoolSyncIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MeshPoolSyncIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MeshPoolSync represents a Sync event raised by the MeshPool contract.
type MeshPoolSync struct {
	ReserveA *big.Int
	ReserveB *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSync is a free log retrieval operation binding the contract event 0x1c411e9a96e071241c2f21f7726b17ae89e3cab4c78be50e062b03a9fffbbad1.
//
// Solidity: event Sync(uint112 reserveA, uint112 reserveB)
func (_MeshPool *MeshPoolFilterer) FilterSync(opts *bind.FilterOpts) (*MeshPoolSyncIterator, error) {

	logs, sub, err := _MeshPool.contract.FilterLogs(opts, "Sync")
	if err != nil {
		return nil, err
	}
	return &MeshPoolSyncIterator{contract: _MeshPool.contract, event: "Sync", logs: logs, sub: sub}, nil
}

// WatchSync is a free log subscription operation binding the contract event 0x1c411e9a96e071241c2f21f7726b17ae89e3cab4c78be50e062b03a9fffbbad1.
//
// Solidity: event Sync(uint112 reserveA, uint112 reserveB)
func (_MeshPool *MeshPoolFilterer) WatchSync(opts *bind.WatchOpts, sink chan<- *MeshPoolSync) (event.Subscription, error) {

	logs, sub, err := _MeshPool.contract.WatchLogs(opts, "Sync")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MeshPoolSync)
				if err := _MeshPool.contract.UnpackLog(event, "Sync", log); err != nil {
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

// ParseSync is a log parse operation binding the contract event 0x1c411e9a96e071241c2f21f7726b17ae89e3cab4c78be50e062b03a9fffbbad1.
//
// Solidity: event Sync(uint112 reserveA, uint112 reserveB)
func (_MeshPool *MeshPoolFilterer) ParseSync(log types.Log) (*MeshPoolSync, error) {
	event := new(MeshPoolSync)
	if err := _MeshPool.contract.UnpackLog(event, "Sync", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MeshPoolTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the MeshPool contract.
type MeshPoolTransferIterator struct {
	Event *MeshPoolTransfer // Event containing the contract specifics and raw log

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
func (it *MeshPoolTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MeshPoolTransfer)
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
		it.Event = new(MeshPoolTransfer)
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
func (it *MeshPoolTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MeshPoolTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MeshPoolTransfer represents a Transfer event raised by the MeshPool contract.
type MeshPoolTransfer struct {
	From   common.Address
	To     common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_MeshPool *MeshPoolFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*MeshPoolTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _MeshPool.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &MeshPoolTransferIterator{contract: _MeshPool.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_MeshPool *MeshPoolFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *MeshPoolTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _MeshPool.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MeshPoolTransfer)
				if err := _MeshPool.contract.UnpackLog(event, "Transfer", log); err != nil {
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
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_MeshPool *MeshPoolFilterer) ParseTransfer(log types.Log) (*MeshPoolTransfer, error) {
	event := new(MeshPoolTransfer)
	if err := _MeshPool.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MeshPoolUpdateMiningIndexIterator is returned from FilterUpdateMiningIndex and is used to iterate over the raw logs and unpacked data for UpdateMiningIndex events raised by the MeshPool contract.
type MeshPoolUpdateMiningIndexIterator struct {
	Event *MeshPoolUpdateMiningIndex // Event containing the contract specifics and raw log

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
func (it *MeshPoolUpdateMiningIndexIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MeshPoolUpdateMiningIndex)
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
		it.Event = new(MeshPoolUpdateMiningIndex)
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
func (it *MeshPoolUpdateMiningIndexIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MeshPoolUpdateMiningIndexIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MeshPoolUpdateMiningIndex represents a UpdateMiningIndex event raised by the MeshPool contract.
type MeshPoolUpdateMiningIndex struct {
	LastMined   *big.Int
	MiningIndex *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterUpdateMiningIndex is a free log retrieval operation binding the contract event 0x08958c674d1654780d97078fb3a6d043c62f4bb7d8c15f9dc779f8409a856f04.
//
// Solidity: event UpdateMiningIndex(uint256 lastMined, uint256 miningIndex)
func (_MeshPool *MeshPoolFilterer) FilterUpdateMiningIndex(opts *bind.FilterOpts) (*MeshPoolUpdateMiningIndexIterator, error) {

	logs, sub, err := _MeshPool.contract.FilterLogs(opts, "UpdateMiningIndex")
	if err != nil {
		return nil, err
	}
	return &MeshPoolUpdateMiningIndexIterator{contract: _MeshPool.contract, event: "UpdateMiningIndex", logs: logs, sub: sub}, nil
}

// WatchUpdateMiningIndex is a free log subscription operation binding the contract event 0x08958c674d1654780d97078fb3a6d043c62f4bb7d8c15f9dc779f8409a856f04.
//
// Solidity: event UpdateMiningIndex(uint256 lastMined, uint256 miningIndex)
func (_MeshPool *MeshPoolFilterer) WatchUpdateMiningIndex(opts *bind.WatchOpts, sink chan<- *MeshPoolUpdateMiningIndex) (event.Subscription, error) {

	logs, sub, err := _MeshPool.contract.WatchLogs(opts, "UpdateMiningIndex")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MeshPoolUpdateMiningIndex)
				if err := _MeshPool.contract.UnpackLog(event, "UpdateMiningIndex", log); err != nil {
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

// ParseUpdateMiningIndex is a log parse operation binding the contract event 0x08958c674d1654780d97078fb3a6d043c62f4bb7d8c15f9dc779f8409a856f04.
//
// Solidity: event UpdateMiningIndex(uint256 lastMined, uint256 miningIndex)
func (_MeshPool *MeshPoolFilterer) ParseUpdateMiningIndex(log types.Log) (*MeshPoolUpdateMiningIndex, error) {
	event := new(MeshPoolUpdateMiningIndex)
	if err := _MeshPool.contract.UnpackLog(event, "UpdateMiningIndex", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
