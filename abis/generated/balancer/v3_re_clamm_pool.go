// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package balancer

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

// ReClammPoolDynamicData is an auto generated low-level Go binding around an user-defined struct.
type ReClammPoolDynamicData struct {
	BalancesLiveScaled18        []*big.Int
	TokenRates                  []*big.Int
	StaticSwapFeePercentage     *big.Int
	TotalSupply                 *big.Int
	LastTimestamp               *big.Int
	LastVirtualBalances         []*big.Int
	DailyPriceShiftExponent     *big.Int
	DailyPriceShiftBase         *big.Int
	CenterednessMargin          *big.Int
	CurrentPriceRatio           *big.Int
	CurrentFourthRootPriceRatio *big.Int
	StartFourthRootPriceRatio   *big.Int
	EndFourthRootPriceRatio     *big.Int
	PriceRatioUpdateStartTime   uint32
	PriceRatioUpdateEndTime     uint32
	IsPoolInitialized           bool
	IsPoolPaused                bool
	IsPoolInRecoveryMode        bool
}

// BalancerV3ReClammPoolMetaData contains all meta data concerning the BalancerV3ReClammPool contract.
var BalancerV3ReClammPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"getReClammPoolDynamicData\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256[]\",\"name\":\"balancesLiveScaled18\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"tokenRates\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"staticSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"totalSupply\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lastTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"lastVirtualBalances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"dailyPriceShiftExponent\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"dailyPriceShiftBase\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"centerednessMargin\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"currentPriceRatio\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"currentFourthRootPriceRatio\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"startFourthRootPriceRatio\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"endFourthRootPriceRatio\",\"type\":\"uint256\"},{\"internalType\":\"uint32\",\"name\":\"priceRatioUpdateStartTime\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"priceRatioUpdateEndTime\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"isPoolInitialized\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"isPoolPaused\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"isPoolInRecoveryMode\",\"type\":\"bool\"}],\"internalType\":\"structReClammPoolDynamicData\",\"name\":\"data\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// BalancerV3ReClammPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use BalancerV3ReClammPoolMetaData.ABI instead.
var BalancerV3ReClammPoolABI = BalancerV3ReClammPoolMetaData.ABI

// BalancerV3ReClammPool is an auto generated Go binding around an Ethereum contract.
type BalancerV3ReClammPool struct {
	BalancerV3ReClammPoolCaller     // Read-only binding to the contract
	BalancerV3ReClammPoolTransactor // Write-only binding to the contract
	BalancerV3ReClammPoolFilterer   // Log filterer for contract events
}

// BalancerV3ReClammPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type BalancerV3ReClammPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV3ReClammPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BalancerV3ReClammPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV3ReClammPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BalancerV3ReClammPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV3ReClammPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BalancerV3ReClammPoolSession struct {
	Contract     *BalancerV3ReClammPool // Generic contract binding to set the session for
	CallOpts     bind.CallOpts          // Call options to use throughout this session
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// BalancerV3ReClammPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BalancerV3ReClammPoolCallerSession struct {
	Contract *BalancerV3ReClammPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                // Call options to use throughout this session
}

// BalancerV3ReClammPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BalancerV3ReClammPoolTransactorSession struct {
	Contract     *BalancerV3ReClammPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                // Transaction auth options to use throughout this session
}

// BalancerV3ReClammPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type BalancerV3ReClammPoolRaw struct {
	Contract *BalancerV3ReClammPool // Generic contract binding to access the raw methods on
}

// BalancerV3ReClammPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BalancerV3ReClammPoolCallerRaw struct {
	Contract *BalancerV3ReClammPoolCaller // Generic read-only contract binding to access the raw methods on
}

// BalancerV3ReClammPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BalancerV3ReClammPoolTransactorRaw struct {
	Contract *BalancerV3ReClammPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBalancerV3ReClammPool creates a new instance of BalancerV3ReClammPool, bound to a specific deployed contract.
func NewBalancerV3ReClammPool(address common.Address, backend bind.ContractBackend) (*BalancerV3ReClammPool, error) {
	contract, err := bindBalancerV3ReClammPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &BalancerV3ReClammPool{BalancerV3ReClammPoolCaller: BalancerV3ReClammPoolCaller{contract: contract}, BalancerV3ReClammPoolTransactor: BalancerV3ReClammPoolTransactor{contract: contract}, BalancerV3ReClammPoolFilterer: BalancerV3ReClammPoolFilterer{contract: contract}}, nil
}

// NewBalancerV3ReClammPoolCaller creates a new read-only instance of BalancerV3ReClammPool, bound to a specific deployed contract.
func NewBalancerV3ReClammPoolCaller(address common.Address, caller bind.ContractCaller) (*BalancerV3ReClammPoolCaller, error) {
	contract, err := bindBalancerV3ReClammPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV3ReClammPoolCaller{contract: contract}, nil
}

// NewBalancerV3ReClammPoolTransactor creates a new write-only instance of BalancerV3ReClammPool, bound to a specific deployed contract.
func NewBalancerV3ReClammPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*BalancerV3ReClammPoolTransactor, error) {
	contract, err := bindBalancerV3ReClammPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV3ReClammPoolTransactor{contract: contract}, nil
}

// NewBalancerV3ReClammPoolFilterer creates a new log filterer instance of BalancerV3ReClammPool, bound to a specific deployed contract.
func NewBalancerV3ReClammPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*BalancerV3ReClammPoolFilterer, error) {
	contract, err := bindBalancerV3ReClammPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BalancerV3ReClammPoolFilterer{contract: contract}, nil
}

// bindBalancerV3ReClammPool binds a generic wrapper to an already deployed contract.
func bindBalancerV3ReClammPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BalancerV3ReClammPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV3ReClammPool *BalancerV3ReClammPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV3ReClammPool.Contract.BalancerV3ReClammPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV3ReClammPool *BalancerV3ReClammPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV3ReClammPool.Contract.BalancerV3ReClammPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV3ReClammPool *BalancerV3ReClammPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV3ReClammPool.Contract.BalancerV3ReClammPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV3ReClammPool *BalancerV3ReClammPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV3ReClammPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV3ReClammPool *BalancerV3ReClammPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV3ReClammPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV3ReClammPool *BalancerV3ReClammPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV3ReClammPool.Contract.contract.Transact(opts, method, params...)
}

// GetReClammPoolDynamicData is a free data retrieval call binding the contract method 0x2c357688.
//
// Solidity: function getReClammPoolDynamicData() view returns((uint256[],uint256[],uint256,uint256,uint256,uint256[],uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint32,uint32,bool,bool,bool) data)
func (_BalancerV3ReClammPool *BalancerV3ReClammPoolCaller) GetReClammPoolDynamicData(opts *bind.CallOpts) (ReClammPoolDynamicData, error) {
	var out []interface{}
	err := _BalancerV3ReClammPool.contract.Call(opts, &out, "getReClammPoolDynamicData")

	if err != nil {
		return *new(ReClammPoolDynamicData), err
	}

	out0 := *abi.ConvertType(out[0], new(ReClammPoolDynamicData)).(*ReClammPoolDynamicData)

	return out0, err

}

// GetReClammPoolDynamicData is a free data retrieval call binding the contract method 0x2c357688.
//
// Solidity: function getReClammPoolDynamicData() view returns((uint256[],uint256[],uint256,uint256,uint256,uint256[],uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint32,uint32,bool,bool,bool) data)
func (_BalancerV3ReClammPool *BalancerV3ReClammPoolSession) GetReClammPoolDynamicData() (ReClammPoolDynamicData, error) {
	return _BalancerV3ReClammPool.Contract.GetReClammPoolDynamicData(&_BalancerV3ReClammPool.CallOpts)
}

// GetReClammPoolDynamicData is a free data retrieval call binding the contract method 0x2c357688.
//
// Solidity: function getReClammPoolDynamicData() view returns((uint256[],uint256[],uint256,uint256,uint256,uint256[],uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint32,uint32,bool,bool,bool) data)
func (_BalancerV3ReClammPool *BalancerV3ReClammPoolCallerSession) GetReClammPoolDynamicData() (ReClammPoolDynamicData, error) {
	return _BalancerV3ReClammPool.Contract.GetReClammPoolDynamicData(&_BalancerV3ReClammPool.CallOpts)
}
