// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package mento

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

// FixidityLibFraction is an auto generated low-level Go binding around an user-defined struct.
type FixidityLibFraction struct {
	Value *big.Int
}

// IBiPoolManagerPoolConfig is an auto generated low-level Go binding around an user-defined struct.
type IBiPoolManagerPoolConfig struct {
	Spread                      FixidityLibFraction
	ReferenceRateFeedID         common.Address
	ReferenceRateResetFrequency *big.Int
	MinimumReports              *big.Int
	StablePoolResetSize         *big.Int
}

// IBiPoolManagerPoolExchange is an auto generated low-level Go binding around an user-defined struct.
type IBiPoolManagerPoolExchange struct {
	Asset0           common.Address
	Asset1           common.Address
	PricingModule    common.Address
	Bucket0          *big.Int
	Bucket1          *big.Int
	LastBucketUpdate *big.Int
	Config           IBiPoolManagerPoolConfig
}

// IExchangeProviderExchange is an auto generated low-level Go binding around an user-defined struct.
type IExchangeProviderExchange struct {
	ExchangeId [32]byte
	Assets     []common.Address
}

// BiPoolManagerMetaData contains all meta data concerning the BiPoolManager contract.
var BiPoolManagerMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"stateMutability\":\"nonpayable\",\"inputs\":[{\"type\":\"bool\",\"name\":\"test\",\"internalType\":\"bool\"}]},{\"type\":\"event\",\"name\":\"BreakerBoxUpdated\",\"inputs\":[{\"type\":\"address\",\"name\":\"newBreakerBox\",\"internalType\":\"address\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"BrokerUpdated\",\"inputs\":[{\"type\":\"address\",\"name\":\"newBroker\",\"internalType\":\"address\",\"indexed\":true}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"BucketsUpdated\",\"inputs\":[{\"type\":\"bytes32\",\"name\":\"exchangeId\",\"internalType\":\"bytes32\",\"indexed\":true},{\"type\":\"uint256\",\"name\":\"bucket0\",\"internalType\":\"uint256\",\"indexed\":false},{\"type\":\"uint256\",\"name\":\"bucket1\",\"internalType\":\"uint256\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"ExchangeCreated\",\"inputs\":[{\"type\":\"bytes32\",\"name\":\"exchangeId\",\"internalType\":\"bytes32\",\"indexed\":true},{\"type\":\"address\",\"name\":\"asset0\",\"internalType\":\"address\",\"indexed\":true},{\"type\":\"address\",\"name\":\"asset1\",\"internalType\":\"address\",\"indexed\":true},{\"type\":\"address\",\"name\":\"pricingModule\",\"internalType\":\"address\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"ExchangeDestroyed\",\"inputs\":[{\"type\":\"bytes32\",\"name\":\"exchangeId\",\"internalType\":\"bytes32\",\"indexed\":true},{\"type\":\"address\",\"name\":\"asset0\",\"internalType\":\"address\",\"indexed\":true},{\"type\":\"address\",\"name\":\"asset1\",\"internalType\":\"address\",\"indexed\":true},{\"type\":\"address\",\"name\":\"pricingModule\",\"internalType\":\"address\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"type\":\"address\",\"name\":\"previousOwner\",\"internalType\":\"address\",\"indexed\":true},{\"type\":\"address\",\"name\":\"newOwner\",\"internalType\":\"address\",\"indexed\":true}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PricingModulesUpdated\",\"inputs\":[{\"type\":\"bytes32[]\",\"name\":\"newIdentifiers\",\"internalType\":\"bytes32[]\",\"indexed\":false},{\"type\":\"address[]\",\"name\":\"newAddresses\",\"internalType\":\"address[]\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"ReserveUpdated\",\"inputs\":[{\"type\":\"address\",\"name\":\"newReserve\",\"internalType\":\"address\",\"indexed\":true}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SortedOraclesUpdated\",\"inputs\":[{\"type\":\"address\",\"name\":\"newSortedOracles\",\"internalType\":\"address\",\"indexed\":true}],\"anonymous\":false},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"bytes32\",\"name\":\"\",\"internalType\":\"bytes32\"}],\"name\":\"CONSTANT_PRODUCT\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"bytes32\",\"name\":\"\",\"internalType\":\"bytes32\"}],\"name\":\"CONSTANT_SUM\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"address\",\"name\":\"\",\"internalType\":\"contractIBreakerBox\"}],\"name\":\"breakerBox\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"address\",\"name\":\"\",\"internalType\":\"address\"}],\"name\":\"broker\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"outputs\":[{\"type\":\"bytes32\",\"name\":\"exchangeId\",\"internalType\":\"bytes32\"}],\"name\":\"createExchange\",\"inputs\":[{\"type\":\"tuple\",\"name\":\"_exchange\",\"internalType\":\"structIBiPoolManager.PoolExchange\",\"components\":[{\"type\":\"address\",\"name\":\"asset0\",\"internalType\":\"address\"},{\"type\":\"address\",\"name\":\"asset1\",\"internalType\":\"address\"},{\"type\":\"address\",\"name\":\"pricingModule\",\"internalType\":\"contractIPricingModule\"},{\"type\":\"uint256\",\"name\":\"bucket0\",\"internalType\":\"uint256\"},{\"type\":\"uint256\",\"name\":\"bucket1\",\"internalType\":\"uint256\"},{\"type\":\"uint256\",\"name\":\"lastBucketUpdate\",\"internalType\":\"uint256\"},{\"type\":\"tuple\",\"name\":\"config\",\"internalType\":\"structIBiPoolManager.PoolConfig\",\"components\":[{\"type\":\"tuple\",\"name\":\"spread\",\"internalType\":\"structFixidityLib.Fraction\",\"components\":[{\"type\":\"uint256\",\"name\":\"value\",\"internalType\":\"uint256\"}]},{\"type\":\"address\",\"name\":\"referenceRateFeedID\",\"internalType\":\"address\"},{\"type\":\"uint256\",\"name\":\"referenceRateResetFrequency\",\"internalType\":\"uint256\"},{\"type\":\"uint256\",\"name\":\"minimumReports\",\"internalType\":\"uint256\"},{\"type\":\"uint256\",\"name\":\"stablePoolResetSize\",\"internalType\":\"uint256\"}]}]}]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"outputs\":[{\"type\":\"bool\",\"name\":\"destroyed\",\"internalType\":\"bool\"}],\"name\":\"destroyExchange\",\"inputs\":[{\"type\":\"bytes32\",\"name\":\"exchangeId\",\"internalType\":\"bytes32\"},{\"type\":\"uint256\",\"name\":\"exchangeIdIndex\",\"internalType\":\"uint256\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"bytes32\",\"name\":\"\",\"internalType\":\"bytes32\"}],\"name\":\"exchangeIds\",\"inputs\":[{\"type\":\"uint256\",\"name\":\"\",\"internalType\":\"uint256\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"address\",\"name\":\"asset0\",\"internalType\":\"address\"},{\"type\":\"address\",\"name\":\"asset1\",\"internalType\":\"address\"},{\"type\":\"address\",\"name\":\"pricingModule\",\"internalType\":\"contractIPricingModule\"},{\"type\":\"uint256\",\"name\":\"bucket0\",\"internalType\":\"uint256\"},{\"type\":\"uint256\",\"name\":\"bucket1\",\"internalType\":\"uint256\"},{\"type\":\"uint256\",\"name\":\"lastBucketUpdate\",\"internalType\":\"uint256\"},{\"type\":\"tuple\",\"name\":\"config\",\"internalType\":\"structIBiPoolManager.PoolConfig\",\"components\":[{\"type\":\"tuple\",\"name\":\"spread\",\"internalType\":\"structFixidityLib.Fraction\",\"components\":[{\"type\":\"uint256\",\"name\":\"value\",\"internalType\":\"uint256\"}]},{\"type\":\"address\",\"name\":\"referenceRateFeedID\",\"internalType\":\"address\"},{\"type\":\"uint256\",\"name\":\"referenceRateResetFrequency\",\"internalType\":\"uint256\"},{\"type\":\"uint256\",\"name\":\"minimumReports\",\"internalType\":\"uint256\"},{\"type\":\"uint256\",\"name\":\"stablePoolResetSize\",\"internalType\":\"uint256\"}]}],\"name\":\"exchanges\",\"inputs\":[{\"type\":\"bytes32\",\"name\":\"\",\"internalType\":\"bytes32\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"uint256\",\"name\":\"amountIn\",\"internalType\":\"uint256\"}],\"name\":\"getAmountIn\",\"inputs\":[{\"type\":\"bytes32\",\"name\":\"exchangeId\",\"internalType\":\"bytes32\"},{\"type\":\"address\",\"name\":\"tokenIn\",\"internalType\":\"address\"},{\"type\":\"address\",\"name\":\"tokenOut\",\"internalType\":\"address\"},{\"type\":\"uint256\",\"name\":\"amountOut\",\"internalType\":\"uint256\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"uint256\",\"name\":\"amountOut\",\"internalType\":\"uint256\"}],\"name\":\"getAmountOut\",\"inputs\":[{\"type\":\"bytes32\",\"name\":\"exchangeId\",\"internalType\":\"bytes32\"},{\"type\":\"address\",\"name\":\"tokenIn\",\"internalType\":\"address\"},{\"type\":\"address\",\"name\":\"tokenOut\",\"internalType\":\"address\"},{\"type\":\"uint256\",\"name\":\"amountIn\",\"internalType\":\"uint256\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"bytes32[]\",\"name\":\"\",\"internalType\":\"bytes32[]\"}],\"name\":\"getExchangeIds\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"tuple[]\",\"name\":\"_exchanges\",\"internalType\":\"structIExchangeProvider.Exchange[]\",\"components\":[{\"type\":\"bytes32\",\"name\":\"exchangeId\",\"internalType\":\"bytes32\"},{\"type\":\"address[]\",\"name\":\"assets\",\"internalType\":\"address[]\"}]}],\"name\":\"getExchanges\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"tuple\",\"name\":\"exchange\",\"internalType\":\"structIBiPoolManager.PoolExchange\",\"components\":[{\"type\":\"address\",\"name\":\"asset0\",\"internalType\":\"address\"},{\"type\":\"address\",\"name\":\"asset1\",\"internalType\":\"address\"},{\"type\":\"address\",\"name\":\"pricingModule\",\"internalType\":\"contractIPricingModule\"},{\"type\":\"uint256\",\"name\":\"bucket0\",\"internalType\":\"uint256\"},{\"type\":\"uint256\",\"name\":\"bucket1\",\"internalType\":\"uint256\"},{\"type\":\"uint256\",\"name\":\"lastBucketUpdate\",\"internalType\":\"uint256\"},{\"type\":\"tuple\",\"name\":\"config\",\"internalType\":\"structIBiPoolManager.PoolConfig\",\"components\":[{\"type\":\"tuple\",\"name\":\"spread\",\"internalType\":\"structFixidityLib.Fraction\",\"components\":[{\"type\":\"uint256\",\"name\":\"value\",\"internalType\":\"uint256\"}]},{\"type\":\"address\",\"name\":\"referenceRateFeedID\",\"internalType\":\"address\"},{\"type\":\"uint256\",\"name\":\"referenceRateResetFrequency\",\"internalType\":\"uint256\"},{\"type\":\"uint256\",\"name\":\"minimumReports\",\"internalType\":\"uint256\"},{\"type\":\"uint256\",\"name\":\"stablePoolResetSize\",\"internalType\":\"uint256\"}]}]}],\"name\":\"getPoolExchange\",\"inputs\":[{\"type\":\"bytes32\",\"name\":\"exchangeId\",\"internalType\":\"bytes32\"}]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"name\":\"initialize\",\"inputs\":[{\"type\":\"address\",\"name\":\"_broker\",\"internalType\":\"address\"},{\"type\":\"address\",\"name\":\"_reserve\",\"internalType\":\"contractIReserve\"},{\"type\":\"address\",\"name\":\"_sortedOracles\",\"internalType\":\"contractISortedOracles\"},{\"type\":\"address\",\"name\":\"_breakerBox\",\"internalType\":\"contractIBreakerBox\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"bool\",\"name\":\"\",\"internalType\":\"bool\"}],\"name\":\"initialized\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"bool\",\"name\":\"\",\"internalType\":\"bool\"}],\"name\":\"isOwner\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"address\",\"name\":\"\",\"internalType\":\"address\"}],\"name\":\"owner\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"address\",\"name\":\"\",\"internalType\":\"address\"}],\"name\":\"pricingModules\",\"inputs\":[{\"type\":\"bytes32\",\"name\":\"\",\"internalType\":\"bytes32\"}]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"name\":\"renounceOwnership\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"address\",\"name\":\"\",\"internalType\":\"contractIReserve\"}],\"name\":\"reserve\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"name\":\"setBreakerBox\",\"inputs\":[{\"type\":\"address\",\"name\":\"_breakerBox\",\"internalType\":\"contractIBreakerBox\"}]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"name\":\"setBroker\",\"inputs\":[{\"type\":\"address\",\"name\":\"_broker\",\"internalType\":\"address\"}]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"name\":\"setPricingModules\",\"inputs\":[{\"type\":\"bytes32[]\",\"name\":\"identifiers\",\"internalType\":\"bytes32[]\"},{\"type\":\"address[]\",\"name\":\"modules\",\"internalType\":\"address[]\"}]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"name\":\"setReserve\",\"inputs\":[{\"type\":\"address\",\"name\":\"_reserve\",\"internalType\":\"contractIReserve\"}]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"name\":\"setSortedOracles\",\"inputs\":[{\"type\":\"address\",\"name\":\"_sortedOracles\",\"internalType\":\"contractISortedOracles\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"address\",\"name\":\"\",\"internalType\":\"contractISortedOracles\"}],\"name\":\"sortedOracles\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"outputs\":[{\"type\":\"uint256\",\"name\":\"amountOut\",\"internalType\":\"uint256\"}],\"name\":\"swapIn\",\"inputs\":[{\"type\":\"bytes32\",\"name\":\"exchangeId\",\"internalType\":\"bytes32\"},{\"type\":\"address\",\"name\":\"tokenIn\",\"internalType\":\"address\"},{\"type\":\"address\",\"name\":\"tokenOut\",\"internalType\":\"address\"},{\"type\":\"uint256\",\"name\":\"amountIn\",\"internalType\":\"uint256\"}]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"outputs\":[{\"type\":\"uint256\",\"name\":\"amountIn\",\"internalType\":\"uint256\"}],\"name\":\"swapOut\",\"inputs\":[{\"type\":\"bytes32\",\"name\":\"exchangeId\",\"internalType\":\"bytes32\"},{\"type\":\"address\",\"name\":\"tokenIn\",\"internalType\":\"address\"},{\"type\":\"address\",\"name\":\"tokenOut\",\"internalType\":\"address\"},{\"type\":\"uint256\",\"name\":\"amountOut\",\"internalType\":\"uint256\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"uint256\",\"name\":\"\",\"internalType\":\"uint256\"}],\"name\":\"tokenPrecisionMultipliers\",\"inputs\":[{\"type\":\"address\",\"name\":\"\",\"internalType\":\"address\"}]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"name\":\"transferOwnership\",\"inputs\":[{\"type\":\"address\",\"name\":\"newOwner\",\"internalType\":\"address\"}]}]",
}

// BiPoolManagerABI is the input ABI used to generate the binding from.
// Deprecated: Use BiPoolManagerMetaData.ABI instead.
var BiPoolManagerABI = BiPoolManagerMetaData.ABI

// BiPoolManager is an auto generated Go binding around an Ethereum contract.
type BiPoolManager struct {
	BiPoolManagerCaller     // Read-only binding to the contract
	BiPoolManagerTransactor // Write-only binding to the contract
	BiPoolManagerFilterer   // Log filterer for contract events
}

// BiPoolManagerCaller is an auto generated read-only Go binding around an Ethereum contract.
type BiPoolManagerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BiPoolManagerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BiPoolManagerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BiPoolManagerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BiPoolManagerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BiPoolManagerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BiPoolManagerSession struct {
	Contract     *BiPoolManager    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// BiPoolManagerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BiPoolManagerCallerSession struct {
	Contract *BiPoolManagerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// BiPoolManagerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BiPoolManagerTransactorSession struct {
	Contract     *BiPoolManagerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// BiPoolManagerRaw is an auto generated low-level Go binding around an Ethereum contract.
type BiPoolManagerRaw struct {
	Contract *BiPoolManager // Generic contract binding to access the raw methods on
}

// BiPoolManagerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BiPoolManagerCallerRaw struct {
	Contract *BiPoolManagerCaller // Generic read-only contract binding to access the raw methods on
}

// BiPoolManagerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BiPoolManagerTransactorRaw struct {
	Contract *BiPoolManagerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBiPoolManager creates a new instance of BiPoolManager, bound to a specific deployed contract.
func NewBiPoolManager(address common.Address, backend bind.ContractBackend) (*BiPoolManager, error) {
	contract, err := bindBiPoolManager(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &BiPoolManager{BiPoolManagerCaller: BiPoolManagerCaller{contract: contract}, BiPoolManagerTransactor: BiPoolManagerTransactor{contract: contract}, BiPoolManagerFilterer: BiPoolManagerFilterer{contract: contract}}, nil
}

// NewBiPoolManagerCaller creates a new read-only instance of BiPoolManager, bound to a specific deployed contract.
func NewBiPoolManagerCaller(address common.Address, caller bind.ContractCaller) (*BiPoolManagerCaller, error) {
	contract, err := bindBiPoolManager(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BiPoolManagerCaller{contract: contract}, nil
}

// NewBiPoolManagerTransactor creates a new write-only instance of BiPoolManager, bound to a specific deployed contract.
func NewBiPoolManagerTransactor(address common.Address, transactor bind.ContractTransactor) (*BiPoolManagerTransactor, error) {
	contract, err := bindBiPoolManager(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BiPoolManagerTransactor{contract: contract}, nil
}

// NewBiPoolManagerFilterer creates a new log filterer instance of BiPoolManager, bound to a specific deployed contract.
func NewBiPoolManagerFilterer(address common.Address, filterer bind.ContractFilterer) (*BiPoolManagerFilterer, error) {
	contract, err := bindBiPoolManager(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BiPoolManagerFilterer{contract: contract}, nil
}

// bindBiPoolManager binds a generic wrapper to an already deployed contract.
func bindBiPoolManager(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BiPoolManagerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BiPoolManager *BiPoolManagerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BiPoolManager.Contract.BiPoolManagerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BiPoolManager *BiPoolManagerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BiPoolManager.Contract.BiPoolManagerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BiPoolManager *BiPoolManagerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BiPoolManager.Contract.BiPoolManagerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BiPoolManager *BiPoolManagerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BiPoolManager.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BiPoolManager *BiPoolManagerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BiPoolManager.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BiPoolManager *BiPoolManagerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BiPoolManager.Contract.contract.Transact(opts, method, params...)
}

// CONSTANTPRODUCT is a free data retrieval call binding the contract method 0xcd8513ba.
//
// Solidity: function CONSTANT_PRODUCT() view returns(bytes32)
func (_BiPoolManager *BiPoolManagerCaller) CONSTANTPRODUCT(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BiPoolManager.contract.Call(opts, &out, "CONSTANT_PRODUCT")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// CONSTANTPRODUCT is a free data retrieval call binding the contract method 0xcd8513ba.
//
// Solidity: function CONSTANT_PRODUCT() view returns(bytes32)
func (_BiPoolManager *BiPoolManagerSession) CONSTANTPRODUCT() ([32]byte, error) {
	return _BiPoolManager.Contract.CONSTANTPRODUCT(&_BiPoolManager.CallOpts)
}

// CONSTANTPRODUCT is a free data retrieval call binding the contract method 0xcd8513ba.
//
// Solidity: function CONSTANT_PRODUCT() view returns(bytes32)
func (_BiPoolManager *BiPoolManagerCallerSession) CONSTANTPRODUCT() ([32]byte, error) {
	return _BiPoolManager.Contract.CONSTANTPRODUCT(&_BiPoolManager.CallOpts)
}

// CONSTANTSUM is a free data retrieval call binding the contract method 0xc0ad52d5.
//
// Solidity: function CONSTANT_SUM() view returns(bytes32)
func (_BiPoolManager *BiPoolManagerCaller) CONSTANTSUM(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BiPoolManager.contract.Call(opts, &out, "CONSTANT_SUM")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// CONSTANTSUM is a free data retrieval call binding the contract method 0xc0ad52d5.
//
// Solidity: function CONSTANT_SUM() view returns(bytes32)
func (_BiPoolManager *BiPoolManagerSession) CONSTANTSUM() ([32]byte, error) {
	return _BiPoolManager.Contract.CONSTANTSUM(&_BiPoolManager.CallOpts)
}

// CONSTANTSUM is a free data retrieval call binding the contract method 0xc0ad52d5.
//
// Solidity: function CONSTANT_SUM() view returns(bytes32)
func (_BiPoolManager *BiPoolManagerCallerSession) CONSTANTSUM() ([32]byte, error) {
	return _BiPoolManager.Contract.CONSTANTSUM(&_BiPoolManager.CallOpts)
}

// BreakerBox is a free data retrieval call binding the contract method 0xf414c5e4.
//
// Solidity: function breakerBox() view returns(address)
func (_BiPoolManager *BiPoolManagerCaller) BreakerBox(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BiPoolManager.contract.Call(opts, &out, "breakerBox")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BreakerBox is a free data retrieval call binding the contract method 0xf414c5e4.
//
// Solidity: function breakerBox() view returns(address)
func (_BiPoolManager *BiPoolManagerSession) BreakerBox() (common.Address, error) {
	return _BiPoolManager.Contract.BreakerBox(&_BiPoolManager.CallOpts)
}

// BreakerBox is a free data retrieval call binding the contract method 0xf414c5e4.
//
// Solidity: function breakerBox() view returns(address)
func (_BiPoolManager *BiPoolManagerCallerSession) BreakerBox() (common.Address, error) {
	return _BiPoolManager.Contract.BreakerBox(&_BiPoolManager.CallOpts)
}

// Broker is a free data retrieval call binding the contract method 0xabff0110.
//
// Solidity: function broker() view returns(address)
func (_BiPoolManager *BiPoolManagerCaller) Broker(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BiPoolManager.contract.Call(opts, &out, "broker")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Broker is a free data retrieval call binding the contract method 0xabff0110.
//
// Solidity: function broker() view returns(address)
func (_BiPoolManager *BiPoolManagerSession) Broker() (common.Address, error) {
	return _BiPoolManager.Contract.Broker(&_BiPoolManager.CallOpts)
}

// Broker is a free data retrieval call binding the contract method 0xabff0110.
//
// Solidity: function broker() view returns(address)
func (_BiPoolManager *BiPoolManagerCallerSession) Broker() (common.Address, error) {
	return _BiPoolManager.Contract.Broker(&_BiPoolManager.CallOpts)
}

// ExchangeIds is a free data retrieval call binding the contract method 0x38b1e9f7.
//
// Solidity: function exchangeIds(uint256 ) view returns(bytes32)
func (_BiPoolManager *BiPoolManagerCaller) ExchangeIds(opts *bind.CallOpts, arg0 *big.Int) ([32]byte, error) {
	var out []interface{}
	err := _BiPoolManager.contract.Call(opts, &out, "exchangeIds", arg0)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ExchangeIds is a free data retrieval call binding the contract method 0x38b1e9f7.
//
// Solidity: function exchangeIds(uint256 ) view returns(bytes32)
func (_BiPoolManager *BiPoolManagerSession) ExchangeIds(arg0 *big.Int) ([32]byte, error) {
	return _BiPoolManager.Contract.ExchangeIds(&_BiPoolManager.CallOpts, arg0)
}

// ExchangeIds is a free data retrieval call binding the contract method 0x38b1e9f7.
//
// Solidity: function exchangeIds(uint256 ) view returns(bytes32)
func (_BiPoolManager *BiPoolManagerCallerSession) ExchangeIds(arg0 *big.Int) ([32]byte, error) {
	return _BiPoolManager.Contract.ExchangeIds(&_BiPoolManager.CallOpts, arg0)
}

// Exchanges is a free data retrieval call binding the contract method 0xd482dda6.
//
// Solidity: function exchanges(bytes32 ) view returns(address asset0, address asset1, address pricingModule, uint256 bucket0, uint256 bucket1, uint256 lastBucketUpdate, ((uint256),address,uint256,uint256,uint256) config)
func (_BiPoolManager *BiPoolManagerCaller) Exchanges(opts *bind.CallOpts, arg0 [32]byte) (struct {
	Asset0           common.Address
	Asset1           common.Address
	PricingModule    common.Address
	Bucket0          *big.Int
	Bucket1          *big.Int
	LastBucketUpdate *big.Int
	Config           IBiPoolManagerPoolConfig
}, error) {
	var out []interface{}
	err := _BiPoolManager.contract.Call(opts, &out, "exchanges", arg0)

	outstruct := new(struct {
		Asset0           common.Address
		Asset1           common.Address
		PricingModule    common.Address
		Bucket0          *big.Int
		Bucket1          *big.Int
		LastBucketUpdate *big.Int
		Config           IBiPoolManagerPoolConfig
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Asset0 = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Asset1 = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	outstruct.PricingModule = *abi.ConvertType(out[2], new(common.Address)).(*common.Address)
	outstruct.Bucket0 = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.Bucket1 = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.LastBucketUpdate = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)
	outstruct.Config = *abi.ConvertType(out[6], new(IBiPoolManagerPoolConfig)).(*IBiPoolManagerPoolConfig)

	return *outstruct, err

}

// Exchanges is a free data retrieval call binding the contract method 0xd482dda6.
//
// Solidity: function exchanges(bytes32 ) view returns(address asset0, address asset1, address pricingModule, uint256 bucket0, uint256 bucket1, uint256 lastBucketUpdate, ((uint256),address,uint256,uint256,uint256) config)
func (_BiPoolManager *BiPoolManagerSession) Exchanges(arg0 [32]byte) (struct {
	Asset0           common.Address
	Asset1           common.Address
	PricingModule    common.Address
	Bucket0          *big.Int
	Bucket1          *big.Int
	LastBucketUpdate *big.Int
	Config           IBiPoolManagerPoolConfig
}, error) {
	return _BiPoolManager.Contract.Exchanges(&_BiPoolManager.CallOpts, arg0)
}

// Exchanges is a free data retrieval call binding the contract method 0xd482dda6.
//
// Solidity: function exchanges(bytes32 ) view returns(address asset0, address asset1, address pricingModule, uint256 bucket0, uint256 bucket1, uint256 lastBucketUpdate, ((uint256),address,uint256,uint256,uint256) config)
func (_BiPoolManager *BiPoolManagerCallerSession) Exchanges(arg0 [32]byte) (struct {
	Asset0           common.Address
	Asset1           common.Address
	PricingModule    common.Address
	Bucket0          *big.Int
	Bucket1          *big.Int
	LastBucketUpdate *big.Int
	Config           IBiPoolManagerPoolConfig
}, error) {
	return _BiPoolManager.Contract.Exchanges(&_BiPoolManager.CallOpts, arg0)
}

// GetAmountIn is a free data retrieval call binding the contract method 0xf670dde1.
//
// Solidity: function getAmountIn(bytes32 exchangeId, address tokenIn, address tokenOut, uint256 amountOut) view returns(uint256 amountIn)
func (_BiPoolManager *BiPoolManagerCaller) GetAmountIn(opts *bind.CallOpts, exchangeId [32]byte, tokenIn common.Address, tokenOut common.Address, amountOut *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _BiPoolManager.contract.Call(opts, &out, "getAmountIn", exchangeId, tokenIn, tokenOut, amountOut)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAmountIn is a free data retrieval call binding the contract method 0xf670dde1.
//
// Solidity: function getAmountIn(bytes32 exchangeId, address tokenIn, address tokenOut, uint256 amountOut) view returns(uint256 amountIn)
func (_BiPoolManager *BiPoolManagerSession) GetAmountIn(exchangeId [32]byte, tokenIn common.Address, tokenOut common.Address, amountOut *big.Int) (*big.Int, error) {
	return _BiPoolManager.Contract.GetAmountIn(&_BiPoolManager.CallOpts, exchangeId, tokenIn, tokenOut, amountOut)
}

// GetAmountIn is a free data retrieval call binding the contract method 0xf670dde1.
//
// Solidity: function getAmountIn(bytes32 exchangeId, address tokenIn, address tokenOut, uint256 amountOut) view returns(uint256 amountIn)
func (_BiPoolManager *BiPoolManagerCallerSession) GetAmountIn(exchangeId [32]byte, tokenIn common.Address, tokenOut common.Address, amountOut *big.Int) (*big.Int, error) {
	return _BiPoolManager.Contract.GetAmountIn(&_BiPoolManager.CallOpts, exchangeId, tokenIn, tokenOut, amountOut)
}

// GetAmountOut is a free data retrieval call binding the contract method 0x93c7e3bc.
//
// Solidity: function getAmountOut(bytes32 exchangeId, address tokenIn, address tokenOut, uint256 amountIn) view returns(uint256 amountOut)
func (_BiPoolManager *BiPoolManagerCaller) GetAmountOut(opts *bind.CallOpts, exchangeId [32]byte, tokenIn common.Address, tokenOut common.Address, amountIn *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _BiPoolManager.contract.Call(opts, &out, "getAmountOut", exchangeId, tokenIn, tokenOut, amountIn)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAmountOut is a free data retrieval call binding the contract method 0x93c7e3bc.
//
// Solidity: function getAmountOut(bytes32 exchangeId, address tokenIn, address tokenOut, uint256 amountIn) view returns(uint256 amountOut)
func (_BiPoolManager *BiPoolManagerSession) GetAmountOut(exchangeId [32]byte, tokenIn common.Address, tokenOut common.Address, amountIn *big.Int) (*big.Int, error) {
	return _BiPoolManager.Contract.GetAmountOut(&_BiPoolManager.CallOpts, exchangeId, tokenIn, tokenOut, amountIn)
}

// GetAmountOut is a free data retrieval call binding the contract method 0x93c7e3bc.
//
// Solidity: function getAmountOut(bytes32 exchangeId, address tokenIn, address tokenOut, uint256 amountIn) view returns(uint256 amountOut)
func (_BiPoolManager *BiPoolManagerCallerSession) GetAmountOut(exchangeId [32]byte, tokenIn common.Address, tokenOut common.Address, amountIn *big.Int) (*big.Int, error) {
	return _BiPoolManager.Contract.GetAmountOut(&_BiPoolManager.CallOpts, exchangeId, tokenIn, tokenOut, amountIn)
}

// GetExchangeIds is a free data retrieval call binding the contract method 0xdc162e36.
//
// Solidity: function getExchangeIds() view returns(bytes32[])
func (_BiPoolManager *BiPoolManagerCaller) GetExchangeIds(opts *bind.CallOpts) ([][32]byte, error) {
	var out []interface{}
	err := _BiPoolManager.contract.Call(opts, &out, "getExchangeIds")

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// GetExchangeIds is a free data retrieval call binding the contract method 0xdc162e36.
//
// Solidity: function getExchangeIds() view returns(bytes32[])
func (_BiPoolManager *BiPoolManagerSession) GetExchangeIds() ([][32]byte, error) {
	return _BiPoolManager.Contract.GetExchangeIds(&_BiPoolManager.CallOpts)
}

// GetExchangeIds is a free data retrieval call binding the contract method 0xdc162e36.
//
// Solidity: function getExchangeIds() view returns(bytes32[])
func (_BiPoolManager *BiPoolManagerCallerSession) GetExchangeIds() ([][32]byte, error) {
	return _BiPoolManager.Contract.GetExchangeIds(&_BiPoolManager.CallOpts)
}

// GetExchanges is a free data retrieval call binding the contract method 0x1e2e3a6b.
//
// Solidity: function getExchanges() view returns((bytes32,address[])[] _exchanges)
func (_BiPoolManager *BiPoolManagerCaller) GetExchanges(opts *bind.CallOpts) ([]IExchangeProviderExchange, error) {
	var out []interface{}
	err := _BiPoolManager.contract.Call(opts, &out, "getExchanges")

	if err != nil {
		return *new([]IExchangeProviderExchange), err
	}

	out0 := *abi.ConvertType(out[0], new([]IExchangeProviderExchange)).(*[]IExchangeProviderExchange)

	return out0, err

}

// GetExchanges is a free data retrieval call binding the contract method 0x1e2e3a6b.
//
// Solidity: function getExchanges() view returns((bytes32,address[])[] _exchanges)
func (_BiPoolManager *BiPoolManagerSession) GetExchanges() ([]IExchangeProviderExchange, error) {
	return _BiPoolManager.Contract.GetExchanges(&_BiPoolManager.CallOpts)
}

// GetExchanges is a free data retrieval call binding the contract method 0x1e2e3a6b.
//
// Solidity: function getExchanges() view returns((bytes32,address[])[] _exchanges)
func (_BiPoolManager *BiPoolManagerCallerSession) GetExchanges() ([]IExchangeProviderExchange, error) {
	return _BiPoolManager.Contract.GetExchanges(&_BiPoolManager.CallOpts)
}

// GetPoolExchange is a free data retrieval call binding the contract method 0x278488a4.
//
// Solidity: function getPoolExchange(bytes32 exchangeId) view returns((address,address,address,uint256,uint256,uint256,((uint256),address,uint256,uint256,uint256)) exchange)
func (_BiPoolManager *BiPoolManagerCaller) GetPoolExchange(opts *bind.CallOpts, exchangeId [32]byte) (IBiPoolManagerPoolExchange, error) {
	var out []interface{}
	err := _BiPoolManager.contract.Call(opts, &out, "getPoolExchange", exchangeId)

	if err != nil {
		return *new(IBiPoolManagerPoolExchange), err
	}

	out0 := *abi.ConvertType(out[0], new(IBiPoolManagerPoolExchange)).(*IBiPoolManagerPoolExchange)

	return out0, err

}

// GetPoolExchange is a free data retrieval call binding the contract method 0x278488a4.
//
// Solidity: function getPoolExchange(bytes32 exchangeId) view returns((address,address,address,uint256,uint256,uint256,((uint256),address,uint256,uint256,uint256)) exchange)
func (_BiPoolManager *BiPoolManagerSession) GetPoolExchange(exchangeId [32]byte) (IBiPoolManagerPoolExchange, error) {
	return _BiPoolManager.Contract.GetPoolExchange(&_BiPoolManager.CallOpts, exchangeId)
}

// GetPoolExchange is a free data retrieval call binding the contract method 0x278488a4.
//
// Solidity: function getPoolExchange(bytes32 exchangeId) view returns((address,address,address,uint256,uint256,uint256,((uint256),address,uint256,uint256,uint256)) exchange)
func (_BiPoolManager *BiPoolManagerCallerSession) GetPoolExchange(exchangeId [32]byte) (IBiPoolManagerPoolExchange, error) {
	return _BiPoolManager.Contract.GetPoolExchange(&_BiPoolManager.CallOpts, exchangeId)
}

// Initialized is a free data retrieval call binding the contract method 0x158ef93e.
//
// Solidity: function initialized() view returns(bool)
func (_BiPoolManager *BiPoolManagerCaller) Initialized(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _BiPoolManager.contract.Call(opts, &out, "initialized")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Initialized is a free data retrieval call binding the contract method 0x158ef93e.
//
// Solidity: function initialized() view returns(bool)
func (_BiPoolManager *BiPoolManagerSession) Initialized() (bool, error) {
	return _BiPoolManager.Contract.Initialized(&_BiPoolManager.CallOpts)
}

// Initialized is a free data retrieval call binding the contract method 0x158ef93e.
//
// Solidity: function initialized() view returns(bool)
func (_BiPoolManager *BiPoolManagerCallerSession) Initialized() (bool, error) {
	return _BiPoolManager.Contract.Initialized(&_BiPoolManager.CallOpts)
}

// IsOwner is a free data retrieval call binding the contract method 0x8f32d59b.
//
// Solidity: function isOwner() view returns(bool)
func (_BiPoolManager *BiPoolManagerCaller) IsOwner(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _BiPoolManager.contract.Call(opts, &out, "isOwner")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsOwner is a free data retrieval call binding the contract method 0x8f32d59b.
//
// Solidity: function isOwner() view returns(bool)
func (_BiPoolManager *BiPoolManagerSession) IsOwner() (bool, error) {
	return _BiPoolManager.Contract.IsOwner(&_BiPoolManager.CallOpts)
}

// IsOwner is a free data retrieval call binding the contract method 0x8f32d59b.
//
// Solidity: function isOwner() view returns(bool)
func (_BiPoolManager *BiPoolManagerCallerSession) IsOwner() (bool, error) {
	return _BiPoolManager.Contract.IsOwner(&_BiPoolManager.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_BiPoolManager *BiPoolManagerCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BiPoolManager.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_BiPoolManager *BiPoolManagerSession) Owner() (common.Address, error) {
	return _BiPoolManager.Contract.Owner(&_BiPoolManager.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_BiPoolManager *BiPoolManagerCallerSession) Owner() (common.Address, error) {
	return _BiPoolManager.Contract.Owner(&_BiPoolManager.CallOpts)
}

// PricingModules is a free data retrieval call binding the contract method 0xeaaba701.
//
// Solidity: function pricingModules(bytes32 ) view returns(address)
func (_BiPoolManager *BiPoolManagerCaller) PricingModules(opts *bind.CallOpts, arg0 [32]byte) (common.Address, error) {
	var out []interface{}
	err := _BiPoolManager.contract.Call(opts, &out, "pricingModules", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PricingModules is a free data retrieval call binding the contract method 0xeaaba701.
//
// Solidity: function pricingModules(bytes32 ) view returns(address)
func (_BiPoolManager *BiPoolManagerSession) PricingModules(arg0 [32]byte) (common.Address, error) {
	return _BiPoolManager.Contract.PricingModules(&_BiPoolManager.CallOpts, arg0)
}

// PricingModules is a free data retrieval call binding the contract method 0xeaaba701.
//
// Solidity: function pricingModules(bytes32 ) view returns(address)
func (_BiPoolManager *BiPoolManagerCallerSession) PricingModules(arg0 [32]byte) (common.Address, error) {
	return _BiPoolManager.Contract.PricingModules(&_BiPoolManager.CallOpts, arg0)
}

// Reserve is a free data retrieval call binding the contract method 0xcd3293de.
//
// Solidity: function reserve() view returns(address)
func (_BiPoolManager *BiPoolManagerCaller) Reserve(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BiPoolManager.contract.Call(opts, &out, "reserve")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Reserve is a free data retrieval call binding the contract method 0xcd3293de.
//
// Solidity: function reserve() view returns(address)
func (_BiPoolManager *BiPoolManagerSession) Reserve() (common.Address, error) {
	return _BiPoolManager.Contract.Reserve(&_BiPoolManager.CallOpts)
}

// Reserve is a free data retrieval call binding the contract method 0xcd3293de.
//
// Solidity: function reserve() view returns(address)
func (_BiPoolManager *BiPoolManagerCallerSession) Reserve() (common.Address, error) {
	return _BiPoolManager.Contract.Reserve(&_BiPoolManager.CallOpts)
}

// SortedOracles is a free data retrieval call binding the contract method 0x132e8aa7.
//
// Solidity: function sortedOracles() view returns(address)
func (_BiPoolManager *BiPoolManagerCaller) SortedOracles(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BiPoolManager.contract.Call(opts, &out, "sortedOracles")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SortedOracles is a free data retrieval call binding the contract method 0x132e8aa7.
//
// Solidity: function sortedOracles() view returns(address)
func (_BiPoolManager *BiPoolManagerSession) SortedOracles() (common.Address, error) {
	return _BiPoolManager.Contract.SortedOracles(&_BiPoolManager.CallOpts)
}

// SortedOracles is a free data retrieval call binding the contract method 0x132e8aa7.
//
// Solidity: function sortedOracles() view returns(address)
func (_BiPoolManager *BiPoolManagerCallerSession) SortedOracles() (common.Address, error) {
	return _BiPoolManager.Contract.SortedOracles(&_BiPoolManager.CallOpts)
}

// TokenPrecisionMultipliers is a free data retrieval call binding the contract method 0x45b2b467.
//
// Solidity: function tokenPrecisionMultipliers(address ) view returns(uint256)
func (_BiPoolManager *BiPoolManagerCaller) TokenPrecisionMultipliers(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BiPoolManager.contract.Call(opts, &out, "tokenPrecisionMultipliers", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TokenPrecisionMultipliers is a free data retrieval call binding the contract method 0x45b2b467.
//
// Solidity: function tokenPrecisionMultipliers(address ) view returns(uint256)
func (_BiPoolManager *BiPoolManagerSession) TokenPrecisionMultipliers(arg0 common.Address) (*big.Int, error) {
	return _BiPoolManager.Contract.TokenPrecisionMultipliers(&_BiPoolManager.CallOpts, arg0)
}

// TokenPrecisionMultipliers is a free data retrieval call binding the contract method 0x45b2b467.
//
// Solidity: function tokenPrecisionMultipliers(address ) view returns(uint256)
func (_BiPoolManager *BiPoolManagerCallerSession) TokenPrecisionMultipliers(arg0 common.Address) (*big.Int, error) {
	return _BiPoolManager.Contract.TokenPrecisionMultipliers(&_BiPoolManager.CallOpts, arg0)
}

// CreateExchange is a paid mutator transaction binding the contract method 0xb0898691.
//
// Solidity: function createExchange((address,address,address,uint256,uint256,uint256,((uint256),address,uint256,uint256,uint256)) _exchange) returns(bytes32 exchangeId)
func (_BiPoolManager *BiPoolManagerTransactor) CreateExchange(opts *bind.TransactOpts, _exchange IBiPoolManagerPoolExchange) (*types.Transaction, error) {
	return _BiPoolManager.contract.Transact(opts, "createExchange", _exchange)
}

// CreateExchange is a paid mutator transaction binding the contract method 0xb0898691.
//
// Solidity: function createExchange((address,address,address,uint256,uint256,uint256,((uint256),address,uint256,uint256,uint256)) _exchange) returns(bytes32 exchangeId)
func (_BiPoolManager *BiPoolManagerSession) CreateExchange(_exchange IBiPoolManagerPoolExchange) (*types.Transaction, error) {
	return _BiPoolManager.Contract.CreateExchange(&_BiPoolManager.TransactOpts, _exchange)
}

// CreateExchange is a paid mutator transaction binding the contract method 0xb0898691.
//
// Solidity: function createExchange((address,address,address,uint256,uint256,uint256,((uint256),address,uint256,uint256,uint256)) _exchange) returns(bytes32 exchangeId)
func (_BiPoolManager *BiPoolManagerTransactorSession) CreateExchange(_exchange IBiPoolManagerPoolExchange) (*types.Transaction, error) {
	return _BiPoolManager.Contract.CreateExchange(&_BiPoolManager.TransactOpts, _exchange)
}

// DestroyExchange is a paid mutator transaction binding the contract method 0xe46eb5b6.
//
// Solidity: function destroyExchange(bytes32 exchangeId, uint256 exchangeIdIndex) returns(bool destroyed)
func (_BiPoolManager *BiPoolManagerTransactor) DestroyExchange(opts *bind.TransactOpts, exchangeId [32]byte, exchangeIdIndex *big.Int) (*types.Transaction, error) {
	return _BiPoolManager.contract.Transact(opts, "destroyExchange", exchangeId, exchangeIdIndex)
}

// DestroyExchange is a paid mutator transaction binding the contract method 0xe46eb5b6.
//
// Solidity: function destroyExchange(bytes32 exchangeId, uint256 exchangeIdIndex) returns(bool destroyed)
func (_BiPoolManager *BiPoolManagerSession) DestroyExchange(exchangeId [32]byte, exchangeIdIndex *big.Int) (*types.Transaction, error) {
	return _BiPoolManager.Contract.DestroyExchange(&_BiPoolManager.TransactOpts, exchangeId, exchangeIdIndex)
}

// DestroyExchange is a paid mutator transaction binding the contract method 0xe46eb5b6.
//
// Solidity: function destroyExchange(bytes32 exchangeId, uint256 exchangeIdIndex) returns(bool destroyed)
func (_BiPoolManager *BiPoolManagerTransactorSession) DestroyExchange(exchangeId [32]byte, exchangeIdIndex *big.Int) (*types.Transaction, error) {
	return _BiPoolManager.Contract.DestroyExchange(&_BiPoolManager.TransactOpts, exchangeId, exchangeIdIndex)
}

// Initialize is a paid mutator transaction binding the contract method 0xf8c8765e.
//
// Solidity: function initialize(address _broker, address _reserve, address _sortedOracles, address _breakerBox) returns()
func (_BiPoolManager *BiPoolManagerTransactor) Initialize(opts *bind.TransactOpts, _broker common.Address, _reserve common.Address, _sortedOracles common.Address, _breakerBox common.Address) (*types.Transaction, error) {
	return _BiPoolManager.contract.Transact(opts, "initialize", _broker, _reserve, _sortedOracles, _breakerBox)
}

// Initialize is a paid mutator transaction binding the contract method 0xf8c8765e.
//
// Solidity: function initialize(address _broker, address _reserve, address _sortedOracles, address _breakerBox) returns()
func (_BiPoolManager *BiPoolManagerSession) Initialize(_broker common.Address, _reserve common.Address, _sortedOracles common.Address, _breakerBox common.Address) (*types.Transaction, error) {
	return _BiPoolManager.Contract.Initialize(&_BiPoolManager.TransactOpts, _broker, _reserve, _sortedOracles, _breakerBox)
}

// Initialize is a paid mutator transaction binding the contract method 0xf8c8765e.
//
// Solidity: function initialize(address _broker, address _reserve, address _sortedOracles, address _breakerBox) returns()
func (_BiPoolManager *BiPoolManagerTransactorSession) Initialize(_broker common.Address, _reserve common.Address, _sortedOracles common.Address, _breakerBox common.Address) (*types.Transaction, error) {
	return _BiPoolManager.Contract.Initialize(&_BiPoolManager.TransactOpts, _broker, _reserve, _sortedOracles, _breakerBox)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_BiPoolManager *BiPoolManagerTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BiPoolManager.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_BiPoolManager *BiPoolManagerSession) RenounceOwnership() (*types.Transaction, error) {
	return _BiPoolManager.Contract.RenounceOwnership(&_BiPoolManager.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_BiPoolManager *BiPoolManagerTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _BiPoolManager.Contract.RenounceOwnership(&_BiPoolManager.TransactOpts)
}

// SetBreakerBox is a paid mutator transaction binding the contract method 0x040bbd35.
//
// Solidity: function setBreakerBox(address _breakerBox) returns()
func (_BiPoolManager *BiPoolManagerTransactor) SetBreakerBox(opts *bind.TransactOpts, _breakerBox common.Address) (*types.Transaction, error) {
	return _BiPoolManager.contract.Transact(opts, "setBreakerBox", _breakerBox)
}

// SetBreakerBox is a paid mutator transaction binding the contract method 0x040bbd35.
//
// Solidity: function setBreakerBox(address _breakerBox) returns()
func (_BiPoolManager *BiPoolManagerSession) SetBreakerBox(_breakerBox common.Address) (*types.Transaction, error) {
	return _BiPoolManager.Contract.SetBreakerBox(&_BiPoolManager.TransactOpts, _breakerBox)
}

// SetBreakerBox is a paid mutator transaction binding the contract method 0x040bbd35.
//
// Solidity: function setBreakerBox(address _breakerBox) returns()
func (_BiPoolManager *BiPoolManagerTransactorSession) SetBreakerBox(_breakerBox common.Address) (*types.Transaction, error) {
	return _BiPoolManager.Contract.SetBreakerBox(&_BiPoolManager.TransactOpts, _breakerBox)
}

// SetBroker is a paid mutator transaction binding the contract method 0xbf0d0213.
//
// Solidity: function setBroker(address _broker) returns()
func (_BiPoolManager *BiPoolManagerTransactor) SetBroker(opts *bind.TransactOpts, _broker common.Address) (*types.Transaction, error) {
	return _BiPoolManager.contract.Transact(opts, "setBroker", _broker)
}

// SetBroker is a paid mutator transaction binding the contract method 0xbf0d0213.
//
// Solidity: function setBroker(address _broker) returns()
func (_BiPoolManager *BiPoolManagerSession) SetBroker(_broker common.Address) (*types.Transaction, error) {
	return _BiPoolManager.Contract.SetBroker(&_BiPoolManager.TransactOpts, _broker)
}

// SetBroker is a paid mutator transaction binding the contract method 0xbf0d0213.
//
// Solidity: function setBroker(address _broker) returns()
func (_BiPoolManager *BiPoolManagerTransactorSession) SetBroker(_broker common.Address) (*types.Transaction, error) {
	return _BiPoolManager.Contract.SetBroker(&_BiPoolManager.TransactOpts, _broker)
}

// SetPricingModules is a paid mutator transaction binding the contract method 0x45015421.
//
// Solidity: function setPricingModules(bytes32[] identifiers, address[] modules) returns()
func (_BiPoolManager *BiPoolManagerTransactor) SetPricingModules(opts *bind.TransactOpts, identifiers [][32]byte, modules []common.Address) (*types.Transaction, error) {
	return _BiPoolManager.contract.Transact(opts, "setPricingModules", identifiers, modules)
}

// SetPricingModules is a paid mutator transaction binding the contract method 0x45015421.
//
// Solidity: function setPricingModules(bytes32[] identifiers, address[] modules) returns()
func (_BiPoolManager *BiPoolManagerSession) SetPricingModules(identifiers [][32]byte, modules []common.Address) (*types.Transaction, error) {
	return _BiPoolManager.Contract.SetPricingModules(&_BiPoolManager.TransactOpts, identifiers, modules)
}

// SetPricingModules is a paid mutator transaction binding the contract method 0x45015421.
//
// Solidity: function setPricingModules(bytes32[] identifiers, address[] modules) returns()
func (_BiPoolManager *BiPoolManagerTransactorSession) SetPricingModules(identifiers [][32]byte, modules []common.Address) (*types.Transaction, error) {
	return _BiPoolManager.Contract.SetPricingModules(&_BiPoolManager.TransactOpts, identifiers, modules)
}

// SetReserve is a paid mutator transaction binding the contract method 0x9cecc80a.
//
// Solidity: function setReserve(address _reserve) returns()
func (_BiPoolManager *BiPoolManagerTransactor) SetReserve(opts *bind.TransactOpts, _reserve common.Address) (*types.Transaction, error) {
	return _BiPoolManager.contract.Transact(opts, "setReserve", _reserve)
}

// SetReserve is a paid mutator transaction binding the contract method 0x9cecc80a.
//
// Solidity: function setReserve(address _reserve) returns()
func (_BiPoolManager *BiPoolManagerSession) SetReserve(_reserve common.Address) (*types.Transaction, error) {
	return _BiPoolManager.Contract.SetReserve(&_BiPoolManager.TransactOpts, _reserve)
}

// SetReserve is a paid mutator transaction binding the contract method 0x9cecc80a.
//
// Solidity: function setReserve(address _reserve) returns()
func (_BiPoolManager *BiPoolManagerTransactorSession) SetReserve(_reserve common.Address) (*types.Transaction, error) {
	return _BiPoolManager.Contract.SetReserve(&_BiPoolManager.TransactOpts, _reserve)
}

// SetSortedOracles is a paid mutator transaction binding the contract method 0x4afb215e.
//
// Solidity: function setSortedOracles(address _sortedOracles) returns()
func (_BiPoolManager *BiPoolManagerTransactor) SetSortedOracles(opts *bind.TransactOpts, _sortedOracles common.Address) (*types.Transaction, error) {
	return _BiPoolManager.contract.Transact(opts, "setSortedOracles", _sortedOracles)
}

// SetSortedOracles is a paid mutator transaction binding the contract method 0x4afb215e.
//
// Solidity: function setSortedOracles(address _sortedOracles) returns()
func (_BiPoolManager *BiPoolManagerSession) SetSortedOracles(_sortedOracles common.Address) (*types.Transaction, error) {
	return _BiPoolManager.Contract.SetSortedOracles(&_BiPoolManager.TransactOpts, _sortedOracles)
}

// SetSortedOracles is a paid mutator transaction binding the contract method 0x4afb215e.
//
// Solidity: function setSortedOracles(address _sortedOracles) returns()
func (_BiPoolManager *BiPoolManagerTransactorSession) SetSortedOracles(_sortedOracles common.Address) (*types.Transaction, error) {
	return _BiPoolManager.Contract.SetSortedOracles(&_BiPoolManager.TransactOpts, _sortedOracles)
}

// SwapIn is a paid mutator transaction binding the contract method 0x42bfc99c.
//
// Solidity: function swapIn(bytes32 exchangeId, address tokenIn, address tokenOut, uint256 amountIn) returns(uint256 amountOut)
func (_BiPoolManager *BiPoolManagerTransactor) SwapIn(opts *bind.TransactOpts, exchangeId [32]byte, tokenIn common.Address, tokenOut common.Address, amountIn *big.Int) (*types.Transaction, error) {
	return _BiPoolManager.contract.Transact(opts, "swapIn", exchangeId, tokenIn, tokenOut, amountIn)
}

// SwapIn is a paid mutator transaction binding the contract method 0x42bfc99c.
//
// Solidity: function swapIn(bytes32 exchangeId, address tokenIn, address tokenOut, uint256 amountIn) returns(uint256 amountOut)
func (_BiPoolManager *BiPoolManagerSession) SwapIn(exchangeId [32]byte, tokenIn common.Address, tokenOut common.Address, amountIn *big.Int) (*types.Transaction, error) {
	return _BiPoolManager.Contract.SwapIn(&_BiPoolManager.TransactOpts, exchangeId, tokenIn, tokenOut, amountIn)
}

// SwapIn is a paid mutator transaction binding the contract method 0x42bfc99c.
//
// Solidity: function swapIn(bytes32 exchangeId, address tokenIn, address tokenOut, uint256 amountIn) returns(uint256 amountOut)
func (_BiPoolManager *BiPoolManagerTransactorSession) SwapIn(exchangeId [32]byte, tokenIn common.Address, tokenOut common.Address, amountIn *big.Int) (*types.Transaction, error) {
	return _BiPoolManager.Contract.SwapIn(&_BiPoolManager.TransactOpts, exchangeId, tokenIn, tokenOut, amountIn)
}

// SwapOut is a paid mutator transaction binding the contract method 0xd3385d05.
//
// Solidity: function swapOut(bytes32 exchangeId, address tokenIn, address tokenOut, uint256 amountOut) returns(uint256 amountIn)
func (_BiPoolManager *BiPoolManagerTransactor) SwapOut(opts *bind.TransactOpts, exchangeId [32]byte, tokenIn common.Address, tokenOut common.Address, amountOut *big.Int) (*types.Transaction, error) {
	return _BiPoolManager.contract.Transact(opts, "swapOut", exchangeId, tokenIn, tokenOut, amountOut)
}

// SwapOut is a paid mutator transaction binding the contract method 0xd3385d05.
//
// Solidity: function swapOut(bytes32 exchangeId, address tokenIn, address tokenOut, uint256 amountOut) returns(uint256 amountIn)
func (_BiPoolManager *BiPoolManagerSession) SwapOut(exchangeId [32]byte, tokenIn common.Address, tokenOut common.Address, amountOut *big.Int) (*types.Transaction, error) {
	return _BiPoolManager.Contract.SwapOut(&_BiPoolManager.TransactOpts, exchangeId, tokenIn, tokenOut, amountOut)
}

// SwapOut is a paid mutator transaction binding the contract method 0xd3385d05.
//
// Solidity: function swapOut(bytes32 exchangeId, address tokenIn, address tokenOut, uint256 amountOut) returns(uint256 amountIn)
func (_BiPoolManager *BiPoolManagerTransactorSession) SwapOut(exchangeId [32]byte, tokenIn common.Address, tokenOut common.Address, amountOut *big.Int) (*types.Transaction, error) {
	return _BiPoolManager.Contract.SwapOut(&_BiPoolManager.TransactOpts, exchangeId, tokenIn, tokenOut, amountOut)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_BiPoolManager *BiPoolManagerTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _BiPoolManager.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_BiPoolManager *BiPoolManagerSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _BiPoolManager.Contract.TransferOwnership(&_BiPoolManager.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_BiPoolManager *BiPoolManagerTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _BiPoolManager.Contract.TransferOwnership(&_BiPoolManager.TransactOpts, newOwner)
}

// BiPoolManagerBreakerBoxUpdatedIterator is returned from FilterBreakerBoxUpdated and is used to iterate over the raw logs and unpacked data for BreakerBoxUpdated events raised by the BiPoolManager contract.
type BiPoolManagerBreakerBoxUpdatedIterator struct {
	Event *BiPoolManagerBreakerBoxUpdated // Event containing the contract specifics and raw log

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
func (it *BiPoolManagerBreakerBoxUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BiPoolManagerBreakerBoxUpdated)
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
		it.Event = new(BiPoolManagerBreakerBoxUpdated)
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
func (it *BiPoolManagerBreakerBoxUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BiPoolManagerBreakerBoxUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BiPoolManagerBreakerBoxUpdated represents a BreakerBoxUpdated event raised by the BiPoolManager contract.
type BiPoolManagerBreakerBoxUpdated struct {
	NewBreakerBox common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterBreakerBoxUpdated is a free log retrieval operation binding the contract event 0x21921b3b46ef2c939e85d6a14410c6e3b9ce132b66e944357ff4f789f68e00e2.
//
// Solidity: event BreakerBoxUpdated(address newBreakerBox)
func (_BiPoolManager *BiPoolManagerFilterer) FilterBreakerBoxUpdated(opts *bind.FilterOpts) (*BiPoolManagerBreakerBoxUpdatedIterator, error) {

	logs, sub, err := _BiPoolManager.contract.FilterLogs(opts, "BreakerBoxUpdated")
	if err != nil {
		return nil, err
	}
	return &BiPoolManagerBreakerBoxUpdatedIterator{contract: _BiPoolManager.contract, event: "BreakerBoxUpdated", logs: logs, sub: sub}, nil
}

// WatchBreakerBoxUpdated is a free log subscription operation binding the contract event 0x21921b3b46ef2c939e85d6a14410c6e3b9ce132b66e944357ff4f789f68e00e2.
//
// Solidity: event BreakerBoxUpdated(address newBreakerBox)
func (_BiPoolManager *BiPoolManagerFilterer) WatchBreakerBoxUpdated(opts *bind.WatchOpts, sink chan<- *BiPoolManagerBreakerBoxUpdated) (event.Subscription, error) {

	logs, sub, err := _BiPoolManager.contract.WatchLogs(opts, "BreakerBoxUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BiPoolManagerBreakerBoxUpdated)
				if err := _BiPoolManager.contract.UnpackLog(event, "BreakerBoxUpdated", log); err != nil {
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

// ParseBreakerBoxUpdated is a log parse operation binding the contract event 0x21921b3b46ef2c939e85d6a14410c6e3b9ce132b66e944357ff4f789f68e00e2.
//
// Solidity: event BreakerBoxUpdated(address newBreakerBox)
func (_BiPoolManager *BiPoolManagerFilterer) ParseBreakerBoxUpdated(log types.Log) (*BiPoolManagerBreakerBoxUpdated, error) {
	event := new(BiPoolManagerBreakerBoxUpdated)
	if err := _BiPoolManager.contract.UnpackLog(event, "BreakerBoxUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BiPoolManagerBrokerUpdatedIterator is returned from FilterBrokerUpdated and is used to iterate over the raw logs and unpacked data for BrokerUpdated events raised by the BiPoolManager contract.
type BiPoolManagerBrokerUpdatedIterator struct {
	Event *BiPoolManagerBrokerUpdated // Event containing the contract specifics and raw log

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
func (it *BiPoolManagerBrokerUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BiPoolManagerBrokerUpdated)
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
		it.Event = new(BiPoolManagerBrokerUpdated)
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
func (it *BiPoolManagerBrokerUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BiPoolManagerBrokerUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BiPoolManagerBrokerUpdated represents a BrokerUpdated event raised by the BiPoolManager contract.
type BiPoolManagerBrokerUpdated struct {
	NewBroker common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterBrokerUpdated is a free log retrieval operation binding the contract event 0x865dab7821134b6eb27cba259b40e33bbc1b898e970a535a18a83147f380a51f.
//
// Solidity: event BrokerUpdated(address indexed newBroker)
func (_BiPoolManager *BiPoolManagerFilterer) FilterBrokerUpdated(opts *bind.FilterOpts, newBroker []common.Address) (*BiPoolManagerBrokerUpdatedIterator, error) {

	var newBrokerRule []interface{}
	for _, newBrokerItem := range newBroker {
		newBrokerRule = append(newBrokerRule, newBrokerItem)
	}

	logs, sub, err := _BiPoolManager.contract.FilterLogs(opts, "BrokerUpdated", newBrokerRule)
	if err != nil {
		return nil, err
	}
	return &BiPoolManagerBrokerUpdatedIterator{contract: _BiPoolManager.contract, event: "BrokerUpdated", logs: logs, sub: sub}, nil
}

// WatchBrokerUpdated is a free log subscription operation binding the contract event 0x865dab7821134b6eb27cba259b40e33bbc1b898e970a535a18a83147f380a51f.
//
// Solidity: event BrokerUpdated(address indexed newBroker)
func (_BiPoolManager *BiPoolManagerFilterer) WatchBrokerUpdated(opts *bind.WatchOpts, sink chan<- *BiPoolManagerBrokerUpdated, newBroker []common.Address) (event.Subscription, error) {

	var newBrokerRule []interface{}
	for _, newBrokerItem := range newBroker {
		newBrokerRule = append(newBrokerRule, newBrokerItem)
	}

	logs, sub, err := _BiPoolManager.contract.WatchLogs(opts, "BrokerUpdated", newBrokerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BiPoolManagerBrokerUpdated)
				if err := _BiPoolManager.contract.UnpackLog(event, "BrokerUpdated", log); err != nil {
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

// ParseBrokerUpdated is a log parse operation binding the contract event 0x865dab7821134b6eb27cba259b40e33bbc1b898e970a535a18a83147f380a51f.
//
// Solidity: event BrokerUpdated(address indexed newBroker)
func (_BiPoolManager *BiPoolManagerFilterer) ParseBrokerUpdated(log types.Log) (*BiPoolManagerBrokerUpdated, error) {
	event := new(BiPoolManagerBrokerUpdated)
	if err := _BiPoolManager.contract.UnpackLog(event, "BrokerUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BiPoolManagerBucketsUpdatedIterator is returned from FilterBucketsUpdated and is used to iterate over the raw logs and unpacked data for BucketsUpdated events raised by the BiPoolManager contract.
type BiPoolManagerBucketsUpdatedIterator struct {
	Event *BiPoolManagerBucketsUpdated // Event containing the contract specifics and raw log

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
func (it *BiPoolManagerBucketsUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BiPoolManagerBucketsUpdated)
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
		it.Event = new(BiPoolManagerBucketsUpdated)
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
func (it *BiPoolManagerBucketsUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BiPoolManagerBucketsUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BiPoolManagerBucketsUpdated represents a BucketsUpdated event raised by the BiPoolManager contract.
type BiPoolManagerBucketsUpdated struct {
	ExchangeId [32]byte
	Bucket0    *big.Int
	Bucket1    *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterBucketsUpdated is a free log retrieval operation binding the contract event 0x949f5db193cbfa01f2d443b1c656bfede15497de0d86838cea089bd60c438342.
//
// Solidity: event BucketsUpdated(bytes32 indexed exchangeId, uint256 bucket0, uint256 bucket1)
func (_BiPoolManager *BiPoolManagerFilterer) FilterBucketsUpdated(opts *bind.FilterOpts, exchangeId [][32]byte) (*BiPoolManagerBucketsUpdatedIterator, error) {

	var exchangeIdRule []interface{}
	for _, exchangeIdItem := range exchangeId {
		exchangeIdRule = append(exchangeIdRule, exchangeIdItem)
	}

	logs, sub, err := _BiPoolManager.contract.FilterLogs(opts, "BucketsUpdated", exchangeIdRule)
	if err != nil {
		return nil, err
	}
	return &BiPoolManagerBucketsUpdatedIterator{contract: _BiPoolManager.contract, event: "BucketsUpdated", logs: logs, sub: sub}, nil
}

// WatchBucketsUpdated is a free log subscription operation binding the contract event 0x949f5db193cbfa01f2d443b1c656bfede15497de0d86838cea089bd60c438342.
//
// Solidity: event BucketsUpdated(bytes32 indexed exchangeId, uint256 bucket0, uint256 bucket1)
func (_BiPoolManager *BiPoolManagerFilterer) WatchBucketsUpdated(opts *bind.WatchOpts, sink chan<- *BiPoolManagerBucketsUpdated, exchangeId [][32]byte) (event.Subscription, error) {

	var exchangeIdRule []interface{}
	for _, exchangeIdItem := range exchangeId {
		exchangeIdRule = append(exchangeIdRule, exchangeIdItem)
	}

	logs, sub, err := _BiPoolManager.contract.WatchLogs(opts, "BucketsUpdated", exchangeIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BiPoolManagerBucketsUpdated)
				if err := _BiPoolManager.contract.UnpackLog(event, "BucketsUpdated", log); err != nil {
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

// ParseBucketsUpdated is a log parse operation binding the contract event 0x949f5db193cbfa01f2d443b1c656bfede15497de0d86838cea089bd60c438342.
//
// Solidity: event BucketsUpdated(bytes32 indexed exchangeId, uint256 bucket0, uint256 bucket1)
func (_BiPoolManager *BiPoolManagerFilterer) ParseBucketsUpdated(log types.Log) (*BiPoolManagerBucketsUpdated, error) {
	event := new(BiPoolManagerBucketsUpdated)
	if err := _BiPoolManager.contract.UnpackLog(event, "BucketsUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BiPoolManagerExchangeCreatedIterator is returned from FilterExchangeCreated and is used to iterate over the raw logs and unpacked data for ExchangeCreated events raised by the BiPoolManager contract.
type BiPoolManagerExchangeCreatedIterator struct {
	Event *BiPoolManagerExchangeCreated // Event containing the contract specifics and raw log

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
func (it *BiPoolManagerExchangeCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BiPoolManagerExchangeCreated)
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
		it.Event = new(BiPoolManagerExchangeCreated)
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
func (it *BiPoolManagerExchangeCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BiPoolManagerExchangeCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BiPoolManagerExchangeCreated represents a ExchangeCreated event raised by the BiPoolManager contract.
type BiPoolManagerExchangeCreated struct {
	ExchangeId    [32]byte
	Asset0        common.Address
	Asset1        common.Address
	PricingModule common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterExchangeCreated is a free log retrieval operation binding the contract event 0xb374789237d43aed0f75b4c50a45793fd70e354bb96eecd573f35f5d509d78a1.
//
// Solidity: event ExchangeCreated(bytes32 indexed exchangeId, address indexed asset0, address indexed asset1, address pricingModule)
func (_BiPoolManager *BiPoolManagerFilterer) FilterExchangeCreated(opts *bind.FilterOpts, exchangeId [][32]byte, asset0 []common.Address, asset1 []common.Address) (*BiPoolManagerExchangeCreatedIterator, error) {

	var exchangeIdRule []interface{}
	for _, exchangeIdItem := range exchangeId {
		exchangeIdRule = append(exchangeIdRule, exchangeIdItem)
	}
	var asset0Rule []interface{}
	for _, asset0Item := range asset0 {
		asset0Rule = append(asset0Rule, asset0Item)
	}
	var asset1Rule []interface{}
	for _, asset1Item := range asset1 {
		asset1Rule = append(asset1Rule, asset1Item)
	}

	logs, sub, err := _BiPoolManager.contract.FilterLogs(opts, "ExchangeCreated", exchangeIdRule, asset0Rule, asset1Rule)
	if err != nil {
		return nil, err
	}
	return &BiPoolManagerExchangeCreatedIterator{contract: _BiPoolManager.contract, event: "ExchangeCreated", logs: logs, sub: sub}, nil
}

// WatchExchangeCreated is a free log subscription operation binding the contract event 0xb374789237d43aed0f75b4c50a45793fd70e354bb96eecd573f35f5d509d78a1.
//
// Solidity: event ExchangeCreated(bytes32 indexed exchangeId, address indexed asset0, address indexed asset1, address pricingModule)
func (_BiPoolManager *BiPoolManagerFilterer) WatchExchangeCreated(opts *bind.WatchOpts, sink chan<- *BiPoolManagerExchangeCreated, exchangeId [][32]byte, asset0 []common.Address, asset1 []common.Address) (event.Subscription, error) {

	var exchangeIdRule []interface{}
	for _, exchangeIdItem := range exchangeId {
		exchangeIdRule = append(exchangeIdRule, exchangeIdItem)
	}
	var asset0Rule []interface{}
	for _, asset0Item := range asset0 {
		asset0Rule = append(asset0Rule, asset0Item)
	}
	var asset1Rule []interface{}
	for _, asset1Item := range asset1 {
		asset1Rule = append(asset1Rule, asset1Item)
	}

	logs, sub, err := _BiPoolManager.contract.WatchLogs(opts, "ExchangeCreated", exchangeIdRule, asset0Rule, asset1Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BiPoolManagerExchangeCreated)
				if err := _BiPoolManager.contract.UnpackLog(event, "ExchangeCreated", log); err != nil {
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

// ParseExchangeCreated is a log parse operation binding the contract event 0xb374789237d43aed0f75b4c50a45793fd70e354bb96eecd573f35f5d509d78a1.
//
// Solidity: event ExchangeCreated(bytes32 indexed exchangeId, address indexed asset0, address indexed asset1, address pricingModule)
func (_BiPoolManager *BiPoolManagerFilterer) ParseExchangeCreated(log types.Log) (*BiPoolManagerExchangeCreated, error) {
	event := new(BiPoolManagerExchangeCreated)
	if err := _BiPoolManager.contract.UnpackLog(event, "ExchangeCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BiPoolManagerExchangeDestroyedIterator is returned from FilterExchangeDestroyed and is used to iterate over the raw logs and unpacked data for ExchangeDestroyed events raised by the BiPoolManager contract.
type BiPoolManagerExchangeDestroyedIterator struct {
	Event *BiPoolManagerExchangeDestroyed // Event containing the contract specifics and raw log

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
func (it *BiPoolManagerExchangeDestroyedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BiPoolManagerExchangeDestroyed)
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
		it.Event = new(BiPoolManagerExchangeDestroyed)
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
func (it *BiPoolManagerExchangeDestroyedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BiPoolManagerExchangeDestroyedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BiPoolManagerExchangeDestroyed represents a ExchangeDestroyed event raised by the BiPoolManager contract.
type BiPoolManagerExchangeDestroyed struct {
	ExchangeId    [32]byte
	Asset0        common.Address
	Asset1        common.Address
	PricingModule common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterExchangeDestroyed is a free log retrieval operation binding the contract event 0xadbbec6c203cb0248e89fe6d15ad651061a9d5203a1ab0273256e2b7decffa89.
//
// Solidity: event ExchangeDestroyed(bytes32 indexed exchangeId, address indexed asset0, address indexed asset1, address pricingModule)
func (_BiPoolManager *BiPoolManagerFilterer) FilterExchangeDestroyed(opts *bind.FilterOpts, exchangeId [][32]byte, asset0 []common.Address, asset1 []common.Address) (*BiPoolManagerExchangeDestroyedIterator, error) {

	var exchangeIdRule []interface{}
	for _, exchangeIdItem := range exchangeId {
		exchangeIdRule = append(exchangeIdRule, exchangeIdItem)
	}
	var asset0Rule []interface{}
	for _, asset0Item := range asset0 {
		asset0Rule = append(asset0Rule, asset0Item)
	}
	var asset1Rule []interface{}
	for _, asset1Item := range asset1 {
		asset1Rule = append(asset1Rule, asset1Item)
	}

	logs, sub, err := _BiPoolManager.contract.FilterLogs(opts, "ExchangeDestroyed", exchangeIdRule, asset0Rule, asset1Rule)
	if err != nil {
		return nil, err
	}
	return &BiPoolManagerExchangeDestroyedIterator{contract: _BiPoolManager.contract, event: "ExchangeDestroyed", logs: logs, sub: sub}, nil
}

// WatchExchangeDestroyed is a free log subscription operation binding the contract event 0xadbbec6c203cb0248e89fe6d15ad651061a9d5203a1ab0273256e2b7decffa89.
//
// Solidity: event ExchangeDestroyed(bytes32 indexed exchangeId, address indexed asset0, address indexed asset1, address pricingModule)
func (_BiPoolManager *BiPoolManagerFilterer) WatchExchangeDestroyed(opts *bind.WatchOpts, sink chan<- *BiPoolManagerExchangeDestroyed, exchangeId [][32]byte, asset0 []common.Address, asset1 []common.Address) (event.Subscription, error) {

	var exchangeIdRule []interface{}
	for _, exchangeIdItem := range exchangeId {
		exchangeIdRule = append(exchangeIdRule, exchangeIdItem)
	}
	var asset0Rule []interface{}
	for _, asset0Item := range asset0 {
		asset0Rule = append(asset0Rule, asset0Item)
	}
	var asset1Rule []interface{}
	for _, asset1Item := range asset1 {
		asset1Rule = append(asset1Rule, asset1Item)
	}

	logs, sub, err := _BiPoolManager.contract.WatchLogs(opts, "ExchangeDestroyed", exchangeIdRule, asset0Rule, asset1Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BiPoolManagerExchangeDestroyed)
				if err := _BiPoolManager.contract.UnpackLog(event, "ExchangeDestroyed", log); err != nil {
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

// ParseExchangeDestroyed is a log parse operation binding the contract event 0xadbbec6c203cb0248e89fe6d15ad651061a9d5203a1ab0273256e2b7decffa89.
//
// Solidity: event ExchangeDestroyed(bytes32 indexed exchangeId, address indexed asset0, address indexed asset1, address pricingModule)
func (_BiPoolManager *BiPoolManagerFilterer) ParseExchangeDestroyed(log types.Log) (*BiPoolManagerExchangeDestroyed, error) {
	event := new(BiPoolManagerExchangeDestroyed)
	if err := _BiPoolManager.contract.UnpackLog(event, "ExchangeDestroyed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BiPoolManagerOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the BiPoolManager contract.
type BiPoolManagerOwnershipTransferredIterator struct {
	Event *BiPoolManagerOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *BiPoolManagerOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BiPoolManagerOwnershipTransferred)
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
		it.Event = new(BiPoolManagerOwnershipTransferred)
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
func (it *BiPoolManagerOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BiPoolManagerOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BiPoolManagerOwnershipTransferred represents a OwnershipTransferred event raised by the BiPoolManager contract.
type BiPoolManagerOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_BiPoolManager *BiPoolManagerFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*BiPoolManagerOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _BiPoolManager.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &BiPoolManagerOwnershipTransferredIterator{contract: _BiPoolManager.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_BiPoolManager *BiPoolManagerFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *BiPoolManagerOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _BiPoolManager.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BiPoolManagerOwnershipTransferred)
				if err := _BiPoolManager.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_BiPoolManager *BiPoolManagerFilterer) ParseOwnershipTransferred(log types.Log) (*BiPoolManagerOwnershipTransferred, error) {
	event := new(BiPoolManagerOwnershipTransferred)
	if err := _BiPoolManager.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BiPoolManagerPricingModulesUpdatedIterator is returned from FilterPricingModulesUpdated and is used to iterate over the raw logs and unpacked data for PricingModulesUpdated events raised by the BiPoolManager contract.
type BiPoolManagerPricingModulesUpdatedIterator struct {
	Event *BiPoolManagerPricingModulesUpdated // Event containing the contract specifics and raw log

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
func (it *BiPoolManagerPricingModulesUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BiPoolManagerPricingModulesUpdated)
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
		it.Event = new(BiPoolManagerPricingModulesUpdated)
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
func (it *BiPoolManagerPricingModulesUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BiPoolManagerPricingModulesUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BiPoolManagerPricingModulesUpdated represents a PricingModulesUpdated event raised by the BiPoolManager contract.
type BiPoolManagerPricingModulesUpdated struct {
	NewIdentifiers [][32]byte
	NewAddresses   []common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterPricingModulesUpdated is a free log retrieval operation binding the contract event 0x84557d458d60fcb29d9a10a8f28861c76847f7ef6450a9266a228a6f3a590baa.
//
// Solidity: event PricingModulesUpdated(bytes32[] newIdentifiers, address[] newAddresses)
func (_BiPoolManager *BiPoolManagerFilterer) FilterPricingModulesUpdated(opts *bind.FilterOpts) (*BiPoolManagerPricingModulesUpdatedIterator, error) {

	logs, sub, err := _BiPoolManager.contract.FilterLogs(opts, "PricingModulesUpdated")
	if err != nil {
		return nil, err
	}
	return &BiPoolManagerPricingModulesUpdatedIterator{contract: _BiPoolManager.contract, event: "PricingModulesUpdated", logs: logs, sub: sub}, nil
}

// WatchPricingModulesUpdated is a free log subscription operation binding the contract event 0x84557d458d60fcb29d9a10a8f28861c76847f7ef6450a9266a228a6f3a590baa.
//
// Solidity: event PricingModulesUpdated(bytes32[] newIdentifiers, address[] newAddresses)
func (_BiPoolManager *BiPoolManagerFilterer) WatchPricingModulesUpdated(opts *bind.WatchOpts, sink chan<- *BiPoolManagerPricingModulesUpdated) (event.Subscription, error) {

	logs, sub, err := _BiPoolManager.contract.WatchLogs(opts, "PricingModulesUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BiPoolManagerPricingModulesUpdated)
				if err := _BiPoolManager.contract.UnpackLog(event, "PricingModulesUpdated", log); err != nil {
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

// ParsePricingModulesUpdated is a log parse operation binding the contract event 0x84557d458d60fcb29d9a10a8f28861c76847f7ef6450a9266a228a6f3a590baa.
//
// Solidity: event PricingModulesUpdated(bytes32[] newIdentifiers, address[] newAddresses)
func (_BiPoolManager *BiPoolManagerFilterer) ParsePricingModulesUpdated(log types.Log) (*BiPoolManagerPricingModulesUpdated, error) {
	event := new(BiPoolManagerPricingModulesUpdated)
	if err := _BiPoolManager.contract.UnpackLog(event, "PricingModulesUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BiPoolManagerReserveUpdatedIterator is returned from FilterReserveUpdated and is used to iterate over the raw logs and unpacked data for ReserveUpdated events raised by the BiPoolManager contract.
type BiPoolManagerReserveUpdatedIterator struct {
	Event *BiPoolManagerReserveUpdated // Event containing the contract specifics and raw log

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
func (it *BiPoolManagerReserveUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BiPoolManagerReserveUpdated)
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
		it.Event = new(BiPoolManagerReserveUpdated)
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
func (it *BiPoolManagerReserveUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BiPoolManagerReserveUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BiPoolManagerReserveUpdated represents a ReserveUpdated event raised by the BiPoolManager contract.
type BiPoolManagerReserveUpdated struct {
	NewReserve common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterReserveUpdated is a free log retrieval operation binding the contract event 0x0b248ab246a87e452fbedee8dc12dfc53e3f3bfdc6920999062c56dea4ab522a.
//
// Solidity: event ReserveUpdated(address indexed newReserve)
func (_BiPoolManager *BiPoolManagerFilterer) FilterReserveUpdated(opts *bind.FilterOpts, newReserve []common.Address) (*BiPoolManagerReserveUpdatedIterator, error) {

	var newReserveRule []interface{}
	for _, newReserveItem := range newReserve {
		newReserveRule = append(newReserveRule, newReserveItem)
	}

	logs, sub, err := _BiPoolManager.contract.FilterLogs(opts, "ReserveUpdated", newReserveRule)
	if err != nil {
		return nil, err
	}
	return &BiPoolManagerReserveUpdatedIterator{contract: _BiPoolManager.contract, event: "ReserveUpdated", logs: logs, sub: sub}, nil
}

// WatchReserveUpdated is a free log subscription operation binding the contract event 0x0b248ab246a87e452fbedee8dc12dfc53e3f3bfdc6920999062c56dea4ab522a.
//
// Solidity: event ReserveUpdated(address indexed newReserve)
func (_BiPoolManager *BiPoolManagerFilterer) WatchReserveUpdated(opts *bind.WatchOpts, sink chan<- *BiPoolManagerReserveUpdated, newReserve []common.Address) (event.Subscription, error) {

	var newReserveRule []interface{}
	for _, newReserveItem := range newReserve {
		newReserveRule = append(newReserveRule, newReserveItem)
	}

	logs, sub, err := _BiPoolManager.contract.WatchLogs(opts, "ReserveUpdated", newReserveRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BiPoolManagerReserveUpdated)
				if err := _BiPoolManager.contract.UnpackLog(event, "ReserveUpdated", log); err != nil {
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

// ParseReserveUpdated is a log parse operation binding the contract event 0x0b248ab246a87e452fbedee8dc12dfc53e3f3bfdc6920999062c56dea4ab522a.
//
// Solidity: event ReserveUpdated(address indexed newReserve)
func (_BiPoolManager *BiPoolManagerFilterer) ParseReserveUpdated(log types.Log) (*BiPoolManagerReserveUpdated, error) {
	event := new(BiPoolManagerReserveUpdated)
	if err := _BiPoolManager.contract.UnpackLog(event, "ReserveUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BiPoolManagerSortedOraclesUpdatedIterator is returned from FilterSortedOraclesUpdated and is used to iterate over the raw logs and unpacked data for SortedOraclesUpdated events raised by the BiPoolManager contract.
type BiPoolManagerSortedOraclesUpdatedIterator struct {
	Event *BiPoolManagerSortedOraclesUpdated // Event containing the contract specifics and raw log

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
func (it *BiPoolManagerSortedOraclesUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BiPoolManagerSortedOraclesUpdated)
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
		it.Event = new(BiPoolManagerSortedOraclesUpdated)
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
func (it *BiPoolManagerSortedOraclesUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BiPoolManagerSortedOraclesUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BiPoolManagerSortedOraclesUpdated represents a SortedOraclesUpdated event raised by the BiPoolManager contract.
type BiPoolManagerSortedOraclesUpdated struct {
	NewSortedOracles common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterSortedOraclesUpdated is a free log retrieval operation binding the contract event 0x590fd633a008765ce9e65e8081adfba311e99e11b958a5ecb5000ea3355f7353.
//
// Solidity: event SortedOraclesUpdated(address indexed newSortedOracles)
func (_BiPoolManager *BiPoolManagerFilterer) FilterSortedOraclesUpdated(opts *bind.FilterOpts, newSortedOracles []common.Address) (*BiPoolManagerSortedOraclesUpdatedIterator, error) {

	var newSortedOraclesRule []interface{}
	for _, newSortedOraclesItem := range newSortedOracles {
		newSortedOraclesRule = append(newSortedOraclesRule, newSortedOraclesItem)
	}

	logs, sub, err := _BiPoolManager.contract.FilterLogs(opts, "SortedOraclesUpdated", newSortedOraclesRule)
	if err != nil {
		return nil, err
	}
	return &BiPoolManagerSortedOraclesUpdatedIterator{contract: _BiPoolManager.contract, event: "SortedOraclesUpdated", logs: logs, sub: sub}, nil
}

// WatchSortedOraclesUpdated is a free log subscription operation binding the contract event 0x590fd633a008765ce9e65e8081adfba311e99e11b958a5ecb5000ea3355f7353.
//
// Solidity: event SortedOraclesUpdated(address indexed newSortedOracles)
func (_BiPoolManager *BiPoolManagerFilterer) WatchSortedOraclesUpdated(opts *bind.WatchOpts, sink chan<- *BiPoolManagerSortedOraclesUpdated, newSortedOracles []common.Address) (event.Subscription, error) {

	var newSortedOraclesRule []interface{}
	for _, newSortedOraclesItem := range newSortedOracles {
		newSortedOraclesRule = append(newSortedOraclesRule, newSortedOraclesItem)
	}

	logs, sub, err := _BiPoolManager.contract.WatchLogs(opts, "SortedOraclesUpdated", newSortedOraclesRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BiPoolManagerSortedOraclesUpdated)
				if err := _BiPoolManager.contract.UnpackLog(event, "SortedOraclesUpdated", log); err != nil {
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

// ParseSortedOraclesUpdated is a log parse operation binding the contract event 0x590fd633a008765ce9e65e8081adfba311e99e11b958a5ecb5000ea3355f7353.
//
// Solidity: event SortedOraclesUpdated(address indexed newSortedOracles)
func (_BiPoolManager *BiPoolManagerFilterer) ParseSortedOraclesUpdated(log types.Log) (*BiPoolManagerSortedOraclesUpdated, error) {
	event := new(BiPoolManagerSortedOraclesUpdated)
	if err := _BiPoolManager.contract.UnpackLog(event, "SortedOraclesUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
