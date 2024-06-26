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

// EulerLinearPoolConstructorArgs is an auto generated low-level Go binding around an user-defined struct.
type EulerLinearPoolConstructorArgs struct {
	Vault                common.Address
	Name                 string
	Symbol               string
	MainToken            common.Address
	WrappedToken         common.Address
	AssetManager         common.Address
	UpperTarget          *big.Int
	SwapFeePercentage    *big.Int
	PauseWindowDuration  *big.Int
	BufferPeriodDuration *big.Int
	Owner                common.Address
	Version              string
}

// BalancerV2LinearPoolMetaData contains all meta data concerning the BalancerV2LinearPool contract.
var BalancerV2LinearPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"components\":[{\"internalType\":\"contractIVault\",\"name\":\"vault\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"symbol\",\"type\":\"string\"},{\"internalType\":\"contractIERC20\",\"name\":\"mainToken\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"wrappedToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"assetManager\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"upperTarget\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"pauseWindowDuration\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"bufferPeriodDuration\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"version\",\"type\":\"string\"}],\"internalType\":\"structEulerLinearPool.ConstructorArgs\",\"name\":\"args\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"}],\"name\":\"PausedStateChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"enabled\",\"type\":\"bool\"}],\"name\":\"RecoveryModeStateChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"}],\"name\":\"SwapFeePercentageChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lowerTarget\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"upperTarget\",\"type\":\"uint256\"}],\"name\":\"TargetsSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"disableRecoveryMode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"enableRecoveryMode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"selector\",\"type\":\"bytes4\"}],\"name\":\"getActionId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAuthorizer\",\"outputs\":[{\"internalType\":\"contractIAuthorizer\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getBptIndex\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getDomainSeparator\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMainIndex\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMainToken\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"getNextNonce\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPausedState\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"pauseWindowEndTime\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"bufferPeriodEndTime\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPoolId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getProtocolFeesCollector\",\"outputs\":[{\"internalType\":\"contractIProtocolFeesCollector\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getScalingFactors\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSwapFeePercentage\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTargets\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"lowerTarget\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"upperTarget\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVault\",\"outputs\":[{\"internalType\":\"contractIVault\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVirtualSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getWrappedIndex\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getWrappedToken\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getWrappedTokenRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"inRecoveryMode\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"onExitPool\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"dueProtocolFees\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"onJoinPool\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"dueProtocolFees\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"queryExit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"queryJoin\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"}],\"name\":\"setSwapFeePercentage\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newLowerTarget\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"newUpperTarget\",\"type\":\"uint256\"}],\"name\":\"setTargets\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// BalancerV2LinearPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use BalancerV2LinearPoolMetaData.ABI instead.
var BalancerV2LinearPoolABI = BalancerV2LinearPoolMetaData.ABI

// BalancerV2LinearPool is an auto generated Go binding around an Ethereum contract.
type BalancerV2LinearPool struct {
	BalancerV2LinearPoolCaller     // Read-only binding to the contract
	BalancerV2LinearPoolTransactor // Write-only binding to the contract
	BalancerV2LinearPoolFilterer   // Log filterer for contract events
}

// BalancerV2LinearPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type BalancerV2LinearPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV2LinearPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BalancerV2LinearPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV2LinearPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BalancerV2LinearPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV2LinearPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BalancerV2LinearPoolSession struct {
	Contract     *BalancerV2LinearPool // Generic contract binding to set the session for
	CallOpts     bind.CallOpts         // Call options to use throughout this session
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// BalancerV2LinearPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BalancerV2LinearPoolCallerSession struct {
	Contract *BalancerV2LinearPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts               // Call options to use throughout this session
}

// BalancerV2LinearPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BalancerV2LinearPoolTransactorSession struct {
	Contract     *BalancerV2LinearPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts               // Transaction auth options to use throughout this session
}

// BalancerV2LinearPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type BalancerV2LinearPoolRaw struct {
	Contract *BalancerV2LinearPool // Generic contract binding to access the raw methods on
}

// BalancerV2LinearPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BalancerV2LinearPoolCallerRaw struct {
	Contract *BalancerV2LinearPoolCaller // Generic read-only contract binding to access the raw methods on
}

// BalancerV2LinearPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BalancerV2LinearPoolTransactorRaw struct {
	Contract *BalancerV2LinearPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBalancerV2LinearPool creates a new instance of BalancerV2LinearPool, bound to a specific deployed contract.
func NewBalancerV2LinearPool(address common.Address, backend bind.ContractBackend) (*BalancerV2LinearPool, error) {
	contract, err := bindBalancerV2LinearPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &BalancerV2LinearPool{BalancerV2LinearPoolCaller: BalancerV2LinearPoolCaller{contract: contract}, BalancerV2LinearPoolTransactor: BalancerV2LinearPoolTransactor{contract: contract}, BalancerV2LinearPoolFilterer: BalancerV2LinearPoolFilterer{contract: contract}}, nil
}

// NewBalancerV2LinearPoolCaller creates a new read-only instance of BalancerV2LinearPool, bound to a specific deployed contract.
func NewBalancerV2LinearPoolCaller(address common.Address, caller bind.ContractCaller) (*BalancerV2LinearPoolCaller, error) {
	contract, err := bindBalancerV2LinearPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV2LinearPoolCaller{contract: contract}, nil
}

// NewBalancerV2LinearPoolTransactor creates a new write-only instance of BalancerV2LinearPool, bound to a specific deployed contract.
func NewBalancerV2LinearPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*BalancerV2LinearPoolTransactor, error) {
	contract, err := bindBalancerV2LinearPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV2LinearPoolTransactor{contract: contract}, nil
}

// NewBalancerV2LinearPoolFilterer creates a new log filterer instance of BalancerV2LinearPool, bound to a specific deployed contract.
func NewBalancerV2LinearPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*BalancerV2LinearPoolFilterer, error) {
	contract, err := bindBalancerV2LinearPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BalancerV2LinearPoolFilterer{contract: contract}, nil
}

// bindBalancerV2LinearPool binds a generic wrapper to an already deployed contract.
func bindBalancerV2LinearPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BalancerV2LinearPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV2LinearPool *BalancerV2LinearPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV2LinearPool.Contract.BalancerV2LinearPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV2LinearPool *BalancerV2LinearPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.BalancerV2LinearPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV2LinearPool *BalancerV2LinearPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.BalancerV2LinearPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV2LinearPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _BalancerV2LinearPool.Contract.DOMAINSEPARATOR(&_BalancerV2LinearPool.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _BalancerV2LinearPool.Contract.DOMAINSEPARATOR(&_BalancerV2LinearPool.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.Allowance(&_BalancerV2LinearPool.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.Allowance(&_BalancerV2LinearPool.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.BalanceOf(&_BalancerV2LinearPool.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.BalanceOf(&_BalancerV2LinearPool.CallOpts, account)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) Decimals() (uint8, error) {
	return _BalancerV2LinearPool.Contract.Decimals(&_BalancerV2LinearPool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) Decimals() (uint8, error) {
	return _BalancerV2LinearPool.Contract.Decimals(&_BalancerV2LinearPool.CallOpts)
}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) GetActionId(opts *bind.CallOpts, selector [4]byte) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "getActionId", selector)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) GetActionId(selector [4]byte) ([32]byte, error) {
	return _BalancerV2LinearPool.Contract.GetActionId(&_BalancerV2LinearPool.CallOpts, selector)
}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) GetActionId(selector [4]byte) ([32]byte, error) {
	return _BalancerV2LinearPool.Contract.GetActionId(&_BalancerV2LinearPool.CallOpts, selector)
}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) GetAuthorizer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "getAuthorizer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) GetAuthorizer() (common.Address, error) {
	return _BalancerV2LinearPool.Contract.GetAuthorizer(&_BalancerV2LinearPool.CallOpts)
}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) GetAuthorizer() (common.Address, error) {
	return _BalancerV2LinearPool.Contract.GetAuthorizer(&_BalancerV2LinearPool.CallOpts)
}

// GetBptIndex is a free data retrieval call binding the contract method 0x82687a56.
//
// Solidity: function getBptIndex() pure returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) GetBptIndex(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "getBptIndex")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetBptIndex is a free data retrieval call binding the contract method 0x82687a56.
//
// Solidity: function getBptIndex() pure returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) GetBptIndex() (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.GetBptIndex(&_BalancerV2LinearPool.CallOpts)
}

// GetBptIndex is a free data retrieval call binding the contract method 0x82687a56.
//
// Solidity: function getBptIndex() pure returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) GetBptIndex() (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.GetBptIndex(&_BalancerV2LinearPool.CallOpts)
}

// GetDomainSeparator is a free data retrieval call binding the contract method 0xed24911d.
//
// Solidity: function getDomainSeparator() view returns(bytes32)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) GetDomainSeparator(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "getDomainSeparator")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetDomainSeparator is a free data retrieval call binding the contract method 0xed24911d.
//
// Solidity: function getDomainSeparator() view returns(bytes32)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) GetDomainSeparator() ([32]byte, error) {
	return _BalancerV2LinearPool.Contract.GetDomainSeparator(&_BalancerV2LinearPool.CallOpts)
}

// GetDomainSeparator is a free data retrieval call binding the contract method 0xed24911d.
//
// Solidity: function getDomainSeparator() view returns(bytes32)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) GetDomainSeparator() ([32]byte, error) {
	return _BalancerV2LinearPool.Contract.GetDomainSeparator(&_BalancerV2LinearPool.CallOpts)
}

// GetMainIndex is a free data retrieval call binding the contract method 0x4d64cd74.
//
// Solidity: function getMainIndex() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) GetMainIndex(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "getMainIndex")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetMainIndex is a free data retrieval call binding the contract method 0x4d64cd74.
//
// Solidity: function getMainIndex() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) GetMainIndex() (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.GetMainIndex(&_BalancerV2LinearPool.CallOpts)
}

// GetMainIndex is a free data retrieval call binding the contract method 0x4d64cd74.
//
// Solidity: function getMainIndex() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) GetMainIndex() (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.GetMainIndex(&_BalancerV2LinearPool.CallOpts)
}

// GetMainToken is a free data retrieval call binding the contract method 0x4de046d5.
//
// Solidity: function getMainToken() view returns(address)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) GetMainToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "getMainToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetMainToken is a free data retrieval call binding the contract method 0x4de046d5.
//
// Solidity: function getMainToken() view returns(address)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) GetMainToken() (common.Address, error) {
	return _BalancerV2LinearPool.Contract.GetMainToken(&_BalancerV2LinearPool.CallOpts)
}

// GetMainToken is a free data retrieval call binding the contract method 0x4de046d5.
//
// Solidity: function getMainToken() view returns(address)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) GetMainToken() (common.Address, error) {
	return _BalancerV2LinearPool.Contract.GetMainToken(&_BalancerV2LinearPool.CallOpts)
}

// GetNextNonce is a free data retrieval call binding the contract method 0x90193b7c.
//
// Solidity: function getNextNonce(address account) view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) GetNextNonce(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "getNextNonce", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetNextNonce is a free data retrieval call binding the contract method 0x90193b7c.
//
// Solidity: function getNextNonce(address account) view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) GetNextNonce(account common.Address) (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.GetNextNonce(&_BalancerV2LinearPool.CallOpts, account)
}

// GetNextNonce is a free data retrieval call binding the contract method 0x90193b7c.
//
// Solidity: function getNextNonce(address account) view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) GetNextNonce(account common.Address) (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.GetNextNonce(&_BalancerV2LinearPool.CallOpts, account)
}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) GetOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "getOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) GetOwner() (common.Address, error) {
	return _BalancerV2LinearPool.Contract.GetOwner(&_BalancerV2LinearPool.CallOpts)
}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) GetOwner() (common.Address, error) {
	return _BalancerV2LinearPool.Contract.GetOwner(&_BalancerV2LinearPool.CallOpts)
}

// GetPausedState is a free data retrieval call binding the contract method 0x1c0de051.
//
// Solidity: function getPausedState() view returns(bool paused, uint256 pauseWindowEndTime, uint256 bufferPeriodEndTime)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) GetPausedState(opts *bind.CallOpts) (struct {
	Paused              bool
	PauseWindowEndTime  *big.Int
	BufferPeriodEndTime *big.Int
}, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "getPausedState")

	outstruct := new(struct {
		Paused              bool
		PauseWindowEndTime  *big.Int
		BufferPeriodEndTime *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Paused = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.PauseWindowEndTime = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.BufferPeriodEndTime = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetPausedState is a free data retrieval call binding the contract method 0x1c0de051.
//
// Solidity: function getPausedState() view returns(bool paused, uint256 pauseWindowEndTime, uint256 bufferPeriodEndTime)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) GetPausedState() (struct {
	Paused              bool
	PauseWindowEndTime  *big.Int
	BufferPeriodEndTime *big.Int
}, error) {
	return _BalancerV2LinearPool.Contract.GetPausedState(&_BalancerV2LinearPool.CallOpts)
}

// GetPausedState is a free data retrieval call binding the contract method 0x1c0de051.
//
// Solidity: function getPausedState() view returns(bool paused, uint256 pauseWindowEndTime, uint256 bufferPeriodEndTime)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) GetPausedState() (struct {
	Paused              bool
	PauseWindowEndTime  *big.Int
	BufferPeriodEndTime *big.Int
}, error) {
	return _BalancerV2LinearPool.Contract.GetPausedState(&_BalancerV2LinearPool.CallOpts)
}

// GetPoolId is a free data retrieval call binding the contract method 0x38fff2d0.
//
// Solidity: function getPoolId() view returns(bytes32)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) GetPoolId(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "getPoolId")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetPoolId is a free data retrieval call binding the contract method 0x38fff2d0.
//
// Solidity: function getPoolId() view returns(bytes32)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) GetPoolId() ([32]byte, error) {
	return _BalancerV2LinearPool.Contract.GetPoolId(&_BalancerV2LinearPool.CallOpts)
}

// GetPoolId is a free data retrieval call binding the contract method 0x38fff2d0.
//
// Solidity: function getPoolId() view returns(bytes32)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) GetPoolId() ([32]byte, error) {
	return _BalancerV2LinearPool.Contract.GetPoolId(&_BalancerV2LinearPool.CallOpts)
}

// GetProtocolFeesCollector is a free data retrieval call binding the contract method 0xd2946c2b.
//
// Solidity: function getProtocolFeesCollector() view returns(address)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) GetProtocolFeesCollector(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "getProtocolFeesCollector")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetProtocolFeesCollector is a free data retrieval call binding the contract method 0xd2946c2b.
//
// Solidity: function getProtocolFeesCollector() view returns(address)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) GetProtocolFeesCollector() (common.Address, error) {
	return _BalancerV2LinearPool.Contract.GetProtocolFeesCollector(&_BalancerV2LinearPool.CallOpts)
}

// GetProtocolFeesCollector is a free data retrieval call binding the contract method 0xd2946c2b.
//
// Solidity: function getProtocolFeesCollector() view returns(address)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) GetProtocolFeesCollector() (common.Address, error) {
	return _BalancerV2LinearPool.Contract.GetProtocolFeesCollector(&_BalancerV2LinearPool.CallOpts)
}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) GetRate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "getRate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) GetRate() (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.GetRate(&_BalancerV2LinearPool.CallOpts)
}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) GetRate() (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.GetRate(&_BalancerV2LinearPool.CallOpts)
}

// GetScalingFactors is a free data retrieval call binding the contract method 0x1dd746ea.
//
// Solidity: function getScalingFactors() view returns(uint256[])
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) GetScalingFactors(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "getScalingFactors")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetScalingFactors is a free data retrieval call binding the contract method 0x1dd746ea.
//
// Solidity: function getScalingFactors() view returns(uint256[])
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) GetScalingFactors() ([]*big.Int, error) {
	return _BalancerV2LinearPool.Contract.GetScalingFactors(&_BalancerV2LinearPool.CallOpts)
}

// GetScalingFactors is a free data retrieval call binding the contract method 0x1dd746ea.
//
// Solidity: function getScalingFactors() view returns(uint256[])
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) GetScalingFactors() ([]*big.Int, error) {
	return _BalancerV2LinearPool.Contract.GetScalingFactors(&_BalancerV2LinearPool.CallOpts)
}

// GetSwapFeePercentage is a free data retrieval call binding the contract method 0x55c67628.
//
// Solidity: function getSwapFeePercentage() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) GetSwapFeePercentage(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "getSwapFeePercentage")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetSwapFeePercentage is a free data retrieval call binding the contract method 0x55c67628.
//
// Solidity: function getSwapFeePercentage() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) GetSwapFeePercentage() (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.GetSwapFeePercentage(&_BalancerV2LinearPool.CallOpts)
}

// GetSwapFeePercentage is a free data retrieval call binding the contract method 0x55c67628.
//
// Solidity: function getSwapFeePercentage() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) GetSwapFeePercentage() (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.GetSwapFeePercentage(&_BalancerV2LinearPool.CallOpts)
}

// GetTargets is a free data retrieval call binding the contract method 0x63fe3b56.
//
// Solidity: function getTargets() view returns(uint256 lowerTarget, uint256 upperTarget)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) GetTargets(opts *bind.CallOpts) (struct {
	LowerTarget *big.Int
	UpperTarget *big.Int
}, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "getTargets")

	outstruct := new(struct {
		LowerTarget *big.Int
		UpperTarget *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.LowerTarget = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.UpperTarget = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetTargets is a free data retrieval call binding the contract method 0x63fe3b56.
//
// Solidity: function getTargets() view returns(uint256 lowerTarget, uint256 upperTarget)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) GetTargets() (struct {
	LowerTarget *big.Int
	UpperTarget *big.Int
}, error) {
	return _BalancerV2LinearPool.Contract.GetTargets(&_BalancerV2LinearPool.CallOpts)
}

// GetTargets is a free data retrieval call binding the contract method 0x63fe3b56.
//
// Solidity: function getTargets() view returns(uint256 lowerTarget, uint256 upperTarget)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) GetTargets() (struct {
	LowerTarget *big.Int
	UpperTarget *big.Int
}, error) {
	return _BalancerV2LinearPool.Contract.GetTargets(&_BalancerV2LinearPool.CallOpts)
}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) GetVault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "getVault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) GetVault() (common.Address, error) {
	return _BalancerV2LinearPool.Contract.GetVault(&_BalancerV2LinearPool.CallOpts)
}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) GetVault() (common.Address, error) {
	return _BalancerV2LinearPool.Contract.GetVault(&_BalancerV2LinearPool.CallOpts)
}

// GetVirtualSupply is a free data retrieval call binding the contract method 0xde82cd34.
//
// Solidity: function getVirtualSupply() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) GetVirtualSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "getVirtualSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetVirtualSupply is a free data retrieval call binding the contract method 0xde82cd34.
//
// Solidity: function getVirtualSupply() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) GetVirtualSupply() (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.GetVirtualSupply(&_BalancerV2LinearPool.CallOpts)
}

// GetVirtualSupply is a free data retrieval call binding the contract method 0xde82cd34.
//
// Solidity: function getVirtualSupply() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) GetVirtualSupply() (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.GetVirtualSupply(&_BalancerV2LinearPool.CallOpts)
}

// GetWrappedIndex is a free data retrieval call binding the contract method 0x16b8d6ff.
//
// Solidity: function getWrappedIndex() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) GetWrappedIndex(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "getWrappedIndex")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetWrappedIndex is a free data retrieval call binding the contract method 0x16b8d6ff.
//
// Solidity: function getWrappedIndex() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) GetWrappedIndex() (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.GetWrappedIndex(&_BalancerV2LinearPool.CallOpts)
}

// GetWrappedIndex is a free data retrieval call binding the contract method 0x16b8d6ff.
//
// Solidity: function getWrappedIndex() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) GetWrappedIndex() (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.GetWrappedIndex(&_BalancerV2LinearPool.CallOpts)
}

// GetWrappedToken is a free data retrieval call binding the contract method 0xf174e241.
//
// Solidity: function getWrappedToken() view returns(address)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) GetWrappedToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "getWrappedToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetWrappedToken is a free data retrieval call binding the contract method 0xf174e241.
//
// Solidity: function getWrappedToken() view returns(address)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) GetWrappedToken() (common.Address, error) {
	return _BalancerV2LinearPool.Contract.GetWrappedToken(&_BalancerV2LinearPool.CallOpts)
}

// GetWrappedToken is a free data retrieval call binding the contract method 0xf174e241.
//
// Solidity: function getWrappedToken() view returns(address)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) GetWrappedToken() (common.Address, error) {
	return _BalancerV2LinearPool.Contract.GetWrappedToken(&_BalancerV2LinearPool.CallOpts)
}

// GetWrappedTokenRate is a free data retrieval call binding the contract method 0xf5431aa8.
//
// Solidity: function getWrappedTokenRate() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) GetWrappedTokenRate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "getWrappedTokenRate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetWrappedTokenRate is a free data retrieval call binding the contract method 0xf5431aa8.
//
// Solidity: function getWrappedTokenRate() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) GetWrappedTokenRate() (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.GetWrappedTokenRate(&_BalancerV2LinearPool.CallOpts)
}

// GetWrappedTokenRate is a free data retrieval call binding the contract method 0xf5431aa8.
//
// Solidity: function getWrappedTokenRate() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) GetWrappedTokenRate() (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.GetWrappedTokenRate(&_BalancerV2LinearPool.CallOpts)
}

// InRecoveryMode is a free data retrieval call binding the contract method 0xb35056b8.
//
// Solidity: function inRecoveryMode() view returns(bool)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) InRecoveryMode(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "inRecoveryMode")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// InRecoveryMode is a free data retrieval call binding the contract method 0xb35056b8.
//
// Solidity: function inRecoveryMode() view returns(bool)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) InRecoveryMode() (bool, error) {
	return _BalancerV2LinearPool.Contract.InRecoveryMode(&_BalancerV2LinearPool.CallOpts)
}

// InRecoveryMode is a free data retrieval call binding the contract method 0xb35056b8.
//
// Solidity: function inRecoveryMode() view returns(bool)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) InRecoveryMode() (bool, error) {
	return _BalancerV2LinearPool.Contract.InRecoveryMode(&_BalancerV2LinearPool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) Name() (string, error) {
	return _BalancerV2LinearPool.Contract.Name(&_BalancerV2LinearPool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) Name() (string, error) {
	return _BalancerV2LinearPool.Contract.Name(&_BalancerV2LinearPool.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) Nonces(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "nonces", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) Nonces(owner common.Address) (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.Nonces(&_BalancerV2LinearPool.CallOpts, owner)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) Nonces(owner common.Address) (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.Nonces(&_BalancerV2LinearPool.CallOpts, owner)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) Symbol() (string, error) {
	return _BalancerV2LinearPool.Contract.Symbol(&_BalancerV2LinearPool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) Symbol() (string, error) {
	return _BalancerV2LinearPool.Contract.Symbol(&_BalancerV2LinearPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) TotalSupply() (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.TotalSupply(&_BalancerV2LinearPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) TotalSupply() (*big.Int, error) {
	return _BalancerV2LinearPool.Contract.TotalSupply(&_BalancerV2LinearPool.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCaller) Version(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _BalancerV2LinearPool.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) Version() (string, error) {
	return _BalancerV2LinearPool.Contract.Version(&_BalancerV2LinearPool.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_BalancerV2LinearPool *BalancerV2LinearPoolCallerSession) Version() (string, error) {
	return _BalancerV2LinearPool.Contract.Version(&_BalancerV2LinearPool.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.Approve(&_BalancerV2LinearPool.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.Approve(&_BalancerV2LinearPool.TransactOpts, spender, amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 amount) returns(bool)
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactor) DecreaseAllowance(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.contract.Transact(opts, "decreaseAllowance", spender, amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 amount) returns(bool)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) DecreaseAllowance(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.DecreaseAllowance(&_BalancerV2LinearPool.TransactOpts, spender, amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 amount) returns(bool)
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactorSession) DecreaseAllowance(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.DecreaseAllowance(&_BalancerV2LinearPool.TransactOpts, spender, amount)
}

// DisableRecoveryMode is a paid mutator transaction binding the contract method 0xb7b814fc.
//
// Solidity: function disableRecoveryMode() returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactor) DisableRecoveryMode(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2LinearPool.contract.Transact(opts, "disableRecoveryMode")
}

// DisableRecoveryMode is a paid mutator transaction binding the contract method 0xb7b814fc.
//
// Solidity: function disableRecoveryMode() returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) DisableRecoveryMode() (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.DisableRecoveryMode(&_BalancerV2LinearPool.TransactOpts)
}

// DisableRecoveryMode is a paid mutator transaction binding the contract method 0xb7b814fc.
//
// Solidity: function disableRecoveryMode() returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactorSession) DisableRecoveryMode() (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.DisableRecoveryMode(&_BalancerV2LinearPool.TransactOpts)
}

// EnableRecoveryMode is a paid mutator transaction binding the contract method 0x54a844ba.
//
// Solidity: function enableRecoveryMode() returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactor) EnableRecoveryMode(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2LinearPool.contract.Transact(opts, "enableRecoveryMode")
}

// EnableRecoveryMode is a paid mutator transaction binding the contract method 0x54a844ba.
//
// Solidity: function enableRecoveryMode() returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) EnableRecoveryMode() (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.EnableRecoveryMode(&_BalancerV2LinearPool.TransactOpts)
}

// EnableRecoveryMode is a paid mutator transaction binding the contract method 0x54a844ba.
//
// Solidity: function enableRecoveryMode() returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactorSession) EnableRecoveryMode() (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.EnableRecoveryMode(&_BalancerV2LinearPool.TransactOpts)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactor) IncreaseAllowance(opts *bind.TransactOpts, spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.contract.Transact(opts, "increaseAllowance", spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.IncreaseAllowance(&_BalancerV2LinearPool.TransactOpts, spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactorSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.IncreaseAllowance(&_BalancerV2LinearPool.TransactOpts, spender, addedValue)
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactor) Initialize(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2LinearPool.contract.Transact(opts, "initialize")
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) Initialize() (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.Initialize(&_BalancerV2LinearPool.TransactOpts)
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactorSession) Initialize() (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.Initialize(&_BalancerV2LinearPool.TransactOpts)
}

// OnExitPool is a paid mutator transaction binding the contract method 0x74f3b009.
//
// Solidity: function onExitPool(bytes32 poolId, address sender, address , uint256[] balances, uint256 , uint256 , bytes userData) returns(uint256[] amountsOut, uint256[] dueProtocolFees)
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactor) OnExitPool(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, arg2 common.Address, balances []*big.Int, arg4 *big.Int, arg5 *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2LinearPool.contract.Transact(opts, "onExitPool", poolId, sender, arg2, balances, arg4, arg5, userData)
}

// OnExitPool is a paid mutator transaction binding the contract method 0x74f3b009.
//
// Solidity: function onExitPool(bytes32 poolId, address sender, address , uint256[] balances, uint256 , uint256 , bytes userData) returns(uint256[] amountsOut, uint256[] dueProtocolFees)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) OnExitPool(poolId [32]byte, sender common.Address, arg2 common.Address, balances []*big.Int, arg4 *big.Int, arg5 *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.OnExitPool(&_BalancerV2LinearPool.TransactOpts, poolId, sender, arg2, balances, arg4, arg5, userData)
}

// OnExitPool is a paid mutator transaction binding the contract method 0x74f3b009.
//
// Solidity: function onExitPool(bytes32 poolId, address sender, address , uint256[] balances, uint256 , uint256 , bytes userData) returns(uint256[] amountsOut, uint256[] dueProtocolFees)
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactorSession) OnExitPool(poolId [32]byte, sender common.Address, arg2 common.Address, balances []*big.Int, arg4 *big.Int, arg5 *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.OnExitPool(&_BalancerV2LinearPool.TransactOpts, poolId, sender, arg2, balances, arg4, arg5, userData)
}

// OnJoinPool is a paid mutator transaction binding the contract method 0xd5c096c4.
//
// Solidity: function onJoinPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 , uint256 , bytes userData) returns(uint256[] amountsIn, uint256[] dueProtocolFees)
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactor) OnJoinPool(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, arg4 *big.Int, arg5 *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2LinearPool.contract.Transact(opts, "onJoinPool", poolId, sender, recipient, balances, arg4, arg5, userData)
}

// OnJoinPool is a paid mutator transaction binding the contract method 0xd5c096c4.
//
// Solidity: function onJoinPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 , uint256 , bytes userData) returns(uint256[] amountsIn, uint256[] dueProtocolFees)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) OnJoinPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, arg4 *big.Int, arg5 *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.OnJoinPool(&_BalancerV2LinearPool.TransactOpts, poolId, sender, recipient, balances, arg4, arg5, userData)
}

// OnJoinPool is a paid mutator transaction binding the contract method 0xd5c096c4.
//
// Solidity: function onJoinPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 , uint256 , bytes userData) returns(uint256[] amountsIn, uint256[] dueProtocolFees)
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactorSession) OnJoinPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, arg4 *big.Int, arg5 *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.OnJoinPool(&_BalancerV2LinearPool.TransactOpts, poolId, sender, recipient, balances, arg4, arg5, userData)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2LinearPool.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) Pause() (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.Pause(&_BalancerV2LinearPool.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactorSession) Pause() (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.Pause(&_BalancerV2LinearPool.TransactOpts)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BalancerV2LinearPool.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.Permit(&_BalancerV2LinearPool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.Permit(&_BalancerV2LinearPool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// QueryExit is a paid mutator transaction binding the contract method 0x6028bfd4.
//
// Solidity: function queryExit(bytes32 , address sender, address , uint256[] balances, uint256 , uint256 , bytes userData) returns(uint256 bptIn, uint256[] amountsOut)
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactor) QueryExit(opts *bind.TransactOpts, arg0 [32]byte, sender common.Address, arg2 common.Address, balances []*big.Int, arg4 *big.Int, arg5 *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2LinearPool.contract.Transact(opts, "queryExit", arg0, sender, arg2, balances, arg4, arg5, userData)
}

// QueryExit is a paid mutator transaction binding the contract method 0x6028bfd4.
//
// Solidity: function queryExit(bytes32 , address sender, address , uint256[] balances, uint256 , uint256 , bytes userData) returns(uint256 bptIn, uint256[] amountsOut)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) QueryExit(arg0 [32]byte, sender common.Address, arg2 common.Address, balances []*big.Int, arg4 *big.Int, arg5 *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.QueryExit(&_BalancerV2LinearPool.TransactOpts, arg0, sender, arg2, balances, arg4, arg5, userData)
}

// QueryExit is a paid mutator transaction binding the contract method 0x6028bfd4.
//
// Solidity: function queryExit(bytes32 , address sender, address , uint256[] balances, uint256 , uint256 , bytes userData) returns(uint256 bptIn, uint256[] amountsOut)
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactorSession) QueryExit(arg0 [32]byte, sender common.Address, arg2 common.Address, balances []*big.Int, arg4 *big.Int, arg5 *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.QueryExit(&_BalancerV2LinearPool.TransactOpts, arg0, sender, arg2, balances, arg4, arg5, userData)
}

// QueryJoin is a paid mutator transaction binding the contract method 0x87ec6817.
//
// Solidity: function queryJoin(bytes32 , address sender, address , uint256[] balances, uint256 , uint256 , bytes userData) returns(uint256 bptOut, uint256[] amountsIn)
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactor) QueryJoin(opts *bind.TransactOpts, arg0 [32]byte, sender common.Address, arg2 common.Address, balances []*big.Int, arg4 *big.Int, arg5 *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2LinearPool.contract.Transact(opts, "queryJoin", arg0, sender, arg2, balances, arg4, arg5, userData)
}

// QueryJoin is a paid mutator transaction binding the contract method 0x87ec6817.
//
// Solidity: function queryJoin(bytes32 , address sender, address , uint256[] balances, uint256 , uint256 , bytes userData) returns(uint256 bptOut, uint256[] amountsIn)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) QueryJoin(arg0 [32]byte, sender common.Address, arg2 common.Address, balances []*big.Int, arg4 *big.Int, arg5 *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.QueryJoin(&_BalancerV2LinearPool.TransactOpts, arg0, sender, arg2, balances, arg4, arg5, userData)
}

// QueryJoin is a paid mutator transaction binding the contract method 0x87ec6817.
//
// Solidity: function queryJoin(bytes32 , address sender, address , uint256[] balances, uint256 , uint256 , bytes userData) returns(uint256 bptOut, uint256[] amountsIn)
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactorSession) QueryJoin(arg0 [32]byte, sender common.Address, arg2 common.Address, balances []*big.Int, arg4 *big.Int, arg5 *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.QueryJoin(&_BalancerV2LinearPool.TransactOpts, arg0, sender, arg2, balances, arg4, arg5, userData)
}

// SetSwapFeePercentage is a paid mutator transaction binding the contract method 0x38e9922e.
//
// Solidity: function setSwapFeePercentage(uint256 swapFeePercentage) returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactor) SetSwapFeePercentage(opts *bind.TransactOpts, swapFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.contract.Transact(opts, "setSwapFeePercentage", swapFeePercentage)
}

// SetSwapFeePercentage is a paid mutator transaction binding the contract method 0x38e9922e.
//
// Solidity: function setSwapFeePercentage(uint256 swapFeePercentage) returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) SetSwapFeePercentage(swapFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.SetSwapFeePercentage(&_BalancerV2LinearPool.TransactOpts, swapFeePercentage)
}

// SetSwapFeePercentage is a paid mutator transaction binding the contract method 0x38e9922e.
//
// Solidity: function setSwapFeePercentage(uint256 swapFeePercentage) returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactorSession) SetSwapFeePercentage(swapFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.SetSwapFeePercentage(&_BalancerV2LinearPool.TransactOpts, swapFeePercentage)
}

// SetTargets is a paid mutator transaction binding the contract method 0x9f11080e.
//
// Solidity: function setTargets(uint256 newLowerTarget, uint256 newUpperTarget) returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactor) SetTargets(opts *bind.TransactOpts, newLowerTarget *big.Int, newUpperTarget *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.contract.Transact(opts, "setTargets", newLowerTarget, newUpperTarget)
}

// SetTargets is a paid mutator transaction binding the contract method 0x9f11080e.
//
// Solidity: function setTargets(uint256 newLowerTarget, uint256 newUpperTarget) returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) SetTargets(newLowerTarget *big.Int, newUpperTarget *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.SetTargets(&_BalancerV2LinearPool.TransactOpts, newLowerTarget, newUpperTarget)
}

// SetTargets is a paid mutator transaction binding the contract method 0x9f11080e.
//
// Solidity: function setTargets(uint256 newLowerTarget, uint256 newUpperTarget) returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactorSession) SetTargets(newLowerTarget *big.Int, newUpperTarget *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.SetTargets(&_BalancerV2LinearPool.TransactOpts, newLowerTarget, newUpperTarget)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactor) Transfer(opts *bind.TransactOpts, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.contract.Transact(opts, "transfer", recipient, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) Transfer(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.Transfer(&_BalancerV2LinearPool.TransactOpts, recipient, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactorSession) Transfer(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.Transfer(&_BalancerV2LinearPool.TransactOpts, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactor) TransferFrom(opts *bind.TransactOpts, sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.contract.Transact(opts, "transferFrom", sender, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) TransferFrom(sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.TransferFrom(&_BalancerV2LinearPool.TransactOpts, sender, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactorSession) TransferFrom(sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.TransferFrom(&_BalancerV2LinearPool.TransactOpts, sender, recipient, amount)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2LinearPool.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolSession) Unpause() (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.Unpause(&_BalancerV2LinearPool.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_BalancerV2LinearPool *BalancerV2LinearPoolTransactorSession) Unpause() (*types.Transaction, error) {
	return _BalancerV2LinearPool.Contract.Unpause(&_BalancerV2LinearPool.TransactOpts)
}

// BalancerV2LinearPoolApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the BalancerV2LinearPool contract.
type BalancerV2LinearPoolApprovalIterator struct {
	Event *BalancerV2LinearPoolApproval // Event containing the contract specifics and raw log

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
func (it *BalancerV2LinearPoolApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2LinearPoolApproval)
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
		it.Event = new(BalancerV2LinearPoolApproval)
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
func (it *BalancerV2LinearPoolApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2LinearPoolApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2LinearPoolApproval represents a Approval event raised by the BalancerV2LinearPool contract.
type BalancerV2LinearPoolApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_BalancerV2LinearPool *BalancerV2LinearPoolFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*BalancerV2LinearPoolApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _BalancerV2LinearPool.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV2LinearPoolApprovalIterator{contract: _BalancerV2LinearPool.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_BalancerV2LinearPool *BalancerV2LinearPoolFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *BalancerV2LinearPoolApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _BalancerV2LinearPool.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2LinearPoolApproval)
				if err := _BalancerV2LinearPool.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_BalancerV2LinearPool *BalancerV2LinearPoolFilterer) ParseApproval(log types.Log) (*BalancerV2LinearPoolApproval, error) {
	event := new(BalancerV2LinearPoolApproval)
	if err := _BalancerV2LinearPool.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2LinearPoolPausedStateChangedIterator is returned from FilterPausedStateChanged and is used to iterate over the raw logs and unpacked data for PausedStateChanged events raised by the BalancerV2LinearPool contract.
type BalancerV2LinearPoolPausedStateChangedIterator struct {
	Event *BalancerV2LinearPoolPausedStateChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV2LinearPoolPausedStateChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2LinearPoolPausedStateChanged)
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
		it.Event = new(BalancerV2LinearPoolPausedStateChanged)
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
func (it *BalancerV2LinearPoolPausedStateChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2LinearPoolPausedStateChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2LinearPoolPausedStateChanged represents a PausedStateChanged event raised by the BalancerV2LinearPool contract.
type BalancerV2LinearPoolPausedStateChanged struct {
	Paused bool
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPausedStateChanged is a free log retrieval operation binding the contract event 0x9e3a5e37224532dea67b89face185703738a228a6e8a23dee546960180d3be64.
//
// Solidity: event PausedStateChanged(bool paused)
func (_BalancerV2LinearPool *BalancerV2LinearPoolFilterer) FilterPausedStateChanged(opts *bind.FilterOpts) (*BalancerV2LinearPoolPausedStateChangedIterator, error) {

	logs, sub, err := _BalancerV2LinearPool.contract.FilterLogs(opts, "PausedStateChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV2LinearPoolPausedStateChangedIterator{contract: _BalancerV2LinearPool.contract, event: "PausedStateChanged", logs: logs, sub: sub}, nil
}

// WatchPausedStateChanged is a free log subscription operation binding the contract event 0x9e3a5e37224532dea67b89face185703738a228a6e8a23dee546960180d3be64.
//
// Solidity: event PausedStateChanged(bool paused)
func (_BalancerV2LinearPool *BalancerV2LinearPoolFilterer) WatchPausedStateChanged(opts *bind.WatchOpts, sink chan<- *BalancerV2LinearPoolPausedStateChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV2LinearPool.contract.WatchLogs(opts, "PausedStateChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2LinearPoolPausedStateChanged)
				if err := _BalancerV2LinearPool.contract.UnpackLog(event, "PausedStateChanged", log); err != nil {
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

// ParsePausedStateChanged is a log parse operation binding the contract event 0x9e3a5e37224532dea67b89face185703738a228a6e8a23dee546960180d3be64.
//
// Solidity: event PausedStateChanged(bool paused)
func (_BalancerV2LinearPool *BalancerV2LinearPoolFilterer) ParsePausedStateChanged(log types.Log) (*BalancerV2LinearPoolPausedStateChanged, error) {
	event := new(BalancerV2LinearPoolPausedStateChanged)
	if err := _BalancerV2LinearPool.contract.UnpackLog(event, "PausedStateChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2LinearPoolRecoveryModeStateChangedIterator is returned from FilterRecoveryModeStateChanged and is used to iterate over the raw logs and unpacked data for RecoveryModeStateChanged events raised by the BalancerV2LinearPool contract.
type BalancerV2LinearPoolRecoveryModeStateChangedIterator struct {
	Event *BalancerV2LinearPoolRecoveryModeStateChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV2LinearPoolRecoveryModeStateChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2LinearPoolRecoveryModeStateChanged)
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
		it.Event = new(BalancerV2LinearPoolRecoveryModeStateChanged)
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
func (it *BalancerV2LinearPoolRecoveryModeStateChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2LinearPoolRecoveryModeStateChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2LinearPoolRecoveryModeStateChanged represents a RecoveryModeStateChanged event raised by the BalancerV2LinearPool contract.
type BalancerV2LinearPoolRecoveryModeStateChanged struct {
	Enabled bool
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRecoveryModeStateChanged is a free log retrieval operation binding the contract event 0xeff3d4d215b42bf0960be9c6d5e05c22cba4df6627a3a523e2acee733b5854c8.
//
// Solidity: event RecoveryModeStateChanged(bool enabled)
func (_BalancerV2LinearPool *BalancerV2LinearPoolFilterer) FilterRecoveryModeStateChanged(opts *bind.FilterOpts) (*BalancerV2LinearPoolRecoveryModeStateChangedIterator, error) {

	logs, sub, err := _BalancerV2LinearPool.contract.FilterLogs(opts, "RecoveryModeStateChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV2LinearPoolRecoveryModeStateChangedIterator{contract: _BalancerV2LinearPool.contract, event: "RecoveryModeStateChanged", logs: logs, sub: sub}, nil
}

// WatchRecoveryModeStateChanged is a free log subscription operation binding the contract event 0xeff3d4d215b42bf0960be9c6d5e05c22cba4df6627a3a523e2acee733b5854c8.
//
// Solidity: event RecoveryModeStateChanged(bool enabled)
func (_BalancerV2LinearPool *BalancerV2LinearPoolFilterer) WatchRecoveryModeStateChanged(opts *bind.WatchOpts, sink chan<- *BalancerV2LinearPoolRecoveryModeStateChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV2LinearPool.contract.WatchLogs(opts, "RecoveryModeStateChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2LinearPoolRecoveryModeStateChanged)
				if err := _BalancerV2LinearPool.contract.UnpackLog(event, "RecoveryModeStateChanged", log); err != nil {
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

// ParseRecoveryModeStateChanged is a log parse operation binding the contract event 0xeff3d4d215b42bf0960be9c6d5e05c22cba4df6627a3a523e2acee733b5854c8.
//
// Solidity: event RecoveryModeStateChanged(bool enabled)
func (_BalancerV2LinearPool *BalancerV2LinearPoolFilterer) ParseRecoveryModeStateChanged(log types.Log) (*BalancerV2LinearPoolRecoveryModeStateChanged, error) {
	event := new(BalancerV2LinearPoolRecoveryModeStateChanged)
	if err := _BalancerV2LinearPool.contract.UnpackLog(event, "RecoveryModeStateChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2LinearPoolSwapFeePercentageChangedIterator is returned from FilterSwapFeePercentageChanged and is used to iterate over the raw logs and unpacked data for SwapFeePercentageChanged events raised by the BalancerV2LinearPool contract.
type BalancerV2LinearPoolSwapFeePercentageChangedIterator struct {
	Event *BalancerV2LinearPoolSwapFeePercentageChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV2LinearPoolSwapFeePercentageChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2LinearPoolSwapFeePercentageChanged)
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
		it.Event = new(BalancerV2LinearPoolSwapFeePercentageChanged)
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
func (it *BalancerV2LinearPoolSwapFeePercentageChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2LinearPoolSwapFeePercentageChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2LinearPoolSwapFeePercentageChanged represents a SwapFeePercentageChanged event raised by the BalancerV2LinearPool contract.
type BalancerV2LinearPoolSwapFeePercentageChanged struct {
	SwapFeePercentage *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterSwapFeePercentageChanged is a free log retrieval operation binding the contract event 0xa9ba3ffe0b6c366b81232caab38605a0699ad5398d6cce76f91ee809e322dafc.
//
// Solidity: event SwapFeePercentageChanged(uint256 swapFeePercentage)
func (_BalancerV2LinearPool *BalancerV2LinearPoolFilterer) FilterSwapFeePercentageChanged(opts *bind.FilterOpts) (*BalancerV2LinearPoolSwapFeePercentageChangedIterator, error) {

	logs, sub, err := _BalancerV2LinearPool.contract.FilterLogs(opts, "SwapFeePercentageChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV2LinearPoolSwapFeePercentageChangedIterator{contract: _BalancerV2LinearPool.contract, event: "SwapFeePercentageChanged", logs: logs, sub: sub}, nil
}

// WatchSwapFeePercentageChanged is a free log subscription operation binding the contract event 0xa9ba3ffe0b6c366b81232caab38605a0699ad5398d6cce76f91ee809e322dafc.
//
// Solidity: event SwapFeePercentageChanged(uint256 swapFeePercentage)
func (_BalancerV2LinearPool *BalancerV2LinearPoolFilterer) WatchSwapFeePercentageChanged(opts *bind.WatchOpts, sink chan<- *BalancerV2LinearPoolSwapFeePercentageChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV2LinearPool.contract.WatchLogs(opts, "SwapFeePercentageChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2LinearPoolSwapFeePercentageChanged)
				if err := _BalancerV2LinearPool.contract.UnpackLog(event, "SwapFeePercentageChanged", log); err != nil {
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

// ParseSwapFeePercentageChanged is a log parse operation binding the contract event 0xa9ba3ffe0b6c366b81232caab38605a0699ad5398d6cce76f91ee809e322dafc.
//
// Solidity: event SwapFeePercentageChanged(uint256 swapFeePercentage)
func (_BalancerV2LinearPool *BalancerV2LinearPoolFilterer) ParseSwapFeePercentageChanged(log types.Log) (*BalancerV2LinearPoolSwapFeePercentageChanged, error) {
	event := new(BalancerV2LinearPoolSwapFeePercentageChanged)
	if err := _BalancerV2LinearPool.contract.UnpackLog(event, "SwapFeePercentageChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2LinearPoolTargetsSetIterator is returned from FilterTargetsSet and is used to iterate over the raw logs and unpacked data for TargetsSet events raised by the BalancerV2LinearPool contract.
type BalancerV2LinearPoolTargetsSetIterator struct {
	Event *BalancerV2LinearPoolTargetsSet // Event containing the contract specifics and raw log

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
func (it *BalancerV2LinearPoolTargetsSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2LinearPoolTargetsSet)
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
		it.Event = new(BalancerV2LinearPoolTargetsSet)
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
func (it *BalancerV2LinearPoolTargetsSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2LinearPoolTargetsSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2LinearPoolTargetsSet represents a TargetsSet event raised by the BalancerV2LinearPool contract.
type BalancerV2LinearPoolTargetsSet struct {
	Token       common.Address
	LowerTarget *big.Int
	UpperTarget *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterTargetsSet is a free log retrieval operation binding the contract event 0xd0e27a0d0c2cb09280fa5e4487315455b32afcdcf012dc35b6ef2a0e3c4d1280.
//
// Solidity: event TargetsSet(address indexed token, uint256 lowerTarget, uint256 upperTarget)
func (_BalancerV2LinearPool *BalancerV2LinearPoolFilterer) FilterTargetsSet(opts *bind.FilterOpts, token []common.Address) (*BalancerV2LinearPoolTargetsSetIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _BalancerV2LinearPool.contract.FilterLogs(opts, "TargetsSet", tokenRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV2LinearPoolTargetsSetIterator{contract: _BalancerV2LinearPool.contract, event: "TargetsSet", logs: logs, sub: sub}, nil
}

// WatchTargetsSet is a free log subscription operation binding the contract event 0xd0e27a0d0c2cb09280fa5e4487315455b32afcdcf012dc35b6ef2a0e3c4d1280.
//
// Solidity: event TargetsSet(address indexed token, uint256 lowerTarget, uint256 upperTarget)
func (_BalancerV2LinearPool *BalancerV2LinearPoolFilterer) WatchTargetsSet(opts *bind.WatchOpts, sink chan<- *BalancerV2LinearPoolTargetsSet, token []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _BalancerV2LinearPool.contract.WatchLogs(opts, "TargetsSet", tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2LinearPoolTargetsSet)
				if err := _BalancerV2LinearPool.contract.UnpackLog(event, "TargetsSet", log); err != nil {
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

// ParseTargetsSet is a log parse operation binding the contract event 0xd0e27a0d0c2cb09280fa5e4487315455b32afcdcf012dc35b6ef2a0e3c4d1280.
//
// Solidity: event TargetsSet(address indexed token, uint256 lowerTarget, uint256 upperTarget)
func (_BalancerV2LinearPool *BalancerV2LinearPoolFilterer) ParseTargetsSet(log types.Log) (*BalancerV2LinearPoolTargetsSet, error) {
	event := new(BalancerV2LinearPoolTargetsSet)
	if err := _BalancerV2LinearPool.contract.UnpackLog(event, "TargetsSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2LinearPoolTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the BalancerV2LinearPool contract.
type BalancerV2LinearPoolTransferIterator struct {
	Event *BalancerV2LinearPoolTransfer // Event containing the contract specifics and raw log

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
func (it *BalancerV2LinearPoolTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2LinearPoolTransfer)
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
		it.Event = new(BalancerV2LinearPoolTransfer)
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
func (it *BalancerV2LinearPoolTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2LinearPoolTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2LinearPoolTransfer represents a Transfer event raised by the BalancerV2LinearPool contract.
type BalancerV2LinearPoolTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_BalancerV2LinearPool *BalancerV2LinearPoolFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*BalancerV2LinearPoolTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BalancerV2LinearPool.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV2LinearPoolTransferIterator{contract: _BalancerV2LinearPool.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_BalancerV2LinearPool *BalancerV2LinearPoolFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *BalancerV2LinearPoolTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BalancerV2LinearPool.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2LinearPoolTransfer)
				if err := _BalancerV2LinearPool.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_BalancerV2LinearPool *BalancerV2LinearPoolFilterer) ParseTransfer(log types.Log) (*BalancerV2LinearPoolTransfer, error) {
	event := new(BalancerV2LinearPoolTransfer)
	if err := _BalancerV2LinearPool.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
