// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package kyber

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

// KyberElasticFactoryMetaData contains all meta data concerning the KyberElasticFactory contract.
var KyberElasticFactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_vestingPeriod\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"_poolOracle\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldConfigMaster\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newConfigMaster\",\"type\":\"address\"}],\"name\":\"ConfigMasterUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"feeTo\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"governmentFeeUnits\",\"type\":\"uint24\"}],\"name\":\"FeeConfigurationUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_nftManager\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"added\",\"type\":\"bool\"}],\"name\":\"NFTManagerAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_nftManager\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"removed\",\"type\":\"bool\"}],\"name\":\"NFTManagerRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint24\",\"name\":\"swapFeeUnits\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"int24\",\"name\":\"tickDistance\",\"type\":\"int24\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"PoolCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint24\",\"name\":\"swapFeeUnits\",\"type\":\"uint24\"},{\"indexed\":true,\"internalType\":\"int24\",\"name\":\"tickDistance\",\"type\":\"int24\"}],\"name\":\"SwapFeeEnabled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"vestingPeriod\",\"type\":\"uint32\"}],\"name\":\"VestingPeriodUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"WhitelistDisabled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"WhitelistEnabled\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nftManager\",\"type\":\"address\"}],\"name\":\"addNFTManager\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"added\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"configMaster\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenB\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"swapFeeUnits\",\"type\":\"uint24\"}],\"name\":\"createPool\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"disableWhitelist\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"swapFeeUnits\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickDistance\",\"type\":\"int24\"}],\"name\":\"enableSwapFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"enableWhitelist\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"name\":\"feeAmountTickDistance\",\"outputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeConfiguration\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"_feeTo\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"_governmentFeeUnits\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCreationCode\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCreationCodeContracts\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"contractA\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"contractB\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"name\":\"getPool\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getWhitelistedNFTManagers\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"isWhitelistedNFTManager\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"parameters\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"poolOracle\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"swapFeeUnits\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickDistance\",\"type\":\"int24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolInitHash\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolOracle\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nftManager\",\"type\":\"address\"}],\"name\":\"removeNFTManager\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"removed\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_configMaster\",\"type\":\"address\"}],\"name\":\"updateConfigMaster\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_feeTo\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"_governmentFeeUnits\",\"type\":\"uint24\"}],\"name\":\"updateFeeConfiguration\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_vestingPeriod\",\"type\":\"uint32\"}],\"name\":\"updateVestingPeriod\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vestingPeriod\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"whitelistDisabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// KyberElasticFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use KyberElasticFactoryMetaData.ABI instead.
var KyberElasticFactoryABI = KyberElasticFactoryMetaData.ABI

// KyberElasticFactory is an auto generated Go binding around an Ethereum contract.
type KyberElasticFactory struct {
	KyberElasticFactoryCaller     // Read-only binding to the contract
	KyberElasticFactoryTransactor // Write-only binding to the contract
	KyberElasticFactoryFilterer   // Log filterer for contract events
}

// KyberElasticFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type KyberElasticFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// KyberElasticFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type KyberElasticFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// KyberElasticFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type KyberElasticFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// KyberElasticFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type KyberElasticFactorySession struct {
	Contract     *KyberElasticFactory // Generic contract binding to set the session for
	CallOpts     bind.CallOpts        // Call options to use throughout this session
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// KyberElasticFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type KyberElasticFactoryCallerSession struct {
	Contract *KyberElasticFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts              // Call options to use throughout this session
}

// KyberElasticFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type KyberElasticFactoryTransactorSession struct {
	Contract     *KyberElasticFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts              // Transaction auth options to use throughout this session
}

// KyberElasticFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type KyberElasticFactoryRaw struct {
	Contract *KyberElasticFactory // Generic contract binding to access the raw methods on
}

// KyberElasticFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type KyberElasticFactoryCallerRaw struct {
	Contract *KyberElasticFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// KyberElasticFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type KyberElasticFactoryTransactorRaw struct {
	Contract *KyberElasticFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewKyberElasticFactory creates a new instance of KyberElasticFactory, bound to a specific deployed contract.
func NewKyberElasticFactory(address common.Address, backend bind.ContractBackend) (*KyberElasticFactory, error) {
	contract, err := bindKyberElasticFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &KyberElasticFactory{KyberElasticFactoryCaller: KyberElasticFactoryCaller{contract: contract}, KyberElasticFactoryTransactor: KyberElasticFactoryTransactor{contract: contract}, KyberElasticFactoryFilterer: KyberElasticFactoryFilterer{contract: contract}}, nil
}

// NewKyberElasticFactoryCaller creates a new read-only instance of KyberElasticFactory, bound to a specific deployed contract.
func NewKyberElasticFactoryCaller(address common.Address, caller bind.ContractCaller) (*KyberElasticFactoryCaller, error) {
	contract, err := bindKyberElasticFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &KyberElasticFactoryCaller{contract: contract}, nil
}

// NewKyberElasticFactoryTransactor creates a new write-only instance of KyberElasticFactory, bound to a specific deployed contract.
func NewKyberElasticFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*KyberElasticFactoryTransactor, error) {
	contract, err := bindKyberElasticFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &KyberElasticFactoryTransactor{contract: contract}, nil
}

// NewKyberElasticFactoryFilterer creates a new log filterer instance of KyberElasticFactory, bound to a specific deployed contract.
func NewKyberElasticFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*KyberElasticFactoryFilterer, error) {
	contract, err := bindKyberElasticFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &KyberElasticFactoryFilterer{contract: contract}, nil
}

// bindKyberElasticFactory binds a generic wrapper to an already deployed contract.
func bindKyberElasticFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := KyberElasticFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_KyberElasticFactory *KyberElasticFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _KyberElasticFactory.Contract.KyberElasticFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_KyberElasticFactory *KyberElasticFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.KyberElasticFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_KyberElasticFactory *KyberElasticFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.KyberElasticFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_KyberElasticFactory *KyberElasticFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _KyberElasticFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_KyberElasticFactory *KyberElasticFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_KyberElasticFactory *KyberElasticFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.contract.Transact(opts, method, params...)
}

// ConfigMaster is a free data retrieval call binding the contract method 0xfc389fce.
//
// Solidity: function configMaster() view returns(address)
func (_KyberElasticFactory *KyberElasticFactoryCaller) ConfigMaster(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _KyberElasticFactory.contract.Call(opts, &out, "configMaster")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ConfigMaster is a free data retrieval call binding the contract method 0xfc389fce.
//
// Solidity: function configMaster() view returns(address)
func (_KyberElasticFactory *KyberElasticFactorySession) ConfigMaster() (common.Address, error) {
	return _KyberElasticFactory.Contract.ConfigMaster(&_KyberElasticFactory.CallOpts)
}

// ConfigMaster is a free data retrieval call binding the contract method 0xfc389fce.
//
// Solidity: function configMaster() view returns(address)
func (_KyberElasticFactory *KyberElasticFactoryCallerSession) ConfigMaster() (common.Address, error) {
	return _KyberElasticFactory.Contract.ConfigMaster(&_KyberElasticFactory.CallOpts)
}

// FeeAmountTickDistance is a free data retrieval call binding the contract method 0x6cc85293.
//
// Solidity: function feeAmountTickDistance(uint24 ) view returns(int24)
func (_KyberElasticFactory *KyberElasticFactoryCaller) FeeAmountTickDistance(opts *bind.CallOpts, arg0 *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _KyberElasticFactory.contract.Call(opts, &out, "feeAmountTickDistance", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FeeAmountTickDistance is a free data retrieval call binding the contract method 0x6cc85293.
//
// Solidity: function feeAmountTickDistance(uint24 ) view returns(int24)
func (_KyberElasticFactory *KyberElasticFactorySession) FeeAmountTickDistance(arg0 *big.Int) (*big.Int, error) {
	return _KyberElasticFactory.Contract.FeeAmountTickDistance(&_KyberElasticFactory.CallOpts, arg0)
}

// FeeAmountTickDistance is a free data retrieval call binding the contract method 0x6cc85293.
//
// Solidity: function feeAmountTickDistance(uint24 ) view returns(int24)
func (_KyberElasticFactory *KyberElasticFactoryCallerSession) FeeAmountTickDistance(arg0 *big.Int) (*big.Int, error) {
	return _KyberElasticFactory.Contract.FeeAmountTickDistance(&_KyberElasticFactory.CallOpts, arg0)
}

// FeeConfiguration is a free data retrieval call binding the contract method 0x98c47e8c.
//
// Solidity: function feeConfiguration() view returns(address _feeTo, uint24 _governmentFeeUnits)
func (_KyberElasticFactory *KyberElasticFactoryCaller) FeeConfiguration(opts *bind.CallOpts) (struct {
	FeeTo              common.Address
	GovernmentFeeUnits *big.Int
}, error) {
	var out []interface{}
	err := _KyberElasticFactory.contract.Call(opts, &out, "feeConfiguration")

	outstruct := new(struct {
		FeeTo              common.Address
		GovernmentFeeUnits *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.FeeTo = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.GovernmentFeeUnits = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// FeeConfiguration is a free data retrieval call binding the contract method 0x98c47e8c.
//
// Solidity: function feeConfiguration() view returns(address _feeTo, uint24 _governmentFeeUnits)
func (_KyberElasticFactory *KyberElasticFactorySession) FeeConfiguration() (struct {
	FeeTo              common.Address
	GovernmentFeeUnits *big.Int
}, error) {
	return _KyberElasticFactory.Contract.FeeConfiguration(&_KyberElasticFactory.CallOpts)
}

// FeeConfiguration is a free data retrieval call binding the contract method 0x98c47e8c.
//
// Solidity: function feeConfiguration() view returns(address _feeTo, uint24 _governmentFeeUnits)
func (_KyberElasticFactory *KyberElasticFactoryCallerSession) FeeConfiguration() (struct {
	FeeTo              common.Address
	GovernmentFeeUnits *big.Int
}, error) {
	return _KyberElasticFactory.Contract.FeeConfiguration(&_KyberElasticFactory.CallOpts)
}

// GetCreationCode is a free data retrieval call binding the contract method 0x00c194db.
//
// Solidity: function getCreationCode() view returns(bytes)
func (_KyberElasticFactory *KyberElasticFactoryCaller) GetCreationCode(opts *bind.CallOpts) ([]byte, error) {
	var out []interface{}
	err := _KyberElasticFactory.contract.Call(opts, &out, "getCreationCode")

	if err != nil {
		return *new([]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)

	return out0, err

}

// GetCreationCode is a free data retrieval call binding the contract method 0x00c194db.
//
// Solidity: function getCreationCode() view returns(bytes)
func (_KyberElasticFactory *KyberElasticFactorySession) GetCreationCode() ([]byte, error) {
	return _KyberElasticFactory.Contract.GetCreationCode(&_KyberElasticFactory.CallOpts)
}

// GetCreationCode is a free data retrieval call binding the contract method 0x00c194db.
//
// Solidity: function getCreationCode() view returns(bytes)
func (_KyberElasticFactory *KyberElasticFactoryCallerSession) GetCreationCode() ([]byte, error) {
	return _KyberElasticFactory.Contract.GetCreationCode(&_KyberElasticFactory.CallOpts)
}

// GetCreationCodeContracts is a free data retrieval call binding the contract method 0x174481fa.
//
// Solidity: function getCreationCodeContracts() view returns(address contractA, address contractB)
func (_KyberElasticFactory *KyberElasticFactoryCaller) GetCreationCodeContracts(opts *bind.CallOpts) (struct {
	ContractA common.Address
	ContractB common.Address
}, error) {
	var out []interface{}
	err := _KyberElasticFactory.contract.Call(opts, &out, "getCreationCodeContracts")

	outstruct := new(struct {
		ContractA common.Address
		ContractB common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ContractA = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.ContractB = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// GetCreationCodeContracts is a free data retrieval call binding the contract method 0x174481fa.
//
// Solidity: function getCreationCodeContracts() view returns(address contractA, address contractB)
func (_KyberElasticFactory *KyberElasticFactorySession) GetCreationCodeContracts() (struct {
	ContractA common.Address
	ContractB common.Address
}, error) {
	return _KyberElasticFactory.Contract.GetCreationCodeContracts(&_KyberElasticFactory.CallOpts)
}

// GetCreationCodeContracts is a free data retrieval call binding the contract method 0x174481fa.
//
// Solidity: function getCreationCodeContracts() view returns(address contractA, address contractB)
func (_KyberElasticFactory *KyberElasticFactoryCallerSession) GetCreationCodeContracts() (struct {
	ContractA common.Address
	ContractB common.Address
}, error) {
	return _KyberElasticFactory.Contract.GetCreationCodeContracts(&_KyberElasticFactory.CallOpts)
}

// GetPool is a free data retrieval call binding the contract method 0x1698ee82.
//
// Solidity: function getPool(address , address , uint24 ) view returns(address)
func (_KyberElasticFactory *KyberElasticFactoryCaller) GetPool(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address, arg2 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _KyberElasticFactory.contract.Call(opts, &out, "getPool", arg0, arg1, arg2)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetPool is a free data retrieval call binding the contract method 0x1698ee82.
//
// Solidity: function getPool(address , address , uint24 ) view returns(address)
func (_KyberElasticFactory *KyberElasticFactorySession) GetPool(arg0 common.Address, arg1 common.Address, arg2 *big.Int) (common.Address, error) {
	return _KyberElasticFactory.Contract.GetPool(&_KyberElasticFactory.CallOpts, arg0, arg1, arg2)
}

// GetPool is a free data retrieval call binding the contract method 0x1698ee82.
//
// Solidity: function getPool(address , address , uint24 ) view returns(address)
func (_KyberElasticFactory *KyberElasticFactoryCallerSession) GetPool(arg0 common.Address, arg1 common.Address, arg2 *big.Int) (common.Address, error) {
	return _KyberElasticFactory.Contract.GetPool(&_KyberElasticFactory.CallOpts, arg0, arg1, arg2)
}

// GetWhitelistedNFTManagers is a free data retrieval call binding the contract method 0x55566962.
//
// Solidity: function getWhitelistedNFTManagers() view returns(address[])
func (_KyberElasticFactory *KyberElasticFactoryCaller) GetWhitelistedNFTManagers(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _KyberElasticFactory.contract.Call(opts, &out, "getWhitelistedNFTManagers")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetWhitelistedNFTManagers is a free data retrieval call binding the contract method 0x55566962.
//
// Solidity: function getWhitelistedNFTManagers() view returns(address[])
func (_KyberElasticFactory *KyberElasticFactorySession) GetWhitelistedNFTManagers() ([]common.Address, error) {
	return _KyberElasticFactory.Contract.GetWhitelistedNFTManagers(&_KyberElasticFactory.CallOpts)
}

// GetWhitelistedNFTManagers is a free data retrieval call binding the contract method 0x55566962.
//
// Solidity: function getWhitelistedNFTManagers() view returns(address[])
func (_KyberElasticFactory *KyberElasticFactoryCallerSession) GetWhitelistedNFTManagers() ([]common.Address, error) {
	return _KyberElasticFactory.Contract.GetWhitelistedNFTManagers(&_KyberElasticFactory.CallOpts)
}

// IsWhitelistedNFTManager is a free data retrieval call binding the contract method 0x4020f01c.
//
// Solidity: function isWhitelistedNFTManager(address sender) view returns(bool)
func (_KyberElasticFactory *KyberElasticFactoryCaller) IsWhitelistedNFTManager(opts *bind.CallOpts, sender common.Address) (bool, error) {
	var out []interface{}
	err := _KyberElasticFactory.contract.Call(opts, &out, "isWhitelistedNFTManager", sender)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsWhitelistedNFTManager is a free data retrieval call binding the contract method 0x4020f01c.
//
// Solidity: function isWhitelistedNFTManager(address sender) view returns(bool)
func (_KyberElasticFactory *KyberElasticFactorySession) IsWhitelistedNFTManager(sender common.Address) (bool, error) {
	return _KyberElasticFactory.Contract.IsWhitelistedNFTManager(&_KyberElasticFactory.CallOpts, sender)
}

// IsWhitelistedNFTManager is a free data retrieval call binding the contract method 0x4020f01c.
//
// Solidity: function isWhitelistedNFTManager(address sender) view returns(bool)
func (_KyberElasticFactory *KyberElasticFactoryCallerSession) IsWhitelistedNFTManager(sender common.Address) (bool, error) {
	return _KyberElasticFactory.Contract.IsWhitelistedNFTManager(&_KyberElasticFactory.CallOpts, sender)
}

// Parameters is a free data retrieval call binding the contract method 0x89035730.
//
// Solidity: function parameters() view returns(address factory, address poolOracle, address token0, address token1, uint24 swapFeeUnits, int24 tickDistance)
func (_KyberElasticFactory *KyberElasticFactoryCaller) Parameters(opts *bind.CallOpts) (struct {
	Factory      common.Address
	PoolOracle   common.Address
	Token0       common.Address
	Token1       common.Address
	SwapFeeUnits *big.Int
	TickDistance *big.Int
}, error) {
	var out []interface{}
	err := _KyberElasticFactory.contract.Call(opts, &out, "parameters")

	outstruct := new(struct {
		Factory      common.Address
		PoolOracle   common.Address
		Token0       common.Address
		Token1       common.Address
		SwapFeeUnits *big.Int
		TickDistance *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Factory = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.PoolOracle = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	outstruct.Token0 = *abi.ConvertType(out[2], new(common.Address)).(*common.Address)
	outstruct.Token1 = *abi.ConvertType(out[3], new(common.Address)).(*common.Address)
	outstruct.SwapFeeUnits = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.TickDistance = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Parameters is a free data retrieval call binding the contract method 0x89035730.
//
// Solidity: function parameters() view returns(address factory, address poolOracle, address token0, address token1, uint24 swapFeeUnits, int24 tickDistance)
func (_KyberElasticFactory *KyberElasticFactorySession) Parameters() (struct {
	Factory      common.Address
	PoolOracle   common.Address
	Token0       common.Address
	Token1       common.Address
	SwapFeeUnits *big.Int
	TickDistance *big.Int
}, error) {
	return _KyberElasticFactory.Contract.Parameters(&_KyberElasticFactory.CallOpts)
}

// Parameters is a free data retrieval call binding the contract method 0x89035730.
//
// Solidity: function parameters() view returns(address factory, address poolOracle, address token0, address token1, uint24 swapFeeUnits, int24 tickDistance)
func (_KyberElasticFactory *KyberElasticFactoryCallerSession) Parameters() (struct {
	Factory      common.Address
	PoolOracle   common.Address
	Token0       common.Address
	Token1       common.Address
	SwapFeeUnits *big.Int
	TickDistance *big.Int
}, error) {
	return _KyberElasticFactory.Contract.Parameters(&_KyberElasticFactory.CallOpts)
}

// PoolInitHash is a free data retrieval call binding the contract method 0xd04b86b0.
//
// Solidity: function poolInitHash() view returns(bytes32)
func (_KyberElasticFactory *KyberElasticFactoryCaller) PoolInitHash(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _KyberElasticFactory.contract.Call(opts, &out, "poolInitHash")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PoolInitHash is a free data retrieval call binding the contract method 0xd04b86b0.
//
// Solidity: function poolInitHash() view returns(bytes32)
func (_KyberElasticFactory *KyberElasticFactorySession) PoolInitHash() ([32]byte, error) {
	return _KyberElasticFactory.Contract.PoolInitHash(&_KyberElasticFactory.CallOpts)
}

// PoolInitHash is a free data retrieval call binding the contract method 0xd04b86b0.
//
// Solidity: function poolInitHash() view returns(bytes32)
func (_KyberElasticFactory *KyberElasticFactoryCallerSession) PoolInitHash() ([32]byte, error) {
	return _KyberElasticFactory.Contract.PoolInitHash(&_KyberElasticFactory.CallOpts)
}

// PoolOracle is a free data retrieval call binding the contract method 0x6efff33b.
//
// Solidity: function poolOracle() view returns(address)
func (_KyberElasticFactory *KyberElasticFactoryCaller) PoolOracle(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _KyberElasticFactory.contract.Call(opts, &out, "poolOracle")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PoolOracle is a free data retrieval call binding the contract method 0x6efff33b.
//
// Solidity: function poolOracle() view returns(address)
func (_KyberElasticFactory *KyberElasticFactorySession) PoolOracle() (common.Address, error) {
	return _KyberElasticFactory.Contract.PoolOracle(&_KyberElasticFactory.CallOpts)
}

// PoolOracle is a free data retrieval call binding the contract method 0x6efff33b.
//
// Solidity: function poolOracle() view returns(address)
func (_KyberElasticFactory *KyberElasticFactoryCallerSession) PoolOracle() (common.Address, error) {
	return _KyberElasticFactory.Contract.PoolOracle(&_KyberElasticFactory.CallOpts)
}

// VestingPeriod is a free data retrieval call binding the contract method 0x7313ee5a.
//
// Solidity: function vestingPeriod() view returns(uint32)
func (_KyberElasticFactory *KyberElasticFactoryCaller) VestingPeriod(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _KyberElasticFactory.contract.Call(opts, &out, "vestingPeriod")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// VestingPeriod is a free data retrieval call binding the contract method 0x7313ee5a.
//
// Solidity: function vestingPeriod() view returns(uint32)
func (_KyberElasticFactory *KyberElasticFactorySession) VestingPeriod() (uint32, error) {
	return _KyberElasticFactory.Contract.VestingPeriod(&_KyberElasticFactory.CallOpts)
}

// VestingPeriod is a free data retrieval call binding the contract method 0x7313ee5a.
//
// Solidity: function vestingPeriod() view returns(uint32)
func (_KyberElasticFactory *KyberElasticFactoryCallerSession) VestingPeriod() (uint32, error) {
	return _KyberElasticFactory.Contract.VestingPeriod(&_KyberElasticFactory.CallOpts)
}

// WhitelistDisabled is a free data retrieval call binding the contract method 0x1c8e8568.
//
// Solidity: function whitelistDisabled() view returns(bool)
func (_KyberElasticFactory *KyberElasticFactoryCaller) WhitelistDisabled(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _KyberElasticFactory.contract.Call(opts, &out, "whitelistDisabled")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// WhitelistDisabled is a free data retrieval call binding the contract method 0x1c8e8568.
//
// Solidity: function whitelistDisabled() view returns(bool)
func (_KyberElasticFactory *KyberElasticFactorySession) WhitelistDisabled() (bool, error) {
	return _KyberElasticFactory.Contract.WhitelistDisabled(&_KyberElasticFactory.CallOpts)
}

// WhitelistDisabled is a free data retrieval call binding the contract method 0x1c8e8568.
//
// Solidity: function whitelistDisabled() view returns(bool)
func (_KyberElasticFactory *KyberElasticFactoryCallerSession) WhitelistDisabled() (bool, error) {
	return _KyberElasticFactory.Contract.WhitelistDisabled(&_KyberElasticFactory.CallOpts)
}

// AddNFTManager is a paid mutator transaction binding the contract method 0x9931ebc9.
//
// Solidity: function addNFTManager(address _nftManager) returns(bool added)
func (_KyberElasticFactory *KyberElasticFactoryTransactor) AddNFTManager(opts *bind.TransactOpts, _nftManager common.Address) (*types.Transaction, error) {
	return _KyberElasticFactory.contract.Transact(opts, "addNFTManager", _nftManager)
}

// AddNFTManager is a paid mutator transaction binding the contract method 0x9931ebc9.
//
// Solidity: function addNFTManager(address _nftManager) returns(bool added)
func (_KyberElasticFactory *KyberElasticFactorySession) AddNFTManager(_nftManager common.Address) (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.AddNFTManager(&_KyberElasticFactory.TransactOpts, _nftManager)
}

// AddNFTManager is a paid mutator transaction binding the contract method 0x9931ebc9.
//
// Solidity: function addNFTManager(address _nftManager) returns(bool added)
func (_KyberElasticFactory *KyberElasticFactoryTransactorSession) AddNFTManager(_nftManager common.Address) (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.AddNFTManager(&_KyberElasticFactory.TransactOpts, _nftManager)
}

// CreatePool is a paid mutator transaction binding the contract method 0xa1671295.
//
// Solidity: function createPool(address tokenA, address tokenB, uint24 swapFeeUnits) returns(address pool)
func (_KyberElasticFactory *KyberElasticFactoryTransactor) CreatePool(opts *bind.TransactOpts, tokenA common.Address, tokenB common.Address, swapFeeUnits *big.Int) (*types.Transaction, error) {
	return _KyberElasticFactory.contract.Transact(opts, "createPool", tokenA, tokenB, swapFeeUnits)
}

// CreatePool is a paid mutator transaction binding the contract method 0xa1671295.
//
// Solidity: function createPool(address tokenA, address tokenB, uint24 swapFeeUnits) returns(address pool)
func (_KyberElasticFactory *KyberElasticFactorySession) CreatePool(tokenA common.Address, tokenB common.Address, swapFeeUnits *big.Int) (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.CreatePool(&_KyberElasticFactory.TransactOpts, tokenA, tokenB, swapFeeUnits)
}

// CreatePool is a paid mutator transaction binding the contract method 0xa1671295.
//
// Solidity: function createPool(address tokenA, address tokenB, uint24 swapFeeUnits) returns(address pool)
func (_KyberElasticFactory *KyberElasticFactoryTransactorSession) CreatePool(tokenA common.Address, tokenB common.Address, swapFeeUnits *big.Int) (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.CreatePool(&_KyberElasticFactory.TransactOpts, tokenA, tokenB, swapFeeUnits)
}

// DisableWhitelist is a paid mutator transaction binding the contract method 0xd6b0f484.
//
// Solidity: function disableWhitelist() returns()
func (_KyberElasticFactory *KyberElasticFactoryTransactor) DisableWhitelist(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _KyberElasticFactory.contract.Transact(opts, "disableWhitelist")
}

// DisableWhitelist is a paid mutator transaction binding the contract method 0xd6b0f484.
//
// Solidity: function disableWhitelist() returns()
func (_KyberElasticFactory *KyberElasticFactorySession) DisableWhitelist() (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.DisableWhitelist(&_KyberElasticFactory.TransactOpts)
}

// DisableWhitelist is a paid mutator transaction binding the contract method 0xd6b0f484.
//
// Solidity: function disableWhitelist() returns()
func (_KyberElasticFactory *KyberElasticFactoryTransactorSession) DisableWhitelist() (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.DisableWhitelist(&_KyberElasticFactory.TransactOpts)
}

// EnableSwapFee is a paid mutator transaction binding the contract method 0xb03d421e.
//
// Solidity: function enableSwapFee(uint24 swapFeeUnits, int24 tickDistance) returns()
func (_KyberElasticFactory *KyberElasticFactoryTransactor) EnableSwapFee(opts *bind.TransactOpts, swapFeeUnits *big.Int, tickDistance *big.Int) (*types.Transaction, error) {
	return _KyberElasticFactory.contract.Transact(opts, "enableSwapFee", swapFeeUnits, tickDistance)
}

// EnableSwapFee is a paid mutator transaction binding the contract method 0xb03d421e.
//
// Solidity: function enableSwapFee(uint24 swapFeeUnits, int24 tickDistance) returns()
func (_KyberElasticFactory *KyberElasticFactorySession) EnableSwapFee(swapFeeUnits *big.Int, tickDistance *big.Int) (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.EnableSwapFee(&_KyberElasticFactory.TransactOpts, swapFeeUnits, tickDistance)
}

// EnableSwapFee is a paid mutator transaction binding the contract method 0xb03d421e.
//
// Solidity: function enableSwapFee(uint24 swapFeeUnits, int24 tickDistance) returns()
func (_KyberElasticFactory *KyberElasticFactoryTransactorSession) EnableSwapFee(swapFeeUnits *big.Int, tickDistance *big.Int) (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.EnableSwapFee(&_KyberElasticFactory.TransactOpts, swapFeeUnits, tickDistance)
}

// EnableWhitelist is a paid mutator transaction binding the contract method 0xcdfb2b4e.
//
// Solidity: function enableWhitelist() returns()
func (_KyberElasticFactory *KyberElasticFactoryTransactor) EnableWhitelist(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _KyberElasticFactory.contract.Transact(opts, "enableWhitelist")
}

// EnableWhitelist is a paid mutator transaction binding the contract method 0xcdfb2b4e.
//
// Solidity: function enableWhitelist() returns()
func (_KyberElasticFactory *KyberElasticFactorySession) EnableWhitelist() (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.EnableWhitelist(&_KyberElasticFactory.TransactOpts)
}

// EnableWhitelist is a paid mutator transaction binding the contract method 0xcdfb2b4e.
//
// Solidity: function enableWhitelist() returns()
func (_KyberElasticFactory *KyberElasticFactoryTransactorSession) EnableWhitelist() (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.EnableWhitelist(&_KyberElasticFactory.TransactOpts)
}

// RemoveNFTManager is a paid mutator transaction binding the contract method 0x7c596588.
//
// Solidity: function removeNFTManager(address _nftManager) returns(bool removed)
func (_KyberElasticFactory *KyberElasticFactoryTransactor) RemoveNFTManager(opts *bind.TransactOpts, _nftManager common.Address) (*types.Transaction, error) {
	return _KyberElasticFactory.contract.Transact(opts, "removeNFTManager", _nftManager)
}

// RemoveNFTManager is a paid mutator transaction binding the contract method 0x7c596588.
//
// Solidity: function removeNFTManager(address _nftManager) returns(bool removed)
func (_KyberElasticFactory *KyberElasticFactorySession) RemoveNFTManager(_nftManager common.Address) (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.RemoveNFTManager(&_KyberElasticFactory.TransactOpts, _nftManager)
}

// RemoveNFTManager is a paid mutator transaction binding the contract method 0x7c596588.
//
// Solidity: function removeNFTManager(address _nftManager) returns(bool removed)
func (_KyberElasticFactory *KyberElasticFactoryTransactorSession) RemoveNFTManager(_nftManager common.Address) (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.RemoveNFTManager(&_KyberElasticFactory.TransactOpts, _nftManager)
}

// UpdateConfigMaster is a paid mutator transaction binding the contract method 0x376bc719.
//
// Solidity: function updateConfigMaster(address _configMaster) returns()
func (_KyberElasticFactory *KyberElasticFactoryTransactor) UpdateConfigMaster(opts *bind.TransactOpts, _configMaster common.Address) (*types.Transaction, error) {
	return _KyberElasticFactory.contract.Transact(opts, "updateConfigMaster", _configMaster)
}

// UpdateConfigMaster is a paid mutator transaction binding the contract method 0x376bc719.
//
// Solidity: function updateConfigMaster(address _configMaster) returns()
func (_KyberElasticFactory *KyberElasticFactorySession) UpdateConfigMaster(_configMaster common.Address) (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.UpdateConfigMaster(&_KyberElasticFactory.TransactOpts, _configMaster)
}

// UpdateConfigMaster is a paid mutator transaction binding the contract method 0x376bc719.
//
// Solidity: function updateConfigMaster(address _configMaster) returns()
func (_KyberElasticFactory *KyberElasticFactoryTransactorSession) UpdateConfigMaster(_configMaster common.Address) (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.UpdateConfigMaster(&_KyberElasticFactory.TransactOpts, _configMaster)
}

// UpdateFeeConfiguration is a paid mutator transaction binding the contract method 0xc3bf128b.
//
// Solidity: function updateFeeConfiguration(address _feeTo, uint24 _governmentFeeUnits) returns()
func (_KyberElasticFactory *KyberElasticFactoryTransactor) UpdateFeeConfiguration(opts *bind.TransactOpts, _feeTo common.Address, _governmentFeeUnits *big.Int) (*types.Transaction, error) {
	return _KyberElasticFactory.contract.Transact(opts, "updateFeeConfiguration", _feeTo, _governmentFeeUnits)
}

// UpdateFeeConfiguration is a paid mutator transaction binding the contract method 0xc3bf128b.
//
// Solidity: function updateFeeConfiguration(address _feeTo, uint24 _governmentFeeUnits) returns()
func (_KyberElasticFactory *KyberElasticFactorySession) UpdateFeeConfiguration(_feeTo common.Address, _governmentFeeUnits *big.Int) (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.UpdateFeeConfiguration(&_KyberElasticFactory.TransactOpts, _feeTo, _governmentFeeUnits)
}

// UpdateFeeConfiguration is a paid mutator transaction binding the contract method 0xc3bf128b.
//
// Solidity: function updateFeeConfiguration(address _feeTo, uint24 _governmentFeeUnits) returns()
func (_KyberElasticFactory *KyberElasticFactoryTransactorSession) UpdateFeeConfiguration(_feeTo common.Address, _governmentFeeUnits *big.Int) (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.UpdateFeeConfiguration(&_KyberElasticFactory.TransactOpts, _feeTo, _governmentFeeUnits)
}

// UpdateVestingPeriod is a paid mutator transaction binding the contract method 0x7546c1a5.
//
// Solidity: function updateVestingPeriod(uint32 _vestingPeriod) returns()
func (_KyberElasticFactory *KyberElasticFactoryTransactor) UpdateVestingPeriod(opts *bind.TransactOpts, _vestingPeriod uint32) (*types.Transaction, error) {
	return _KyberElasticFactory.contract.Transact(opts, "updateVestingPeriod", _vestingPeriod)
}

// UpdateVestingPeriod is a paid mutator transaction binding the contract method 0x7546c1a5.
//
// Solidity: function updateVestingPeriod(uint32 _vestingPeriod) returns()
func (_KyberElasticFactory *KyberElasticFactorySession) UpdateVestingPeriod(_vestingPeriod uint32) (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.UpdateVestingPeriod(&_KyberElasticFactory.TransactOpts, _vestingPeriod)
}

// UpdateVestingPeriod is a paid mutator transaction binding the contract method 0x7546c1a5.
//
// Solidity: function updateVestingPeriod(uint32 _vestingPeriod) returns()
func (_KyberElasticFactory *KyberElasticFactoryTransactorSession) UpdateVestingPeriod(_vestingPeriod uint32) (*types.Transaction, error) {
	return _KyberElasticFactory.Contract.UpdateVestingPeriod(&_KyberElasticFactory.TransactOpts, _vestingPeriod)
}

// KyberElasticFactoryConfigMasterUpdatedIterator is returned from FilterConfigMasterUpdated and is used to iterate over the raw logs and unpacked data for ConfigMasterUpdated events raised by the KyberElasticFactory contract.
type KyberElasticFactoryConfigMasterUpdatedIterator struct {
	Event *KyberElasticFactoryConfigMasterUpdated // Event containing the contract specifics and raw log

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
func (it *KyberElasticFactoryConfigMasterUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberElasticFactoryConfigMasterUpdated)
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
		it.Event = new(KyberElasticFactoryConfigMasterUpdated)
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
func (it *KyberElasticFactoryConfigMasterUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberElasticFactoryConfigMasterUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberElasticFactoryConfigMasterUpdated represents a ConfigMasterUpdated event raised by the KyberElasticFactory contract.
type KyberElasticFactoryConfigMasterUpdated struct {
	OldConfigMaster common.Address
	NewConfigMaster common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterConfigMasterUpdated is a free log retrieval operation binding the contract event 0xe9ac60f3bc8d850e44718544ec14e5d6789839d5ef9e9828b40be8209949c950.
//
// Solidity: event ConfigMasterUpdated(address oldConfigMaster, address newConfigMaster)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) FilterConfigMasterUpdated(opts *bind.FilterOpts) (*KyberElasticFactoryConfigMasterUpdatedIterator, error) {

	logs, sub, err := _KyberElasticFactory.contract.FilterLogs(opts, "ConfigMasterUpdated")
	if err != nil {
		return nil, err
	}
	return &KyberElasticFactoryConfigMasterUpdatedIterator{contract: _KyberElasticFactory.contract, event: "ConfigMasterUpdated", logs: logs, sub: sub}, nil
}

// WatchConfigMasterUpdated is a free log subscription operation binding the contract event 0xe9ac60f3bc8d850e44718544ec14e5d6789839d5ef9e9828b40be8209949c950.
//
// Solidity: event ConfigMasterUpdated(address oldConfigMaster, address newConfigMaster)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) WatchConfigMasterUpdated(opts *bind.WatchOpts, sink chan<- *KyberElasticFactoryConfigMasterUpdated) (event.Subscription, error) {

	logs, sub, err := _KyberElasticFactory.contract.WatchLogs(opts, "ConfigMasterUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberElasticFactoryConfigMasterUpdated)
				if err := _KyberElasticFactory.contract.UnpackLog(event, "ConfigMasterUpdated", log); err != nil {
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

// ParseConfigMasterUpdated is a log parse operation binding the contract event 0xe9ac60f3bc8d850e44718544ec14e5d6789839d5ef9e9828b40be8209949c950.
//
// Solidity: event ConfigMasterUpdated(address oldConfigMaster, address newConfigMaster)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) ParseConfigMasterUpdated(log types.Log) (*KyberElasticFactoryConfigMasterUpdated, error) {
	event := new(KyberElasticFactoryConfigMasterUpdated)
	if err := _KyberElasticFactory.contract.UnpackLog(event, "ConfigMasterUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberElasticFactoryFeeConfigurationUpdatedIterator is returned from FilterFeeConfigurationUpdated and is used to iterate over the raw logs and unpacked data for FeeConfigurationUpdated events raised by the KyberElasticFactory contract.
type KyberElasticFactoryFeeConfigurationUpdatedIterator struct {
	Event *KyberElasticFactoryFeeConfigurationUpdated // Event containing the contract specifics and raw log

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
func (it *KyberElasticFactoryFeeConfigurationUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberElasticFactoryFeeConfigurationUpdated)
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
		it.Event = new(KyberElasticFactoryFeeConfigurationUpdated)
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
func (it *KyberElasticFactoryFeeConfigurationUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberElasticFactoryFeeConfigurationUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberElasticFactoryFeeConfigurationUpdated represents a FeeConfigurationUpdated event raised by the KyberElasticFactory contract.
type KyberElasticFactoryFeeConfigurationUpdated struct {
	FeeTo              common.Address
	GovernmentFeeUnits *big.Int
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterFeeConfigurationUpdated is a free log retrieval operation binding the contract event 0xc49deb64d3d5e0848ae1250e3e8e5d6a4f841b9a16f972d36314a2d519e72df9.
//
// Solidity: event FeeConfigurationUpdated(address feeTo, uint24 governmentFeeUnits)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) FilterFeeConfigurationUpdated(opts *bind.FilterOpts) (*KyberElasticFactoryFeeConfigurationUpdatedIterator, error) {

	logs, sub, err := _KyberElasticFactory.contract.FilterLogs(opts, "FeeConfigurationUpdated")
	if err != nil {
		return nil, err
	}
	return &KyberElasticFactoryFeeConfigurationUpdatedIterator{contract: _KyberElasticFactory.contract, event: "FeeConfigurationUpdated", logs: logs, sub: sub}, nil
}

// WatchFeeConfigurationUpdated is a free log subscription operation binding the contract event 0xc49deb64d3d5e0848ae1250e3e8e5d6a4f841b9a16f972d36314a2d519e72df9.
//
// Solidity: event FeeConfigurationUpdated(address feeTo, uint24 governmentFeeUnits)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) WatchFeeConfigurationUpdated(opts *bind.WatchOpts, sink chan<- *KyberElasticFactoryFeeConfigurationUpdated) (event.Subscription, error) {

	logs, sub, err := _KyberElasticFactory.contract.WatchLogs(opts, "FeeConfigurationUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberElasticFactoryFeeConfigurationUpdated)
				if err := _KyberElasticFactory.contract.UnpackLog(event, "FeeConfigurationUpdated", log); err != nil {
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

// ParseFeeConfigurationUpdated is a log parse operation binding the contract event 0xc49deb64d3d5e0848ae1250e3e8e5d6a4f841b9a16f972d36314a2d519e72df9.
//
// Solidity: event FeeConfigurationUpdated(address feeTo, uint24 governmentFeeUnits)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) ParseFeeConfigurationUpdated(log types.Log) (*KyberElasticFactoryFeeConfigurationUpdated, error) {
	event := new(KyberElasticFactoryFeeConfigurationUpdated)
	if err := _KyberElasticFactory.contract.UnpackLog(event, "FeeConfigurationUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberElasticFactoryNFTManagerAddedIterator is returned from FilterNFTManagerAdded and is used to iterate over the raw logs and unpacked data for NFTManagerAdded events raised by the KyberElasticFactory contract.
type KyberElasticFactoryNFTManagerAddedIterator struct {
	Event *KyberElasticFactoryNFTManagerAdded // Event containing the contract specifics and raw log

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
func (it *KyberElasticFactoryNFTManagerAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberElasticFactoryNFTManagerAdded)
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
		it.Event = new(KyberElasticFactoryNFTManagerAdded)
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
func (it *KyberElasticFactoryNFTManagerAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberElasticFactoryNFTManagerAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberElasticFactoryNFTManagerAdded represents a NFTManagerAdded event raised by the KyberElasticFactory contract.
type KyberElasticFactoryNFTManagerAdded struct {
	NftManager common.Address
	Added      bool
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterNFTManagerAdded is a free log retrieval operation binding the contract event 0x1455fdcebe276a9396d367c9b0f23ed2c5dd7a7ea7ec1518c36e7e1e7cc5238d.
//
// Solidity: event NFTManagerAdded(address _nftManager, bool added)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) FilterNFTManagerAdded(opts *bind.FilterOpts) (*KyberElasticFactoryNFTManagerAddedIterator, error) {

	logs, sub, err := _KyberElasticFactory.contract.FilterLogs(opts, "NFTManagerAdded")
	if err != nil {
		return nil, err
	}
	return &KyberElasticFactoryNFTManagerAddedIterator{contract: _KyberElasticFactory.contract, event: "NFTManagerAdded", logs: logs, sub: sub}, nil
}

// WatchNFTManagerAdded is a free log subscription operation binding the contract event 0x1455fdcebe276a9396d367c9b0f23ed2c5dd7a7ea7ec1518c36e7e1e7cc5238d.
//
// Solidity: event NFTManagerAdded(address _nftManager, bool added)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) WatchNFTManagerAdded(opts *bind.WatchOpts, sink chan<- *KyberElasticFactoryNFTManagerAdded) (event.Subscription, error) {

	logs, sub, err := _KyberElasticFactory.contract.WatchLogs(opts, "NFTManagerAdded")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberElasticFactoryNFTManagerAdded)
				if err := _KyberElasticFactory.contract.UnpackLog(event, "NFTManagerAdded", log); err != nil {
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

// ParseNFTManagerAdded is a log parse operation binding the contract event 0x1455fdcebe276a9396d367c9b0f23ed2c5dd7a7ea7ec1518c36e7e1e7cc5238d.
//
// Solidity: event NFTManagerAdded(address _nftManager, bool added)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) ParseNFTManagerAdded(log types.Log) (*KyberElasticFactoryNFTManagerAdded, error) {
	event := new(KyberElasticFactoryNFTManagerAdded)
	if err := _KyberElasticFactory.contract.UnpackLog(event, "NFTManagerAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberElasticFactoryNFTManagerRemovedIterator is returned from FilterNFTManagerRemoved and is used to iterate over the raw logs and unpacked data for NFTManagerRemoved events raised by the KyberElasticFactory contract.
type KyberElasticFactoryNFTManagerRemovedIterator struct {
	Event *KyberElasticFactoryNFTManagerRemoved // Event containing the contract specifics and raw log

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
func (it *KyberElasticFactoryNFTManagerRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberElasticFactoryNFTManagerRemoved)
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
		it.Event = new(KyberElasticFactoryNFTManagerRemoved)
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
func (it *KyberElasticFactoryNFTManagerRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberElasticFactoryNFTManagerRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberElasticFactoryNFTManagerRemoved represents a NFTManagerRemoved event raised by the KyberElasticFactory contract.
type KyberElasticFactoryNFTManagerRemoved struct {
	NftManager common.Address
	Removed    bool
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterNFTManagerRemoved is a free log retrieval operation binding the contract event 0xfcfda6c52a034c5f675a9ae926f825dad7715a583bad3445fb7446a2ac0f3280.
//
// Solidity: event NFTManagerRemoved(address _nftManager, bool removed)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) FilterNFTManagerRemoved(opts *bind.FilterOpts) (*KyberElasticFactoryNFTManagerRemovedIterator, error) {

	logs, sub, err := _KyberElasticFactory.contract.FilterLogs(opts, "NFTManagerRemoved")
	if err != nil {
		return nil, err
	}
	return &KyberElasticFactoryNFTManagerRemovedIterator{contract: _KyberElasticFactory.contract, event: "NFTManagerRemoved", logs: logs, sub: sub}, nil
}

// WatchNFTManagerRemoved is a free log subscription operation binding the contract event 0xfcfda6c52a034c5f675a9ae926f825dad7715a583bad3445fb7446a2ac0f3280.
//
// Solidity: event NFTManagerRemoved(address _nftManager, bool removed)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) WatchNFTManagerRemoved(opts *bind.WatchOpts, sink chan<- *KyberElasticFactoryNFTManagerRemoved) (event.Subscription, error) {

	logs, sub, err := _KyberElasticFactory.contract.WatchLogs(opts, "NFTManagerRemoved")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberElasticFactoryNFTManagerRemoved)
				if err := _KyberElasticFactory.contract.UnpackLog(event, "NFTManagerRemoved", log); err != nil {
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

// ParseNFTManagerRemoved is a log parse operation binding the contract event 0xfcfda6c52a034c5f675a9ae926f825dad7715a583bad3445fb7446a2ac0f3280.
//
// Solidity: event NFTManagerRemoved(address _nftManager, bool removed)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) ParseNFTManagerRemoved(log types.Log) (*KyberElasticFactoryNFTManagerRemoved, error) {
	event := new(KyberElasticFactoryNFTManagerRemoved)
	if err := _KyberElasticFactory.contract.UnpackLog(event, "NFTManagerRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberElasticFactoryPoolCreatedIterator is returned from FilterPoolCreated and is used to iterate over the raw logs and unpacked data for PoolCreated events raised by the KyberElasticFactory contract.
type KyberElasticFactoryPoolCreatedIterator struct {
	Event *KyberElasticFactoryPoolCreated // Event containing the contract specifics and raw log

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
func (it *KyberElasticFactoryPoolCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberElasticFactoryPoolCreated)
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
		it.Event = new(KyberElasticFactoryPoolCreated)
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
func (it *KyberElasticFactoryPoolCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberElasticFactoryPoolCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberElasticFactoryPoolCreated represents a PoolCreated event raised by the KyberElasticFactory contract.
type KyberElasticFactoryPoolCreated struct {
	Token0       common.Address
	Token1       common.Address
	SwapFeeUnits *big.Int
	TickDistance *big.Int
	Pool         common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterPoolCreated is a free log retrieval operation binding the contract event 0x783cca1c0412dd0d695e784568c96da2e9c22ff989357a2e8b1d9b2b4e6b7118.
//
// Solidity: event PoolCreated(address indexed token0, address indexed token1, uint24 indexed swapFeeUnits, int24 tickDistance, address pool)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) FilterPoolCreated(opts *bind.FilterOpts, token0 []common.Address, token1 []common.Address, swapFeeUnits []*big.Int) (*KyberElasticFactoryPoolCreatedIterator, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}
	var swapFeeUnitsRule []interface{}
	for _, swapFeeUnitsItem := range swapFeeUnits {
		swapFeeUnitsRule = append(swapFeeUnitsRule, swapFeeUnitsItem)
	}

	logs, sub, err := _KyberElasticFactory.contract.FilterLogs(opts, "PoolCreated", token0Rule, token1Rule, swapFeeUnitsRule)
	if err != nil {
		return nil, err
	}
	return &KyberElasticFactoryPoolCreatedIterator{contract: _KyberElasticFactory.contract, event: "PoolCreated", logs: logs, sub: sub}, nil
}

// WatchPoolCreated is a free log subscription operation binding the contract event 0x783cca1c0412dd0d695e784568c96da2e9c22ff989357a2e8b1d9b2b4e6b7118.
//
// Solidity: event PoolCreated(address indexed token0, address indexed token1, uint24 indexed swapFeeUnits, int24 tickDistance, address pool)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) WatchPoolCreated(opts *bind.WatchOpts, sink chan<- *KyberElasticFactoryPoolCreated, token0 []common.Address, token1 []common.Address, swapFeeUnits []*big.Int) (event.Subscription, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}
	var swapFeeUnitsRule []interface{}
	for _, swapFeeUnitsItem := range swapFeeUnits {
		swapFeeUnitsRule = append(swapFeeUnitsRule, swapFeeUnitsItem)
	}

	logs, sub, err := _KyberElasticFactory.contract.WatchLogs(opts, "PoolCreated", token0Rule, token1Rule, swapFeeUnitsRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberElasticFactoryPoolCreated)
				if err := _KyberElasticFactory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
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

// ParsePoolCreated is a log parse operation binding the contract event 0x783cca1c0412dd0d695e784568c96da2e9c22ff989357a2e8b1d9b2b4e6b7118.
//
// Solidity: event PoolCreated(address indexed token0, address indexed token1, uint24 indexed swapFeeUnits, int24 tickDistance, address pool)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) ParsePoolCreated(log types.Log) (*KyberElasticFactoryPoolCreated, error) {
	event := new(KyberElasticFactoryPoolCreated)
	if err := _KyberElasticFactory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberElasticFactorySwapFeeEnabledIterator is returned from FilterSwapFeeEnabled and is used to iterate over the raw logs and unpacked data for SwapFeeEnabled events raised by the KyberElasticFactory contract.
type KyberElasticFactorySwapFeeEnabledIterator struct {
	Event *KyberElasticFactorySwapFeeEnabled // Event containing the contract specifics and raw log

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
func (it *KyberElasticFactorySwapFeeEnabledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberElasticFactorySwapFeeEnabled)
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
		it.Event = new(KyberElasticFactorySwapFeeEnabled)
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
func (it *KyberElasticFactorySwapFeeEnabledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberElasticFactorySwapFeeEnabledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberElasticFactorySwapFeeEnabled represents a SwapFeeEnabled event raised by the KyberElasticFactory contract.
type KyberElasticFactorySwapFeeEnabled struct {
	SwapFeeUnits *big.Int
	TickDistance *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterSwapFeeEnabled is a free log retrieval operation binding the contract event 0x6f406634e7dd70954c5839918b5b301612c89d7c15e6b52548fa5b4c0f2cf422.
//
// Solidity: event SwapFeeEnabled(uint24 indexed swapFeeUnits, int24 indexed tickDistance)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) FilterSwapFeeEnabled(opts *bind.FilterOpts, swapFeeUnits []*big.Int, tickDistance []*big.Int) (*KyberElasticFactorySwapFeeEnabledIterator, error) {

	var swapFeeUnitsRule []interface{}
	for _, swapFeeUnitsItem := range swapFeeUnits {
		swapFeeUnitsRule = append(swapFeeUnitsRule, swapFeeUnitsItem)
	}
	var tickDistanceRule []interface{}
	for _, tickDistanceItem := range tickDistance {
		tickDistanceRule = append(tickDistanceRule, tickDistanceItem)
	}

	logs, sub, err := _KyberElasticFactory.contract.FilterLogs(opts, "SwapFeeEnabled", swapFeeUnitsRule, tickDistanceRule)
	if err != nil {
		return nil, err
	}
	return &KyberElasticFactorySwapFeeEnabledIterator{contract: _KyberElasticFactory.contract, event: "SwapFeeEnabled", logs: logs, sub: sub}, nil
}

// WatchSwapFeeEnabled is a free log subscription operation binding the contract event 0x6f406634e7dd70954c5839918b5b301612c89d7c15e6b52548fa5b4c0f2cf422.
//
// Solidity: event SwapFeeEnabled(uint24 indexed swapFeeUnits, int24 indexed tickDistance)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) WatchSwapFeeEnabled(opts *bind.WatchOpts, sink chan<- *KyberElasticFactorySwapFeeEnabled, swapFeeUnits []*big.Int, tickDistance []*big.Int) (event.Subscription, error) {

	var swapFeeUnitsRule []interface{}
	for _, swapFeeUnitsItem := range swapFeeUnits {
		swapFeeUnitsRule = append(swapFeeUnitsRule, swapFeeUnitsItem)
	}
	var tickDistanceRule []interface{}
	for _, tickDistanceItem := range tickDistance {
		tickDistanceRule = append(tickDistanceRule, tickDistanceItem)
	}

	logs, sub, err := _KyberElasticFactory.contract.WatchLogs(opts, "SwapFeeEnabled", swapFeeUnitsRule, tickDistanceRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberElasticFactorySwapFeeEnabled)
				if err := _KyberElasticFactory.contract.UnpackLog(event, "SwapFeeEnabled", log); err != nil {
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

// ParseSwapFeeEnabled is a log parse operation binding the contract event 0x6f406634e7dd70954c5839918b5b301612c89d7c15e6b52548fa5b4c0f2cf422.
//
// Solidity: event SwapFeeEnabled(uint24 indexed swapFeeUnits, int24 indexed tickDistance)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) ParseSwapFeeEnabled(log types.Log) (*KyberElasticFactorySwapFeeEnabled, error) {
	event := new(KyberElasticFactorySwapFeeEnabled)
	if err := _KyberElasticFactory.contract.UnpackLog(event, "SwapFeeEnabled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberElasticFactoryVestingPeriodUpdatedIterator is returned from FilterVestingPeriodUpdated and is used to iterate over the raw logs and unpacked data for VestingPeriodUpdated events raised by the KyberElasticFactory contract.
type KyberElasticFactoryVestingPeriodUpdatedIterator struct {
	Event *KyberElasticFactoryVestingPeriodUpdated // Event containing the contract specifics and raw log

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
func (it *KyberElasticFactoryVestingPeriodUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberElasticFactoryVestingPeriodUpdated)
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
		it.Event = new(KyberElasticFactoryVestingPeriodUpdated)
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
func (it *KyberElasticFactoryVestingPeriodUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberElasticFactoryVestingPeriodUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberElasticFactoryVestingPeriodUpdated represents a VestingPeriodUpdated event raised by the KyberElasticFactory contract.
type KyberElasticFactoryVestingPeriodUpdated struct {
	VestingPeriod uint32
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterVestingPeriodUpdated is a free log retrieval operation binding the contract event 0x640783e66d2ee504deeb565fda895748ea14f8bca8c87339b182bc4c167de5a0.
//
// Solidity: event VestingPeriodUpdated(uint32 vestingPeriod)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) FilterVestingPeriodUpdated(opts *bind.FilterOpts) (*KyberElasticFactoryVestingPeriodUpdatedIterator, error) {

	logs, sub, err := _KyberElasticFactory.contract.FilterLogs(opts, "VestingPeriodUpdated")
	if err != nil {
		return nil, err
	}
	return &KyberElasticFactoryVestingPeriodUpdatedIterator{contract: _KyberElasticFactory.contract, event: "VestingPeriodUpdated", logs: logs, sub: sub}, nil
}

// WatchVestingPeriodUpdated is a free log subscription operation binding the contract event 0x640783e66d2ee504deeb565fda895748ea14f8bca8c87339b182bc4c167de5a0.
//
// Solidity: event VestingPeriodUpdated(uint32 vestingPeriod)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) WatchVestingPeriodUpdated(opts *bind.WatchOpts, sink chan<- *KyberElasticFactoryVestingPeriodUpdated) (event.Subscription, error) {

	logs, sub, err := _KyberElasticFactory.contract.WatchLogs(opts, "VestingPeriodUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberElasticFactoryVestingPeriodUpdated)
				if err := _KyberElasticFactory.contract.UnpackLog(event, "VestingPeriodUpdated", log); err != nil {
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

// ParseVestingPeriodUpdated is a log parse operation binding the contract event 0x640783e66d2ee504deeb565fda895748ea14f8bca8c87339b182bc4c167de5a0.
//
// Solidity: event VestingPeriodUpdated(uint32 vestingPeriod)
func (_KyberElasticFactory *KyberElasticFactoryFilterer) ParseVestingPeriodUpdated(log types.Log) (*KyberElasticFactoryVestingPeriodUpdated, error) {
	event := new(KyberElasticFactoryVestingPeriodUpdated)
	if err := _KyberElasticFactory.contract.UnpackLog(event, "VestingPeriodUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberElasticFactoryWhitelistDisabledIterator is returned from FilterWhitelistDisabled and is used to iterate over the raw logs and unpacked data for WhitelistDisabled events raised by the KyberElasticFactory contract.
type KyberElasticFactoryWhitelistDisabledIterator struct {
	Event *KyberElasticFactoryWhitelistDisabled // Event containing the contract specifics and raw log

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
func (it *KyberElasticFactoryWhitelistDisabledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberElasticFactoryWhitelistDisabled)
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
		it.Event = new(KyberElasticFactoryWhitelistDisabled)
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
func (it *KyberElasticFactoryWhitelistDisabledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberElasticFactoryWhitelistDisabledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberElasticFactoryWhitelistDisabled represents a WhitelistDisabled event raised by the KyberElasticFactory contract.
type KyberElasticFactoryWhitelistDisabled struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterWhitelistDisabled is a free log retrieval operation binding the contract event 0x212c6e1d3045c9581ef0adf2504dbb1d137f52f38162ccf77a16c69d14eba5c3.
//
// Solidity: event WhitelistDisabled()
func (_KyberElasticFactory *KyberElasticFactoryFilterer) FilterWhitelistDisabled(opts *bind.FilterOpts) (*KyberElasticFactoryWhitelistDisabledIterator, error) {

	logs, sub, err := _KyberElasticFactory.contract.FilterLogs(opts, "WhitelistDisabled")
	if err != nil {
		return nil, err
	}
	return &KyberElasticFactoryWhitelistDisabledIterator{contract: _KyberElasticFactory.contract, event: "WhitelistDisabled", logs: logs, sub: sub}, nil
}

// WatchWhitelistDisabled is a free log subscription operation binding the contract event 0x212c6e1d3045c9581ef0adf2504dbb1d137f52f38162ccf77a16c69d14eba5c3.
//
// Solidity: event WhitelistDisabled()
func (_KyberElasticFactory *KyberElasticFactoryFilterer) WatchWhitelistDisabled(opts *bind.WatchOpts, sink chan<- *KyberElasticFactoryWhitelistDisabled) (event.Subscription, error) {

	logs, sub, err := _KyberElasticFactory.contract.WatchLogs(opts, "WhitelistDisabled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberElasticFactoryWhitelistDisabled)
				if err := _KyberElasticFactory.contract.UnpackLog(event, "WhitelistDisabled", log); err != nil {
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

// ParseWhitelistDisabled is a log parse operation binding the contract event 0x212c6e1d3045c9581ef0adf2504dbb1d137f52f38162ccf77a16c69d14eba5c3.
//
// Solidity: event WhitelistDisabled()
func (_KyberElasticFactory *KyberElasticFactoryFilterer) ParseWhitelistDisabled(log types.Log) (*KyberElasticFactoryWhitelistDisabled, error) {
	event := new(KyberElasticFactoryWhitelistDisabled)
	if err := _KyberElasticFactory.contract.UnpackLog(event, "WhitelistDisabled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberElasticFactoryWhitelistEnabledIterator is returned from FilterWhitelistEnabled and is used to iterate over the raw logs and unpacked data for WhitelistEnabled events raised by the KyberElasticFactory contract.
type KyberElasticFactoryWhitelistEnabledIterator struct {
	Event *KyberElasticFactoryWhitelistEnabled // Event containing the contract specifics and raw log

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
func (it *KyberElasticFactoryWhitelistEnabledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberElasticFactoryWhitelistEnabled)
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
		it.Event = new(KyberElasticFactoryWhitelistEnabled)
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
func (it *KyberElasticFactoryWhitelistEnabledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberElasticFactoryWhitelistEnabledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberElasticFactoryWhitelistEnabled represents a WhitelistEnabled event raised by the KyberElasticFactory contract.
type KyberElasticFactoryWhitelistEnabled struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterWhitelistEnabled is a free log retrieval operation binding the contract event 0xe5e5846f783279948f6ec5faad38318cde86fe5be7ea845ede56d62f16c37434.
//
// Solidity: event WhitelistEnabled()
func (_KyberElasticFactory *KyberElasticFactoryFilterer) FilterWhitelistEnabled(opts *bind.FilterOpts) (*KyberElasticFactoryWhitelistEnabledIterator, error) {

	logs, sub, err := _KyberElasticFactory.contract.FilterLogs(opts, "WhitelistEnabled")
	if err != nil {
		return nil, err
	}
	return &KyberElasticFactoryWhitelistEnabledIterator{contract: _KyberElasticFactory.contract, event: "WhitelistEnabled", logs: logs, sub: sub}, nil
}

// WatchWhitelistEnabled is a free log subscription operation binding the contract event 0xe5e5846f783279948f6ec5faad38318cde86fe5be7ea845ede56d62f16c37434.
//
// Solidity: event WhitelistEnabled()
func (_KyberElasticFactory *KyberElasticFactoryFilterer) WatchWhitelistEnabled(opts *bind.WatchOpts, sink chan<- *KyberElasticFactoryWhitelistEnabled) (event.Subscription, error) {

	logs, sub, err := _KyberElasticFactory.contract.WatchLogs(opts, "WhitelistEnabled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberElasticFactoryWhitelistEnabled)
				if err := _KyberElasticFactory.contract.UnpackLog(event, "WhitelistEnabled", log); err != nil {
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

// ParseWhitelistEnabled is a log parse operation binding the contract event 0xe5e5846f783279948f6ec5faad38318cde86fe5be7ea845ede56d62f16c37434.
//
// Solidity: event WhitelistEnabled()
func (_KyberElasticFactory *KyberElasticFactoryFilterer) ParseWhitelistEnabled(log types.Log) (*KyberElasticFactoryWhitelistEnabled, error) {
	event := new(KyberElasticFactoryWhitelistEnabled)
	if err := _KyberElasticFactory.contract.UnpackLog(event, "WhitelistEnabled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
