// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package maverick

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

// MaverickV2FactoryMetaData contains all meta data concerning the MaverickV2Factory contract.
var MaverickV2FactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"initialOwner\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"FactorAlreadyInitialized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FactorNotInitialized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FactoryAccessorMustBeNonZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FactoryInvalidFee\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"kinds\",\"type\":\"uint8\"}],\"name\":\"FactoryInvalidKinds\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"protocolLendingFeeRateD18\",\"type\":\"uint256\"}],\"name\":\"FactoryInvalidLendingFeeRate\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"lookback\",\"type\":\"uint256\"}],\"name\":\"FactoryInvalidLookback\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"protocolFeeRatioD3\",\"type\":\"uint8\"}],\"name\":\"FactoryInvalidProtocolFeeRatio\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tickSpacing\",\"type\":\"uint256\"}],\"name\":\"FactoryInvalidTickSpacing\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"decimalsA\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"decimalsB\",\"type\":\"uint8\"}],\"name\":\"FactoryInvalidTokenDecimals\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"_tokenA\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"_tokenB\",\"type\":\"address\"}],\"name\":\"FactoryInvalidTokenOrder\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"feeAIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"feeBIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"tickSpacing\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lookback\",\"type\":\"uint256\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenB\",\"type\":\"address\"},{\"internalType\":\"uint8\",\"name\":\"kinds\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"accessor\",\"type\":\"address\"}],\"name\":\"FactoryPoolAlreadyExists\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"protocolFeeRatioD3\",\"type\":\"uint8\"}],\"name\":\"FactoryProtocolFeeOnRenounce\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"bits\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"SafeCastOverflowedUintDowncast\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"poolAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"protocolFeeRatio\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"feeAIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"feeBIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"tickSpacing\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lookback\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"int32\",\"name\":\"activeTick\",\"type\":\"int32\"},{\"indexed\":false,\"internalType\":\"contractIERC20\",\"name\":\"tokenA\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"contractIERC20\",\"name\":\"tokenB\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"kinds\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"accessor\",\"type\":\"address\"}],\"name\":\"PoolCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"protocolFeeRatioD3\",\"type\":\"uint8\"}],\"name\":\"SetFactoryProtocolFeeRatio\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"SetFactoryProtocolFeeReceiver\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lendingFeeRateD18\",\"type\":\"uint256\"}],\"name\":\"SetFactoryProtocolLendingFeeRate\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"isTokenA\",\"type\":\"bool\"}],\"name\":\"claimProtocolFeeForPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"claimProtocolFeeForPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"fee\",\"type\":\"uint64\"},{\"internalType\":\"uint16\",\"name\":\"tickSpacing\",\"type\":\"uint16\"},{\"internalType\":\"uint32\",\"name\":\"lookback\",\"type\":\"uint32\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenB\",\"type\":\"address\"},{\"internalType\":\"int32\",\"name\":\"activeTick\",\"type\":\"int32\"},{\"internalType\":\"uint8\",\"name\":\"kinds\",\"type\":\"uint8\"}],\"name\":\"create\",\"outputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"feeAIn\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"feeBIn\",\"type\":\"uint64\"},{\"internalType\":\"uint16\",\"name\":\"tickSpacing\",\"type\":\"uint16\"},{\"internalType\":\"uint32\",\"name\":\"lookback\",\"type\":\"uint32\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenB\",\"type\":\"address\"},{\"internalType\":\"int32\",\"name\":\"activeTick\",\"type\":\"int32\"},{\"internalType\":\"uint8\",\"name\":\"kinds\",\"type\":\"uint8\"}],\"name\":\"create\",\"outputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"feeAIn\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"feeBIn\",\"type\":\"uint64\"},{\"internalType\":\"uint16\",\"name\":\"tickSpacing\",\"type\":\"uint16\"},{\"internalType\":\"uint32\",\"name\":\"lookback\",\"type\":\"uint32\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenB\",\"type\":\"address\"},{\"internalType\":\"int32\",\"name\":\"activeTick\",\"type\":\"int32\"},{\"internalType\":\"uint8\",\"name\":\"kinds\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"accessor\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"permissionedLiquidity\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"permissionedSwap\",\"type\":\"bool\"}],\"name\":\"createPermissioned\",\"outputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"feeAIn\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"feeBIn\",\"type\":\"uint64\"},{\"internalType\":\"uint16\",\"name\":\"tickSpacing\",\"type\":\"uint16\"},{\"internalType\":\"uint32\",\"name\":\"lookback\",\"type\":\"uint32\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenB\",\"type\":\"address\"},{\"internalType\":\"int32\",\"name\":\"activeTick\",\"type\":\"int32\"},{\"internalType\":\"uint8\",\"name\":\"kinds\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"accessor\",\"type\":\"address\"}],\"name\":\"createPermissioned\",\"outputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"fee\",\"type\":\"uint64\"},{\"internalType\":\"uint16\",\"name\":\"tickSpacing\",\"type\":\"uint16\"},{\"internalType\":\"uint32\",\"name\":\"lookback\",\"type\":\"uint32\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenB\",\"type\":\"address\"},{\"internalType\":\"int32\",\"name\":\"activeTick\",\"type\":\"int32\"},{\"internalType\":\"uint8\",\"name\":\"kinds\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"accessor\",\"type\":\"address\"}],\"name\":\"createPermissioned\",\"outputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"deployParameters\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"feeAIn\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"feeBIn\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"lookback\",\"type\":\"uint32\"},{\"internalType\":\"int32\",\"name\":\"activeTick\",\"type\":\"int32\"},{\"internalType\":\"uint64\",\"name\":\"tokenAScale\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"tokenBScale\",\"type\":\"uint64\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenB\",\"type\":\"address\"},{\"internalType\":\"uint16\",\"name\":\"tickSpacing\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"options\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"accessor\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"isFactoryPool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"startIndex\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"endIndex\",\"type\":\"uint256\"}],\"name\":\"lookup\",\"outputs\":[{\"internalType\":\"contractIMaverickV2Pool[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_feeAIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_feeBIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_tickSpacing\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_lookback\",\"type\":\"uint256\"},{\"internalType\":\"contractIERC20\",\"name\":\"_tokenA\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"_tokenB\",\"type\":\"address\"},{\"internalType\":\"uint8\",\"name\":\"_kinds\",\"type\":\"uint8\"}],\"name\":\"lookup\",\"outputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"_tokenA\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"_tokenB\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"startIndex\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"endIndex\",\"type\":\"uint256\"}],\"name\":\"lookup\",\"outputs\":[{\"internalType\":\"contractIMaverickV2Pool[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"_tokenA\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"_tokenB\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"accessor\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"startIndex\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"endIndex\",\"type\":\"uint256\"}],\"name\":\"lookupPermissioned\",\"outputs\":[{\"internalType\":\"contractIMaverickV2Pool[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"startIndex\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"endIndex\",\"type\":\"uint256\"}],\"name\":\"lookupPermissioned\",\"outputs\":[{\"internalType\":\"contractIMaverickV2Pool[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_feeAIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_feeBIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_tickSpacing\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_lookback\",\"type\":\"uint256\"},{\"internalType\":\"contractIERC20\",\"name\":\"_tokenA\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"_tokenB\",\"type\":\"address\"},{\"internalType\":\"uint8\",\"name\":\"_options\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"accessor\",\"type\":\"address\"}],\"name\":\"lookupPermissioned\",\"outputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"_tokenA\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"_tokenB\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"accessor\",\"type\":\"address\"}],\"name\":\"poolByTokenCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_poolCount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_poolCount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolPermissionedCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_poolCount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"protocolFeeRatioD3\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"protocolFeeReceiver\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"protocolLendingFeeRateD18\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"_protocolFeeRatioD3\",\"type\":\"uint8\"}],\"name\":\"setProtocolFeeRatio\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"setProtocolFeeReceiver\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_protocolLendingFeeRateD18\",\"type\":\"uint256\"}],\"name\":\"setProtocolLendingFeeRate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"updateProtocolFeeRatioForPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"updateProtocolLendingFeeRateForPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// MaverickV2FactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use MaverickV2FactoryMetaData.ABI instead.
var MaverickV2FactoryABI = MaverickV2FactoryMetaData.ABI

// MaverickV2Factory is an auto generated Go binding around an Ethereum contract.
type MaverickV2Factory struct {
	MaverickV2FactoryCaller     // Read-only binding to the contract
	MaverickV2FactoryTransactor // Write-only binding to the contract
	MaverickV2FactoryFilterer   // Log filterer for contract events
}

// MaverickV2FactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type MaverickV2FactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MaverickV2FactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MaverickV2FactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MaverickV2FactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MaverickV2FactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MaverickV2FactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MaverickV2FactorySession struct {
	Contract     *MaverickV2Factory // Generic contract binding to set the session for
	CallOpts     bind.CallOpts      // Call options to use throughout this session
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// MaverickV2FactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MaverickV2FactoryCallerSession struct {
	Contract *MaverickV2FactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts            // Call options to use throughout this session
}

// MaverickV2FactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MaverickV2FactoryTransactorSession struct {
	Contract     *MaverickV2FactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts            // Transaction auth options to use throughout this session
}

// MaverickV2FactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type MaverickV2FactoryRaw struct {
	Contract *MaverickV2Factory // Generic contract binding to access the raw methods on
}

// MaverickV2FactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MaverickV2FactoryCallerRaw struct {
	Contract *MaverickV2FactoryCaller // Generic read-only contract binding to access the raw methods on
}

// MaverickV2FactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MaverickV2FactoryTransactorRaw struct {
	Contract *MaverickV2FactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMaverickV2Factory creates a new instance of MaverickV2Factory, bound to a specific deployed contract.
func NewMaverickV2Factory(address common.Address, backend bind.ContractBackend) (*MaverickV2Factory, error) {
	contract, err := bindMaverickV2Factory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MaverickV2Factory{MaverickV2FactoryCaller: MaverickV2FactoryCaller{contract: contract}, MaverickV2FactoryTransactor: MaverickV2FactoryTransactor{contract: contract}, MaverickV2FactoryFilterer: MaverickV2FactoryFilterer{contract: contract}}, nil
}

// NewMaverickV2FactoryCaller creates a new read-only instance of MaverickV2Factory, bound to a specific deployed contract.
func NewMaverickV2FactoryCaller(address common.Address, caller bind.ContractCaller) (*MaverickV2FactoryCaller, error) {
	contract, err := bindMaverickV2Factory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MaverickV2FactoryCaller{contract: contract}, nil
}

// NewMaverickV2FactoryTransactor creates a new write-only instance of MaverickV2Factory, bound to a specific deployed contract.
func NewMaverickV2FactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*MaverickV2FactoryTransactor, error) {
	contract, err := bindMaverickV2Factory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MaverickV2FactoryTransactor{contract: contract}, nil
}

// NewMaverickV2FactoryFilterer creates a new log filterer instance of MaverickV2Factory, bound to a specific deployed contract.
func NewMaverickV2FactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*MaverickV2FactoryFilterer, error) {
	contract, err := bindMaverickV2Factory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MaverickV2FactoryFilterer{contract: contract}, nil
}

// bindMaverickV2Factory binds a generic wrapper to an already deployed contract.
func bindMaverickV2Factory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MaverickV2FactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MaverickV2Factory *MaverickV2FactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MaverickV2Factory.Contract.MaverickV2FactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MaverickV2Factory *MaverickV2FactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.MaverickV2FactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MaverickV2Factory *MaverickV2FactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.MaverickV2FactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MaverickV2Factory *MaverickV2FactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MaverickV2Factory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MaverickV2Factory *MaverickV2FactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MaverickV2Factory *MaverickV2FactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.contract.Transact(opts, method, params...)
}

// DeployParameters is a free data retrieval call binding the contract method 0x866e44b6.
//
// Solidity: function deployParameters() view returns(uint64 feeAIn, uint64 feeBIn, uint32 lookback, int32 activeTick, uint64 tokenAScale, uint64 tokenBScale, address tokenA, address tokenB, uint16 tickSpacing, uint8 options, address accessor)
func (_MaverickV2Factory *MaverickV2FactoryCaller) DeployParameters(opts *bind.CallOpts) (struct {
	FeeAIn      uint64
	FeeBIn      uint64
	Lookback    uint32
	ActiveTick  int32
	TokenAScale uint64
	TokenBScale uint64
	TokenA      common.Address
	TokenB      common.Address
	TickSpacing uint16
	Options     uint8
	Accessor    common.Address
}, error) {
	var out []interface{}
	err := _MaverickV2Factory.contract.Call(opts, &out, "deployParameters")

	outstruct := new(struct {
		FeeAIn      uint64
		FeeBIn      uint64
		Lookback    uint32
		ActiveTick  int32
		TokenAScale uint64
		TokenBScale uint64
		TokenA      common.Address
		TokenB      common.Address
		TickSpacing uint16
		Options     uint8
		Accessor    common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.FeeAIn = *abi.ConvertType(out[0], new(uint64)).(*uint64)
	outstruct.FeeBIn = *abi.ConvertType(out[1], new(uint64)).(*uint64)
	outstruct.Lookback = *abi.ConvertType(out[2], new(uint32)).(*uint32)
	outstruct.ActiveTick = *abi.ConvertType(out[3], new(int32)).(*int32)
	outstruct.TokenAScale = *abi.ConvertType(out[4], new(uint64)).(*uint64)
	outstruct.TokenBScale = *abi.ConvertType(out[5], new(uint64)).(*uint64)
	outstruct.TokenA = *abi.ConvertType(out[6], new(common.Address)).(*common.Address)
	outstruct.TokenB = *abi.ConvertType(out[7], new(common.Address)).(*common.Address)
	outstruct.TickSpacing = *abi.ConvertType(out[8], new(uint16)).(*uint16)
	outstruct.Options = *abi.ConvertType(out[9], new(uint8)).(*uint8)
	outstruct.Accessor = *abi.ConvertType(out[10], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// DeployParameters is a free data retrieval call binding the contract method 0x866e44b6.
//
// Solidity: function deployParameters() view returns(uint64 feeAIn, uint64 feeBIn, uint32 lookback, int32 activeTick, uint64 tokenAScale, uint64 tokenBScale, address tokenA, address tokenB, uint16 tickSpacing, uint8 options, address accessor)
func (_MaverickV2Factory *MaverickV2FactorySession) DeployParameters() (struct {
	FeeAIn      uint64
	FeeBIn      uint64
	Lookback    uint32
	ActiveTick  int32
	TokenAScale uint64
	TokenBScale uint64
	TokenA      common.Address
	TokenB      common.Address
	TickSpacing uint16
	Options     uint8
	Accessor    common.Address
}, error) {
	return _MaverickV2Factory.Contract.DeployParameters(&_MaverickV2Factory.CallOpts)
}

// DeployParameters is a free data retrieval call binding the contract method 0x866e44b6.
//
// Solidity: function deployParameters() view returns(uint64 feeAIn, uint64 feeBIn, uint32 lookback, int32 activeTick, uint64 tokenAScale, uint64 tokenBScale, address tokenA, address tokenB, uint16 tickSpacing, uint8 options, address accessor)
func (_MaverickV2Factory *MaverickV2FactoryCallerSession) DeployParameters() (struct {
	FeeAIn      uint64
	FeeBIn      uint64
	Lookback    uint32
	ActiveTick  int32
	TokenAScale uint64
	TokenBScale uint64
	TokenA      common.Address
	TokenB      common.Address
	TickSpacing uint16
	Options     uint8
	Accessor    common.Address
}, error) {
	return _MaverickV2Factory.Contract.DeployParameters(&_MaverickV2Factory.CallOpts)
}

// IsFactoryPool is a free data retrieval call binding the contract method 0x578eaca4.
//
// Solidity: function isFactoryPool(address ) view returns(bool)
func (_MaverickV2Factory *MaverickV2FactoryCaller) IsFactoryPool(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _MaverickV2Factory.contract.Call(opts, &out, "isFactoryPool", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsFactoryPool is a free data retrieval call binding the contract method 0x578eaca4.
//
// Solidity: function isFactoryPool(address ) view returns(bool)
func (_MaverickV2Factory *MaverickV2FactorySession) IsFactoryPool(arg0 common.Address) (bool, error) {
	return _MaverickV2Factory.Contract.IsFactoryPool(&_MaverickV2Factory.CallOpts, arg0)
}

// IsFactoryPool is a free data retrieval call binding the contract method 0x578eaca4.
//
// Solidity: function isFactoryPool(address ) view returns(bool)
func (_MaverickV2Factory *MaverickV2FactoryCallerSession) IsFactoryPool(arg0 common.Address) (bool, error) {
	return _MaverickV2Factory.Contract.IsFactoryPool(&_MaverickV2Factory.CallOpts, arg0)
}

// Lookup is a free data retrieval call binding the contract method 0xb4b9d1f1.
//
// Solidity: function lookup(uint256 startIndex, uint256 endIndex) view returns(address[])
func (_MaverickV2Factory *MaverickV2FactoryCaller) Lookup(opts *bind.CallOpts, startIndex *big.Int, endIndex *big.Int) ([]common.Address, error) {
	var out []interface{}
	err := _MaverickV2Factory.contract.Call(opts, &out, "lookup", startIndex, endIndex)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// Lookup is a free data retrieval call binding the contract method 0xb4b9d1f1.
//
// Solidity: function lookup(uint256 startIndex, uint256 endIndex) view returns(address[])
func (_MaverickV2Factory *MaverickV2FactorySession) Lookup(startIndex *big.Int, endIndex *big.Int) ([]common.Address, error) {
	return _MaverickV2Factory.Contract.Lookup(&_MaverickV2Factory.CallOpts, startIndex, endIndex)
}

// Lookup is a free data retrieval call binding the contract method 0xb4b9d1f1.
//
// Solidity: function lookup(uint256 startIndex, uint256 endIndex) view returns(address[])
func (_MaverickV2Factory *MaverickV2FactoryCallerSession) Lookup(startIndex *big.Int, endIndex *big.Int) ([]common.Address, error) {
	return _MaverickV2Factory.Contract.Lookup(&_MaverickV2Factory.CallOpts, startIndex, endIndex)
}

// Lookup0 is a free data retrieval call binding the contract method 0xdafc3db1.
//
// Solidity: function lookup(uint256 _feeAIn, uint256 _feeBIn, uint256 _tickSpacing, uint256 _lookback, address _tokenA, address _tokenB, uint8 _kinds) view returns(address pool)
func (_MaverickV2Factory *MaverickV2FactoryCaller) Lookup0(opts *bind.CallOpts, _feeAIn *big.Int, _feeBIn *big.Int, _tickSpacing *big.Int, _lookback *big.Int, _tokenA common.Address, _tokenB common.Address, _kinds uint8) (common.Address, error) {
	var out []interface{}
	err := _MaverickV2Factory.contract.Call(opts, &out, "lookup0", _feeAIn, _feeBIn, _tickSpacing, _lookback, _tokenA, _tokenB, _kinds)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Lookup0 is a free data retrieval call binding the contract method 0xdafc3db1.
//
// Solidity: function lookup(uint256 _feeAIn, uint256 _feeBIn, uint256 _tickSpacing, uint256 _lookback, address _tokenA, address _tokenB, uint8 _kinds) view returns(address pool)
func (_MaverickV2Factory *MaverickV2FactorySession) Lookup0(_feeAIn *big.Int, _feeBIn *big.Int, _tickSpacing *big.Int, _lookback *big.Int, _tokenA common.Address, _tokenB common.Address, _kinds uint8) (common.Address, error) {
	return _MaverickV2Factory.Contract.Lookup0(&_MaverickV2Factory.CallOpts, _feeAIn, _feeBIn, _tickSpacing, _lookback, _tokenA, _tokenB, _kinds)
}

// Lookup0 is a free data retrieval call binding the contract method 0xdafc3db1.
//
// Solidity: function lookup(uint256 _feeAIn, uint256 _feeBIn, uint256 _tickSpacing, uint256 _lookback, address _tokenA, address _tokenB, uint8 _kinds) view returns(address pool)
func (_MaverickV2Factory *MaverickV2FactoryCallerSession) Lookup0(_feeAIn *big.Int, _feeBIn *big.Int, _tickSpacing *big.Int, _lookback *big.Int, _tokenA common.Address, _tokenB common.Address, _kinds uint8) (common.Address, error) {
	return _MaverickV2Factory.Contract.Lookup0(&_MaverickV2Factory.CallOpts, _feeAIn, _feeBIn, _tickSpacing, _lookback, _tokenA, _tokenB, _kinds)
}

// Lookup1 is a free data retrieval call binding the contract method 0xe262790d.
//
// Solidity: function lookup(address _tokenA, address _tokenB, uint256 startIndex, uint256 endIndex) view returns(address[])
func (_MaverickV2Factory *MaverickV2FactoryCaller) Lookup1(opts *bind.CallOpts, _tokenA common.Address, _tokenB common.Address, startIndex *big.Int, endIndex *big.Int) ([]common.Address, error) {
	var out []interface{}
	err := _MaverickV2Factory.contract.Call(opts, &out, "lookup1", _tokenA, _tokenB, startIndex, endIndex)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// Lookup1 is a free data retrieval call binding the contract method 0xe262790d.
//
// Solidity: function lookup(address _tokenA, address _tokenB, uint256 startIndex, uint256 endIndex) view returns(address[])
func (_MaverickV2Factory *MaverickV2FactorySession) Lookup1(_tokenA common.Address, _tokenB common.Address, startIndex *big.Int, endIndex *big.Int) ([]common.Address, error) {
	return _MaverickV2Factory.Contract.Lookup1(&_MaverickV2Factory.CallOpts, _tokenA, _tokenB, startIndex, endIndex)
}

// Lookup1 is a free data retrieval call binding the contract method 0xe262790d.
//
// Solidity: function lookup(address _tokenA, address _tokenB, uint256 startIndex, uint256 endIndex) view returns(address[])
func (_MaverickV2Factory *MaverickV2FactoryCallerSession) Lookup1(_tokenA common.Address, _tokenB common.Address, startIndex *big.Int, endIndex *big.Int) ([]common.Address, error) {
	return _MaverickV2Factory.Contract.Lookup1(&_MaverickV2Factory.CallOpts, _tokenA, _tokenB, startIndex, endIndex)
}

// LookupPermissioned is a free data retrieval call binding the contract method 0x3268f2b9.
//
// Solidity: function lookupPermissioned(address _tokenA, address _tokenB, address accessor, uint256 startIndex, uint256 endIndex) view returns(address[])
func (_MaverickV2Factory *MaverickV2FactoryCaller) LookupPermissioned(opts *bind.CallOpts, _tokenA common.Address, _tokenB common.Address, accessor common.Address, startIndex *big.Int, endIndex *big.Int) ([]common.Address, error) {
	var out []interface{}
	err := _MaverickV2Factory.contract.Call(opts, &out, "lookupPermissioned", _tokenA, _tokenB, accessor, startIndex, endIndex)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// LookupPermissioned is a free data retrieval call binding the contract method 0x3268f2b9.
//
// Solidity: function lookupPermissioned(address _tokenA, address _tokenB, address accessor, uint256 startIndex, uint256 endIndex) view returns(address[])
func (_MaverickV2Factory *MaverickV2FactorySession) LookupPermissioned(_tokenA common.Address, _tokenB common.Address, accessor common.Address, startIndex *big.Int, endIndex *big.Int) ([]common.Address, error) {
	return _MaverickV2Factory.Contract.LookupPermissioned(&_MaverickV2Factory.CallOpts, _tokenA, _tokenB, accessor, startIndex, endIndex)
}

// LookupPermissioned is a free data retrieval call binding the contract method 0x3268f2b9.
//
// Solidity: function lookupPermissioned(address _tokenA, address _tokenB, address accessor, uint256 startIndex, uint256 endIndex) view returns(address[])
func (_MaverickV2Factory *MaverickV2FactoryCallerSession) LookupPermissioned(_tokenA common.Address, _tokenB common.Address, accessor common.Address, startIndex *big.Int, endIndex *big.Int) ([]common.Address, error) {
	return _MaverickV2Factory.Contract.LookupPermissioned(&_MaverickV2Factory.CallOpts, _tokenA, _tokenB, accessor, startIndex, endIndex)
}

// LookupPermissioned0 is a free data retrieval call binding the contract method 0x882437fa.
//
// Solidity: function lookupPermissioned(uint256 startIndex, uint256 endIndex) view returns(address[])
func (_MaverickV2Factory *MaverickV2FactoryCaller) LookupPermissioned0(opts *bind.CallOpts, startIndex *big.Int, endIndex *big.Int) ([]common.Address, error) {
	var out []interface{}
	err := _MaverickV2Factory.contract.Call(opts, &out, "lookupPermissioned0", startIndex, endIndex)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// LookupPermissioned0 is a free data retrieval call binding the contract method 0x882437fa.
//
// Solidity: function lookupPermissioned(uint256 startIndex, uint256 endIndex) view returns(address[])
func (_MaverickV2Factory *MaverickV2FactorySession) LookupPermissioned0(startIndex *big.Int, endIndex *big.Int) ([]common.Address, error) {
	return _MaverickV2Factory.Contract.LookupPermissioned0(&_MaverickV2Factory.CallOpts, startIndex, endIndex)
}

// LookupPermissioned0 is a free data retrieval call binding the contract method 0x882437fa.
//
// Solidity: function lookupPermissioned(uint256 startIndex, uint256 endIndex) view returns(address[])
func (_MaverickV2Factory *MaverickV2FactoryCallerSession) LookupPermissioned0(startIndex *big.Int, endIndex *big.Int) ([]common.Address, error) {
	return _MaverickV2Factory.Contract.LookupPermissioned0(&_MaverickV2Factory.CallOpts, startIndex, endIndex)
}

// LookupPermissioned1 is a free data retrieval call binding the contract method 0xd11123d8.
//
// Solidity: function lookupPermissioned(uint256 _feeAIn, uint256 _feeBIn, uint256 _tickSpacing, uint256 _lookback, address _tokenA, address _tokenB, uint8 _options, address accessor) view returns(address pool)
func (_MaverickV2Factory *MaverickV2FactoryCaller) LookupPermissioned1(opts *bind.CallOpts, _feeAIn *big.Int, _feeBIn *big.Int, _tickSpacing *big.Int, _lookback *big.Int, _tokenA common.Address, _tokenB common.Address, _options uint8, accessor common.Address) (common.Address, error) {
	var out []interface{}
	err := _MaverickV2Factory.contract.Call(opts, &out, "lookupPermissioned1", _feeAIn, _feeBIn, _tickSpacing, _lookback, _tokenA, _tokenB, _options, accessor)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// LookupPermissioned1 is a free data retrieval call binding the contract method 0xd11123d8.
//
// Solidity: function lookupPermissioned(uint256 _feeAIn, uint256 _feeBIn, uint256 _tickSpacing, uint256 _lookback, address _tokenA, address _tokenB, uint8 _options, address accessor) view returns(address pool)
func (_MaverickV2Factory *MaverickV2FactorySession) LookupPermissioned1(_feeAIn *big.Int, _feeBIn *big.Int, _tickSpacing *big.Int, _lookback *big.Int, _tokenA common.Address, _tokenB common.Address, _options uint8, accessor common.Address) (common.Address, error) {
	return _MaverickV2Factory.Contract.LookupPermissioned1(&_MaverickV2Factory.CallOpts, _feeAIn, _feeBIn, _tickSpacing, _lookback, _tokenA, _tokenB, _options, accessor)
}

// LookupPermissioned1 is a free data retrieval call binding the contract method 0xd11123d8.
//
// Solidity: function lookupPermissioned(uint256 _feeAIn, uint256 _feeBIn, uint256 _tickSpacing, uint256 _lookback, address _tokenA, address _tokenB, uint8 _options, address accessor) view returns(address pool)
func (_MaverickV2Factory *MaverickV2FactoryCallerSession) LookupPermissioned1(_feeAIn *big.Int, _feeBIn *big.Int, _tickSpacing *big.Int, _lookback *big.Int, _tokenA common.Address, _tokenB common.Address, _options uint8, accessor common.Address) (common.Address, error) {
	return _MaverickV2Factory.Contract.LookupPermissioned1(&_MaverickV2Factory.CallOpts, _feeAIn, _feeBIn, _tickSpacing, _lookback, _tokenA, _tokenB, _options, accessor)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MaverickV2Factory *MaverickV2FactoryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MaverickV2Factory.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MaverickV2Factory *MaverickV2FactorySession) Owner() (common.Address, error) {
	return _MaverickV2Factory.Contract.Owner(&_MaverickV2Factory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MaverickV2Factory *MaverickV2FactoryCallerSession) Owner() (common.Address, error) {
	return _MaverickV2Factory.Contract.Owner(&_MaverickV2Factory.CallOpts)
}

// PoolByTokenCount is a free data retrieval call binding the contract method 0xb4c991c6.
//
// Solidity: function poolByTokenCount(address _tokenA, address _tokenB, address accessor) view returns(uint256 _poolCount)
func (_MaverickV2Factory *MaverickV2FactoryCaller) PoolByTokenCount(opts *bind.CallOpts, _tokenA common.Address, _tokenB common.Address, accessor common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MaverickV2Factory.contract.Call(opts, &out, "poolByTokenCount", _tokenA, _tokenB, accessor)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PoolByTokenCount is a free data retrieval call binding the contract method 0xb4c991c6.
//
// Solidity: function poolByTokenCount(address _tokenA, address _tokenB, address accessor) view returns(uint256 _poolCount)
func (_MaverickV2Factory *MaverickV2FactorySession) PoolByTokenCount(_tokenA common.Address, _tokenB common.Address, accessor common.Address) (*big.Int, error) {
	return _MaverickV2Factory.Contract.PoolByTokenCount(&_MaverickV2Factory.CallOpts, _tokenA, _tokenB, accessor)
}

// PoolByTokenCount is a free data retrieval call binding the contract method 0xb4c991c6.
//
// Solidity: function poolByTokenCount(address _tokenA, address _tokenB, address accessor) view returns(uint256 _poolCount)
func (_MaverickV2Factory *MaverickV2FactoryCallerSession) PoolByTokenCount(_tokenA common.Address, _tokenB common.Address, accessor common.Address) (*big.Int, error) {
	return _MaverickV2Factory.Contract.PoolByTokenCount(&_MaverickV2Factory.CallOpts, _tokenA, _tokenB, accessor)
}

// PoolCount is a free data retrieval call binding the contract method 0xf525cb68.
//
// Solidity: function poolCount() view returns(uint256 _poolCount)
func (_MaverickV2Factory *MaverickV2FactoryCaller) PoolCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MaverickV2Factory.contract.Call(opts, &out, "poolCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PoolCount is a free data retrieval call binding the contract method 0xf525cb68.
//
// Solidity: function poolCount() view returns(uint256 _poolCount)
func (_MaverickV2Factory *MaverickV2FactorySession) PoolCount() (*big.Int, error) {
	return _MaverickV2Factory.Contract.PoolCount(&_MaverickV2Factory.CallOpts)
}

// PoolCount is a free data retrieval call binding the contract method 0xf525cb68.
//
// Solidity: function poolCount() view returns(uint256 _poolCount)
func (_MaverickV2Factory *MaverickV2FactoryCallerSession) PoolCount() (*big.Int, error) {
	return _MaverickV2Factory.Contract.PoolCount(&_MaverickV2Factory.CallOpts)
}

// PoolPermissionedCount is a free data retrieval call binding the contract method 0x8a52ccc2.
//
// Solidity: function poolPermissionedCount() view returns(uint256 _poolCount)
func (_MaverickV2Factory *MaverickV2FactoryCaller) PoolPermissionedCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MaverickV2Factory.contract.Call(opts, &out, "poolPermissionedCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PoolPermissionedCount is a free data retrieval call binding the contract method 0x8a52ccc2.
//
// Solidity: function poolPermissionedCount() view returns(uint256 _poolCount)
func (_MaverickV2Factory *MaverickV2FactorySession) PoolPermissionedCount() (*big.Int, error) {
	return _MaverickV2Factory.Contract.PoolPermissionedCount(&_MaverickV2Factory.CallOpts)
}

// PoolPermissionedCount is a free data retrieval call binding the contract method 0x8a52ccc2.
//
// Solidity: function poolPermissionedCount() view returns(uint256 _poolCount)
func (_MaverickV2Factory *MaverickV2FactoryCallerSession) PoolPermissionedCount() (*big.Int, error) {
	return _MaverickV2Factory.Contract.PoolPermissionedCount(&_MaverickV2Factory.CallOpts)
}

// ProtocolFeeRatioD3 is a free data retrieval call binding the contract method 0x1de283a6.
//
// Solidity: function protocolFeeRatioD3() view returns(uint8)
func (_MaverickV2Factory *MaverickV2FactoryCaller) ProtocolFeeRatioD3(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _MaverickV2Factory.contract.Call(opts, &out, "protocolFeeRatioD3")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// ProtocolFeeRatioD3 is a free data retrieval call binding the contract method 0x1de283a6.
//
// Solidity: function protocolFeeRatioD3() view returns(uint8)
func (_MaverickV2Factory *MaverickV2FactorySession) ProtocolFeeRatioD3() (uint8, error) {
	return _MaverickV2Factory.Contract.ProtocolFeeRatioD3(&_MaverickV2Factory.CallOpts)
}

// ProtocolFeeRatioD3 is a free data retrieval call binding the contract method 0x1de283a6.
//
// Solidity: function protocolFeeRatioD3() view returns(uint8)
func (_MaverickV2Factory *MaverickV2FactoryCallerSession) ProtocolFeeRatioD3() (uint8, error) {
	return _MaverickV2Factory.Contract.ProtocolFeeRatioD3(&_MaverickV2Factory.CallOpts)
}

// ProtocolFeeReceiver is a free data retrieval call binding the contract method 0x39a51be5.
//
// Solidity: function protocolFeeReceiver() view returns(address)
func (_MaverickV2Factory *MaverickV2FactoryCaller) ProtocolFeeReceiver(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MaverickV2Factory.contract.Call(opts, &out, "protocolFeeReceiver")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ProtocolFeeReceiver is a free data retrieval call binding the contract method 0x39a51be5.
//
// Solidity: function protocolFeeReceiver() view returns(address)
func (_MaverickV2Factory *MaverickV2FactorySession) ProtocolFeeReceiver() (common.Address, error) {
	return _MaverickV2Factory.Contract.ProtocolFeeReceiver(&_MaverickV2Factory.CallOpts)
}

// ProtocolFeeReceiver is a free data retrieval call binding the contract method 0x39a51be5.
//
// Solidity: function protocolFeeReceiver() view returns(address)
func (_MaverickV2Factory *MaverickV2FactoryCallerSession) ProtocolFeeReceiver() (common.Address, error) {
	return _MaverickV2Factory.Contract.ProtocolFeeReceiver(&_MaverickV2Factory.CallOpts)
}

// ProtocolLendingFeeRateD18 is a free data retrieval call binding the contract method 0x31ad53fa.
//
// Solidity: function protocolLendingFeeRateD18() view returns(uint256)
func (_MaverickV2Factory *MaverickV2FactoryCaller) ProtocolLendingFeeRateD18(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MaverickV2Factory.contract.Call(opts, &out, "protocolLendingFeeRateD18")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ProtocolLendingFeeRateD18 is a free data retrieval call binding the contract method 0x31ad53fa.
//
// Solidity: function protocolLendingFeeRateD18() view returns(uint256)
func (_MaverickV2Factory *MaverickV2FactorySession) ProtocolLendingFeeRateD18() (*big.Int, error) {
	return _MaverickV2Factory.Contract.ProtocolLendingFeeRateD18(&_MaverickV2Factory.CallOpts)
}

// ProtocolLendingFeeRateD18 is a free data retrieval call binding the contract method 0x31ad53fa.
//
// Solidity: function protocolLendingFeeRateD18() view returns(uint256)
func (_MaverickV2Factory *MaverickV2FactoryCallerSession) ProtocolLendingFeeRateD18() (*big.Int, error) {
	return _MaverickV2Factory.Contract.ProtocolLendingFeeRateD18(&_MaverickV2Factory.CallOpts)
}

// ClaimProtocolFeeForPool is a paid mutator transaction binding the contract method 0x4cc44256.
//
// Solidity: function claimProtocolFeeForPool(address pool, bool isTokenA) returns()
func (_MaverickV2Factory *MaverickV2FactoryTransactor) ClaimProtocolFeeForPool(opts *bind.TransactOpts, pool common.Address, isTokenA bool) (*types.Transaction, error) {
	return _MaverickV2Factory.contract.Transact(opts, "claimProtocolFeeForPool", pool, isTokenA)
}

// ClaimProtocolFeeForPool is a paid mutator transaction binding the contract method 0x4cc44256.
//
// Solidity: function claimProtocolFeeForPool(address pool, bool isTokenA) returns()
func (_MaverickV2Factory *MaverickV2FactorySession) ClaimProtocolFeeForPool(pool common.Address, isTokenA bool) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.ClaimProtocolFeeForPool(&_MaverickV2Factory.TransactOpts, pool, isTokenA)
}

// ClaimProtocolFeeForPool is a paid mutator transaction binding the contract method 0x4cc44256.
//
// Solidity: function claimProtocolFeeForPool(address pool, bool isTokenA) returns()
func (_MaverickV2Factory *MaverickV2FactoryTransactorSession) ClaimProtocolFeeForPool(pool common.Address, isTokenA bool) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.ClaimProtocolFeeForPool(&_MaverickV2Factory.TransactOpts, pool, isTokenA)
}

// ClaimProtocolFeeForPool0 is a paid mutator transaction binding the contract method 0x64677e32.
//
// Solidity: function claimProtocolFeeForPool(address pool) returns()
func (_MaverickV2Factory *MaverickV2FactoryTransactor) ClaimProtocolFeeForPool0(opts *bind.TransactOpts, pool common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.contract.Transact(opts, "claimProtocolFeeForPool0", pool)
}

// ClaimProtocolFeeForPool0 is a paid mutator transaction binding the contract method 0x64677e32.
//
// Solidity: function claimProtocolFeeForPool(address pool) returns()
func (_MaverickV2Factory *MaverickV2FactorySession) ClaimProtocolFeeForPool0(pool common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.ClaimProtocolFeeForPool0(&_MaverickV2Factory.TransactOpts, pool)
}

// ClaimProtocolFeeForPool0 is a paid mutator transaction binding the contract method 0x64677e32.
//
// Solidity: function claimProtocolFeeForPool(address pool) returns()
func (_MaverickV2Factory *MaverickV2FactoryTransactorSession) ClaimProtocolFeeForPool0(pool common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.ClaimProtocolFeeForPool0(&_MaverickV2Factory.TransactOpts, pool)
}

// Create is a paid mutator transaction binding the contract method 0xe559abbf.
//
// Solidity: function create(uint64 fee, uint16 tickSpacing, uint32 lookback, address tokenA, address tokenB, int32 activeTick, uint8 kinds) returns(address pool)
func (_MaverickV2Factory *MaverickV2FactoryTransactor) Create(opts *bind.TransactOpts, fee uint64, tickSpacing uint16, lookback uint32, tokenA common.Address, tokenB common.Address, activeTick int32, kinds uint8) (*types.Transaction, error) {
	return _MaverickV2Factory.contract.Transact(opts, "create", fee, tickSpacing, lookback, tokenA, tokenB, activeTick, kinds)
}

// Create is a paid mutator transaction binding the contract method 0xe559abbf.
//
// Solidity: function create(uint64 fee, uint16 tickSpacing, uint32 lookback, address tokenA, address tokenB, int32 activeTick, uint8 kinds) returns(address pool)
func (_MaverickV2Factory *MaverickV2FactorySession) Create(fee uint64, tickSpacing uint16, lookback uint32, tokenA common.Address, tokenB common.Address, activeTick int32, kinds uint8) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.Create(&_MaverickV2Factory.TransactOpts, fee, tickSpacing, lookback, tokenA, tokenB, activeTick, kinds)
}

// Create is a paid mutator transaction binding the contract method 0xe559abbf.
//
// Solidity: function create(uint64 fee, uint16 tickSpacing, uint32 lookback, address tokenA, address tokenB, int32 activeTick, uint8 kinds) returns(address pool)
func (_MaverickV2Factory *MaverickV2FactoryTransactorSession) Create(fee uint64, tickSpacing uint16, lookback uint32, tokenA common.Address, tokenB common.Address, activeTick int32, kinds uint8) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.Create(&_MaverickV2Factory.TransactOpts, fee, tickSpacing, lookback, tokenA, tokenB, activeTick, kinds)
}

// Create0 is a paid mutator transaction binding the contract method 0xf4b52483.
//
// Solidity: function create(uint64 feeAIn, uint64 feeBIn, uint16 tickSpacing, uint32 lookback, address tokenA, address tokenB, int32 activeTick, uint8 kinds) returns(address pool)
func (_MaverickV2Factory *MaverickV2FactoryTransactor) Create0(opts *bind.TransactOpts, feeAIn uint64, feeBIn uint64, tickSpacing uint16, lookback uint32, tokenA common.Address, tokenB common.Address, activeTick int32, kinds uint8) (*types.Transaction, error) {
	return _MaverickV2Factory.contract.Transact(opts, "create0", feeAIn, feeBIn, tickSpacing, lookback, tokenA, tokenB, activeTick, kinds)
}

// Create0 is a paid mutator transaction binding the contract method 0xf4b52483.
//
// Solidity: function create(uint64 feeAIn, uint64 feeBIn, uint16 tickSpacing, uint32 lookback, address tokenA, address tokenB, int32 activeTick, uint8 kinds) returns(address pool)
func (_MaverickV2Factory *MaverickV2FactorySession) Create0(feeAIn uint64, feeBIn uint64, tickSpacing uint16, lookback uint32, tokenA common.Address, tokenB common.Address, activeTick int32, kinds uint8) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.Create0(&_MaverickV2Factory.TransactOpts, feeAIn, feeBIn, tickSpacing, lookback, tokenA, tokenB, activeTick, kinds)
}

// Create0 is a paid mutator transaction binding the contract method 0xf4b52483.
//
// Solidity: function create(uint64 feeAIn, uint64 feeBIn, uint16 tickSpacing, uint32 lookback, address tokenA, address tokenB, int32 activeTick, uint8 kinds) returns(address pool)
func (_MaverickV2Factory *MaverickV2FactoryTransactorSession) Create0(feeAIn uint64, feeBIn uint64, tickSpacing uint16, lookback uint32, tokenA common.Address, tokenB common.Address, activeTick int32, kinds uint8) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.Create0(&_MaverickV2Factory.TransactOpts, feeAIn, feeBIn, tickSpacing, lookback, tokenA, tokenB, activeTick, kinds)
}

// CreatePermissioned is a paid mutator transaction binding the contract method 0x0978525c.
//
// Solidity: function createPermissioned(uint64 feeAIn, uint64 feeBIn, uint16 tickSpacing, uint32 lookback, address tokenA, address tokenB, int32 activeTick, uint8 kinds, address accessor, bool permissionedLiquidity, bool permissionedSwap) returns(address pool)
func (_MaverickV2Factory *MaverickV2FactoryTransactor) CreatePermissioned(opts *bind.TransactOpts, feeAIn uint64, feeBIn uint64, tickSpacing uint16, lookback uint32, tokenA common.Address, tokenB common.Address, activeTick int32, kinds uint8, accessor common.Address, permissionedLiquidity bool, permissionedSwap bool) (*types.Transaction, error) {
	return _MaverickV2Factory.contract.Transact(opts, "createPermissioned", feeAIn, feeBIn, tickSpacing, lookback, tokenA, tokenB, activeTick, kinds, accessor, permissionedLiquidity, permissionedSwap)
}

// CreatePermissioned is a paid mutator transaction binding the contract method 0x0978525c.
//
// Solidity: function createPermissioned(uint64 feeAIn, uint64 feeBIn, uint16 tickSpacing, uint32 lookback, address tokenA, address tokenB, int32 activeTick, uint8 kinds, address accessor, bool permissionedLiquidity, bool permissionedSwap) returns(address pool)
func (_MaverickV2Factory *MaverickV2FactorySession) CreatePermissioned(feeAIn uint64, feeBIn uint64, tickSpacing uint16, lookback uint32, tokenA common.Address, tokenB common.Address, activeTick int32, kinds uint8, accessor common.Address, permissionedLiquidity bool, permissionedSwap bool) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.CreatePermissioned(&_MaverickV2Factory.TransactOpts, feeAIn, feeBIn, tickSpacing, lookback, tokenA, tokenB, activeTick, kinds, accessor, permissionedLiquidity, permissionedSwap)
}

// CreatePermissioned is a paid mutator transaction binding the contract method 0x0978525c.
//
// Solidity: function createPermissioned(uint64 feeAIn, uint64 feeBIn, uint16 tickSpacing, uint32 lookback, address tokenA, address tokenB, int32 activeTick, uint8 kinds, address accessor, bool permissionedLiquidity, bool permissionedSwap) returns(address pool)
func (_MaverickV2Factory *MaverickV2FactoryTransactorSession) CreatePermissioned(feeAIn uint64, feeBIn uint64, tickSpacing uint16, lookback uint32, tokenA common.Address, tokenB common.Address, activeTick int32, kinds uint8, accessor common.Address, permissionedLiquidity bool, permissionedSwap bool) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.CreatePermissioned(&_MaverickV2Factory.TransactOpts, feeAIn, feeBIn, tickSpacing, lookback, tokenA, tokenB, activeTick, kinds, accessor, permissionedLiquidity, permissionedSwap)
}

// CreatePermissioned0 is a paid mutator transaction binding the contract method 0x0a5f0b03.
//
// Solidity: function createPermissioned(uint64 feeAIn, uint64 feeBIn, uint16 tickSpacing, uint32 lookback, address tokenA, address tokenB, int32 activeTick, uint8 kinds, address accessor) returns(address pool)
func (_MaverickV2Factory *MaverickV2FactoryTransactor) CreatePermissioned0(opts *bind.TransactOpts, feeAIn uint64, feeBIn uint64, tickSpacing uint16, lookback uint32, tokenA common.Address, tokenB common.Address, activeTick int32, kinds uint8, accessor common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.contract.Transact(opts, "createPermissioned0", feeAIn, feeBIn, tickSpacing, lookback, tokenA, tokenB, activeTick, kinds, accessor)
}

// CreatePermissioned0 is a paid mutator transaction binding the contract method 0x0a5f0b03.
//
// Solidity: function createPermissioned(uint64 feeAIn, uint64 feeBIn, uint16 tickSpacing, uint32 lookback, address tokenA, address tokenB, int32 activeTick, uint8 kinds, address accessor) returns(address pool)
func (_MaverickV2Factory *MaverickV2FactorySession) CreatePermissioned0(feeAIn uint64, feeBIn uint64, tickSpacing uint16, lookback uint32, tokenA common.Address, tokenB common.Address, activeTick int32, kinds uint8, accessor common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.CreatePermissioned0(&_MaverickV2Factory.TransactOpts, feeAIn, feeBIn, tickSpacing, lookback, tokenA, tokenB, activeTick, kinds, accessor)
}

// CreatePermissioned0 is a paid mutator transaction binding the contract method 0x0a5f0b03.
//
// Solidity: function createPermissioned(uint64 feeAIn, uint64 feeBIn, uint16 tickSpacing, uint32 lookback, address tokenA, address tokenB, int32 activeTick, uint8 kinds, address accessor) returns(address pool)
func (_MaverickV2Factory *MaverickV2FactoryTransactorSession) CreatePermissioned0(feeAIn uint64, feeBIn uint64, tickSpacing uint16, lookback uint32, tokenA common.Address, tokenB common.Address, activeTick int32, kinds uint8, accessor common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.CreatePermissioned0(&_MaverickV2Factory.TransactOpts, feeAIn, feeBIn, tickSpacing, lookback, tokenA, tokenB, activeTick, kinds, accessor)
}

// CreatePermissioned1 is a paid mutator transaction binding the contract method 0x5ba90210.
//
// Solidity: function createPermissioned(uint64 fee, uint16 tickSpacing, uint32 lookback, address tokenA, address tokenB, int32 activeTick, uint8 kinds, address accessor) returns(address pool)
func (_MaverickV2Factory *MaverickV2FactoryTransactor) CreatePermissioned1(opts *bind.TransactOpts, fee uint64, tickSpacing uint16, lookback uint32, tokenA common.Address, tokenB common.Address, activeTick int32, kinds uint8, accessor common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.contract.Transact(opts, "createPermissioned1", fee, tickSpacing, lookback, tokenA, tokenB, activeTick, kinds, accessor)
}

// CreatePermissioned1 is a paid mutator transaction binding the contract method 0x5ba90210.
//
// Solidity: function createPermissioned(uint64 fee, uint16 tickSpacing, uint32 lookback, address tokenA, address tokenB, int32 activeTick, uint8 kinds, address accessor) returns(address pool)
func (_MaverickV2Factory *MaverickV2FactorySession) CreatePermissioned1(fee uint64, tickSpacing uint16, lookback uint32, tokenA common.Address, tokenB common.Address, activeTick int32, kinds uint8, accessor common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.CreatePermissioned1(&_MaverickV2Factory.TransactOpts, fee, tickSpacing, lookback, tokenA, tokenB, activeTick, kinds, accessor)
}

// CreatePermissioned1 is a paid mutator transaction binding the contract method 0x5ba90210.
//
// Solidity: function createPermissioned(uint64 fee, uint16 tickSpacing, uint32 lookback, address tokenA, address tokenB, int32 activeTick, uint8 kinds, address accessor) returns(address pool)
func (_MaverickV2Factory *MaverickV2FactoryTransactorSession) CreatePermissioned1(fee uint64, tickSpacing uint16, lookback uint32, tokenA common.Address, tokenB common.Address, activeTick int32, kinds uint8, accessor common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.CreatePermissioned1(&_MaverickV2Factory.TransactOpts, fee, tickSpacing, lookback, tokenA, tokenB, activeTick, kinds, accessor)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_MaverickV2Factory *MaverickV2FactoryTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MaverickV2Factory.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_MaverickV2Factory *MaverickV2FactorySession) RenounceOwnership() (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.RenounceOwnership(&_MaverickV2Factory.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_MaverickV2Factory *MaverickV2FactoryTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.RenounceOwnership(&_MaverickV2Factory.TransactOpts)
}

// SetProtocolFeeRatio is a paid mutator transaction binding the contract method 0x048c8654.
//
// Solidity: function setProtocolFeeRatio(uint8 _protocolFeeRatioD3) returns()
func (_MaverickV2Factory *MaverickV2FactoryTransactor) SetProtocolFeeRatio(opts *bind.TransactOpts, _protocolFeeRatioD3 uint8) (*types.Transaction, error) {
	return _MaverickV2Factory.contract.Transact(opts, "setProtocolFeeRatio", _protocolFeeRatioD3)
}

// SetProtocolFeeRatio is a paid mutator transaction binding the contract method 0x048c8654.
//
// Solidity: function setProtocolFeeRatio(uint8 _protocolFeeRatioD3) returns()
func (_MaverickV2Factory *MaverickV2FactorySession) SetProtocolFeeRatio(_protocolFeeRatioD3 uint8) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.SetProtocolFeeRatio(&_MaverickV2Factory.TransactOpts, _protocolFeeRatioD3)
}

// SetProtocolFeeRatio is a paid mutator transaction binding the contract method 0x048c8654.
//
// Solidity: function setProtocolFeeRatio(uint8 _protocolFeeRatioD3) returns()
func (_MaverickV2Factory *MaverickV2FactoryTransactorSession) SetProtocolFeeRatio(_protocolFeeRatioD3 uint8) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.SetProtocolFeeRatio(&_MaverickV2Factory.TransactOpts, _protocolFeeRatioD3)
}

// SetProtocolFeeReceiver is a paid mutator transaction binding the contract method 0x46877b1a.
//
// Solidity: function setProtocolFeeReceiver(address receiver) returns()
func (_MaverickV2Factory *MaverickV2FactoryTransactor) SetProtocolFeeReceiver(opts *bind.TransactOpts, receiver common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.contract.Transact(opts, "setProtocolFeeReceiver", receiver)
}

// SetProtocolFeeReceiver is a paid mutator transaction binding the contract method 0x46877b1a.
//
// Solidity: function setProtocolFeeReceiver(address receiver) returns()
func (_MaverickV2Factory *MaverickV2FactorySession) SetProtocolFeeReceiver(receiver common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.SetProtocolFeeReceiver(&_MaverickV2Factory.TransactOpts, receiver)
}

// SetProtocolFeeReceiver is a paid mutator transaction binding the contract method 0x46877b1a.
//
// Solidity: function setProtocolFeeReceiver(address receiver) returns()
func (_MaverickV2Factory *MaverickV2FactoryTransactorSession) SetProtocolFeeReceiver(receiver common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.SetProtocolFeeReceiver(&_MaverickV2Factory.TransactOpts, receiver)
}

// SetProtocolLendingFeeRate is a paid mutator transaction binding the contract method 0xaec3fd7c.
//
// Solidity: function setProtocolLendingFeeRate(uint256 _protocolLendingFeeRateD18) returns()
func (_MaverickV2Factory *MaverickV2FactoryTransactor) SetProtocolLendingFeeRate(opts *bind.TransactOpts, _protocolLendingFeeRateD18 *big.Int) (*types.Transaction, error) {
	return _MaverickV2Factory.contract.Transact(opts, "setProtocolLendingFeeRate", _protocolLendingFeeRateD18)
}

// SetProtocolLendingFeeRate is a paid mutator transaction binding the contract method 0xaec3fd7c.
//
// Solidity: function setProtocolLendingFeeRate(uint256 _protocolLendingFeeRateD18) returns()
func (_MaverickV2Factory *MaverickV2FactorySession) SetProtocolLendingFeeRate(_protocolLendingFeeRateD18 *big.Int) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.SetProtocolLendingFeeRate(&_MaverickV2Factory.TransactOpts, _protocolLendingFeeRateD18)
}

// SetProtocolLendingFeeRate is a paid mutator transaction binding the contract method 0xaec3fd7c.
//
// Solidity: function setProtocolLendingFeeRate(uint256 _protocolLendingFeeRateD18) returns()
func (_MaverickV2Factory *MaverickV2FactoryTransactorSession) SetProtocolLendingFeeRate(_protocolLendingFeeRateD18 *big.Int) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.SetProtocolLendingFeeRate(&_MaverickV2Factory.TransactOpts, _protocolLendingFeeRateD18)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_MaverickV2Factory *MaverickV2FactoryTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_MaverickV2Factory *MaverickV2FactorySession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.TransferOwnership(&_MaverickV2Factory.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_MaverickV2Factory *MaverickV2FactoryTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.TransferOwnership(&_MaverickV2Factory.TransactOpts, newOwner)
}

// UpdateProtocolFeeRatioForPool is a paid mutator transaction binding the contract method 0x9dc6ccae.
//
// Solidity: function updateProtocolFeeRatioForPool(address pool) returns()
func (_MaverickV2Factory *MaverickV2FactoryTransactor) UpdateProtocolFeeRatioForPool(opts *bind.TransactOpts, pool common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.contract.Transact(opts, "updateProtocolFeeRatioForPool", pool)
}

// UpdateProtocolFeeRatioForPool is a paid mutator transaction binding the contract method 0x9dc6ccae.
//
// Solidity: function updateProtocolFeeRatioForPool(address pool) returns()
func (_MaverickV2Factory *MaverickV2FactorySession) UpdateProtocolFeeRatioForPool(pool common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.UpdateProtocolFeeRatioForPool(&_MaverickV2Factory.TransactOpts, pool)
}

// UpdateProtocolFeeRatioForPool is a paid mutator transaction binding the contract method 0x9dc6ccae.
//
// Solidity: function updateProtocolFeeRatioForPool(address pool) returns()
func (_MaverickV2Factory *MaverickV2FactoryTransactorSession) UpdateProtocolFeeRatioForPool(pool common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.UpdateProtocolFeeRatioForPool(&_MaverickV2Factory.TransactOpts, pool)
}

// UpdateProtocolLendingFeeRateForPool is a paid mutator transaction binding the contract method 0x0157aa77.
//
// Solidity: function updateProtocolLendingFeeRateForPool(address pool) returns()
func (_MaverickV2Factory *MaverickV2FactoryTransactor) UpdateProtocolLendingFeeRateForPool(opts *bind.TransactOpts, pool common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.contract.Transact(opts, "updateProtocolLendingFeeRateForPool", pool)
}

// UpdateProtocolLendingFeeRateForPool is a paid mutator transaction binding the contract method 0x0157aa77.
//
// Solidity: function updateProtocolLendingFeeRateForPool(address pool) returns()
func (_MaverickV2Factory *MaverickV2FactorySession) UpdateProtocolLendingFeeRateForPool(pool common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.UpdateProtocolLendingFeeRateForPool(&_MaverickV2Factory.TransactOpts, pool)
}

// UpdateProtocolLendingFeeRateForPool is a paid mutator transaction binding the contract method 0x0157aa77.
//
// Solidity: function updateProtocolLendingFeeRateForPool(address pool) returns()
func (_MaverickV2Factory *MaverickV2FactoryTransactorSession) UpdateProtocolLendingFeeRateForPool(pool common.Address) (*types.Transaction, error) {
	return _MaverickV2Factory.Contract.UpdateProtocolLendingFeeRateForPool(&_MaverickV2Factory.TransactOpts, pool)
}

// MaverickV2FactoryOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the MaverickV2Factory contract.
type MaverickV2FactoryOwnershipTransferredIterator struct {
	Event *MaverickV2FactoryOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *MaverickV2FactoryOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickV2FactoryOwnershipTransferred)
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
		it.Event = new(MaverickV2FactoryOwnershipTransferred)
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
func (it *MaverickV2FactoryOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickV2FactoryOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickV2FactoryOwnershipTransferred represents a OwnershipTransferred event raised by the MaverickV2Factory contract.
type MaverickV2FactoryOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_MaverickV2Factory *MaverickV2FactoryFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*MaverickV2FactoryOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _MaverickV2Factory.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &MaverickV2FactoryOwnershipTransferredIterator{contract: _MaverickV2Factory.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_MaverickV2Factory *MaverickV2FactoryFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *MaverickV2FactoryOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _MaverickV2Factory.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickV2FactoryOwnershipTransferred)
				if err := _MaverickV2Factory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_MaverickV2Factory *MaverickV2FactoryFilterer) ParseOwnershipTransferred(log types.Log) (*MaverickV2FactoryOwnershipTransferred, error) {
	event := new(MaverickV2FactoryOwnershipTransferred)
	if err := _MaverickV2Factory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MaverickV2FactoryPoolCreatedIterator is returned from FilterPoolCreated and is used to iterate over the raw logs and unpacked data for PoolCreated events raised by the MaverickV2Factory contract.
type MaverickV2FactoryPoolCreatedIterator struct {
	Event *MaverickV2FactoryPoolCreated // Event containing the contract specifics and raw log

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
func (it *MaverickV2FactoryPoolCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickV2FactoryPoolCreated)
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
		it.Event = new(MaverickV2FactoryPoolCreated)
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
func (it *MaverickV2FactoryPoolCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickV2FactoryPoolCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickV2FactoryPoolCreated represents a PoolCreated event raised by the MaverickV2Factory contract.
type MaverickV2FactoryPoolCreated struct {
	PoolAddress      common.Address
	ProtocolFeeRatio uint8
	FeeAIn           *big.Int
	FeeBIn           *big.Int
	TickSpacing      *big.Int
	Lookback         *big.Int
	ActiveTick       int32
	TokenA           common.Address
	TokenB           common.Address
	Kinds            uint8
	Accessor         common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterPoolCreated is a free log retrieval operation binding the contract event 0x848331e408557f4b7eb6561ca1c18a3ac43004fbe64b8b5bce613855cfdf22d2.
//
// Solidity: event PoolCreated(address poolAddress, uint8 protocolFeeRatio, uint256 feeAIn, uint256 feeBIn, uint256 tickSpacing, uint256 lookback, int32 activeTick, address tokenA, address tokenB, uint8 kinds, address accessor)
func (_MaverickV2Factory *MaverickV2FactoryFilterer) FilterPoolCreated(opts *bind.FilterOpts) (*MaverickV2FactoryPoolCreatedIterator, error) {

	logs, sub, err := _MaverickV2Factory.contract.FilterLogs(opts, "PoolCreated")
	if err != nil {
		return nil, err
	}
	return &MaverickV2FactoryPoolCreatedIterator{contract: _MaverickV2Factory.contract, event: "PoolCreated", logs: logs, sub: sub}, nil
}

// WatchPoolCreated is a free log subscription operation binding the contract event 0x848331e408557f4b7eb6561ca1c18a3ac43004fbe64b8b5bce613855cfdf22d2.
//
// Solidity: event PoolCreated(address poolAddress, uint8 protocolFeeRatio, uint256 feeAIn, uint256 feeBIn, uint256 tickSpacing, uint256 lookback, int32 activeTick, address tokenA, address tokenB, uint8 kinds, address accessor)
func (_MaverickV2Factory *MaverickV2FactoryFilterer) WatchPoolCreated(opts *bind.WatchOpts, sink chan<- *MaverickV2FactoryPoolCreated) (event.Subscription, error) {

	logs, sub, err := _MaverickV2Factory.contract.WatchLogs(opts, "PoolCreated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickV2FactoryPoolCreated)
				if err := _MaverickV2Factory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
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

// ParsePoolCreated is a log parse operation binding the contract event 0x848331e408557f4b7eb6561ca1c18a3ac43004fbe64b8b5bce613855cfdf22d2.
//
// Solidity: event PoolCreated(address poolAddress, uint8 protocolFeeRatio, uint256 feeAIn, uint256 feeBIn, uint256 tickSpacing, uint256 lookback, int32 activeTick, address tokenA, address tokenB, uint8 kinds, address accessor)
func (_MaverickV2Factory *MaverickV2FactoryFilterer) ParsePoolCreated(log types.Log) (*MaverickV2FactoryPoolCreated, error) {
	event := new(MaverickV2FactoryPoolCreated)
	if err := _MaverickV2Factory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MaverickV2FactorySetFactoryProtocolFeeRatioIterator is returned from FilterSetFactoryProtocolFeeRatio and is used to iterate over the raw logs and unpacked data for SetFactoryProtocolFeeRatio events raised by the MaverickV2Factory contract.
type MaverickV2FactorySetFactoryProtocolFeeRatioIterator struct {
	Event *MaverickV2FactorySetFactoryProtocolFeeRatio // Event containing the contract specifics and raw log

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
func (it *MaverickV2FactorySetFactoryProtocolFeeRatioIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickV2FactorySetFactoryProtocolFeeRatio)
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
		it.Event = new(MaverickV2FactorySetFactoryProtocolFeeRatio)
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
func (it *MaverickV2FactorySetFactoryProtocolFeeRatioIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickV2FactorySetFactoryProtocolFeeRatioIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickV2FactorySetFactoryProtocolFeeRatio represents a SetFactoryProtocolFeeRatio event raised by the MaverickV2Factory contract.
type MaverickV2FactorySetFactoryProtocolFeeRatio struct {
	ProtocolFeeRatioD3 uint8
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterSetFactoryProtocolFeeRatio is a free log retrieval operation binding the contract event 0x122124d5d276601a37a2c8c05c14a9d05986fa42633e3ae676ca85d31009f05f.
//
// Solidity: event SetFactoryProtocolFeeRatio(uint8 protocolFeeRatioD3)
func (_MaverickV2Factory *MaverickV2FactoryFilterer) FilterSetFactoryProtocolFeeRatio(opts *bind.FilterOpts) (*MaverickV2FactorySetFactoryProtocolFeeRatioIterator, error) {

	logs, sub, err := _MaverickV2Factory.contract.FilterLogs(opts, "SetFactoryProtocolFeeRatio")
	if err != nil {
		return nil, err
	}
	return &MaverickV2FactorySetFactoryProtocolFeeRatioIterator{contract: _MaverickV2Factory.contract, event: "SetFactoryProtocolFeeRatio", logs: logs, sub: sub}, nil
}

// WatchSetFactoryProtocolFeeRatio is a free log subscription operation binding the contract event 0x122124d5d276601a37a2c8c05c14a9d05986fa42633e3ae676ca85d31009f05f.
//
// Solidity: event SetFactoryProtocolFeeRatio(uint8 protocolFeeRatioD3)
func (_MaverickV2Factory *MaverickV2FactoryFilterer) WatchSetFactoryProtocolFeeRatio(opts *bind.WatchOpts, sink chan<- *MaverickV2FactorySetFactoryProtocolFeeRatio) (event.Subscription, error) {

	logs, sub, err := _MaverickV2Factory.contract.WatchLogs(opts, "SetFactoryProtocolFeeRatio")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickV2FactorySetFactoryProtocolFeeRatio)
				if err := _MaverickV2Factory.contract.UnpackLog(event, "SetFactoryProtocolFeeRatio", log); err != nil {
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

// ParseSetFactoryProtocolFeeRatio is a log parse operation binding the contract event 0x122124d5d276601a37a2c8c05c14a9d05986fa42633e3ae676ca85d31009f05f.
//
// Solidity: event SetFactoryProtocolFeeRatio(uint8 protocolFeeRatioD3)
func (_MaverickV2Factory *MaverickV2FactoryFilterer) ParseSetFactoryProtocolFeeRatio(log types.Log) (*MaverickV2FactorySetFactoryProtocolFeeRatio, error) {
	event := new(MaverickV2FactorySetFactoryProtocolFeeRatio)
	if err := _MaverickV2Factory.contract.UnpackLog(event, "SetFactoryProtocolFeeRatio", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MaverickV2FactorySetFactoryProtocolFeeReceiverIterator is returned from FilterSetFactoryProtocolFeeReceiver and is used to iterate over the raw logs and unpacked data for SetFactoryProtocolFeeReceiver events raised by the MaverickV2Factory contract.
type MaverickV2FactorySetFactoryProtocolFeeReceiverIterator struct {
	Event *MaverickV2FactorySetFactoryProtocolFeeReceiver // Event containing the contract specifics and raw log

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
func (it *MaverickV2FactorySetFactoryProtocolFeeReceiverIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickV2FactorySetFactoryProtocolFeeReceiver)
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
		it.Event = new(MaverickV2FactorySetFactoryProtocolFeeReceiver)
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
func (it *MaverickV2FactorySetFactoryProtocolFeeReceiverIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickV2FactorySetFactoryProtocolFeeReceiverIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickV2FactorySetFactoryProtocolFeeReceiver represents a SetFactoryProtocolFeeReceiver event raised by the MaverickV2Factory contract.
type MaverickV2FactorySetFactoryProtocolFeeReceiver struct {
	Receiver common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSetFactoryProtocolFeeReceiver is a free log retrieval operation binding the contract event 0x8af336dab30893e29266528ddca68cd2f72e44362c2b62c21c2e22190b1dbf68.
//
// Solidity: event SetFactoryProtocolFeeReceiver(address receiver)
func (_MaverickV2Factory *MaverickV2FactoryFilterer) FilterSetFactoryProtocolFeeReceiver(opts *bind.FilterOpts) (*MaverickV2FactorySetFactoryProtocolFeeReceiverIterator, error) {

	logs, sub, err := _MaverickV2Factory.contract.FilterLogs(opts, "SetFactoryProtocolFeeReceiver")
	if err != nil {
		return nil, err
	}
	return &MaverickV2FactorySetFactoryProtocolFeeReceiverIterator{contract: _MaverickV2Factory.contract, event: "SetFactoryProtocolFeeReceiver", logs: logs, sub: sub}, nil
}

// WatchSetFactoryProtocolFeeReceiver is a free log subscription operation binding the contract event 0x8af336dab30893e29266528ddca68cd2f72e44362c2b62c21c2e22190b1dbf68.
//
// Solidity: event SetFactoryProtocolFeeReceiver(address receiver)
func (_MaverickV2Factory *MaverickV2FactoryFilterer) WatchSetFactoryProtocolFeeReceiver(opts *bind.WatchOpts, sink chan<- *MaverickV2FactorySetFactoryProtocolFeeReceiver) (event.Subscription, error) {

	logs, sub, err := _MaverickV2Factory.contract.WatchLogs(opts, "SetFactoryProtocolFeeReceiver")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickV2FactorySetFactoryProtocolFeeReceiver)
				if err := _MaverickV2Factory.contract.UnpackLog(event, "SetFactoryProtocolFeeReceiver", log); err != nil {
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

// ParseSetFactoryProtocolFeeReceiver is a log parse operation binding the contract event 0x8af336dab30893e29266528ddca68cd2f72e44362c2b62c21c2e22190b1dbf68.
//
// Solidity: event SetFactoryProtocolFeeReceiver(address receiver)
func (_MaverickV2Factory *MaverickV2FactoryFilterer) ParseSetFactoryProtocolFeeReceiver(log types.Log) (*MaverickV2FactorySetFactoryProtocolFeeReceiver, error) {
	event := new(MaverickV2FactorySetFactoryProtocolFeeReceiver)
	if err := _MaverickV2Factory.contract.UnpackLog(event, "SetFactoryProtocolFeeReceiver", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MaverickV2FactorySetFactoryProtocolLendingFeeRateIterator is returned from FilterSetFactoryProtocolLendingFeeRate and is used to iterate over the raw logs and unpacked data for SetFactoryProtocolLendingFeeRate events raised by the MaverickV2Factory contract.
type MaverickV2FactorySetFactoryProtocolLendingFeeRateIterator struct {
	Event *MaverickV2FactorySetFactoryProtocolLendingFeeRate // Event containing the contract specifics and raw log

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
func (it *MaverickV2FactorySetFactoryProtocolLendingFeeRateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MaverickV2FactorySetFactoryProtocolLendingFeeRate)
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
		it.Event = new(MaverickV2FactorySetFactoryProtocolLendingFeeRate)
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
func (it *MaverickV2FactorySetFactoryProtocolLendingFeeRateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MaverickV2FactorySetFactoryProtocolLendingFeeRateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MaverickV2FactorySetFactoryProtocolLendingFeeRate represents a SetFactoryProtocolLendingFeeRate event raised by the MaverickV2Factory contract.
type MaverickV2FactorySetFactoryProtocolLendingFeeRate struct {
	LendingFeeRateD18 *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterSetFactoryProtocolLendingFeeRate is a free log retrieval operation binding the contract event 0xd1ca9d9ed7be938968857977bef4ed88f314c2264739e9570ac62444ba98f07f.
//
// Solidity: event SetFactoryProtocolLendingFeeRate(uint256 lendingFeeRateD18)
func (_MaverickV2Factory *MaverickV2FactoryFilterer) FilterSetFactoryProtocolLendingFeeRate(opts *bind.FilterOpts) (*MaverickV2FactorySetFactoryProtocolLendingFeeRateIterator, error) {

	logs, sub, err := _MaverickV2Factory.contract.FilterLogs(opts, "SetFactoryProtocolLendingFeeRate")
	if err != nil {
		return nil, err
	}
	return &MaverickV2FactorySetFactoryProtocolLendingFeeRateIterator{contract: _MaverickV2Factory.contract, event: "SetFactoryProtocolLendingFeeRate", logs: logs, sub: sub}, nil
}

// WatchSetFactoryProtocolLendingFeeRate is a free log subscription operation binding the contract event 0xd1ca9d9ed7be938968857977bef4ed88f314c2264739e9570ac62444ba98f07f.
//
// Solidity: event SetFactoryProtocolLendingFeeRate(uint256 lendingFeeRateD18)
func (_MaverickV2Factory *MaverickV2FactoryFilterer) WatchSetFactoryProtocolLendingFeeRate(opts *bind.WatchOpts, sink chan<- *MaverickV2FactorySetFactoryProtocolLendingFeeRate) (event.Subscription, error) {

	logs, sub, err := _MaverickV2Factory.contract.WatchLogs(opts, "SetFactoryProtocolLendingFeeRate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MaverickV2FactorySetFactoryProtocolLendingFeeRate)
				if err := _MaverickV2Factory.contract.UnpackLog(event, "SetFactoryProtocolLendingFeeRate", log); err != nil {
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

// ParseSetFactoryProtocolLendingFeeRate is a log parse operation binding the contract event 0xd1ca9d9ed7be938968857977bef4ed88f314c2264739e9570ac62444ba98f07f.
//
// Solidity: event SetFactoryProtocolLendingFeeRate(uint256 lendingFeeRateD18)
func (_MaverickV2Factory *MaverickV2FactoryFilterer) ParseSetFactoryProtocolLendingFeeRate(log types.Log) (*MaverickV2FactorySetFactoryProtocolLendingFeeRate, error) {
	event := new(MaverickV2FactorySetFactoryProtocolLendingFeeRate)
	if err := _MaverickV2Factory.contract.UnpackLog(event, "SetFactoryProtocolLendingFeeRate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
