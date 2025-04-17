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

// AfterSwapParams is an auto generated low-level Go binding around an user-defined struct.
type AfterSwapParams struct {
	Kind                     uint8
	TokenIn                  common.Address
	TokenOut                 common.Address
	AmountInScaled18         *big.Int
	AmountOutScaled18        *big.Int
	TokenInBalanceScaled18   *big.Int
	TokenOutBalanceScaled18  *big.Int
	AmountCalculatedScaled18 *big.Int
	AmountCalculatedRaw      *big.Int
	Router                   common.Address
	Pool                     common.Address
	UserData                 []byte
}

// BalancerV3StableSurgeHookMetaData contains all meta data concerning the BalancerV3StableSurgeHook contract.
var BalancerV3StableSurgeHookMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIVault\",\"name\":\"vault\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"defaultMaxSurgeFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"defaultSurgeThresholdPercentage\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"InputLengthMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidPercentage\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"bits\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"SafeCastOverflowedUintDowncast\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"SenderIsNotVault\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SenderNotAllowed\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newMaxSurgeFeePercentage\",\"type\":\"uint256\"}],\"name\":\"MaxSurgeFeePercentageChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"factory\",\"type\":\"address\"}],\"name\":\"StableSurgeHookRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newSurgeThresholdPercentage\",\"type\":\"uint256\"}],\"name\":\"ThresholdSurgePercentageChanged\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"selector\",\"type\":\"bytes4\"}],\"name\":\"getActionId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAllowedPoolFactory\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAuthorizer\",\"outputs\":[{\"internalType\":\"contractIAuthorizer\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getDefaultMaxSurgeFeePercentage\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getDefaultSurgeThresholdPercentage\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getMaxSurgeFeePercentage\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getSurgeThresholdPercentage\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVault\",\"outputs\":[{\"internalType\":\"contractIVault\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"enumAddLiquidityKind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsInScaled18\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsInRaw\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"balancesScaled18\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"name\":\"onAfterAddLiquidity\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"success\",\"type\":\"bool\"},{\"internalType\":\"uint256[]\",\"name\":\"hookAdjustedAmountsInRaw\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"name\":\"onAfterInitialize\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"enumRemoveLiquidityKind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsOutScaled18\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsOutRaw\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"balancesScaled18\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"name\":\"onAfterRemoveLiquidity\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"success\",\"type\":\"bool\"},{\"internalType\":\"uint256[]\",\"name\":\"hookAdjustedAmountsOutRaw\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"enumSwapKind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountInScaled18\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOutScaled18\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"tokenInBalanceScaled18\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"tokenOutBalanceScaled18\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountCalculatedScaled18\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountCalculatedRaw\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"router\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"internalType\":\"structAfterSwapParams\",\"name\":\"\",\"type\":\"tuple\"}],\"name\":\"onAfterSwap\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"enumAddLiquidityKind\",\"name\":\"\",\"type\":\"uint8\"},{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"name\":\"onBeforeAddLiquidity\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"name\":\"onBeforeInitialize\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"enumRemoveLiquidityKind\",\"name\":\"\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"name\":\"onBeforeRemoveLiquidity\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"newMaxSurgeSurgeFeePercentage\",\"type\":\"uint256\"}],\"name\":\"setMaxSurgeFeePercentage\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"newSurgeThresholdPercentage\",\"type\":\"uint256\"}],\"name\":\"setSurgeThresholdPercentage\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// BalancerV3StableSurgeHookABI is the input ABI used to generate the binding from.
// Deprecated: Use BalancerV3StableSurgeHookMetaData.ABI instead.
var BalancerV3StableSurgeHookABI = BalancerV3StableSurgeHookMetaData.ABI

// BalancerV3StableSurgeHook is an auto generated Go binding around an Ethereum contract.
type BalancerV3StableSurgeHook struct {
	BalancerV3StableSurgeHookCaller     // Read-only binding to the contract
	BalancerV3StableSurgeHookTransactor // Write-only binding to the contract
	BalancerV3StableSurgeHookFilterer   // Log filterer for contract events
}

// BalancerV3StableSurgeHookCaller is an auto generated read-only Go binding around an Ethereum contract.
type BalancerV3StableSurgeHookCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV3StableSurgeHookTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BalancerV3StableSurgeHookTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV3StableSurgeHookFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BalancerV3StableSurgeHookFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV3StableSurgeHookSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BalancerV3StableSurgeHookSession struct {
	Contract     *BalancerV3StableSurgeHook // Generic contract binding to set the session for
	CallOpts     bind.CallOpts              // Call options to use throughout this session
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// BalancerV3StableSurgeHookCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BalancerV3StableSurgeHookCallerSession struct {
	Contract *BalancerV3StableSurgeHookCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                    // Call options to use throughout this session
}

// BalancerV3StableSurgeHookTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BalancerV3StableSurgeHookTransactorSession struct {
	Contract     *BalancerV3StableSurgeHookTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                    // Transaction auth options to use throughout this session
}

// BalancerV3StableSurgeHookRaw is an auto generated low-level Go binding around an Ethereum contract.
type BalancerV3StableSurgeHookRaw struct {
	Contract *BalancerV3StableSurgeHook // Generic contract binding to access the raw methods on
}

// BalancerV3StableSurgeHookCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BalancerV3StableSurgeHookCallerRaw struct {
	Contract *BalancerV3StableSurgeHookCaller // Generic read-only contract binding to access the raw methods on
}

// BalancerV3StableSurgeHookTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BalancerV3StableSurgeHookTransactorRaw struct {
	Contract *BalancerV3StableSurgeHookTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBalancerV3StableSurgeHook creates a new instance of BalancerV3StableSurgeHook, bound to a specific deployed contract.
func NewBalancerV3StableSurgeHook(address common.Address, backend bind.ContractBackend) (*BalancerV3StableSurgeHook, error) {
	contract, err := bindBalancerV3StableSurgeHook(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &BalancerV3StableSurgeHook{BalancerV3StableSurgeHookCaller: BalancerV3StableSurgeHookCaller{contract: contract}, BalancerV3StableSurgeHookTransactor: BalancerV3StableSurgeHookTransactor{contract: contract}, BalancerV3StableSurgeHookFilterer: BalancerV3StableSurgeHookFilterer{contract: contract}}, nil
}

// NewBalancerV3StableSurgeHookCaller creates a new read-only instance of BalancerV3StableSurgeHook, bound to a specific deployed contract.
func NewBalancerV3StableSurgeHookCaller(address common.Address, caller bind.ContractCaller) (*BalancerV3StableSurgeHookCaller, error) {
	contract, err := bindBalancerV3StableSurgeHook(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV3StableSurgeHookCaller{contract: contract}, nil
}

// NewBalancerV3StableSurgeHookTransactor creates a new write-only instance of BalancerV3StableSurgeHook, bound to a specific deployed contract.
func NewBalancerV3StableSurgeHookTransactor(address common.Address, transactor bind.ContractTransactor) (*BalancerV3StableSurgeHookTransactor, error) {
	contract, err := bindBalancerV3StableSurgeHook(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV3StableSurgeHookTransactor{contract: contract}, nil
}

// NewBalancerV3StableSurgeHookFilterer creates a new log filterer instance of BalancerV3StableSurgeHook, bound to a specific deployed contract.
func NewBalancerV3StableSurgeHookFilterer(address common.Address, filterer bind.ContractFilterer) (*BalancerV3StableSurgeHookFilterer, error) {
	contract, err := bindBalancerV3StableSurgeHook(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BalancerV3StableSurgeHookFilterer{contract: contract}, nil
}

// bindBalancerV3StableSurgeHook binds a generic wrapper to an already deployed contract.
func bindBalancerV3StableSurgeHook(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BalancerV3StableSurgeHookMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV3StableSurgeHook.Contract.BalancerV3StableSurgeHookCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.Contract.BalancerV3StableSurgeHookTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.Contract.BalancerV3StableSurgeHookTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV3StableSurgeHook.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.Contract.contract.Transact(opts, method, params...)
}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCaller) GetActionId(opts *bind.CallOpts, selector [4]byte) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV3StableSurgeHook.contract.Call(opts, &out, "getActionId", selector)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookSession) GetActionId(selector [4]byte) ([32]byte, error) {
	return _BalancerV3StableSurgeHook.Contract.GetActionId(&_BalancerV3StableSurgeHook.CallOpts, selector)
}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCallerSession) GetActionId(selector [4]byte) ([32]byte, error) {
	return _BalancerV3StableSurgeHook.Contract.GetActionId(&_BalancerV3StableSurgeHook.CallOpts, selector)
}

// GetAllowedPoolFactory is a free data retrieval call binding the contract method 0x45347f9c.
//
// Solidity: function getAllowedPoolFactory() view returns(address)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCaller) GetAllowedPoolFactory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV3StableSurgeHook.contract.Call(opts, &out, "getAllowedPoolFactory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetAllowedPoolFactory is a free data retrieval call binding the contract method 0x45347f9c.
//
// Solidity: function getAllowedPoolFactory() view returns(address)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookSession) GetAllowedPoolFactory() (common.Address, error) {
	return _BalancerV3StableSurgeHook.Contract.GetAllowedPoolFactory(&_BalancerV3StableSurgeHook.CallOpts)
}

// GetAllowedPoolFactory is a free data retrieval call binding the contract method 0x45347f9c.
//
// Solidity: function getAllowedPoolFactory() view returns(address)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCallerSession) GetAllowedPoolFactory() (common.Address, error) {
	return _BalancerV3StableSurgeHook.Contract.GetAllowedPoolFactory(&_BalancerV3StableSurgeHook.CallOpts)
}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCaller) GetAuthorizer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV3StableSurgeHook.contract.Call(opts, &out, "getAuthorizer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookSession) GetAuthorizer() (common.Address, error) {
	return _BalancerV3StableSurgeHook.Contract.GetAuthorizer(&_BalancerV3StableSurgeHook.CallOpts)
}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCallerSession) GetAuthorizer() (common.Address, error) {
	return _BalancerV3StableSurgeHook.Contract.GetAuthorizer(&_BalancerV3StableSurgeHook.CallOpts)
}

// GetDefaultMaxSurgeFeePercentage is a free data retrieval call binding the contract method 0xc17ef2cc.
//
// Solidity: function getDefaultMaxSurgeFeePercentage() view returns(uint256)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCaller) GetDefaultMaxSurgeFeePercentage(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV3StableSurgeHook.contract.Call(opts, &out, "getDefaultMaxSurgeFeePercentage")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetDefaultMaxSurgeFeePercentage is a free data retrieval call binding the contract method 0xc17ef2cc.
//
// Solidity: function getDefaultMaxSurgeFeePercentage() view returns(uint256)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookSession) GetDefaultMaxSurgeFeePercentage() (*big.Int, error) {
	return _BalancerV3StableSurgeHook.Contract.GetDefaultMaxSurgeFeePercentage(&_BalancerV3StableSurgeHook.CallOpts)
}

// GetDefaultMaxSurgeFeePercentage is a free data retrieval call binding the contract method 0xc17ef2cc.
//
// Solidity: function getDefaultMaxSurgeFeePercentage() view returns(uint256)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCallerSession) GetDefaultMaxSurgeFeePercentage() (*big.Int, error) {
	return _BalancerV3StableSurgeHook.Contract.GetDefaultMaxSurgeFeePercentage(&_BalancerV3StableSurgeHook.CallOpts)
}

// GetDefaultSurgeThresholdPercentage is a free data retrieval call binding the contract method 0x8bc694ad.
//
// Solidity: function getDefaultSurgeThresholdPercentage() view returns(uint256)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCaller) GetDefaultSurgeThresholdPercentage(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV3StableSurgeHook.contract.Call(opts, &out, "getDefaultSurgeThresholdPercentage")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetDefaultSurgeThresholdPercentage is a free data retrieval call binding the contract method 0x8bc694ad.
//
// Solidity: function getDefaultSurgeThresholdPercentage() view returns(uint256)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookSession) GetDefaultSurgeThresholdPercentage() (*big.Int, error) {
	return _BalancerV3StableSurgeHook.Contract.GetDefaultSurgeThresholdPercentage(&_BalancerV3StableSurgeHook.CallOpts)
}

// GetDefaultSurgeThresholdPercentage is a free data retrieval call binding the contract method 0x8bc694ad.
//
// Solidity: function getDefaultSurgeThresholdPercentage() view returns(uint256)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCallerSession) GetDefaultSurgeThresholdPercentage() (*big.Int, error) {
	return _BalancerV3StableSurgeHook.Contract.GetDefaultSurgeThresholdPercentage(&_BalancerV3StableSurgeHook.CallOpts)
}

// GetMaxSurgeFeePercentage is a free data retrieval call binding the contract method 0x1a4a64be.
//
// Solidity: function getMaxSurgeFeePercentage(address pool) view returns(uint256)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCaller) GetMaxSurgeFeePercentage(opts *bind.CallOpts, pool common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV3StableSurgeHook.contract.Call(opts, &out, "getMaxSurgeFeePercentage", pool)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetMaxSurgeFeePercentage is a free data retrieval call binding the contract method 0x1a4a64be.
//
// Solidity: function getMaxSurgeFeePercentage(address pool) view returns(uint256)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookSession) GetMaxSurgeFeePercentage(pool common.Address) (*big.Int, error) {
	return _BalancerV3StableSurgeHook.Contract.GetMaxSurgeFeePercentage(&_BalancerV3StableSurgeHook.CallOpts, pool)
}

// GetMaxSurgeFeePercentage is a free data retrieval call binding the contract method 0x1a4a64be.
//
// Solidity: function getMaxSurgeFeePercentage(address pool) view returns(uint256)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCallerSession) GetMaxSurgeFeePercentage(pool common.Address) (*big.Int, error) {
	return _BalancerV3StableSurgeHook.Contract.GetMaxSurgeFeePercentage(&_BalancerV3StableSurgeHook.CallOpts, pool)
}

// GetSurgeThresholdPercentage is a free data retrieval call binding the contract method 0xe2381602.
//
// Solidity: function getSurgeThresholdPercentage(address pool) view returns(uint256)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCaller) GetSurgeThresholdPercentage(opts *bind.CallOpts, pool common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV3StableSurgeHook.contract.Call(opts, &out, "getSurgeThresholdPercentage", pool)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetSurgeThresholdPercentage is a free data retrieval call binding the contract method 0xe2381602.
//
// Solidity: function getSurgeThresholdPercentage(address pool) view returns(uint256)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookSession) GetSurgeThresholdPercentage(pool common.Address) (*big.Int, error) {
	return _BalancerV3StableSurgeHook.Contract.GetSurgeThresholdPercentage(&_BalancerV3StableSurgeHook.CallOpts, pool)
}

// GetSurgeThresholdPercentage is a free data retrieval call binding the contract method 0xe2381602.
//
// Solidity: function getSurgeThresholdPercentage(address pool) view returns(uint256)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCallerSession) GetSurgeThresholdPercentage(pool common.Address) (*big.Int, error) {
	return _BalancerV3StableSurgeHook.Contract.GetSurgeThresholdPercentage(&_BalancerV3StableSurgeHook.CallOpts, pool)
}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCaller) GetVault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV3StableSurgeHook.contract.Call(opts, &out, "getVault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookSession) GetVault() (common.Address, error) {
	return _BalancerV3StableSurgeHook.Contract.GetVault(&_BalancerV3StableSurgeHook.CallOpts)
}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCallerSession) GetVault() (common.Address, error) {
	return _BalancerV3StableSurgeHook.Contract.GetVault(&_BalancerV3StableSurgeHook.CallOpts)
}

// OnAfterAddLiquidity is a free data retrieval call binding the contract method 0x976907cc.
//
// Solidity: function onAfterAddLiquidity(address , address pool, uint8 kind, uint256[] amountsInScaled18, uint256[] amountsInRaw, uint256 , uint256[] balancesScaled18, bytes ) view returns(bool success, uint256[] hookAdjustedAmountsInRaw)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCaller) OnAfterAddLiquidity(opts *bind.CallOpts, arg0 common.Address, pool common.Address, kind uint8, amountsInScaled18 []*big.Int, amountsInRaw []*big.Int, arg5 *big.Int, balancesScaled18 []*big.Int, arg7 []byte) (struct {
	Success                  bool
	HookAdjustedAmountsInRaw []*big.Int
}, error) {
	var out []interface{}
	err := _BalancerV3StableSurgeHook.contract.Call(opts, &out, "onAfterAddLiquidity", arg0, pool, kind, amountsInScaled18, amountsInRaw, arg5, balancesScaled18, arg7)

	outstruct := new(struct {
		Success                  bool
		HookAdjustedAmountsInRaw []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Success = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.HookAdjustedAmountsInRaw = *abi.ConvertType(out[1], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// OnAfterAddLiquidity is a free data retrieval call binding the contract method 0x976907cc.
//
// Solidity: function onAfterAddLiquidity(address , address pool, uint8 kind, uint256[] amountsInScaled18, uint256[] amountsInRaw, uint256 , uint256[] balancesScaled18, bytes ) view returns(bool success, uint256[] hookAdjustedAmountsInRaw)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookSession) OnAfterAddLiquidity(arg0 common.Address, pool common.Address, kind uint8, amountsInScaled18 []*big.Int, amountsInRaw []*big.Int, arg5 *big.Int, balancesScaled18 []*big.Int, arg7 []byte) (struct {
	Success                  bool
	HookAdjustedAmountsInRaw []*big.Int
}, error) {
	return _BalancerV3StableSurgeHook.Contract.OnAfterAddLiquidity(&_BalancerV3StableSurgeHook.CallOpts, arg0, pool, kind, amountsInScaled18, amountsInRaw, arg5, balancesScaled18, arg7)
}

// OnAfterAddLiquidity is a free data retrieval call binding the contract method 0x976907cc.
//
// Solidity: function onAfterAddLiquidity(address , address pool, uint8 kind, uint256[] amountsInScaled18, uint256[] amountsInRaw, uint256 , uint256[] balancesScaled18, bytes ) view returns(bool success, uint256[] hookAdjustedAmountsInRaw)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCallerSession) OnAfterAddLiquidity(arg0 common.Address, pool common.Address, kind uint8, amountsInScaled18 []*big.Int, amountsInRaw []*big.Int, arg5 *big.Int, balancesScaled18 []*big.Int, arg7 []byte) (struct {
	Success                  bool
	HookAdjustedAmountsInRaw []*big.Int
}, error) {
	return _BalancerV3StableSurgeHook.Contract.OnAfterAddLiquidity(&_BalancerV3StableSurgeHook.CallOpts, arg0, pool, kind, amountsInScaled18, amountsInRaw, arg5, balancesScaled18, arg7)
}

// OnAfterRemoveLiquidity is a free data retrieval call binding the contract method 0x2754888d.
//
// Solidity: function onAfterRemoveLiquidity(address , address pool, uint8 kind, uint256 , uint256[] amountsOutScaled18, uint256[] amountsOutRaw, uint256[] balancesScaled18, bytes ) view returns(bool success, uint256[] hookAdjustedAmountsOutRaw)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCaller) OnAfterRemoveLiquidity(opts *bind.CallOpts, arg0 common.Address, pool common.Address, kind uint8, arg3 *big.Int, amountsOutScaled18 []*big.Int, amountsOutRaw []*big.Int, balancesScaled18 []*big.Int, arg7 []byte) (struct {
	Success                   bool
	HookAdjustedAmountsOutRaw []*big.Int
}, error) {
	var out []interface{}
	err := _BalancerV3StableSurgeHook.contract.Call(opts, &out, "onAfterRemoveLiquidity", arg0, pool, kind, arg3, amountsOutScaled18, amountsOutRaw, balancesScaled18, arg7)

	outstruct := new(struct {
		Success                   bool
		HookAdjustedAmountsOutRaw []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Success = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.HookAdjustedAmountsOutRaw = *abi.ConvertType(out[1], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// OnAfterRemoveLiquidity is a free data retrieval call binding the contract method 0x2754888d.
//
// Solidity: function onAfterRemoveLiquidity(address , address pool, uint8 kind, uint256 , uint256[] amountsOutScaled18, uint256[] amountsOutRaw, uint256[] balancesScaled18, bytes ) view returns(bool success, uint256[] hookAdjustedAmountsOutRaw)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookSession) OnAfterRemoveLiquidity(arg0 common.Address, pool common.Address, kind uint8, arg3 *big.Int, amountsOutScaled18 []*big.Int, amountsOutRaw []*big.Int, balancesScaled18 []*big.Int, arg7 []byte) (struct {
	Success                   bool
	HookAdjustedAmountsOutRaw []*big.Int
}, error) {
	return _BalancerV3StableSurgeHook.Contract.OnAfterRemoveLiquidity(&_BalancerV3StableSurgeHook.CallOpts, arg0, pool, kind, arg3, amountsOutScaled18, amountsOutRaw, balancesScaled18, arg7)
}

// OnAfterRemoveLiquidity is a free data retrieval call binding the contract method 0x2754888d.
//
// Solidity: function onAfterRemoveLiquidity(address , address pool, uint8 kind, uint256 , uint256[] amountsOutScaled18, uint256[] amountsOutRaw, uint256[] balancesScaled18, bytes ) view returns(bool success, uint256[] hookAdjustedAmountsOutRaw)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookCallerSession) OnAfterRemoveLiquidity(arg0 common.Address, pool common.Address, kind uint8, arg3 *big.Int, amountsOutScaled18 []*big.Int, amountsOutRaw []*big.Int, balancesScaled18 []*big.Int, arg7 []byte) (struct {
	Success                   bool
	HookAdjustedAmountsOutRaw []*big.Int
}, error) {
	return _BalancerV3StableSurgeHook.Contract.OnAfterRemoveLiquidity(&_BalancerV3StableSurgeHook.CallOpts, arg0, pool, kind, arg3, amountsOutScaled18, amountsOutRaw, balancesScaled18, arg7)
}

// OnAfterInitialize is a paid mutator transaction binding the contract method 0x38be241d.
//
// Solidity: function onAfterInitialize(uint256[] , uint256 , bytes ) returns(bool)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookTransactor) OnAfterInitialize(opts *bind.TransactOpts, arg0 []*big.Int, arg1 *big.Int, arg2 []byte) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.contract.Transact(opts, "onAfterInitialize", arg0, arg1, arg2)
}

// OnAfterInitialize is a paid mutator transaction binding the contract method 0x38be241d.
//
// Solidity: function onAfterInitialize(uint256[] , uint256 , bytes ) returns(bool)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookSession) OnAfterInitialize(arg0 []*big.Int, arg1 *big.Int, arg2 []byte) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.Contract.OnAfterInitialize(&_BalancerV3StableSurgeHook.TransactOpts, arg0, arg1, arg2)
}

// OnAfterInitialize is a paid mutator transaction binding the contract method 0x38be241d.
//
// Solidity: function onAfterInitialize(uint256[] , uint256 , bytes ) returns(bool)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookTransactorSession) OnAfterInitialize(arg0 []*big.Int, arg1 *big.Int, arg2 []byte) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.Contract.OnAfterInitialize(&_BalancerV3StableSurgeHook.TransactOpts, arg0, arg1, arg2)
}

// OnAfterSwap is a paid mutator transaction binding the contract method 0x18b6eb55.
//
// Solidity: function onAfterSwap((uint8,address,address,uint256,uint256,uint256,uint256,uint256,uint256,address,address,bytes) ) returns(bool, uint256)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookTransactor) OnAfterSwap(opts *bind.TransactOpts, arg0 AfterSwapParams) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.contract.Transact(opts, "onAfterSwap", arg0)
}

// OnAfterSwap is a paid mutator transaction binding the contract method 0x18b6eb55.
//
// Solidity: function onAfterSwap((uint8,address,address,uint256,uint256,uint256,uint256,uint256,uint256,address,address,bytes) ) returns(bool, uint256)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookSession) OnAfterSwap(arg0 AfterSwapParams) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.Contract.OnAfterSwap(&_BalancerV3StableSurgeHook.TransactOpts, arg0)
}

// OnAfterSwap is a paid mutator transaction binding the contract method 0x18b6eb55.
//
// Solidity: function onAfterSwap((uint8,address,address,uint256,uint256,uint256,uint256,uint256,uint256,address,address,bytes) ) returns(bool, uint256)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookTransactorSession) OnAfterSwap(arg0 AfterSwapParams) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.Contract.OnAfterSwap(&_BalancerV3StableSurgeHook.TransactOpts, arg0)
}

// OnBeforeAddLiquidity is a paid mutator transaction binding the contract method 0x45421ec7.
//
// Solidity: function onBeforeAddLiquidity(address , address , uint8 , uint256[] , uint256 , uint256[] , bytes ) returns(bool)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookTransactor) OnBeforeAddLiquidity(opts *bind.TransactOpts, arg0 common.Address, arg1 common.Address, arg2 uint8, arg3 []*big.Int, arg4 *big.Int, arg5 []*big.Int, arg6 []byte) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.contract.Transact(opts, "onBeforeAddLiquidity", arg0, arg1, arg2, arg3, arg4, arg5, arg6)
}

// OnBeforeAddLiquidity is a paid mutator transaction binding the contract method 0x45421ec7.
//
// Solidity: function onBeforeAddLiquidity(address , address , uint8 , uint256[] , uint256 , uint256[] , bytes ) returns(bool)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookSession) OnBeforeAddLiquidity(arg0 common.Address, arg1 common.Address, arg2 uint8, arg3 []*big.Int, arg4 *big.Int, arg5 []*big.Int, arg6 []byte) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.Contract.OnBeforeAddLiquidity(&_BalancerV3StableSurgeHook.TransactOpts, arg0, arg1, arg2, arg3, arg4, arg5, arg6)
}

// OnBeforeAddLiquidity is a paid mutator transaction binding the contract method 0x45421ec7.
//
// Solidity: function onBeforeAddLiquidity(address , address , uint8 , uint256[] , uint256 , uint256[] , bytes ) returns(bool)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookTransactorSession) OnBeforeAddLiquidity(arg0 common.Address, arg1 common.Address, arg2 uint8, arg3 []*big.Int, arg4 *big.Int, arg5 []*big.Int, arg6 []byte) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.Contract.OnBeforeAddLiquidity(&_BalancerV3StableSurgeHook.TransactOpts, arg0, arg1, arg2, arg3, arg4, arg5, arg6)
}

// OnBeforeInitialize is a paid mutator transaction binding the contract method 0x1c149e28.
//
// Solidity: function onBeforeInitialize(uint256[] , bytes ) returns(bool)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookTransactor) OnBeforeInitialize(opts *bind.TransactOpts, arg0 []*big.Int, arg1 []byte) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.contract.Transact(opts, "onBeforeInitialize", arg0, arg1)
}

// OnBeforeInitialize is a paid mutator transaction binding the contract method 0x1c149e28.
//
// Solidity: function onBeforeInitialize(uint256[] , bytes ) returns(bool)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookSession) OnBeforeInitialize(arg0 []*big.Int, arg1 []byte) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.Contract.OnBeforeInitialize(&_BalancerV3StableSurgeHook.TransactOpts, arg0, arg1)
}

// OnBeforeInitialize is a paid mutator transaction binding the contract method 0x1c149e28.
//
// Solidity: function onBeforeInitialize(uint256[] , bytes ) returns(bool)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookTransactorSession) OnBeforeInitialize(arg0 []*big.Int, arg1 []byte) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.Contract.OnBeforeInitialize(&_BalancerV3StableSurgeHook.TransactOpts, arg0, arg1)
}

// OnBeforeRemoveLiquidity is a paid mutator transaction binding the contract method 0xba5f9f40.
//
// Solidity: function onBeforeRemoveLiquidity(address , address , uint8 , uint256 , uint256[] , uint256[] , bytes ) returns(bool)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookTransactor) OnBeforeRemoveLiquidity(opts *bind.TransactOpts, arg0 common.Address, arg1 common.Address, arg2 uint8, arg3 *big.Int, arg4 []*big.Int, arg5 []*big.Int, arg6 []byte) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.contract.Transact(opts, "onBeforeRemoveLiquidity", arg0, arg1, arg2, arg3, arg4, arg5, arg6)
}

// OnBeforeRemoveLiquidity is a paid mutator transaction binding the contract method 0xba5f9f40.
//
// Solidity: function onBeforeRemoveLiquidity(address , address , uint8 , uint256 , uint256[] , uint256[] , bytes ) returns(bool)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookSession) OnBeforeRemoveLiquidity(arg0 common.Address, arg1 common.Address, arg2 uint8, arg3 *big.Int, arg4 []*big.Int, arg5 []*big.Int, arg6 []byte) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.Contract.OnBeforeRemoveLiquidity(&_BalancerV3StableSurgeHook.TransactOpts, arg0, arg1, arg2, arg3, arg4, arg5, arg6)
}

// OnBeforeRemoveLiquidity is a paid mutator transaction binding the contract method 0xba5f9f40.
//
// Solidity: function onBeforeRemoveLiquidity(address , address , uint8 , uint256 , uint256[] , uint256[] , bytes ) returns(bool)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookTransactorSession) OnBeforeRemoveLiquidity(arg0 common.Address, arg1 common.Address, arg2 uint8, arg3 *big.Int, arg4 []*big.Int, arg5 []*big.Int, arg6 []byte) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.Contract.OnBeforeRemoveLiquidity(&_BalancerV3StableSurgeHook.TransactOpts, arg0, arg1, arg2, arg3, arg4, arg5, arg6)
}

// SetMaxSurgeFeePercentage is a paid mutator transaction binding the contract method 0x4e493cfd.
//
// Solidity: function setMaxSurgeFeePercentage(address pool, uint256 newMaxSurgeSurgeFeePercentage) returns()
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookTransactor) SetMaxSurgeFeePercentage(opts *bind.TransactOpts, pool common.Address, newMaxSurgeSurgeFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.contract.Transact(opts, "setMaxSurgeFeePercentage", pool, newMaxSurgeSurgeFeePercentage)
}

// SetMaxSurgeFeePercentage is a paid mutator transaction binding the contract method 0x4e493cfd.
//
// Solidity: function setMaxSurgeFeePercentage(address pool, uint256 newMaxSurgeSurgeFeePercentage) returns()
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookSession) SetMaxSurgeFeePercentage(pool common.Address, newMaxSurgeSurgeFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.Contract.SetMaxSurgeFeePercentage(&_BalancerV3StableSurgeHook.TransactOpts, pool, newMaxSurgeSurgeFeePercentage)
}

// SetMaxSurgeFeePercentage is a paid mutator transaction binding the contract method 0x4e493cfd.
//
// Solidity: function setMaxSurgeFeePercentage(address pool, uint256 newMaxSurgeSurgeFeePercentage) returns()
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookTransactorSession) SetMaxSurgeFeePercentage(pool common.Address, newMaxSurgeSurgeFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.Contract.SetMaxSurgeFeePercentage(&_BalancerV3StableSurgeHook.TransactOpts, pool, newMaxSurgeSurgeFeePercentage)
}

// SetSurgeThresholdPercentage is a paid mutator transaction binding the contract method 0x59f00466.
//
// Solidity: function setSurgeThresholdPercentage(address pool, uint256 newSurgeThresholdPercentage) returns()
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookTransactor) SetSurgeThresholdPercentage(opts *bind.TransactOpts, pool common.Address, newSurgeThresholdPercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.contract.Transact(opts, "setSurgeThresholdPercentage", pool, newSurgeThresholdPercentage)
}

// SetSurgeThresholdPercentage is a paid mutator transaction binding the contract method 0x59f00466.
//
// Solidity: function setSurgeThresholdPercentage(address pool, uint256 newSurgeThresholdPercentage) returns()
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookSession) SetSurgeThresholdPercentage(pool common.Address, newSurgeThresholdPercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.Contract.SetSurgeThresholdPercentage(&_BalancerV3StableSurgeHook.TransactOpts, pool, newSurgeThresholdPercentage)
}

// SetSurgeThresholdPercentage is a paid mutator transaction binding the contract method 0x59f00466.
//
// Solidity: function setSurgeThresholdPercentage(address pool, uint256 newSurgeThresholdPercentage) returns()
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookTransactorSession) SetSurgeThresholdPercentage(pool common.Address, newSurgeThresholdPercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV3StableSurgeHook.Contract.SetSurgeThresholdPercentage(&_BalancerV3StableSurgeHook.TransactOpts, pool, newSurgeThresholdPercentage)
}

// BalancerV3StableSurgeHookMaxSurgeFeePercentageChangedIterator is returned from FilterMaxSurgeFeePercentageChanged and is used to iterate over the raw logs and unpacked data for MaxSurgeFeePercentageChanged events raised by the BalancerV3StableSurgeHook contract.
type BalancerV3StableSurgeHookMaxSurgeFeePercentageChangedIterator struct {
	Event *BalancerV3StableSurgeHookMaxSurgeFeePercentageChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV3StableSurgeHookMaxSurgeFeePercentageChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3StableSurgeHookMaxSurgeFeePercentageChanged)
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
		it.Event = new(BalancerV3StableSurgeHookMaxSurgeFeePercentageChanged)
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
func (it *BalancerV3StableSurgeHookMaxSurgeFeePercentageChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3StableSurgeHookMaxSurgeFeePercentageChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3StableSurgeHookMaxSurgeFeePercentageChanged represents a MaxSurgeFeePercentageChanged event raised by the BalancerV3StableSurgeHook contract.
type BalancerV3StableSurgeHookMaxSurgeFeePercentageChanged struct {
	Pool                     common.Address
	NewMaxSurgeFeePercentage *big.Int
	Raw                      types.Log // Blockchain specific contextual infos
}

// FilterMaxSurgeFeePercentageChanged is a free log retrieval operation binding the contract event 0xcc7585f1dd40a0def67658a884745a1eca326ed902fe084d36e9e04084212032.
//
// Solidity: event MaxSurgeFeePercentageChanged(address indexed pool, uint256 newMaxSurgeFeePercentage)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookFilterer) FilterMaxSurgeFeePercentageChanged(opts *bind.FilterOpts, pool []common.Address) (*BalancerV3StableSurgeHookMaxSurgeFeePercentageChangedIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _BalancerV3StableSurgeHook.contract.FilterLogs(opts, "MaxSurgeFeePercentageChanged", poolRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3StableSurgeHookMaxSurgeFeePercentageChangedIterator{contract: _BalancerV3StableSurgeHook.contract, event: "MaxSurgeFeePercentageChanged", logs: logs, sub: sub}, nil
}

// WatchMaxSurgeFeePercentageChanged is a free log subscription operation binding the contract event 0xcc7585f1dd40a0def67658a884745a1eca326ed902fe084d36e9e04084212032.
//
// Solidity: event MaxSurgeFeePercentageChanged(address indexed pool, uint256 newMaxSurgeFeePercentage)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookFilterer) WatchMaxSurgeFeePercentageChanged(opts *bind.WatchOpts, sink chan<- *BalancerV3StableSurgeHookMaxSurgeFeePercentageChanged, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _BalancerV3StableSurgeHook.contract.WatchLogs(opts, "MaxSurgeFeePercentageChanged", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3StableSurgeHookMaxSurgeFeePercentageChanged)
				if err := _BalancerV3StableSurgeHook.contract.UnpackLog(event, "MaxSurgeFeePercentageChanged", log); err != nil {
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

// ParseMaxSurgeFeePercentageChanged is a log parse operation binding the contract event 0xcc7585f1dd40a0def67658a884745a1eca326ed902fe084d36e9e04084212032.
//
// Solidity: event MaxSurgeFeePercentageChanged(address indexed pool, uint256 newMaxSurgeFeePercentage)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookFilterer) ParseMaxSurgeFeePercentageChanged(log types.Log) (*BalancerV3StableSurgeHookMaxSurgeFeePercentageChanged, error) {
	event := new(BalancerV3StableSurgeHookMaxSurgeFeePercentageChanged)
	if err := _BalancerV3StableSurgeHook.contract.UnpackLog(event, "MaxSurgeFeePercentageChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3StableSurgeHookStableSurgeHookRegisteredIterator is returned from FilterStableSurgeHookRegistered and is used to iterate over the raw logs and unpacked data for StableSurgeHookRegistered events raised by the BalancerV3StableSurgeHook contract.
type BalancerV3StableSurgeHookStableSurgeHookRegisteredIterator struct {
	Event *BalancerV3StableSurgeHookStableSurgeHookRegistered // Event containing the contract specifics and raw log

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
func (it *BalancerV3StableSurgeHookStableSurgeHookRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3StableSurgeHookStableSurgeHookRegistered)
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
		it.Event = new(BalancerV3StableSurgeHookStableSurgeHookRegistered)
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
func (it *BalancerV3StableSurgeHookStableSurgeHookRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3StableSurgeHookStableSurgeHookRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3StableSurgeHookStableSurgeHookRegistered represents a StableSurgeHookRegistered event raised by the BalancerV3StableSurgeHook contract.
type BalancerV3StableSurgeHookStableSurgeHookRegistered struct {
	Pool    common.Address
	Factory common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterStableSurgeHookRegistered is a free log retrieval operation binding the contract event 0xfd42028b1ab0233596a5bfda7bb185da4a89e41288da447e5135765d4b50d46b.
//
// Solidity: event StableSurgeHookRegistered(address indexed pool, address indexed factory)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookFilterer) FilterStableSurgeHookRegistered(opts *bind.FilterOpts, pool []common.Address, factory []common.Address) (*BalancerV3StableSurgeHookStableSurgeHookRegisteredIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var factoryRule []interface{}
	for _, factoryItem := range factory {
		factoryRule = append(factoryRule, factoryItem)
	}

	logs, sub, err := _BalancerV3StableSurgeHook.contract.FilterLogs(opts, "StableSurgeHookRegistered", poolRule, factoryRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3StableSurgeHookStableSurgeHookRegisteredIterator{contract: _BalancerV3StableSurgeHook.contract, event: "StableSurgeHookRegistered", logs: logs, sub: sub}, nil
}

// WatchStableSurgeHookRegistered is a free log subscription operation binding the contract event 0xfd42028b1ab0233596a5bfda7bb185da4a89e41288da447e5135765d4b50d46b.
//
// Solidity: event StableSurgeHookRegistered(address indexed pool, address indexed factory)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookFilterer) WatchStableSurgeHookRegistered(opts *bind.WatchOpts, sink chan<- *BalancerV3StableSurgeHookStableSurgeHookRegistered, pool []common.Address, factory []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var factoryRule []interface{}
	for _, factoryItem := range factory {
		factoryRule = append(factoryRule, factoryItem)
	}

	logs, sub, err := _BalancerV3StableSurgeHook.contract.WatchLogs(opts, "StableSurgeHookRegistered", poolRule, factoryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3StableSurgeHookStableSurgeHookRegistered)
				if err := _BalancerV3StableSurgeHook.contract.UnpackLog(event, "StableSurgeHookRegistered", log); err != nil {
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

// ParseStableSurgeHookRegistered is a log parse operation binding the contract event 0xfd42028b1ab0233596a5bfda7bb185da4a89e41288da447e5135765d4b50d46b.
//
// Solidity: event StableSurgeHookRegistered(address indexed pool, address indexed factory)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookFilterer) ParseStableSurgeHookRegistered(log types.Log) (*BalancerV3StableSurgeHookStableSurgeHookRegistered, error) {
	event := new(BalancerV3StableSurgeHookStableSurgeHookRegistered)
	if err := _BalancerV3StableSurgeHook.contract.UnpackLog(event, "StableSurgeHookRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3StableSurgeHookThresholdSurgePercentageChangedIterator is returned from FilterThresholdSurgePercentageChanged and is used to iterate over the raw logs and unpacked data for ThresholdSurgePercentageChanged events raised by the BalancerV3StableSurgeHook contract.
type BalancerV3StableSurgeHookThresholdSurgePercentageChangedIterator struct {
	Event *BalancerV3StableSurgeHookThresholdSurgePercentageChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV3StableSurgeHookThresholdSurgePercentageChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3StableSurgeHookThresholdSurgePercentageChanged)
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
		it.Event = new(BalancerV3StableSurgeHookThresholdSurgePercentageChanged)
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
func (it *BalancerV3StableSurgeHookThresholdSurgePercentageChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3StableSurgeHookThresholdSurgePercentageChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3StableSurgeHookThresholdSurgePercentageChanged represents a ThresholdSurgePercentageChanged event raised by the BalancerV3StableSurgeHook contract.
type BalancerV3StableSurgeHookThresholdSurgePercentageChanged struct {
	Pool                        common.Address
	NewSurgeThresholdPercentage *big.Int
	Raw                         types.Log // Blockchain specific contextual infos
}

// FilterThresholdSurgePercentageChanged is a free log retrieval operation binding the contract event 0x3b64afdb883fd4fa590572fb2db0b4d199d8ffb9703f5d32f4d87d1d468c026c.
//
// Solidity: event ThresholdSurgePercentageChanged(address indexed pool, uint256 newSurgeThresholdPercentage)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookFilterer) FilterThresholdSurgePercentageChanged(opts *bind.FilterOpts, pool []common.Address) (*BalancerV3StableSurgeHookThresholdSurgePercentageChangedIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _BalancerV3StableSurgeHook.contract.FilterLogs(opts, "ThresholdSurgePercentageChanged", poolRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3StableSurgeHookThresholdSurgePercentageChangedIterator{contract: _BalancerV3StableSurgeHook.contract, event: "ThresholdSurgePercentageChanged", logs: logs, sub: sub}, nil
}

// WatchThresholdSurgePercentageChanged is a free log subscription operation binding the contract event 0x3b64afdb883fd4fa590572fb2db0b4d199d8ffb9703f5d32f4d87d1d468c026c.
//
// Solidity: event ThresholdSurgePercentageChanged(address indexed pool, uint256 newSurgeThresholdPercentage)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookFilterer) WatchThresholdSurgePercentageChanged(opts *bind.WatchOpts, sink chan<- *BalancerV3StableSurgeHookThresholdSurgePercentageChanged, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _BalancerV3StableSurgeHook.contract.WatchLogs(opts, "ThresholdSurgePercentageChanged", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3StableSurgeHookThresholdSurgePercentageChanged)
				if err := _BalancerV3StableSurgeHook.contract.UnpackLog(event, "ThresholdSurgePercentageChanged", log); err != nil {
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

// ParseThresholdSurgePercentageChanged is a log parse operation binding the contract event 0x3b64afdb883fd4fa590572fb2db0b4d199d8ffb9703f5d32f4d87d1d468c026c.
//
// Solidity: event ThresholdSurgePercentageChanged(address indexed pool, uint256 newSurgeThresholdPercentage)
func (_BalancerV3StableSurgeHook *BalancerV3StableSurgeHookFilterer) ParseThresholdSurgePercentageChanged(log types.Log) (*BalancerV3StableSurgeHookThresholdSurgePercentageChanged, error) {
	event := new(BalancerV3StableSurgeHookThresholdSurgePercentageChanged)
	if err := _BalancerV3StableSurgeHook.contract.UnpackLog(event, "ThresholdSurgePercentageChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
