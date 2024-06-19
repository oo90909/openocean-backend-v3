// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package wombat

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

// VooiPoolMetaData contains all meta data concerning the VooiPool contract.
var VooiPoolMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"ApprovalForAll\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"AssetAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"bool\",\"name\":\"status\",\"type\":\"bool\"}],\"name\":\"AssetStatusChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Deposit\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"FillPool\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"NewA\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lpDividendRatio\",\"type\":\"uint256\"}],\"name\":\"NewFee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newVeSIS\",\"type\":\"address\"}],\"name\":\"NewFeeCollector\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"}],\"name\":\"NewFeeTo\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"NewLPFee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"newMaxSupply\",\"type\":\"uint256\"}],\"name\":\"NewMaxSupply\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"NewMintFeeThreshold\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"toToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fromAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"toAmount\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"values\",\"type\":\"uint256[]\"}],\"name\":\"TransferBatch\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"TransferSingle\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"value\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"URI\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Withdraw\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"a\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_maxSupply\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"_decimals\",\"type\":\"uint8\"}],\"name\":\"addAsset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"assetToIndex\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"accounts\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"}],\"name\":\"balanceOfBatch\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_tokenID\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_newMaxSupply\",\"type\":\"uint256\"}],\"name\":\"changeMaxSupply\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_id\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_minimumLiquidity\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_deadline\",\"type\":\"uint256\"}],\"name\":\"deposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"devaddr\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeCollector\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeTo\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"globalEquilCovRatio\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"equilCovRatio\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"invariant\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"indexToAsset\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"cash\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"liability\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxSupply\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"totalSupply\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"decimals\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_a\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_lpFee\",\"type\":\"uint256\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"isApprovedForAll\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lastIndex\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lpDividendRatio\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lpFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_id\",\"type\":\"uint256\"}],\"name\":\"mintFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"mintFeeThreshold\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amounts\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"safeBatchTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"safeTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_newA\",\"type\":\"uint256\"}],\"name\":\"setA\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"setApprovalForAll\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_id\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"_active\",\"type\":\"bool\"}],\"name\":\"setAssetStatus\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_newFeeCollector\",\"type\":\"address\"}],\"name\":\"setFeeCollectorAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_newLpDividendRatio\",\"type\":\"uint256\"}],\"name\":\"setFeeRatio\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_newFeeTo\",\"type\":\"address\"}],\"name\":\"setFeeTo\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_newLpFee\",\"type\":\"uint256\"}],\"name\":\"setLPFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_newMintFeeThreshold\",\"type\":\"uint256\"}],\"name\":\"setMintFeeThreshold\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_id\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"spreadAccumulatedError\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_fromID\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_toID\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_fromAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_minToAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_deadline\",\"type\":\"uint256\"}],\"name\":\"swap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"actualToAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lpFeeAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"uri\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_id\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_liquidity\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_minAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_deadline\",\"type\":\"uint256\"}],\"name\":\"withdraw\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// VooiPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use VooiPoolMetaData.ABI instead.
var VooiPoolABI = VooiPoolMetaData.ABI

// VooiPool is an auto generated Go binding around an Ethereum contract.
type VooiPool struct {
	VooiPoolCaller     // Read-only binding to the contract
	VooiPoolTransactor // Write-only binding to the contract
	VooiPoolFilterer   // Log filterer for contract events
}

// VooiPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type VooiPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VooiPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VooiPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VooiPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VooiPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VooiPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VooiPoolSession struct {
	Contract     *VooiPool         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VooiPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VooiPoolCallerSession struct {
	Contract *VooiPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// VooiPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VooiPoolTransactorSession struct {
	Contract     *VooiPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// VooiPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type VooiPoolRaw struct {
	Contract *VooiPool // Generic contract binding to access the raw methods on
}

// VooiPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VooiPoolCallerRaw struct {
	Contract *VooiPoolCaller // Generic read-only contract binding to access the raw methods on
}

// VooiPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VooiPoolTransactorRaw struct {
	Contract *VooiPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVooiPool creates a new instance of VooiPool, bound to a specific deployed contract.
func NewVooiPool(address common.Address, backend bind.ContractBackend) (*VooiPool, error) {
	contract, err := bindVooiPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VooiPool{VooiPoolCaller: VooiPoolCaller{contract: contract}, VooiPoolTransactor: VooiPoolTransactor{contract: contract}, VooiPoolFilterer: VooiPoolFilterer{contract: contract}}, nil
}

// NewVooiPoolCaller creates a new read-only instance of VooiPool, bound to a specific deployed contract.
func NewVooiPoolCaller(address common.Address, caller bind.ContractCaller) (*VooiPoolCaller, error) {
	contract, err := bindVooiPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VooiPoolCaller{contract: contract}, nil
}

// NewVooiPoolTransactor creates a new write-only instance of VooiPool, bound to a specific deployed contract.
func NewVooiPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*VooiPoolTransactor, error) {
	contract, err := bindVooiPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VooiPoolTransactor{contract: contract}, nil
}

// NewVooiPoolFilterer creates a new log filterer instance of VooiPool, bound to a specific deployed contract.
func NewVooiPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*VooiPoolFilterer, error) {
	contract, err := bindVooiPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VooiPoolFilterer{contract: contract}, nil
}

// bindVooiPool binds a generic wrapper to an already deployed contract.
func bindVooiPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VooiPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VooiPool *VooiPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VooiPool.Contract.VooiPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VooiPool *VooiPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VooiPool.Contract.VooiPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VooiPool *VooiPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VooiPool.Contract.VooiPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VooiPool *VooiPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VooiPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VooiPool *VooiPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VooiPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VooiPool *VooiPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VooiPool.Contract.contract.Transact(opts, method, params...)
}

// A is a free data retrieval call binding the contract method 0x0dbe671f.
//
// Solidity: function a() view returns(uint256)
func (_VooiPool *VooiPoolCaller) A(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VooiPool.contract.Call(opts, &out, "a")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// A is a free data retrieval call binding the contract method 0x0dbe671f.
//
// Solidity: function a() view returns(uint256)
func (_VooiPool *VooiPoolSession) A() (*big.Int, error) {
	return _VooiPool.Contract.A(&_VooiPool.CallOpts)
}

// A is a free data retrieval call binding the contract method 0x0dbe671f.
//
// Solidity: function a() view returns(uint256)
func (_VooiPool *VooiPoolCallerSession) A() (*big.Int, error) {
	return _VooiPool.Contract.A(&_VooiPool.CallOpts)
}

// AssetToIndex is a free data retrieval call binding the contract method 0x39e59945.
//
// Solidity: function assetToIndex(address ) view returns(uint256)
func (_VooiPool *VooiPoolCaller) AssetToIndex(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _VooiPool.contract.Call(opts, &out, "assetToIndex", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AssetToIndex is a free data retrieval call binding the contract method 0x39e59945.
//
// Solidity: function assetToIndex(address ) view returns(uint256)
func (_VooiPool *VooiPoolSession) AssetToIndex(arg0 common.Address) (*big.Int, error) {
	return _VooiPool.Contract.AssetToIndex(&_VooiPool.CallOpts, arg0)
}

// AssetToIndex is a free data retrieval call binding the contract method 0x39e59945.
//
// Solidity: function assetToIndex(address ) view returns(uint256)
func (_VooiPool *VooiPoolCallerSession) AssetToIndex(arg0 common.Address) (*big.Int, error) {
	return _VooiPool.Contract.AssetToIndex(&_VooiPool.CallOpts, arg0)
}

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address account, uint256 id) view returns(uint256)
func (_VooiPool *VooiPoolCaller) BalanceOf(opts *bind.CallOpts, account common.Address, id *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _VooiPool.contract.Call(opts, &out, "balanceOf", account, id)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address account, uint256 id) view returns(uint256)
func (_VooiPool *VooiPoolSession) BalanceOf(account common.Address, id *big.Int) (*big.Int, error) {
	return _VooiPool.Contract.BalanceOf(&_VooiPool.CallOpts, account, id)
}

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address account, uint256 id) view returns(uint256)
func (_VooiPool *VooiPoolCallerSession) BalanceOf(account common.Address, id *big.Int) (*big.Int, error) {
	return _VooiPool.Contract.BalanceOf(&_VooiPool.CallOpts, account, id)
}

// BalanceOfBatch is a free data retrieval call binding the contract method 0x4e1273f4.
//
// Solidity: function balanceOfBatch(address[] accounts, uint256[] ids) view returns(uint256[])
func (_VooiPool *VooiPoolCaller) BalanceOfBatch(opts *bind.CallOpts, accounts []common.Address, ids []*big.Int) ([]*big.Int, error) {
	var out []interface{}
	err := _VooiPool.contract.Call(opts, &out, "balanceOfBatch", accounts, ids)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// BalanceOfBatch is a free data retrieval call binding the contract method 0x4e1273f4.
//
// Solidity: function balanceOfBatch(address[] accounts, uint256[] ids) view returns(uint256[])
func (_VooiPool *VooiPoolSession) BalanceOfBatch(accounts []common.Address, ids []*big.Int) ([]*big.Int, error) {
	return _VooiPool.Contract.BalanceOfBatch(&_VooiPool.CallOpts, accounts, ids)
}

// BalanceOfBatch is a free data retrieval call binding the contract method 0x4e1273f4.
//
// Solidity: function balanceOfBatch(address[] accounts, uint256[] ids) view returns(uint256[])
func (_VooiPool *VooiPoolCallerSession) BalanceOfBatch(accounts []common.Address, ids []*big.Int) ([]*big.Int, error) {
	return _VooiPool.Contract.BalanceOfBatch(&_VooiPool.CallOpts, accounts, ids)
}

// Devaddr is a free data retrieval call binding the contract method 0xd49e77cd.
//
// Solidity: function devaddr() view returns(address)
func (_VooiPool *VooiPoolCaller) Devaddr(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VooiPool.contract.Call(opts, &out, "devaddr")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Devaddr is a free data retrieval call binding the contract method 0xd49e77cd.
//
// Solidity: function devaddr() view returns(address)
func (_VooiPool *VooiPoolSession) Devaddr() (common.Address, error) {
	return _VooiPool.Contract.Devaddr(&_VooiPool.CallOpts)
}

// Devaddr is a free data retrieval call binding the contract method 0xd49e77cd.
//
// Solidity: function devaddr() view returns(address)
func (_VooiPool *VooiPoolCallerSession) Devaddr() (common.Address, error) {
	return _VooiPool.Contract.Devaddr(&_VooiPool.CallOpts)
}

// FeeCollector is a free data retrieval call binding the contract method 0xc415b95c.
//
// Solidity: function feeCollector() view returns(address)
func (_VooiPool *VooiPoolCaller) FeeCollector(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VooiPool.contract.Call(opts, &out, "feeCollector")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FeeCollector is a free data retrieval call binding the contract method 0xc415b95c.
//
// Solidity: function feeCollector() view returns(address)
func (_VooiPool *VooiPoolSession) FeeCollector() (common.Address, error) {
	return _VooiPool.Contract.FeeCollector(&_VooiPool.CallOpts)
}

// FeeCollector is a free data retrieval call binding the contract method 0xc415b95c.
//
// Solidity: function feeCollector() view returns(address)
func (_VooiPool *VooiPoolCallerSession) FeeCollector() (common.Address, error) {
	return _VooiPool.Contract.FeeCollector(&_VooiPool.CallOpts)
}

// FeeTo is a free data retrieval call binding the contract method 0x017e7e58.
//
// Solidity: function feeTo() view returns(address)
func (_VooiPool *VooiPoolCaller) FeeTo(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VooiPool.contract.Call(opts, &out, "feeTo")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FeeTo is a free data retrieval call binding the contract method 0x017e7e58.
//
// Solidity: function feeTo() view returns(address)
func (_VooiPool *VooiPoolSession) FeeTo() (common.Address, error) {
	return _VooiPool.Contract.FeeTo(&_VooiPool.CallOpts)
}

// FeeTo is a free data retrieval call binding the contract method 0x017e7e58.
//
// Solidity: function feeTo() view returns(address)
func (_VooiPool *VooiPoolCallerSession) FeeTo() (common.Address, error) {
	return _VooiPool.Contract.FeeTo(&_VooiPool.CallOpts)
}

// GlobalEquilCovRatio is a free data retrieval call binding the contract method 0x8a2dfe09.
//
// Solidity: function globalEquilCovRatio() view returns(uint256 equilCovRatio, uint256 invariant)
func (_VooiPool *VooiPoolCaller) GlobalEquilCovRatio(opts *bind.CallOpts) (struct {
	EquilCovRatio *big.Int
	Invariant     *big.Int
}, error) {
	var out []interface{}
	err := _VooiPool.contract.Call(opts, &out, "globalEquilCovRatio")

	outstruct := new(struct {
		EquilCovRatio *big.Int
		Invariant     *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.EquilCovRatio = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Invariant = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GlobalEquilCovRatio is a free data retrieval call binding the contract method 0x8a2dfe09.
//
// Solidity: function globalEquilCovRatio() view returns(uint256 equilCovRatio, uint256 invariant)
func (_VooiPool *VooiPoolSession) GlobalEquilCovRatio() (struct {
	EquilCovRatio *big.Int
	Invariant     *big.Int
}, error) {
	return _VooiPool.Contract.GlobalEquilCovRatio(&_VooiPool.CallOpts)
}

// GlobalEquilCovRatio is a free data retrieval call binding the contract method 0x8a2dfe09.
//
// Solidity: function globalEquilCovRatio() view returns(uint256 equilCovRatio, uint256 invariant)
func (_VooiPool *VooiPoolCallerSession) GlobalEquilCovRatio() (struct {
	EquilCovRatio *big.Int
	Invariant     *big.Int
}, error) {
	return _VooiPool.Contract.GlobalEquilCovRatio(&_VooiPool.CallOpts)
}

// IndexToAsset is a free data retrieval call binding the contract method 0x9eeb6a22.
//
// Solidity: function indexToAsset(uint256 ) view returns(uint256 cash, uint256 liability, uint256 maxSupply, uint256 totalSupply, uint8 decimals, address token, bool active)
func (_VooiPool *VooiPoolCaller) IndexToAsset(opts *bind.CallOpts, arg0 *big.Int) (struct {
	Cash        *big.Int
	Liability   *big.Int
	MaxSupply   *big.Int
	TotalSupply *big.Int
	Decimals    uint8
	Token       common.Address
	Active      bool
}, error) {
	var out []interface{}
	err := _VooiPool.contract.Call(opts, &out, "indexToAsset", arg0)

	outstruct := new(struct {
		Cash        *big.Int
		Liability   *big.Int
		MaxSupply   *big.Int
		TotalSupply *big.Int
		Decimals    uint8
		Token       common.Address
		Active      bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Cash = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Liability = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.MaxSupply = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.TotalSupply = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.Decimals = *abi.ConvertType(out[4], new(uint8)).(*uint8)
	outstruct.Token = *abi.ConvertType(out[5], new(common.Address)).(*common.Address)
	outstruct.Active = *abi.ConvertType(out[6], new(bool)).(*bool)

	return *outstruct, err

}

// IndexToAsset is a free data retrieval call binding the contract method 0x9eeb6a22.
//
// Solidity: function indexToAsset(uint256 ) view returns(uint256 cash, uint256 liability, uint256 maxSupply, uint256 totalSupply, uint8 decimals, address token, bool active)
func (_VooiPool *VooiPoolSession) IndexToAsset(arg0 *big.Int) (struct {
	Cash        *big.Int
	Liability   *big.Int
	MaxSupply   *big.Int
	TotalSupply *big.Int
	Decimals    uint8
	Token       common.Address
	Active      bool
}, error) {
	return _VooiPool.Contract.IndexToAsset(&_VooiPool.CallOpts, arg0)
}

// IndexToAsset is a free data retrieval call binding the contract method 0x9eeb6a22.
//
// Solidity: function indexToAsset(uint256 ) view returns(uint256 cash, uint256 liability, uint256 maxSupply, uint256 totalSupply, uint8 decimals, address token, bool active)
func (_VooiPool *VooiPoolCallerSession) IndexToAsset(arg0 *big.Int) (struct {
	Cash        *big.Int
	Liability   *big.Int
	MaxSupply   *big.Int
	TotalSupply *big.Int
	Decimals    uint8
	Token       common.Address
	Active      bool
}, error) {
	return _VooiPool.Contract.IndexToAsset(&_VooiPool.CallOpts, arg0)
}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address account, address operator) view returns(bool)
func (_VooiPool *VooiPoolCaller) IsApprovedForAll(opts *bind.CallOpts, account common.Address, operator common.Address) (bool, error) {
	var out []interface{}
	err := _VooiPool.contract.Call(opts, &out, "isApprovedForAll", account, operator)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address account, address operator) view returns(bool)
func (_VooiPool *VooiPoolSession) IsApprovedForAll(account common.Address, operator common.Address) (bool, error) {
	return _VooiPool.Contract.IsApprovedForAll(&_VooiPool.CallOpts, account, operator)
}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address account, address operator) view returns(bool)
func (_VooiPool *VooiPoolCallerSession) IsApprovedForAll(account common.Address, operator common.Address) (bool, error) {
	return _VooiPool.Contract.IsApprovedForAll(&_VooiPool.CallOpts, account, operator)
}

// LastIndex is a free data retrieval call binding the contract method 0xf3f6f0d7.
//
// Solidity: function lastIndex() view returns(uint256)
func (_VooiPool *VooiPoolCaller) LastIndex(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VooiPool.contract.Call(opts, &out, "lastIndex")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LastIndex is a free data retrieval call binding the contract method 0xf3f6f0d7.
//
// Solidity: function lastIndex() view returns(uint256)
func (_VooiPool *VooiPoolSession) LastIndex() (*big.Int, error) {
	return _VooiPool.Contract.LastIndex(&_VooiPool.CallOpts)
}

// LastIndex is a free data retrieval call binding the contract method 0xf3f6f0d7.
//
// Solidity: function lastIndex() view returns(uint256)
func (_VooiPool *VooiPoolCallerSession) LastIndex() (*big.Int, error) {
	return _VooiPool.Contract.LastIndex(&_VooiPool.CallOpts)
}

// LpDividendRatio is a free data retrieval call binding the contract method 0x815bfd29.
//
// Solidity: function lpDividendRatio() view returns(uint256)
func (_VooiPool *VooiPoolCaller) LpDividendRatio(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VooiPool.contract.Call(opts, &out, "lpDividendRatio")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LpDividendRatio is a free data retrieval call binding the contract method 0x815bfd29.
//
// Solidity: function lpDividendRatio() view returns(uint256)
func (_VooiPool *VooiPoolSession) LpDividendRatio() (*big.Int, error) {
	return _VooiPool.Contract.LpDividendRatio(&_VooiPool.CallOpts)
}

// LpDividendRatio is a free data retrieval call binding the contract method 0x815bfd29.
//
// Solidity: function lpDividendRatio() view returns(uint256)
func (_VooiPool *VooiPoolCallerSession) LpDividendRatio() (*big.Int, error) {
	return _VooiPool.Contract.LpDividendRatio(&_VooiPool.CallOpts)
}

// LpFee is a free data retrieval call binding the contract method 0x704ce43e.
//
// Solidity: function lpFee() view returns(uint256)
func (_VooiPool *VooiPoolCaller) LpFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VooiPool.contract.Call(opts, &out, "lpFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LpFee is a free data retrieval call binding the contract method 0x704ce43e.
//
// Solidity: function lpFee() view returns(uint256)
func (_VooiPool *VooiPoolSession) LpFee() (*big.Int, error) {
	return _VooiPool.Contract.LpFee(&_VooiPool.CallOpts)
}

// LpFee is a free data retrieval call binding the contract method 0x704ce43e.
//
// Solidity: function lpFee() view returns(uint256)
func (_VooiPool *VooiPoolCallerSession) LpFee() (*big.Int, error) {
	return _VooiPool.Contract.LpFee(&_VooiPool.CallOpts)
}

// MintFeeThreshold is a free data retrieval call binding the contract method 0x5cfe092e.
//
// Solidity: function mintFeeThreshold() view returns(uint256)
func (_VooiPool *VooiPoolCaller) MintFeeThreshold(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VooiPool.contract.Call(opts, &out, "mintFeeThreshold")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MintFeeThreshold is a free data retrieval call binding the contract method 0x5cfe092e.
//
// Solidity: function mintFeeThreshold() view returns(uint256)
func (_VooiPool *VooiPoolSession) MintFeeThreshold() (*big.Int, error) {
	return _VooiPool.Contract.MintFeeThreshold(&_VooiPool.CallOpts)
}

// MintFeeThreshold is a free data retrieval call binding the contract method 0x5cfe092e.
//
// Solidity: function mintFeeThreshold() view returns(uint256)
func (_VooiPool *VooiPoolCallerSession) MintFeeThreshold() (*big.Int, error) {
	return _VooiPool.Contract.MintFeeThreshold(&_VooiPool.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VooiPool *VooiPoolCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VooiPool.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VooiPool *VooiPoolSession) Owner() (common.Address, error) {
	return _VooiPool.Contract.Owner(&_VooiPool.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VooiPool *VooiPoolCallerSession) Owner() (common.Address, error) {
	return _VooiPool.Contract.Owner(&_VooiPool.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_VooiPool *VooiPoolCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _VooiPool.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_VooiPool *VooiPoolSession) Paused() (bool, error) {
	return _VooiPool.Contract.Paused(&_VooiPool.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_VooiPool *VooiPoolCallerSession) Paused() (bool, error) {
	return _VooiPool.Contract.Paused(&_VooiPool.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_VooiPool *VooiPoolCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _VooiPool.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_VooiPool *VooiPoolSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _VooiPool.Contract.SupportsInterface(&_VooiPool.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_VooiPool *VooiPoolCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _VooiPool.Contract.SupportsInterface(&_VooiPool.CallOpts, interfaceId)
}

// Uri is a free data retrieval call binding the contract method 0x0e89341c.
//
// Solidity: function uri(uint256 ) view returns(string)
func (_VooiPool *VooiPoolCaller) Uri(opts *bind.CallOpts, arg0 *big.Int) (string, error) {
	var out []interface{}
	err := _VooiPool.contract.Call(opts, &out, "uri", arg0)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Uri is a free data retrieval call binding the contract method 0x0e89341c.
//
// Solidity: function uri(uint256 ) view returns(string)
func (_VooiPool *VooiPoolSession) Uri(arg0 *big.Int) (string, error) {
	return _VooiPool.Contract.Uri(&_VooiPool.CallOpts, arg0)
}

// Uri is a free data retrieval call binding the contract method 0x0e89341c.
//
// Solidity: function uri(uint256 ) view returns(string)
func (_VooiPool *VooiPoolCallerSession) Uri(arg0 *big.Int) (string, error) {
	return _VooiPool.Contract.Uri(&_VooiPool.CallOpts, arg0)
}

// AddAsset is a paid mutator transaction binding the contract method 0x36e5f0b0.
//
// Solidity: function addAsset(address _token, uint256 _maxSupply, uint8 _decimals) returns()
func (_VooiPool *VooiPoolTransactor) AddAsset(opts *bind.TransactOpts, _token common.Address, _maxSupply *big.Int, _decimals uint8) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "addAsset", _token, _maxSupply, _decimals)
}

// AddAsset is a paid mutator transaction binding the contract method 0x36e5f0b0.
//
// Solidity: function addAsset(address _token, uint256 _maxSupply, uint8 _decimals) returns()
func (_VooiPool *VooiPoolSession) AddAsset(_token common.Address, _maxSupply *big.Int, _decimals uint8) (*types.Transaction, error) {
	return _VooiPool.Contract.AddAsset(&_VooiPool.TransactOpts, _token, _maxSupply, _decimals)
}

// AddAsset is a paid mutator transaction binding the contract method 0x36e5f0b0.
//
// Solidity: function addAsset(address _token, uint256 _maxSupply, uint8 _decimals) returns()
func (_VooiPool *VooiPoolTransactorSession) AddAsset(_token common.Address, _maxSupply *big.Int, _decimals uint8) (*types.Transaction, error) {
	return _VooiPool.Contract.AddAsset(&_VooiPool.TransactOpts, _token, _maxSupply, _decimals)
}

// ChangeMaxSupply is a paid mutator transaction binding the contract method 0x265e7bde.
//
// Solidity: function changeMaxSupply(uint256 _tokenID, uint256 _newMaxSupply) returns()
func (_VooiPool *VooiPoolTransactor) ChangeMaxSupply(opts *bind.TransactOpts, _tokenID *big.Int, _newMaxSupply *big.Int) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "changeMaxSupply", _tokenID, _newMaxSupply)
}

// ChangeMaxSupply is a paid mutator transaction binding the contract method 0x265e7bde.
//
// Solidity: function changeMaxSupply(uint256 _tokenID, uint256 _newMaxSupply) returns()
func (_VooiPool *VooiPoolSession) ChangeMaxSupply(_tokenID *big.Int, _newMaxSupply *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.ChangeMaxSupply(&_VooiPool.TransactOpts, _tokenID, _newMaxSupply)
}

// ChangeMaxSupply is a paid mutator transaction binding the contract method 0x265e7bde.
//
// Solidity: function changeMaxSupply(uint256 _tokenID, uint256 _newMaxSupply) returns()
func (_VooiPool *VooiPoolTransactorSession) ChangeMaxSupply(_tokenID *big.Int, _newMaxSupply *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.ChangeMaxSupply(&_VooiPool.TransactOpts, _tokenID, _newMaxSupply)
}

// Deposit is a paid mutator transaction binding the contract method 0x5f4b9bde.
//
// Solidity: function deposit(uint256 _id, uint256 _amount, uint256 _minimumLiquidity, address _to, uint256 _deadline) returns(uint256 liquidity, uint256 fee)
func (_VooiPool *VooiPoolTransactor) Deposit(opts *bind.TransactOpts, _id *big.Int, _amount *big.Int, _minimumLiquidity *big.Int, _to common.Address, _deadline *big.Int) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "deposit", _id, _amount, _minimumLiquidity, _to, _deadline)
}

// Deposit is a paid mutator transaction binding the contract method 0x5f4b9bde.
//
// Solidity: function deposit(uint256 _id, uint256 _amount, uint256 _minimumLiquidity, address _to, uint256 _deadline) returns(uint256 liquidity, uint256 fee)
func (_VooiPool *VooiPoolSession) Deposit(_id *big.Int, _amount *big.Int, _minimumLiquidity *big.Int, _to common.Address, _deadline *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.Deposit(&_VooiPool.TransactOpts, _id, _amount, _minimumLiquidity, _to, _deadline)
}

// Deposit is a paid mutator transaction binding the contract method 0x5f4b9bde.
//
// Solidity: function deposit(uint256 _id, uint256 _amount, uint256 _minimumLiquidity, address _to, uint256 _deadline) returns(uint256 liquidity, uint256 fee)
func (_VooiPool *VooiPoolTransactorSession) Deposit(_id *big.Int, _amount *big.Int, _minimumLiquidity *big.Int, _to common.Address, _deadline *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.Deposit(&_VooiPool.TransactOpts, _id, _amount, _minimumLiquidity, _to, _deadline)
}

// Initialize is a paid mutator transaction binding the contract method 0xe4a30116.
//
// Solidity: function initialize(uint256 _a, uint256 _lpFee) returns()
func (_VooiPool *VooiPoolTransactor) Initialize(opts *bind.TransactOpts, _a *big.Int, _lpFee *big.Int) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "initialize", _a, _lpFee)
}

// Initialize is a paid mutator transaction binding the contract method 0xe4a30116.
//
// Solidity: function initialize(uint256 _a, uint256 _lpFee) returns()
func (_VooiPool *VooiPoolSession) Initialize(_a *big.Int, _lpFee *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.Initialize(&_VooiPool.TransactOpts, _a, _lpFee)
}

// Initialize is a paid mutator transaction binding the contract method 0xe4a30116.
//
// Solidity: function initialize(uint256 _a, uint256 _lpFee) returns()
func (_VooiPool *VooiPoolTransactorSession) Initialize(_a *big.Int, _lpFee *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.Initialize(&_VooiPool.TransactOpts, _a, _lpFee)
}

// MintFee is a paid mutator transaction binding the contract method 0x8a35ace3.
//
// Solidity: function mintFee(uint256 _id) returns()
func (_VooiPool *VooiPoolTransactor) MintFee(opts *bind.TransactOpts, _id *big.Int) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "mintFee", _id)
}

// MintFee is a paid mutator transaction binding the contract method 0x8a35ace3.
//
// Solidity: function mintFee(uint256 _id) returns()
func (_VooiPool *VooiPoolSession) MintFee(_id *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.MintFee(&_VooiPool.TransactOpts, _id)
}

// MintFee is a paid mutator transaction binding the contract method 0x8a35ace3.
//
// Solidity: function mintFee(uint256 _id) returns()
func (_VooiPool *VooiPoolTransactorSession) MintFee(_id *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.MintFee(&_VooiPool.TransactOpts, _id)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_VooiPool *VooiPoolTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_VooiPool *VooiPoolSession) Pause() (*types.Transaction, error) {
	return _VooiPool.Contract.Pause(&_VooiPool.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_VooiPool *VooiPoolTransactorSession) Pause() (*types.Transaction, error) {
	return _VooiPool.Contract.Pause(&_VooiPool.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_VooiPool *VooiPoolTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_VooiPool *VooiPoolSession) RenounceOwnership() (*types.Transaction, error) {
	return _VooiPool.Contract.RenounceOwnership(&_VooiPool.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_VooiPool *VooiPoolTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _VooiPool.Contract.RenounceOwnership(&_VooiPool.TransactOpts)
}

// SafeBatchTransferFrom is a paid mutator transaction binding the contract method 0x2eb2c2d6.
//
// Solidity: function safeBatchTransferFrom(address from, address to, uint256[] ids, uint256[] amounts, bytes data) returns()
func (_VooiPool *VooiPoolTransactor) SafeBatchTransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, ids []*big.Int, amounts []*big.Int, data []byte) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "safeBatchTransferFrom", from, to, ids, amounts, data)
}

// SafeBatchTransferFrom is a paid mutator transaction binding the contract method 0x2eb2c2d6.
//
// Solidity: function safeBatchTransferFrom(address from, address to, uint256[] ids, uint256[] amounts, bytes data) returns()
func (_VooiPool *VooiPoolSession) SafeBatchTransferFrom(from common.Address, to common.Address, ids []*big.Int, amounts []*big.Int, data []byte) (*types.Transaction, error) {
	return _VooiPool.Contract.SafeBatchTransferFrom(&_VooiPool.TransactOpts, from, to, ids, amounts, data)
}

// SafeBatchTransferFrom is a paid mutator transaction binding the contract method 0x2eb2c2d6.
//
// Solidity: function safeBatchTransferFrom(address from, address to, uint256[] ids, uint256[] amounts, bytes data) returns()
func (_VooiPool *VooiPoolTransactorSession) SafeBatchTransferFrom(from common.Address, to common.Address, ids []*big.Int, amounts []*big.Int, data []byte) (*types.Transaction, error) {
	return _VooiPool.Contract.SafeBatchTransferFrom(&_VooiPool.TransactOpts, from, to, ids, amounts, data)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0xf242432a.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 id, uint256 amount, bytes data) returns()
func (_VooiPool *VooiPoolTransactor) SafeTransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, id *big.Int, amount *big.Int, data []byte) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "safeTransferFrom", from, to, id, amount, data)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0xf242432a.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 id, uint256 amount, bytes data) returns()
func (_VooiPool *VooiPoolSession) SafeTransferFrom(from common.Address, to common.Address, id *big.Int, amount *big.Int, data []byte) (*types.Transaction, error) {
	return _VooiPool.Contract.SafeTransferFrom(&_VooiPool.TransactOpts, from, to, id, amount, data)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0xf242432a.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 id, uint256 amount, bytes data) returns()
func (_VooiPool *VooiPoolTransactorSession) SafeTransferFrom(from common.Address, to common.Address, id *big.Int, amount *big.Int, data []byte) (*types.Transaction, error) {
	return _VooiPool.Contract.SafeTransferFrom(&_VooiPool.TransactOpts, from, to, id, amount, data)
}

// SetA is a paid mutator transaction binding the contract method 0xee919d50.
//
// Solidity: function setA(uint256 _newA) returns()
func (_VooiPool *VooiPoolTransactor) SetA(opts *bind.TransactOpts, _newA *big.Int) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "setA", _newA)
}

// SetA is a paid mutator transaction binding the contract method 0xee919d50.
//
// Solidity: function setA(uint256 _newA) returns()
func (_VooiPool *VooiPoolSession) SetA(_newA *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.SetA(&_VooiPool.TransactOpts, _newA)
}

// SetA is a paid mutator transaction binding the contract method 0xee919d50.
//
// Solidity: function setA(uint256 _newA) returns()
func (_VooiPool *VooiPoolTransactorSession) SetA(_newA *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.SetA(&_VooiPool.TransactOpts, _newA)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_VooiPool *VooiPoolTransactor) SetApprovalForAll(opts *bind.TransactOpts, operator common.Address, approved bool) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "setApprovalForAll", operator, approved)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_VooiPool *VooiPoolSession) SetApprovalForAll(operator common.Address, approved bool) (*types.Transaction, error) {
	return _VooiPool.Contract.SetApprovalForAll(&_VooiPool.TransactOpts, operator, approved)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_VooiPool *VooiPoolTransactorSession) SetApprovalForAll(operator common.Address, approved bool) (*types.Transaction, error) {
	return _VooiPool.Contract.SetApprovalForAll(&_VooiPool.TransactOpts, operator, approved)
}

// SetAssetStatus is a paid mutator transaction binding the contract method 0x24e75ca0.
//
// Solidity: function setAssetStatus(uint256 _id, bool _active) returns()
func (_VooiPool *VooiPoolTransactor) SetAssetStatus(opts *bind.TransactOpts, _id *big.Int, _active bool) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "setAssetStatus", _id, _active)
}

// SetAssetStatus is a paid mutator transaction binding the contract method 0x24e75ca0.
//
// Solidity: function setAssetStatus(uint256 _id, bool _active) returns()
func (_VooiPool *VooiPoolSession) SetAssetStatus(_id *big.Int, _active bool) (*types.Transaction, error) {
	return _VooiPool.Contract.SetAssetStatus(&_VooiPool.TransactOpts, _id, _active)
}

// SetAssetStatus is a paid mutator transaction binding the contract method 0x24e75ca0.
//
// Solidity: function setAssetStatus(uint256 _id, bool _active) returns()
func (_VooiPool *VooiPoolTransactorSession) SetAssetStatus(_id *big.Int, _active bool) (*types.Transaction, error) {
	return _VooiPool.Contract.SetAssetStatus(&_VooiPool.TransactOpts, _id, _active)
}

// SetFeeCollectorAddress is a paid mutator transaction binding the contract method 0x7d6ba5b3.
//
// Solidity: function setFeeCollectorAddress(address _newFeeCollector) returns()
func (_VooiPool *VooiPoolTransactor) SetFeeCollectorAddress(opts *bind.TransactOpts, _newFeeCollector common.Address) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "setFeeCollectorAddress", _newFeeCollector)
}

// SetFeeCollectorAddress is a paid mutator transaction binding the contract method 0x7d6ba5b3.
//
// Solidity: function setFeeCollectorAddress(address _newFeeCollector) returns()
func (_VooiPool *VooiPoolSession) SetFeeCollectorAddress(_newFeeCollector common.Address) (*types.Transaction, error) {
	return _VooiPool.Contract.SetFeeCollectorAddress(&_VooiPool.TransactOpts, _newFeeCollector)
}

// SetFeeCollectorAddress is a paid mutator transaction binding the contract method 0x7d6ba5b3.
//
// Solidity: function setFeeCollectorAddress(address _newFeeCollector) returns()
func (_VooiPool *VooiPoolTransactorSession) SetFeeCollectorAddress(_newFeeCollector common.Address) (*types.Transaction, error) {
	return _VooiPool.Contract.SetFeeCollectorAddress(&_VooiPool.TransactOpts, _newFeeCollector)
}

// SetFeeRatio is a paid mutator transaction binding the contract method 0x19f4ff2f.
//
// Solidity: function setFeeRatio(uint256 _newLpDividendRatio) returns()
func (_VooiPool *VooiPoolTransactor) SetFeeRatio(opts *bind.TransactOpts, _newLpDividendRatio *big.Int) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "setFeeRatio", _newLpDividendRatio)
}

// SetFeeRatio is a paid mutator transaction binding the contract method 0x19f4ff2f.
//
// Solidity: function setFeeRatio(uint256 _newLpDividendRatio) returns()
func (_VooiPool *VooiPoolSession) SetFeeRatio(_newLpDividendRatio *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.SetFeeRatio(&_VooiPool.TransactOpts, _newLpDividendRatio)
}

// SetFeeRatio is a paid mutator transaction binding the contract method 0x19f4ff2f.
//
// Solidity: function setFeeRatio(uint256 _newLpDividendRatio) returns()
func (_VooiPool *VooiPoolTransactorSession) SetFeeRatio(_newLpDividendRatio *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.SetFeeRatio(&_VooiPool.TransactOpts, _newLpDividendRatio)
}

// SetFeeTo is a paid mutator transaction binding the contract method 0xf46901ed.
//
// Solidity: function setFeeTo(address _newFeeTo) returns()
func (_VooiPool *VooiPoolTransactor) SetFeeTo(opts *bind.TransactOpts, _newFeeTo common.Address) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "setFeeTo", _newFeeTo)
}

// SetFeeTo is a paid mutator transaction binding the contract method 0xf46901ed.
//
// Solidity: function setFeeTo(address _newFeeTo) returns()
func (_VooiPool *VooiPoolSession) SetFeeTo(_newFeeTo common.Address) (*types.Transaction, error) {
	return _VooiPool.Contract.SetFeeTo(&_VooiPool.TransactOpts, _newFeeTo)
}

// SetFeeTo is a paid mutator transaction binding the contract method 0xf46901ed.
//
// Solidity: function setFeeTo(address _newFeeTo) returns()
func (_VooiPool *VooiPoolTransactorSession) SetFeeTo(_newFeeTo common.Address) (*types.Transaction, error) {
	return _VooiPool.Contract.SetFeeTo(&_VooiPool.TransactOpts, _newFeeTo)
}

// SetLPFee is a paid mutator transaction binding the contract method 0x53cb6a5e.
//
// Solidity: function setLPFee(uint256 _newLpFee) returns()
func (_VooiPool *VooiPoolTransactor) SetLPFee(opts *bind.TransactOpts, _newLpFee *big.Int) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "setLPFee", _newLpFee)
}

// SetLPFee is a paid mutator transaction binding the contract method 0x53cb6a5e.
//
// Solidity: function setLPFee(uint256 _newLpFee) returns()
func (_VooiPool *VooiPoolSession) SetLPFee(_newLpFee *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.SetLPFee(&_VooiPool.TransactOpts, _newLpFee)
}

// SetLPFee is a paid mutator transaction binding the contract method 0x53cb6a5e.
//
// Solidity: function setLPFee(uint256 _newLpFee) returns()
func (_VooiPool *VooiPoolTransactorSession) SetLPFee(_newLpFee *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.SetLPFee(&_VooiPool.TransactOpts, _newLpFee)
}

// SetMintFeeThreshold is a paid mutator transaction binding the contract method 0xd043c565.
//
// Solidity: function setMintFeeThreshold(uint256 _newMintFeeThreshold) returns()
func (_VooiPool *VooiPoolTransactor) SetMintFeeThreshold(opts *bind.TransactOpts, _newMintFeeThreshold *big.Int) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "setMintFeeThreshold", _newMintFeeThreshold)
}

// SetMintFeeThreshold is a paid mutator transaction binding the contract method 0xd043c565.
//
// Solidity: function setMintFeeThreshold(uint256 _newMintFeeThreshold) returns()
func (_VooiPool *VooiPoolSession) SetMintFeeThreshold(_newMintFeeThreshold *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.SetMintFeeThreshold(&_VooiPool.TransactOpts, _newMintFeeThreshold)
}

// SetMintFeeThreshold is a paid mutator transaction binding the contract method 0xd043c565.
//
// Solidity: function setMintFeeThreshold(uint256 _newMintFeeThreshold) returns()
func (_VooiPool *VooiPoolTransactorSession) SetMintFeeThreshold(_newMintFeeThreshold *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.SetMintFeeThreshold(&_VooiPool.TransactOpts, _newMintFeeThreshold)
}

// SpreadAccumulatedError is a paid mutator transaction binding the contract method 0x8c9a4bb8.
//
// Solidity: function spreadAccumulatedError(uint256 _id, uint256 _amount) returns()
func (_VooiPool *VooiPoolTransactor) SpreadAccumulatedError(opts *bind.TransactOpts, _id *big.Int, _amount *big.Int) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "spreadAccumulatedError", _id, _amount)
}

// SpreadAccumulatedError is a paid mutator transaction binding the contract method 0x8c9a4bb8.
//
// Solidity: function spreadAccumulatedError(uint256 _id, uint256 _amount) returns()
func (_VooiPool *VooiPoolSession) SpreadAccumulatedError(_id *big.Int, _amount *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.SpreadAccumulatedError(&_VooiPool.TransactOpts, _id, _amount)
}

// SpreadAccumulatedError is a paid mutator transaction binding the contract method 0x8c9a4bb8.
//
// Solidity: function spreadAccumulatedError(uint256 _id, uint256 _amount) returns()
func (_VooiPool *VooiPoolTransactorSession) SpreadAccumulatedError(_id *big.Int, _amount *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.SpreadAccumulatedError(&_VooiPool.TransactOpts, _id, _amount)
}

// Swap is a paid mutator transaction binding the contract method 0x8f6bdeaa.
//
// Solidity: function swap(uint256 _fromID, uint256 _toID, uint256 _fromAmount, uint256 _minToAmount, address _to, uint256 _deadline) returns(uint256 actualToAmount, uint256 lpFeeAmount)
func (_VooiPool *VooiPoolTransactor) Swap(opts *bind.TransactOpts, _fromID *big.Int, _toID *big.Int, _fromAmount *big.Int, _minToAmount *big.Int, _to common.Address, _deadline *big.Int) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "swap", _fromID, _toID, _fromAmount, _minToAmount, _to, _deadline)
}

// Swap is a paid mutator transaction binding the contract method 0x8f6bdeaa.
//
// Solidity: function swap(uint256 _fromID, uint256 _toID, uint256 _fromAmount, uint256 _minToAmount, address _to, uint256 _deadline) returns(uint256 actualToAmount, uint256 lpFeeAmount)
func (_VooiPool *VooiPoolSession) Swap(_fromID *big.Int, _toID *big.Int, _fromAmount *big.Int, _minToAmount *big.Int, _to common.Address, _deadline *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.Swap(&_VooiPool.TransactOpts, _fromID, _toID, _fromAmount, _minToAmount, _to, _deadline)
}

// Swap is a paid mutator transaction binding the contract method 0x8f6bdeaa.
//
// Solidity: function swap(uint256 _fromID, uint256 _toID, uint256 _fromAmount, uint256 _minToAmount, address _to, uint256 _deadline) returns(uint256 actualToAmount, uint256 lpFeeAmount)
func (_VooiPool *VooiPoolTransactorSession) Swap(_fromID *big.Int, _toID *big.Int, _fromAmount *big.Int, _minToAmount *big.Int, _to common.Address, _deadline *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.Swap(&_VooiPool.TransactOpts, _fromID, _toID, _fromAmount, _minToAmount, _to, _deadline)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VooiPool *VooiPoolTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VooiPool *VooiPoolSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _VooiPool.Contract.TransferOwnership(&_VooiPool.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VooiPool *VooiPoolTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _VooiPool.Contract.TransferOwnership(&_VooiPool.TransactOpts, newOwner)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_VooiPool *VooiPoolTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_VooiPool *VooiPoolSession) Unpause() (*types.Transaction, error) {
	return _VooiPool.Contract.Unpause(&_VooiPool.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_VooiPool *VooiPoolTransactorSession) Unpause() (*types.Transaction, error) {
	return _VooiPool.Contract.Unpause(&_VooiPool.TransactOpts)
}

// Withdraw is a paid mutator transaction binding the contract method 0x4422a8dd.
//
// Solidity: function withdraw(uint256 _id, uint256 _liquidity, uint256 _minAmount, address _to, uint256 _deadline) returns(uint256 amount, uint256 fee)
func (_VooiPool *VooiPoolTransactor) Withdraw(opts *bind.TransactOpts, _id *big.Int, _liquidity *big.Int, _minAmount *big.Int, _to common.Address, _deadline *big.Int) (*types.Transaction, error) {
	return _VooiPool.contract.Transact(opts, "withdraw", _id, _liquidity, _minAmount, _to, _deadline)
}

// Withdraw is a paid mutator transaction binding the contract method 0x4422a8dd.
//
// Solidity: function withdraw(uint256 _id, uint256 _liquidity, uint256 _minAmount, address _to, uint256 _deadline) returns(uint256 amount, uint256 fee)
func (_VooiPool *VooiPoolSession) Withdraw(_id *big.Int, _liquidity *big.Int, _minAmount *big.Int, _to common.Address, _deadline *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.Withdraw(&_VooiPool.TransactOpts, _id, _liquidity, _minAmount, _to, _deadline)
}

// Withdraw is a paid mutator transaction binding the contract method 0x4422a8dd.
//
// Solidity: function withdraw(uint256 _id, uint256 _liquidity, uint256 _minAmount, address _to, uint256 _deadline) returns(uint256 amount, uint256 fee)
func (_VooiPool *VooiPoolTransactorSession) Withdraw(_id *big.Int, _liquidity *big.Int, _minAmount *big.Int, _to common.Address, _deadline *big.Int) (*types.Transaction, error) {
	return _VooiPool.Contract.Withdraw(&_VooiPool.TransactOpts, _id, _liquidity, _minAmount, _to, _deadline)
}

// VooiPoolApprovalForAllIterator is returned from FilterApprovalForAll and is used to iterate over the raw logs and unpacked data for ApprovalForAll events raised by the VooiPool contract.
type VooiPoolApprovalForAllIterator struct {
	Event *VooiPoolApprovalForAll // Event containing the contract specifics and raw log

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
func (it *VooiPoolApprovalForAllIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolApprovalForAll)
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
		it.Event = new(VooiPoolApprovalForAll)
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
func (it *VooiPoolApprovalForAllIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolApprovalForAllIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolApprovalForAll represents a ApprovalForAll event raised by the VooiPool contract.
type VooiPoolApprovalForAll struct {
	Account  common.Address
	Operator common.Address
	Approved bool
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterApprovalForAll is a free log retrieval operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed account, address indexed operator, bool approved)
func (_VooiPool *VooiPoolFilterer) FilterApprovalForAll(opts *bind.FilterOpts, account []common.Address, operator []common.Address) (*VooiPoolApprovalForAllIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "ApprovalForAll", accountRule, operatorRule)
	if err != nil {
		return nil, err
	}
	return &VooiPoolApprovalForAllIterator{contract: _VooiPool.contract, event: "ApprovalForAll", logs: logs, sub: sub}, nil
}

// WatchApprovalForAll is a free log subscription operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed account, address indexed operator, bool approved)
func (_VooiPool *VooiPoolFilterer) WatchApprovalForAll(opts *bind.WatchOpts, sink chan<- *VooiPoolApprovalForAll, account []common.Address, operator []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "ApprovalForAll", accountRule, operatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolApprovalForAll)
				if err := _VooiPool.contract.UnpackLog(event, "ApprovalForAll", log); err != nil {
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
func (_VooiPool *VooiPoolFilterer) ParseApprovalForAll(log types.Log) (*VooiPoolApprovalForAll, error) {
	event := new(VooiPoolApprovalForAll)
	if err := _VooiPool.contract.UnpackLog(event, "ApprovalForAll", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VooiPoolAssetAddedIterator is returned from FilterAssetAdded and is used to iterate over the raw logs and unpacked data for AssetAdded events raised by the VooiPool contract.
type VooiPoolAssetAddedIterator struct {
	Event *VooiPoolAssetAdded // Event containing the contract specifics and raw log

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
func (it *VooiPoolAssetAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolAssetAdded)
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
		it.Event = new(VooiPoolAssetAdded)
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
func (it *VooiPoolAssetAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolAssetAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolAssetAdded represents a AssetAdded event raised by the VooiPool contract.
type VooiPoolAssetAdded struct {
	Token common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterAssetAdded is a free log retrieval operation binding the contract event 0x0e3c58ebfb2e7465fbb1c32e6b4f40c3c4f5ca77e8218a386aff8617831260d7.
//
// Solidity: event AssetAdded(address indexed token)
func (_VooiPool *VooiPoolFilterer) FilterAssetAdded(opts *bind.FilterOpts, token []common.Address) (*VooiPoolAssetAddedIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "AssetAdded", tokenRule)
	if err != nil {
		return nil, err
	}
	return &VooiPoolAssetAddedIterator{contract: _VooiPool.contract, event: "AssetAdded", logs: logs, sub: sub}, nil
}

// WatchAssetAdded is a free log subscription operation binding the contract event 0x0e3c58ebfb2e7465fbb1c32e6b4f40c3c4f5ca77e8218a386aff8617831260d7.
//
// Solidity: event AssetAdded(address indexed token)
func (_VooiPool *VooiPoolFilterer) WatchAssetAdded(opts *bind.WatchOpts, sink chan<- *VooiPoolAssetAdded, token []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "AssetAdded", tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolAssetAdded)
				if err := _VooiPool.contract.UnpackLog(event, "AssetAdded", log); err != nil {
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

// ParseAssetAdded is a log parse operation binding the contract event 0x0e3c58ebfb2e7465fbb1c32e6b4f40c3c4f5ca77e8218a386aff8617831260d7.
//
// Solidity: event AssetAdded(address indexed token)
func (_VooiPool *VooiPoolFilterer) ParseAssetAdded(log types.Log) (*VooiPoolAssetAdded, error) {
	event := new(VooiPoolAssetAdded)
	if err := _VooiPool.contract.UnpackLog(event, "AssetAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VooiPoolAssetStatusChangedIterator is returned from FilterAssetStatusChanged and is used to iterate over the raw logs and unpacked data for AssetStatusChanged events raised by the VooiPool contract.
type VooiPoolAssetStatusChangedIterator struct {
	Event *VooiPoolAssetStatusChanged // Event containing the contract specifics and raw log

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
func (it *VooiPoolAssetStatusChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolAssetStatusChanged)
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
		it.Event = new(VooiPoolAssetStatusChanged)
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
func (it *VooiPoolAssetStatusChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolAssetStatusChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolAssetStatusChanged represents a AssetStatusChanged event raised by the VooiPool contract.
type VooiPoolAssetStatusChanged struct {
	Token  common.Address
	Status bool
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterAssetStatusChanged is a free log retrieval operation binding the contract event 0x409295ac74e8693e50d9c1104ed31735b01ce0bbb0772e2fc4392180993c8a94.
//
// Solidity: event AssetStatusChanged(address indexed token, bool indexed status)
func (_VooiPool *VooiPoolFilterer) FilterAssetStatusChanged(opts *bind.FilterOpts, token []common.Address, status []bool) (*VooiPoolAssetStatusChangedIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var statusRule []interface{}
	for _, statusItem := range status {
		statusRule = append(statusRule, statusItem)
	}

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "AssetStatusChanged", tokenRule, statusRule)
	if err != nil {
		return nil, err
	}
	return &VooiPoolAssetStatusChangedIterator{contract: _VooiPool.contract, event: "AssetStatusChanged", logs: logs, sub: sub}, nil
}

// WatchAssetStatusChanged is a free log subscription operation binding the contract event 0x409295ac74e8693e50d9c1104ed31735b01ce0bbb0772e2fc4392180993c8a94.
//
// Solidity: event AssetStatusChanged(address indexed token, bool indexed status)
func (_VooiPool *VooiPoolFilterer) WatchAssetStatusChanged(opts *bind.WatchOpts, sink chan<- *VooiPoolAssetStatusChanged, token []common.Address, status []bool) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var statusRule []interface{}
	for _, statusItem := range status {
		statusRule = append(statusRule, statusItem)
	}

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "AssetStatusChanged", tokenRule, statusRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolAssetStatusChanged)
				if err := _VooiPool.contract.UnpackLog(event, "AssetStatusChanged", log); err != nil {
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

// ParseAssetStatusChanged is a log parse operation binding the contract event 0x409295ac74e8693e50d9c1104ed31735b01ce0bbb0772e2fc4392180993c8a94.
//
// Solidity: event AssetStatusChanged(address indexed token, bool indexed status)
func (_VooiPool *VooiPoolFilterer) ParseAssetStatusChanged(log types.Log) (*VooiPoolAssetStatusChanged, error) {
	event := new(VooiPoolAssetStatusChanged)
	if err := _VooiPool.contract.UnpackLog(event, "AssetStatusChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VooiPoolDepositIterator is returned from FilterDeposit and is used to iterate over the raw logs and unpacked data for Deposit events raised by the VooiPool contract.
type VooiPoolDepositIterator struct {
	Event *VooiPoolDeposit // Event containing the contract specifics and raw log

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
func (it *VooiPoolDepositIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolDeposit)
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
		it.Event = new(VooiPoolDeposit)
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
func (it *VooiPoolDepositIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolDepositIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolDeposit represents a Deposit event raised by the VooiPool contract.
type VooiPoolDeposit struct {
	Sender    common.Address
	Token     common.Address
	Amount    *big.Int
	Liquidity *big.Int
	To        common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterDeposit is a free log retrieval operation binding the contract event 0xf5dd9317b9e63ac316ce44acc85f670b54b339cfa3e9076e1dd55065b922314b.
//
// Solidity: event Deposit(address indexed sender, address indexed token, uint256 amount, uint256 liquidity, address indexed to)
func (_VooiPool *VooiPoolFilterer) FilterDeposit(opts *bind.FilterOpts, sender []common.Address, token []common.Address, to []common.Address) (*VooiPoolDepositIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "Deposit", senderRule, tokenRule, toRule)
	if err != nil {
		return nil, err
	}
	return &VooiPoolDepositIterator{contract: _VooiPool.contract, event: "Deposit", logs: logs, sub: sub}, nil
}

// WatchDeposit is a free log subscription operation binding the contract event 0xf5dd9317b9e63ac316ce44acc85f670b54b339cfa3e9076e1dd55065b922314b.
//
// Solidity: event Deposit(address indexed sender, address indexed token, uint256 amount, uint256 liquidity, address indexed to)
func (_VooiPool *VooiPoolFilterer) WatchDeposit(opts *bind.WatchOpts, sink chan<- *VooiPoolDeposit, sender []common.Address, token []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "Deposit", senderRule, tokenRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolDeposit)
				if err := _VooiPool.contract.UnpackLog(event, "Deposit", log); err != nil {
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

// ParseDeposit is a log parse operation binding the contract event 0xf5dd9317b9e63ac316ce44acc85f670b54b339cfa3e9076e1dd55065b922314b.
//
// Solidity: event Deposit(address indexed sender, address indexed token, uint256 amount, uint256 liquidity, address indexed to)
func (_VooiPool *VooiPoolFilterer) ParseDeposit(log types.Log) (*VooiPoolDeposit, error) {
	event := new(VooiPoolDeposit)
	if err := _VooiPool.contract.UnpackLog(event, "Deposit", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VooiPoolFillPoolIterator is returned from FilterFillPool and is used to iterate over the raw logs and unpacked data for FillPool events raised by the VooiPool contract.
type VooiPoolFillPoolIterator struct {
	Event *VooiPoolFillPool // Event containing the contract specifics and raw log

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
func (it *VooiPoolFillPoolIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolFillPool)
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
		it.Event = new(VooiPoolFillPool)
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
func (it *VooiPoolFillPoolIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolFillPoolIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolFillPool represents a FillPool event raised by the VooiPool contract.
type VooiPoolFillPool struct {
	Token  common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterFillPool is a free log retrieval operation binding the contract event 0x4941e18a2bcbb0f9fa0081238f26793a8ad8c202b913ae8bf5f7e523f68ff137.
//
// Solidity: event FillPool(address indexed token, uint256 amount)
func (_VooiPool *VooiPoolFilterer) FilterFillPool(opts *bind.FilterOpts, token []common.Address) (*VooiPoolFillPoolIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "FillPool", tokenRule)
	if err != nil {
		return nil, err
	}
	return &VooiPoolFillPoolIterator{contract: _VooiPool.contract, event: "FillPool", logs: logs, sub: sub}, nil
}

// WatchFillPool is a free log subscription operation binding the contract event 0x4941e18a2bcbb0f9fa0081238f26793a8ad8c202b913ae8bf5f7e523f68ff137.
//
// Solidity: event FillPool(address indexed token, uint256 amount)
func (_VooiPool *VooiPoolFilterer) WatchFillPool(opts *bind.WatchOpts, sink chan<- *VooiPoolFillPool, token []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "FillPool", tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolFillPool)
				if err := _VooiPool.contract.UnpackLog(event, "FillPool", log); err != nil {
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

// ParseFillPool is a log parse operation binding the contract event 0x4941e18a2bcbb0f9fa0081238f26793a8ad8c202b913ae8bf5f7e523f68ff137.
//
// Solidity: event FillPool(address indexed token, uint256 amount)
func (_VooiPool *VooiPoolFilterer) ParseFillPool(log types.Log) (*VooiPoolFillPool, error) {
	event := new(VooiPoolFillPool)
	if err := _VooiPool.contract.UnpackLog(event, "FillPool", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VooiPoolInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the VooiPool contract.
type VooiPoolInitializedIterator struct {
	Event *VooiPoolInitialized // Event containing the contract specifics and raw log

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
func (it *VooiPoolInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolInitialized)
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
		it.Event = new(VooiPoolInitialized)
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
func (it *VooiPoolInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolInitialized represents a Initialized event raised by the VooiPool contract.
type VooiPoolInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_VooiPool *VooiPoolFilterer) FilterInitialized(opts *bind.FilterOpts) (*VooiPoolInitializedIterator, error) {

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &VooiPoolInitializedIterator{contract: _VooiPool.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_VooiPool *VooiPoolFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *VooiPoolInitialized) (event.Subscription, error) {

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolInitialized)
				if err := _VooiPool.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_VooiPool *VooiPoolFilterer) ParseInitialized(log types.Log) (*VooiPoolInitialized, error) {
	event := new(VooiPoolInitialized)
	if err := _VooiPool.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VooiPoolNewAIterator is returned from FilterNewA and is used to iterate over the raw logs and unpacked data for NewA events raised by the VooiPool contract.
type VooiPoolNewAIterator struct {
	Event *VooiPoolNewA // Event containing the contract specifics and raw log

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
func (it *VooiPoolNewAIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolNewA)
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
		it.Event = new(VooiPoolNewA)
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
func (it *VooiPoolNewAIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolNewAIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolNewA represents a NewA event raised by the VooiPool contract.
type VooiPoolNewA struct {
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterNewA is a free log retrieval operation binding the contract event 0x3f4ccc115548cf9126e487dcdf7c805dbb3578de78180051ace88afa59675e9c.
//
// Solidity: event NewA(uint256 value)
func (_VooiPool *VooiPoolFilterer) FilterNewA(opts *bind.FilterOpts) (*VooiPoolNewAIterator, error) {

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "NewA")
	if err != nil {
		return nil, err
	}
	return &VooiPoolNewAIterator{contract: _VooiPool.contract, event: "NewA", logs: logs, sub: sub}, nil
}

// WatchNewA is a free log subscription operation binding the contract event 0x3f4ccc115548cf9126e487dcdf7c805dbb3578de78180051ace88afa59675e9c.
//
// Solidity: event NewA(uint256 value)
func (_VooiPool *VooiPoolFilterer) WatchNewA(opts *bind.WatchOpts, sink chan<- *VooiPoolNewA) (event.Subscription, error) {

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "NewA")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolNewA)
				if err := _VooiPool.contract.UnpackLog(event, "NewA", log); err != nil {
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

// ParseNewA is a log parse operation binding the contract event 0x3f4ccc115548cf9126e487dcdf7c805dbb3578de78180051ace88afa59675e9c.
//
// Solidity: event NewA(uint256 value)
func (_VooiPool *VooiPoolFilterer) ParseNewA(log types.Log) (*VooiPoolNewA, error) {
	event := new(VooiPoolNewA)
	if err := _VooiPool.contract.UnpackLog(event, "NewA", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VooiPoolNewFeeIterator is returned from FilterNewFee and is used to iterate over the raw logs and unpacked data for NewFee events raised by the VooiPool contract.
type VooiPoolNewFeeIterator struct {
	Event *VooiPoolNewFee // Event containing the contract specifics and raw log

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
func (it *VooiPoolNewFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolNewFee)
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
		it.Event = new(VooiPoolNewFee)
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
func (it *VooiPoolNewFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolNewFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolNewFee represents a NewFee event raised by the VooiPool contract.
type VooiPoolNewFee struct {
	LpDividendRatio *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterNewFee is a free log retrieval operation binding the contract event 0x63fe946ed58429ac3c5e64d4356ff92c26d7fa1e73586515df8ba9f059ab54a5.
//
// Solidity: event NewFee(uint256 lpDividendRatio)
func (_VooiPool *VooiPoolFilterer) FilterNewFee(opts *bind.FilterOpts) (*VooiPoolNewFeeIterator, error) {

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "NewFee")
	if err != nil {
		return nil, err
	}
	return &VooiPoolNewFeeIterator{contract: _VooiPool.contract, event: "NewFee", logs: logs, sub: sub}, nil
}

// WatchNewFee is a free log subscription operation binding the contract event 0x63fe946ed58429ac3c5e64d4356ff92c26d7fa1e73586515df8ba9f059ab54a5.
//
// Solidity: event NewFee(uint256 lpDividendRatio)
func (_VooiPool *VooiPoolFilterer) WatchNewFee(opts *bind.WatchOpts, sink chan<- *VooiPoolNewFee) (event.Subscription, error) {

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "NewFee")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolNewFee)
				if err := _VooiPool.contract.UnpackLog(event, "NewFee", log); err != nil {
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

// ParseNewFee is a log parse operation binding the contract event 0x63fe946ed58429ac3c5e64d4356ff92c26d7fa1e73586515df8ba9f059ab54a5.
//
// Solidity: event NewFee(uint256 lpDividendRatio)
func (_VooiPool *VooiPoolFilterer) ParseNewFee(log types.Log) (*VooiPoolNewFee, error) {
	event := new(VooiPoolNewFee)
	if err := _VooiPool.contract.UnpackLog(event, "NewFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VooiPoolNewFeeCollectorIterator is returned from FilterNewFeeCollector and is used to iterate over the raw logs and unpacked data for NewFeeCollector events raised by the VooiPool contract.
type VooiPoolNewFeeCollectorIterator struct {
	Event *VooiPoolNewFeeCollector // Event containing the contract specifics and raw log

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
func (it *VooiPoolNewFeeCollectorIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolNewFeeCollector)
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
		it.Event = new(VooiPoolNewFeeCollector)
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
func (it *VooiPoolNewFeeCollectorIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolNewFeeCollectorIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolNewFeeCollector represents a NewFeeCollector event raised by the VooiPool contract.
type VooiPoolNewFeeCollector struct {
	NewVeSIS common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterNewFeeCollector is a free log retrieval operation binding the contract event 0x5b3a6d9c65a2724eb803a0a5c54acff6e6805eaa888cf4609baad4266c06fa90.
//
// Solidity: event NewFeeCollector(address indexed newVeSIS)
func (_VooiPool *VooiPoolFilterer) FilterNewFeeCollector(opts *bind.FilterOpts, newVeSIS []common.Address) (*VooiPoolNewFeeCollectorIterator, error) {

	var newVeSISRule []interface{}
	for _, newVeSISItem := range newVeSIS {
		newVeSISRule = append(newVeSISRule, newVeSISItem)
	}

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "NewFeeCollector", newVeSISRule)
	if err != nil {
		return nil, err
	}
	return &VooiPoolNewFeeCollectorIterator{contract: _VooiPool.contract, event: "NewFeeCollector", logs: logs, sub: sub}, nil
}

// WatchNewFeeCollector is a free log subscription operation binding the contract event 0x5b3a6d9c65a2724eb803a0a5c54acff6e6805eaa888cf4609baad4266c06fa90.
//
// Solidity: event NewFeeCollector(address indexed newVeSIS)
func (_VooiPool *VooiPoolFilterer) WatchNewFeeCollector(opts *bind.WatchOpts, sink chan<- *VooiPoolNewFeeCollector, newVeSIS []common.Address) (event.Subscription, error) {

	var newVeSISRule []interface{}
	for _, newVeSISItem := range newVeSIS {
		newVeSISRule = append(newVeSISRule, newVeSISItem)
	}

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "NewFeeCollector", newVeSISRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolNewFeeCollector)
				if err := _VooiPool.contract.UnpackLog(event, "NewFeeCollector", log); err != nil {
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

// ParseNewFeeCollector is a log parse operation binding the contract event 0x5b3a6d9c65a2724eb803a0a5c54acff6e6805eaa888cf4609baad4266c06fa90.
//
// Solidity: event NewFeeCollector(address indexed newVeSIS)
func (_VooiPool *VooiPoolFilterer) ParseNewFeeCollector(log types.Log) (*VooiPoolNewFeeCollector, error) {
	event := new(VooiPoolNewFeeCollector)
	if err := _VooiPool.contract.UnpackLog(event, "NewFeeCollector", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VooiPoolNewFeeToIterator is returned from FilterNewFeeTo and is used to iterate over the raw logs and unpacked data for NewFeeTo events raised by the VooiPool contract.
type VooiPoolNewFeeToIterator struct {
	Event *VooiPoolNewFeeTo // Event containing the contract specifics and raw log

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
func (it *VooiPoolNewFeeToIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolNewFeeTo)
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
		it.Event = new(VooiPoolNewFeeTo)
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
func (it *VooiPoolNewFeeToIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolNewFeeToIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolNewFeeTo represents a NewFeeTo event raised by the VooiPool contract.
type VooiPoolNewFeeTo struct {
	Addr common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterNewFeeTo is a free log retrieval operation binding the contract event 0xd7ecd1f497e38c39a3455e0704e1bddc382baa8059756b571ff24b92cab7ff54.
//
// Solidity: event NewFeeTo(address indexed addr)
func (_VooiPool *VooiPoolFilterer) FilterNewFeeTo(opts *bind.FilterOpts, addr []common.Address) (*VooiPoolNewFeeToIterator, error) {

	var addrRule []interface{}
	for _, addrItem := range addr {
		addrRule = append(addrRule, addrItem)
	}

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "NewFeeTo", addrRule)
	if err != nil {
		return nil, err
	}
	return &VooiPoolNewFeeToIterator{contract: _VooiPool.contract, event: "NewFeeTo", logs: logs, sub: sub}, nil
}

// WatchNewFeeTo is a free log subscription operation binding the contract event 0xd7ecd1f497e38c39a3455e0704e1bddc382baa8059756b571ff24b92cab7ff54.
//
// Solidity: event NewFeeTo(address indexed addr)
func (_VooiPool *VooiPoolFilterer) WatchNewFeeTo(opts *bind.WatchOpts, sink chan<- *VooiPoolNewFeeTo, addr []common.Address) (event.Subscription, error) {

	var addrRule []interface{}
	for _, addrItem := range addr {
		addrRule = append(addrRule, addrItem)
	}

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "NewFeeTo", addrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolNewFeeTo)
				if err := _VooiPool.contract.UnpackLog(event, "NewFeeTo", log); err != nil {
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

// ParseNewFeeTo is a log parse operation binding the contract event 0xd7ecd1f497e38c39a3455e0704e1bddc382baa8059756b571ff24b92cab7ff54.
//
// Solidity: event NewFeeTo(address indexed addr)
func (_VooiPool *VooiPoolFilterer) ParseNewFeeTo(log types.Log) (*VooiPoolNewFeeTo, error) {
	event := new(VooiPoolNewFeeTo)
	if err := _VooiPool.contract.UnpackLog(event, "NewFeeTo", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VooiPoolNewLPFeeIterator is returned from FilterNewLPFee and is used to iterate over the raw logs and unpacked data for NewLPFee events raised by the VooiPool contract.
type VooiPoolNewLPFeeIterator struct {
	Event *VooiPoolNewLPFee // Event containing the contract specifics and raw log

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
func (it *VooiPoolNewLPFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolNewLPFee)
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
		it.Event = new(VooiPoolNewLPFee)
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
func (it *VooiPoolNewLPFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolNewLPFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolNewLPFee represents a NewLPFee event raised by the VooiPool contract.
type VooiPoolNewLPFee struct {
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterNewLPFee is a free log retrieval operation binding the contract event 0x0df0ce83543295289f05f3782542da3058e533082716a3b74f8913499444f3c5.
//
// Solidity: event NewLPFee(uint256 value)
func (_VooiPool *VooiPoolFilterer) FilterNewLPFee(opts *bind.FilterOpts) (*VooiPoolNewLPFeeIterator, error) {

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "NewLPFee")
	if err != nil {
		return nil, err
	}
	return &VooiPoolNewLPFeeIterator{contract: _VooiPool.contract, event: "NewLPFee", logs: logs, sub: sub}, nil
}

// WatchNewLPFee is a free log subscription operation binding the contract event 0x0df0ce83543295289f05f3782542da3058e533082716a3b74f8913499444f3c5.
//
// Solidity: event NewLPFee(uint256 value)
func (_VooiPool *VooiPoolFilterer) WatchNewLPFee(opts *bind.WatchOpts, sink chan<- *VooiPoolNewLPFee) (event.Subscription, error) {

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "NewLPFee")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolNewLPFee)
				if err := _VooiPool.contract.UnpackLog(event, "NewLPFee", log); err != nil {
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

// ParseNewLPFee is a log parse operation binding the contract event 0x0df0ce83543295289f05f3782542da3058e533082716a3b74f8913499444f3c5.
//
// Solidity: event NewLPFee(uint256 value)
func (_VooiPool *VooiPoolFilterer) ParseNewLPFee(log types.Log) (*VooiPoolNewLPFee, error) {
	event := new(VooiPoolNewLPFee)
	if err := _VooiPool.contract.UnpackLog(event, "NewLPFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VooiPoolNewMaxSupplyIterator is returned from FilterNewMaxSupply and is used to iterate over the raw logs and unpacked data for NewMaxSupply events raised by the VooiPool contract.
type VooiPoolNewMaxSupplyIterator struct {
	Event *VooiPoolNewMaxSupply // Event containing the contract specifics and raw log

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
func (it *VooiPoolNewMaxSupplyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolNewMaxSupply)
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
		it.Event = new(VooiPoolNewMaxSupply)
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
func (it *VooiPoolNewMaxSupplyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolNewMaxSupplyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolNewMaxSupply represents a NewMaxSupply event raised by the VooiPool contract.
type VooiPoolNewMaxSupply struct {
	Token        common.Address
	NewMaxSupply *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterNewMaxSupply is a free log retrieval operation binding the contract event 0xc5d8aa673058ca711657496eae7c88ab5e64efd2f3391dcb3ed365b93ecb184f.
//
// Solidity: event NewMaxSupply(address indexed token, uint256 indexed newMaxSupply)
func (_VooiPool *VooiPoolFilterer) FilterNewMaxSupply(opts *bind.FilterOpts, token []common.Address, newMaxSupply []*big.Int) (*VooiPoolNewMaxSupplyIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var newMaxSupplyRule []interface{}
	for _, newMaxSupplyItem := range newMaxSupply {
		newMaxSupplyRule = append(newMaxSupplyRule, newMaxSupplyItem)
	}

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "NewMaxSupply", tokenRule, newMaxSupplyRule)
	if err != nil {
		return nil, err
	}
	return &VooiPoolNewMaxSupplyIterator{contract: _VooiPool.contract, event: "NewMaxSupply", logs: logs, sub: sub}, nil
}

// WatchNewMaxSupply is a free log subscription operation binding the contract event 0xc5d8aa673058ca711657496eae7c88ab5e64efd2f3391dcb3ed365b93ecb184f.
//
// Solidity: event NewMaxSupply(address indexed token, uint256 indexed newMaxSupply)
func (_VooiPool *VooiPoolFilterer) WatchNewMaxSupply(opts *bind.WatchOpts, sink chan<- *VooiPoolNewMaxSupply, token []common.Address, newMaxSupply []*big.Int) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var newMaxSupplyRule []interface{}
	for _, newMaxSupplyItem := range newMaxSupply {
		newMaxSupplyRule = append(newMaxSupplyRule, newMaxSupplyItem)
	}

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "NewMaxSupply", tokenRule, newMaxSupplyRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolNewMaxSupply)
				if err := _VooiPool.contract.UnpackLog(event, "NewMaxSupply", log); err != nil {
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

// ParseNewMaxSupply is a log parse operation binding the contract event 0xc5d8aa673058ca711657496eae7c88ab5e64efd2f3391dcb3ed365b93ecb184f.
//
// Solidity: event NewMaxSupply(address indexed token, uint256 indexed newMaxSupply)
func (_VooiPool *VooiPoolFilterer) ParseNewMaxSupply(log types.Log) (*VooiPoolNewMaxSupply, error) {
	event := new(VooiPoolNewMaxSupply)
	if err := _VooiPool.contract.UnpackLog(event, "NewMaxSupply", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VooiPoolNewMintFeeThresholdIterator is returned from FilterNewMintFeeThreshold and is used to iterate over the raw logs and unpacked data for NewMintFeeThreshold events raised by the VooiPool contract.
type VooiPoolNewMintFeeThresholdIterator struct {
	Event *VooiPoolNewMintFeeThreshold // Event containing the contract specifics and raw log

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
func (it *VooiPoolNewMintFeeThresholdIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolNewMintFeeThreshold)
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
		it.Event = new(VooiPoolNewMintFeeThreshold)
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
func (it *VooiPoolNewMintFeeThresholdIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolNewMintFeeThresholdIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolNewMintFeeThreshold represents a NewMintFeeThreshold event raised by the VooiPool contract.
type VooiPoolNewMintFeeThreshold struct {
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterNewMintFeeThreshold is a free log retrieval operation binding the contract event 0x71592c407ca0abb34bb7ada163a2a8b25a2e58342a3c0926df1b9ce73cb214a5.
//
// Solidity: event NewMintFeeThreshold(uint256 value)
func (_VooiPool *VooiPoolFilterer) FilterNewMintFeeThreshold(opts *bind.FilterOpts) (*VooiPoolNewMintFeeThresholdIterator, error) {

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "NewMintFeeThreshold")
	if err != nil {
		return nil, err
	}
	return &VooiPoolNewMintFeeThresholdIterator{contract: _VooiPool.contract, event: "NewMintFeeThreshold", logs: logs, sub: sub}, nil
}

// WatchNewMintFeeThreshold is a free log subscription operation binding the contract event 0x71592c407ca0abb34bb7ada163a2a8b25a2e58342a3c0926df1b9ce73cb214a5.
//
// Solidity: event NewMintFeeThreshold(uint256 value)
func (_VooiPool *VooiPoolFilterer) WatchNewMintFeeThreshold(opts *bind.WatchOpts, sink chan<- *VooiPoolNewMintFeeThreshold) (event.Subscription, error) {

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "NewMintFeeThreshold")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolNewMintFeeThreshold)
				if err := _VooiPool.contract.UnpackLog(event, "NewMintFeeThreshold", log); err != nil {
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

// ParseNewMintFeeThreshold is a log parse operation binding the contract event 0x71592c407ca0abb34bb7ada163a2a8b25a2e58342a3c0926df1b9ce73cb214a5.
//
// Solidity: event NewMintFeeThreshold(uint256 value)
func (_VooiPool *VooiPoolFilterer) ParseNewMintFeeThreshold(log types.Log) (*VooiPoolNewMintFeeThreshold, error) {
	event := new(VooiPoolNewMintFeeThreshold)
	if err := _VooiPool.contract.UnpackLog(event, "NewMintFeeThreshold", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VooiPoolOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the VooiPool contract.
type VooiPoolOwnershipTransferredIterator struct {
	Event *VooiPoolOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *VooiPoolOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolOwnershipTransferred)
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
		it.Event = new(VooiPoolOwnershipTransferred)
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
func (it *VooiPoolOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolOwnershipTransferred represents a OwnershipTransferred event raised by the VooiPool contract.
type VooiPoolOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_VooiPool *VooiPoolFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*VooiPoolOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &VooiPoolOwnershipTransferredIterator{contract: _VooiPool.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_VooiPool *VooiPoolFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *VooiPoolOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolOwnershipTransferred)
				if err := _VooiPool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_VooiPool *VooiPoolFilterer) ParseOwnershipTransferred(log types.Log) (*VooiPoolOwnershipTransferred, error) {
	event := new(VooiPoolOwnershipTransferred)
	if err := _VooiPool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VooiPoolPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the VooiPool contract.
type VooiPoolPausedIterator struct {
	Event *VooiPoolPaused // Event containing the contract specifics and raw log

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
func (it *VooiPoolPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolPaused)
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
		it.Event = new(VooiPoolPaused)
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
func (it *VooiPoolPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolPaused represents a Paused event raised by the VooiPool contract.
type VooiPoolPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_VooiPool *VooiPoolFilterer) FilterPaused(opts *bind.FilterOpts) (*VooiPoolPausedIterator, error) {

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &VooiPoolPausedIterator{contract: _VooiPool.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_VooiPool *VooiPoolFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *VooiPoolPaused) (event.Subscription, error) {

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolPaused)
				if err := _VooiPool.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_VooiPool *VooiPoolFilterer) ParsePaused(log types.Log) (*VooiPoolPaused, error) {
	event := new(VooiPoolPaused)
	if err := _VooiPool.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VooiPoolSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the VooiPool contract.
type VooiPoolSwapIterator struct {
	Event *VooiPoolSwap // Event containing the contract specifics and raw log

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
func (it *VooiPoolSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolSwap)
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
		it.Event = new(VooiPoolSwap)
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
func (it *VooiPoolSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolSwap represents a Swap event raised by the VooiPool contract.
type VooiPoolSwap struct {
	Sender     common.Address
	FromToken  common.Address
	ToToken    common.Address
	FromAmount *big.Int
	ToAmount   *big.Int
	To         common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0x54787c404bb33c88e86f4baf88183a3b0141d0a848e6a9f7a13b66ae3a9b73d1.
//
// Solidity: event Swap(address indexed sender, address fromToken, address toToken, uint256 fromAmount, uint256 toAmount, address indexed to)
func (_VooiPool *VooiPoolFilterer) FilterSwap(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*VooiPoolSwapIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &VooiPoolSwapIterator{contract: _VooiPool.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0x54787c404bb33c88e86f4baf88183a3b0141d0a848e6a9f7a13b66ae3a9b73d1.
//
// Solidity: event Swap(address indexed sender, address fromToken, address toToken, uint256 fromAmount, uint256 toAmount, address indexed to)
func (_VooiPool *VooiPoolFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *VooiPoolSwap, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolSwap)
				if err := _VooiPool.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0x54787c404bb33c88e86f4baf88183a3b0141d0a848e6a9f7a13b66ae3a9b73d1.
//
// Solidity: event Swap(address indexed sender, address fromToken, address toToken, uint256 fromAmount, uint256 toAmount, address indexed to)
func (_VooiPool *VooiPoolFilterer) ParseSwap(log types.Log) (*VooiPoolSwap, error) {
	event := new(VooiPoolSwap)
	if err := _VooiPool.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VooiPoolTransferBatchIterator is returned from FilterTransferBatch and is used to iterate over the raw logs and unpacked data for TransferBatch events raised by the VooiPool contract.
type VooiPoolTransferBatchIterator struct {
	Event *VooiPoolTransferBatch // Event containing the contract specifics and raw log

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
func (it *VooiPoolTransferBatchIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolTransferBatch)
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
		it.Event = new(VooiPoolTransferBatch)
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
func (it *VooiPoolTransferBatchIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolTransferBatchIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolTransferBatch represents a TransferBatch event raised by the VooiPool contract.
type VooiPoolTransferBatch struct {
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
func (_VooiPool *VooiPoolFilterer) FilterTransferBatch(opts *bind.FilterOpts, operator []common.Address, from []common.Address, to []common.Address) (*VooiPoolTransferBatchIterator, error) {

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

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "TransferBatch", operatorRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &VooiPoolTransferBatchIterator{contract: _VooiPool.contract, event: "TransferBatch", logs: logs, sub: sub}, nil
}

// WatchTransferBatch is a free log subscription operation binding the contract event 0x4a39dc06d4c0dbc64b70af90fd698a233a518aa5d07e595d983b8c0526c8f7fb.
//
// Solidity: event TransferBatch(address indexed operator, address indexed from, address indexed to, uint256[] ids, uint256[] values)
func (_VooiPool *VooiPoolFilterer) WatchTransferBatch(opts *bind.WatchOpts, sink chan<- *VooiPoolTransferBatch, operator []common.Address, from []common.Address, to []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "TransferBatch", operatorRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolTransferBatch)
				if err := _VooiPool.contract.UnpackLog(event, "TransferBatch", log); err != nil {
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
func (_VooiPool *VooiPoolFilterer) ParseTransferBatch(log types.Log) (*VooiPoolTransferBatch, error) {
	event := new(VooiPoolTransferBatch)
	if err := _VooiPool.contract.UnpackLog(event, "TransferBatch", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VooiPoolTransferSingleIterator is returned from FilterTransferSingle and is used to iterate over the raw logs and unpacked data for TransferSingle events raised by the VooiPool contract.
type VooiPoolTransferSingleIterator struct {
	Event *VooiPoolTransferSingle // Event containing the contract specifics and raw log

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
func (it *VooiPoolTransferSingleIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolTransferSingle)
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
		it.Event = new(VooiPoolTransferSingle)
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
func (it *VooiPoolTransferSingleIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolTransferSingleIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolTransferSingle represents a TransferSingle event raised by the VooiPool contract.
type VooiPoolTransferSingle struct {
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
func (_VooiPool *VooiPoolFilterer) FilterTransferSingle(opts *bind.FilterOpts, operator []common.Address, from []common.Address, to []common.Address) (*VooiPoolTransferSingleIterator, error) {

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

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "TransferSingle", operatorRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &VooiPoolTransferSingleIterator{contract: _VooiPool.contract, event: "TransferSingle", logs: logs, sub: sub}, nil
}

// WatchTransferSingle is a free log subscription operation binding the contract event 0xc3d58168c5ae7397731d063d5bbf3d657854427343f4c083240f7aacaa2d0f62.
//
// Solidity: event TransferSingle(address indexed operator, address indexed from, address indexed to, uint256 id, uint256 value)
func (_VooiPool *VooiPoolFilterer) WatchTransferSingle(opts *bind.WatchOpts, sink chan<- *VooiPoolTransferSingle, operator []common.Address, from []common.Address, to []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "TransferSingle", operatorRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolTransferSingle)
				if err := _VooiPool.contract.UnpackLog(event, "TransferSingle", log); err != nil {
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
func (_VooiPool *VooiPoolFilterer) ParseTransferSingle(log types.Log) (*VooiPoolTransferSingle, error) {
	event := new(VooiPoolTransferSingle)
	if err := _VooiPool.contract.UnpackLog(event, "TransferSingle", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VooiPoolURIIterator is returned from FilterURI and is used to iterate over the raw logs and unpacked data for URI events raised by the VooiPool contract.
type VooiPoolURIIterator struct {
	Event *VooiPoolURI // Event containing the contract specifics and raw log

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
func (it *VooiPoolURIIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolURI)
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
		it.Event = new(VooiPoolURI)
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
func (it *VooiPoolURIIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolURIIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolURI represents a URI event raised by the VooiPool contract.
type VooiPoolURI struct {
	Value string
	Id    *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterURI is a free log retrieval operation binding the contract event 0x6bb7ff708619ba0610cba295a58592e0451dee2622938c8755667688daf3529b.
//
// Solidity: event URI(string value, uint256 indexed id)
func (_VooiPool *VooiPoolFilterer) FilterURI(opts *bind.FilterOpts, id []*big.Int) (*VooiPoolURIIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "URI", idRule)
	if err != nil {
		return nil, err
	}
	return &VooiPoolURIIterator{contract: _VooiPool.contract, event: "URI", logs: logs, sub: sub}, nil
}

// WatchURI is a free log subscription operation binding the contract event 0x6bb7ff708619ba0610cba295a58592e0451dee2622938c8755667688daf3529b.
//
// Solidity: event URI(string value, uint256 indexed id)
func (_VooiPool *VooiPoolFilterer) WatchURI(opts *bind.WatchOpts, sink chan<- *VooiPoolURI, id []*big.Int) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "URI", idRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolURI)
				if err := _VooiPool.contract.UnpackLog(event, "URI", log); err != nil {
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
func (_VooiPool *VooiPoolFilterer) ParseURI(log types.Log) (*VooiPoolURI, error) {
	event := new(VooiPoolURI)
	if err := _VooiPool.contract.UnpackLog(event, "URI", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VooiPoolUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the VooiPool contract.
type VooiPoolUnpausedIterator struct {
	Event *VooiPoolUnpaused // Event containing the contract specifics and raw log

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
func (it *VooiPoolUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolUnpaused)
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
		it.Event = new(VooiPoolUnpaused)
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
func (it *VooiPoolUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolUnpaused represents a Unpaused event raised by the VooiPool contract.
type VooiPoolUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_VooiPool *VooiPoolFilterer) FilterUnpaused(opts *bind.FilterOpts) (*VooiPoolUnpausedIterator, error) {

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &VooiPoolUnpausedIterator{contract: _VooiPool.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_VooiPool *VooiPoolFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *VooiPoolUnpaused) (event.Subscription, error) {

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolUnpaused)
				if err := _VooiPool.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_VooiPool *VooiPoolFilterer) ParseUnpaused(log types.Log) (*VooiPoolUnpaused, error) {
	event := new(VooiPoolUnpaused)
	if err := _VooiPool.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VooiPoolWithdrawIterator is returned from FilterWithdraw and is used to iterate over the raw logs and unpacked data for Withdraw events raised by the VooiPool contract.
type VooiPoolWithdrawIterator struct {
	Event *VooiPoolWithdraw // Event containing the contract specifics and raw log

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
func (it *VooiPoolWithdrawIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VooiPoolWithdraw)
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
		it.Event = new(VooiPoolWithdraw)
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
func (it *VooiPoolWithdrawIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VooiPoolWithdrawIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VooiPoolWithdraw represents a Withdraw event raised by the VooiPool contract.
type VooiPoolWithdraw struct {
	Sender    common.Address
	Token     common.Address
	Amount    *big.Int
	Liquidity *big.Int
	To        common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterWithdraw is a free log retrieval operation binding the contract event 0xfb80d861da582b723be2d19507ce3e03851820c464abea89156ec77e089b1ad9.
//
// Solidity: event Withdraw(address indexed sender, address indexed token, uint256 amount, uint256 liquidity, address indexed to)
func (_VooiPool *VooiPoolFilterer) FilterWithdraw(opts *bind.FilterOpts, sender []common.Address, token []common.Address, to []common.Address) (*VooiPoolWithdrawIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VooiPool.contract.FilterLogs(opts, "Withdraw", senderRule, tokenRule, toRule)
	if err != nil {
		return nil, err
	}
	return &VooiPoolWithdrawIterator{contract: _VooiPool.contract, event: "Withdraw", logs: logs, sub: sub}, nil
}

// WatchWithdraw is a free log subscription operation binding the contract event 0xfb80d861da582b723be2d19507ce3e03851820c464abea89156ec77e089b1ad9.
//
// Solidity: event Withdraw(address indexed sender, address indexed token, uint256 amount, uint256 liquidity, address indexed to)
func (_VooiPool *VooiPoolFilterer) WatchWithdraw(opts *bind.WatchOpts, sink chan<- *VooiPoolWithdraw, sender []common.Address, token []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VooiPool.contract.WatchLogs(opts, "Withdraw", senderRule, tokenRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VooiPoolWithdraw)
				if err := _VooiPool.contract.UnpackLog(event, "Withdraw", log); err != nil {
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

// ParseWithdraw is a log parse operation binding the contract event 0xfb80d861da582b723be2d19507ce3e03851820c464abea89156ec77e089b1ad9.
//
// Solidity: event Withdraw(address indexed sender, address indexed token, uint256 amount, uint256 liquidity, address indexed to)
func (_VooiPool *VooiPoolFilterer) ParseWithdraw(log types.Log) (*VooiPoolWithdraw, error) {
	event := new(VooiPoolWithdraw)
	if err := _VooiPool.contract.UnpackLog(event, "Withdraw", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
