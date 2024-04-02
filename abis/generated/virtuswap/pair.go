// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package virtuswap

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

// VirtualPoolModel is an auto generated low-level Go binding around an user-defined struct.
// type VirtualPoolModel struct {
// 	Fee         *big.Int
// 	Token0      common.Address
// 	Token1      common.Address
// 	Balance0    *big.Int
// 	Balance1    *big.Int
// 	CommonToken common.Address
// 	JkPair      common.Address
// 	IkPair      common.Address
// }

// VirtuSwapPairMetaData contains all meta data concerning the VirtuSwapPair contract.
var VirtuSwapPairMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"}],\"name\":\"AllowListChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_newBlocksDelay\",\"type\":\"uint256\"}],\"name\":\"BlocksDelayChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"totalSupply\",\"type\":\"uint256\"}],\"name\":\"Burn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint16\",\"name\":\"fee\",\"type\":\"uint16\"},{\"indexed\":false,\"internalType\":\"uint16\",\"name\":\"vFee\",\"type\":\"uint16\"}],\"name\":\"FeeChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lpTokens\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"poolLPTokens\",\"type\":\"uint256\"}],\"name\":\"Mint\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_newReserveRatioWarningThreshold\",\"type\":\"uint256\"}],\"name\":\"ReserveRatioWarningThresholdChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rRatio\",\"type\":\"uint256\"}],\"name\":\"ReserveSync\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newThreshold\",\"type\":\"uint256\"}],\"name\":\"ReserveThresholdChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"ikPool\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"SwapReserve\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"components\":[{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"balance0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"balance1\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"commonToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"jkPair\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ikPair\",\"type\":\"address\"}],\"indexed\":false,\"internalType\":\"structVirtualPoolModel\",\"name\":\"vPool\",\"type\":\"tuple\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"maxTradeAmount\",\"type\":\"uint256\"}],\"name\":\"TestEvent\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint112\",\"name\":\"balance0\",\"type\":\"uint112\"},{\"indexed\":false,\"internalType\":\"uint112\",\"name\":\"balance1\",\"type\":\"uint112\"}],\"name\":\"vSync\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"allowList\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"allowListLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"allowListMap\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"blocksDelay\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"burn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"calculateReserveRatio\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"rRatio\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"closed\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"subtractedValue\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"emergencyToggle\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"factory\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fee\",\"outputs\":[{\"internalType\":\"uint16\",\"name\":\"\",\"type\":\"uint16\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getBalances\",\"outputs\":[{\"internalType\":\"uint112\",\"name\":\"_balance0\",\"type\":\"uint112\"},{\"internalType\":\"uint112\",\"name\":\"_balance1\",\"type\":\"uint112\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTokens\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"_token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_token1\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lastSwapBlock\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"reserveToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"nativePool\",\"type\":\"address\"}],\"name\":\"liquidateReserve\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"maxReserveRatio\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pairBalance0\",\"outputs\":[{\"internalType\":\"uint112\",\"name\":\"\",\"type\":\"uint112\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pairBalance1\",\"outputs\":[{\"internalType\":\"uint112\",\"name\":\"\",\"type\":\"uint112\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reserveRatioFactor\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reserveRatioWarningThreshold\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"reserves\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"reservesBaseValue\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reservesBaseValueSum\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_allowList\",\"type\":\"address[]\"}],\"name\":\"setAllowList\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint128\",\"name\":\"_newBlocksDelay\",\"type\":\"uint128\"}],\"name\":\"setBlocksDelay\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"_fee\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"_vFee\",\"type\":\"uint16\"}],\"name\":\"setFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"threshold\",\"type\":\"uint256\"}],\"name\":\"setMaxReserveThreshold\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_reserveRatioWarningThreshold\",\"type\":\"uint256\"}],\"name\":\"setReserveRatioWarningThreshold\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swapNative\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_amountIn\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"ikPair\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"incentivesLimitPct\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swapNativeToReserve\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"_leftoverToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_leftoverAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"ikPair\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swapReserveToNative\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token0\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token1\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vFee\",\"outputs\":[{\"internalType\":\"uint16\",\"name\":\"\",\"type\":\"uint16\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// VirtuSwapPairABI is the input ABI used to generate the binding from.
// Deprecated: Use VirtuSwapPairMetaData.ABI instead.
var VirtuSwapPairABI = VirtuSwapPairMetaData.ABI

// VirtuSwapPair is an auto generated Go binding around an Ethereum contract.
type VirtuSwapPair struct {
	VirtuSwapPairCaller     // Read-only binding to the contract
	VirtuSwapPairTransactor // Write-only binding to the contract
	VirtuSwapPairFilterer   // Log filterer for contract events
}

// VirtuSwapPairCaller is an auto generated read-only Go binding around an Ethereum contract.
type VirtuSwapPairCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtuSwapPairTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VirtuSwapPairTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtuSwapPairFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VirtuSwapPairFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtuSwapPairSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VirtuSwapPairSession struct {
	Contract     *VirtuSwapPair    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VirtuSwapPairCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VirtuSwapPairCallerSession struct {
	Contract *VirtuSwapPairCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// VirtuSwapPairTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VirtuSwapPairTransactorSession struct {
	Contract     *VirtuSwapPairTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// VirtuSwapPairRaw is an auto generated low-level Go binding around an Ethereum contract.
type VirtuSwapPairRaw struct {
	Contract *VirtuSwapPair // Generic contract binding to access the raw methods on
}

// VirtuSwapPairCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VirtuSwapPairCallerRaw struct {
	Contract *VirtuSwapPairCaller // Generic read-only contract binding to access the raw methods on
}

// VirtuSwapPairTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VirtuSwapPairTransactorRaw struct {
	Contract *VirtuSwapPairTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVirtuSwapPair creates a new instance of VirtuSwapPair, bound to a specific deployed contract.
func NewVirtuSwapPair(address common.Address, backend bind.ContractBackend) (*VirtuSwapPair, error) {
	contract, err := bindVirtuSwapPair(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VirtuSwapPair{VirtuSwapPairCaller: VirtuSwapPairCaller{contract: contract}, VirtuSwapPairTransactor: VirtuSwapPairTransactor{contract: contract}, VirtuSwapPairFilterer: VirtuSwapPairFilterer{contract: contract}}, nil
}

// NewVirtuSwapPairCaller creates a new read-only instance of VirtuSwapPair, bound to a specific deployed contract.
func NewVirtuSwapPairCaller(address common.Address, caller bind.ContractCaller) (*VirtuSwapPairCaller, error) {
	contract, err := bindVirtuSwapPair(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VirtuSwapPairCaller{contract: contract}, nil
}

// NewVirtuSwapPairTransactor creates a new write-only instance of VirtuSwapPair, bound to a specific deployed contract.
func NewVirtuSwapPairTransactor(address common.Address, transactor bind.ContractTransactor) (*VirtuSwapPairTransactor, error) {
	contract, err := bindVirtuSwapPair(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VirtuSwapPairTransactor{contract: contract}, nil
}

// NewVirtuSwapPairFilterer creates a new log filterer instance of VirtuSwapPair, bound to a specific deployed contract.
func NewVirtuSwapPairFilterer(address common.Address, filterer bind.ContractFilterer) (*VirtuSwapPairFilterer, error) {
	contract, err := bindVirtuSwapPair(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VirtuSwapPairFilterer{contract: contract}, nil
}

// bindVirtuSwapPair binds a generic wrapper to an already deployed contract.
func bindVirtuSwapPair(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VirtuSwapPairMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VirtuSwapPair *VirtuSwapPairRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VirtuSwapPair.Contract.VirtuSwapPairCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VirtuSwapPair *VirtuSwapPairRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.VirtuSwapPairTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VirtuSwapPair *VirtuSwapPairRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.VirtuSwapPairTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VirtuSwapPair *VirtuSwapPairCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VirtuSwapPair.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VirtuSwapPair *VirtuSwapPairTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VirtuSwapPair *VirtuSwapPairTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.contract.Transact(opts, method, params...)
}

// AllowList is a free data retrieval call binding the contract method 0x62a6d197.
//
// Solidity: function allowList(uint256 ) view returns(address)
func (_VirtuSwapPair *VirtuSwapPairCaller) AllowList(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "allowList", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AllowList is a free data retrieval call binding the contract method 0x62a6d197.
//
// Solidity: function allowList(uint256 ) view returns(address)
func (_VirtuSwapPair *VirtuSwapPairSession) AllowList(arg0 *big.Int) (common.Address, error) {
	return _VirtuSwapPair.Contract.AllowList(&_VirtuSwapPair.CallOpts, arg0)
}

// AllowList is a free data retrieval call binding the contract method 0x62a6d197.
//
// Solidity: function allowList(uint256 ) view returns(address)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) AllowList(arg0 *big.Int) (common.Address, error) {
	return _VirtuSwapPair.Contract.AllowList(&_VirtuSwapPair.CallOpts, arg0)
}

// AllowListLength is a free data retrieval call binding the contract method 0xd832b87a.
//
// Solidity: function allowListLength() view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairCaller) AllowListLength(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "allowListLength")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AllowListLength is a free data retrieval call binding the contract method 0xd832b87a.
//
// Solidity: function allowListLength() view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairSession) AllowListLength() (*big.Int, error) {
	return _VirtuSwapPair.Contract.AllowListLength(&_VirtuSwapPair.CallOpts)
}

// AllowListLength is a free data retrieval call binding the contract method 0xd832b87a.
//
// Solidity: function allowListLength() view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) AllowListLength() (*big.Int, error) {
	return _VirtuSwapPair.Contract.AllowListLength(&_VirtuSwapPair.CallOpts)
}

// AllowListMap is a free data retrieval call binding the contract method 0xba81c385.
//
// Solidity: function allowListMap(address ) view returns(bool)
func (_VirtuSwapPair *VirtuSwapPairCaller) AllowListMap(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "allowListMap", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// AllowListMap is a free data retrieval call binding the contract method 0xba81c385.
//
// Solidity: function allowListMap(address ) view returns(bool)
func (_VirtuSwapPair *VirtuSwapPairSession) AllowListMap(arg0 common.Address) (bool, error) {
	return _VirtuSwapPair.Contract.AllowListMap(&_VirtuSwapPair.CallOpts, arg0)
}

// AllowListMap is a free data retrieval call binding the contract method 0xba81c385.
//
// Solidity: function allowListMap(address ) view returns(bool)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) AllowListMap(arg0 common.Address) (bool, error) {
	return _VirtuSwapPair.Contract.AllowListMap(&_VirtuSwapPair.CallOpts, arg0)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _VirtuSwapPair.Contract.Allowance(&_VirtuSwapPair.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _VirtuSwapPair.Contract.Allowance(&_VirtuSwapPair.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _VirtuSwapPair.Contract.BalanceOf(&_VirtuSwapPair.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _VirtuSwapPair.Contract.BalanceOf(&_VirtuSwapPair.CallOpts, account)
}

// BlocksDelay is a free data retrieval call binding the contract method 0x8a689784.
//
// Solidity: function blocksDelay() view returns(uint128)
func (_VirtuSwapPair *VirtuSwapPairCaller) BlocksDelay(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "blocksDelay")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BlocksDelay is a free data retrieval call binding the contract method 0x8a689784.
//
// Solidity: function blocksDelay() view returns(uint128)
func (_VirtuSwapPair *VirtuSwapPairSession) BlocksDelay() (*big.Int, error) {
	return _VirtuSwapPair.Contract.BlocksDelay(&_VirtuSwapPair.CallOpts)
}

// BlocksDelay is a free data retrieval call binding the contract method 0x8a689784.
//
// Solidity: function blocksDelay() view returns(uint128)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) BlocksDelay() (*big.Int, error) {
	return _VirtuSwapPair.Contract.BlocksDelay(&_VirtuSwapPair.CallOpts)
}

// CalculateReserveRatio is a free data retrieval call binding the contract method 0x4617a937.
//
// Solidity: function calculateReserveRatio() view returns(uint256 rRatio)
func (_VirtuSwapPair *VirtuSwapPairCaller) CalculateReserveRatio(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "calculateReserveRatio")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CalculateReserveRatio is a free data retrieval call binding the contract method 0x4617a937.
//
// Solidity: function calculateReserveRatio() view returns(uint256 rRatio)
func (_VirtuSwapPair *VirtuSwapPairSession) CalculateReserveRatio() (*big.Int, error) {
	return _VirtuSwapPair.Contract.CalculateReserveRatio(&_VirtuSwapPair.CallOpts)
}

// CalculateReserveRatio is a free data retrieval call binding the contract method 0x4617a937.
//
// Solidity: function calculateReserveRatio() view returns(uint256 rRatio)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) CalculateReserveRatio() (*big.Int, error) {
	return _VirtuSwapPair.Contract.CalculateReserveRatio(&_VirtuSwapPair.CallOpts)
}

// Closed is a free data retrieval call binding the contract method 0x597e1fb5.
//
// Solidity: function closed() view returns(bool)
func (_VirtuSwapPair *VirtuSwapPairCaller) Closed(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "closed")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Closed is a free data retrieval call binding the contract method 0x597e1fb5.
//
// Solidity: function closed() view returns(bool)
func (_VirtuSwapPair *VirtuSwapPairSession) Closed() (bool, error) {
	return _VirtuSwapPair.Contract.Closed(&_VirtuSwapPair.CallOpts)
}

// Closed is a free data retrieval call binding the contract method 0x597e1fb5.
//
// Solidity: function closed() view returns(bool)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) Closed() (bool, error) {
	return _VirtuSwapPair.Contract.Closed(&_VirtuSwapPair.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_VirtuSwapPair *VirtuSwapPairCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_VirtuSwapPair *VirtuSwapPairSession) Decimals() (uint8, error) {
	return _VirtuSwapPair.Contract.Decimals(&_VirtuSwapPair.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) Decimals() (uint8, error) {
	return _VirtuSwapPair.Contract.Decimals(&_VirtuSwapPair.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_VirtuSwapPair *VirtuSwapPairCaller) Factory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "factory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_VirtuSwapPair *VirtuSwapPairSession) Factory() (common.Address, error) {
	return _VirtuSwapPair.Contract.Factory(&_VirtuSwapPair.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) Factory() (common.Address, error) {
	return _VirtuSwapPair.Contract.Factory(&_VirtuSwapPair.CallOpts)
}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint16)
func (_VirtuSwapPair *VirtuSwapPairCaller) Fee(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "fee")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint16)
func (_VirtuSwapPair *VirtuSwapPairSession) Fee() (uint16, error) {
	return _VirtuSwapPair.Contract.Fee(&_VirtuSwapPair.CallOpts)
}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint16)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) Fee() (uint16, error) {
	return _VirtuSwapPair.Contract.Fee(&_VirtuSwapPair.CallOpts)
}

// GetBalances is a free data retrieval call binding the contract method 0x00113e08.
//
// Solidity: function getBalances() view returns(uint112 _balance0, uint112 _balance1)
func (_VirtuSwapPair *VirtuSwapPairCaller) GetBalances(opts *bind.CallOpts) (struct {
	Balance0 *big.Int
	Balance1 *big.Int
}, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "getBalances")

	outstruct := new(struct {
		Balance0 *big.Int
		Balance1 *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Balance0 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Balance1 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetBalances is a free data retrieval call binding the contract method 0x00113e08.
//
// Solidity: function getBalances() view returns(uint112 _balance0, uint112 _balance1)
func (_VirtuSwapPair *VirtuSwapPairSession) GetBalances() (struct {
	Balance0 *big.Int
	Balance1 *big.Int
}, error) {
	return _VirtuSwapPair.Contract.GetBalances(&_VirtuSwapPair.CallOpts)
}

// GetBalances is a free data retrieval call binding the contract method 0x00113e08.
//
// Solidity: function getBalances() view returns(uint112 _balance0, uint112 _balance1)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) GetBalances() (struct {
	Balance0 *big.Int
	Balance1 *big.Int
}, error) {
	return _VirtuSwapPair.Contract.GetBalances(&_VirtuSwapPair.CallOpts)
}

// GetTokens is a free data retrieval call binding the contract method 0xaa6ca808.
//
// Solidity: function getTokens() view returns(address _token0, address _token1)
func (_VirtuSwapPair *VirtuSwapPairCaller) GetTokens(opts *bind.CallOpts) (struct {
	Token0 common.Address
	Token1 common.Address
}, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "getTokens")

	outstruct := new(struct {
		Token0 common.Address
		Token1 common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Token0 = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Token1 = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// GetTokens is a free data retrieval call binding the contract method 0xaa6ca808.
//
// Solidity: function getTokens() view returns(address _token0, address _token1)
func (_VirtuSwapPair *VirtuSwapPairSession) GetTokens() (struct {
	Token0 common.Address
	Token1 common.Address
}, error) {
	return _VirtuSwapPair.Contract.GetTokens(&_VirtuSwapPair.CallOpts)
}

// GetTokens is a free data retrieval call binding the contract method 0xaa6ca808.
//
// Solidity: function getTokens() view returns(address _token0, address _token1)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) GetTokens() (struct {
	Token0 common.Address
	Token1 common.Address
}, error) {
	return _VirtuSwapPair.Contract.GetTokens(&_VirtuSwapPair.CallOpts)
}

// LastSwapBlock is a free data retrieval call binding the contract method 0x591f09eb.
//
// Solidity: function lastSwapBlock() view returns(uint128)
func (_VirtuSwapPair *VirtuSwapPairCaller) LastSwapBlock(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "lastSwapBlock")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LastSwapBlock is a free data retrieval call binding the contract method 0x591f09eb.
//
// Solidity: function lastSwapBlock() view returns(uint128)
func (_VirtuSwapPair *VirtuSwapPairSession) LastSwapBlock() (*big.Int, error) {
	return _VirtuSwapPair.Contract.LastSwapBlock(&_VirtuSwapPair.CallOpts)
}

// LastSwapBlock is a free data retrieval call binding the contract method 0x591f09eb.
//
// Solidity: function lastSwapBlock() view returns(uint128)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) LastSwapBlock() (*big.Int, error) {
	return _VirtuSwapPair.Contract.LastSwapBlock(&_VirtuSwapPair.CallOpts)
}

// MaxReserveRatio is a free data retrieval call binding the contract method 0x268c74e4.
//
// Solidity: function maxReserveRatio() view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairCaller) MaxReserveRatio(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "maxReserveRatio")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxReserveRatio is a free data retrieval call binding the contract method 0x268c74e4.
//
// Solidity: function maxReserveRatio() view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairSession) MaxReserveRatio() (*big.Int, error) {
	return _VirtuSwapPair.Contract.MaxReserveRatio(&_VirtuSwapPair.CallOpts)
}

// MaxReserveRatio is a free data retrieval call binding the contract method 0x268c74e4.
//
// Solidity: function maxReserveRatio() view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) MaxReserveRatio() (*big.Int, error) {
	return _VirtuSwapPair.Contract.MaxReserveRatio(&_VirtuSwapPair.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_VirtuSwapPair *VirtuSwapPairCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_VirtuSwapPair *VirtuSwapPairSession) Name() (string, error) {
	return _VirtuSwapPair.Contract.Name(&_VirtuSwapPair.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) Name() (string, error) {
	return _VirtuSwapPair.Contract.Name(&_VirtuSwapPair.CallOpts)
}

// PairBalance0 is a free data retrieval call binding the contract method 0xda33b3df.
//
// Solidity: function pairBalance0() view returns(uint112)
func (_VirtuSwapPair *VirtuSwapPairCaller) PairBalance0(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "pairBalance0")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PairBalance0 is a free data retrieval call binding the contract method 0xda33b3df.
//
// Solidity: function pairBalance0() view returns(uint112)
func (_VirtuSwapPair *VirtuSwapPairSession) PairBalance0() (*big.Int, error) {
	return _VirtuSwapPair.Contract.PairBalance0(&_VirtuSwapPair.CallOpts)
}

// PairBalance0 is a free data retrieval call binding the contract method 0xda33b3df.
//
// Solidity: function pairBalance0() view returns(uint112)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) PairBalance0() (*big.Int, error) {
	return _VirtuSwapPair.Contract.PairBalance0(&_VirtuSwapPair.CallOpts)
}

// PairBalance1 is a free data retrieval call binding the contract method 0x64be513f.
//
// Solidity: function pairBalance1() view returns(uint112)
func (_VirtuSwapPair *VirtuSwapPairCaller) PairBalance1(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "pairBalance1")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PairBalance1 is a free data retrieval call binding the contract method 0x64be513f.
//
// Solidity: function pairBalance1() view returns(uint112)
func (_VirtuSwapPair *VirtuSwapPairSession) PairBalance1() (*big.Int, error) {
	return _VirtuSwapPair.Contract.PairBalance1(&_VirtuSwapPair.CallOpts)
}

// PairBalance1 is a free data retrieval call binding the contract method 0x64be513f.
//
// Solidity: function pairBalance1() view returns(uint112)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) PairBalance1() (*big.Int, error) {
	return _VirtuSwapPair.Contract.PairBalance1(&_VirtuSwapPair.CallOpts)
}

// ReserveRatioFactor is a free data retrieval call binding the contract method 0xd5d7b44b.
//
// Solidity: function reserveRatioFactor() pure returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairCaller) ReserveRatioFactor(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "reserveRatioFactor")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ReserveRatioFactor is a free data retrieval call binding the contract method 0xd5d7b44b.
//
// Solidity: function reserveRatioFactor() pure returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairSession) ReserveRatioFactor() (*big.Int, error) {
	return _VirtuSwapPair.Contract.ReserveRatioFactor(&_VirtuSwapPair.CallOpts)
}

// ReserveRatioFactor is a free data retrieval call binding the contract method 0xd5d7b44b.
//
// Solidity: function reserveRatioFactor() pure returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) ReserveRatioFactor() (*big.Int, error) {
	return _VirtuSwapPair.Contract.ReserveRatioFactor(&_VirtuSwapPair.CallOpts)
}

// ReserveRatioWarningThreshold is a free data retrieval call binding the contract method 0x8858c753.
//
// Solidity: function reserveRatioWarningThreshold() view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairCaller) ReserveRatioWarningThreshold(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "reserveRatioWarningThreshold")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ReserveRatioWarningThreshold is a free data retrieval call binding the contract method 0x8858c753.
//
// Solidity: function reserveRatioWarningThreshold() view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairSession) ReserveRatioWarningThreshold() (*big.Int, error) {
	return _VirtuSwapPair.Contract.ReserveRatioWarningThreshold(&_VirtuSwapPair.CallOpts)
}

// ReserveRatioWarningThreshold is a free data retrieval call binding the contract method 0x8858c753.
//
// Solidity: function reserveRatioWarningThreshold() view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) ReserveRatioWarningThreshold() (*big.Int, error) {
	return _VirtuSwapPair.Contract.ReserveRatioWarningThreshold(&_VirtuSwapPair.CallOpts)
}

// Reserves is a free data retrieval call binding the contract method 0xd66bd524.
//
// Solidity: function reserves(address ) view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairCaller) Reserves(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "reserves", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Reserves is a free data retrieval call binding the contract method 0xd66bd524.
//
// Solidity: function reserves(address ) view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairSession) Reserves(arg0 common.Address) (*big.Int, error) {
	return _VirtuSwapPair.Contract.Reserves(&_VirtuSwapPair.CallOpts, arg0)
}

// Reserves is a free data retrieval call binding the contract method 0xd66bd524.
//
// Solidity: function reserves(address ) view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) Reserves(arg0 common.Address) (*big.Int, error) {
	return _VirtuSwapPair.Contract.Reserves(&_VirtuSwapPair.CallOpts, arg0)
}

// ReservesBaseValue is a free data retrieval call binding the contract method 0x77c6a715.
//
// Solidity: function reservesBaseValue(address ) view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairCaller) ReservesBaseValue(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "reservesBaseValue", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ReservesBaseValue is a free data retrieval call binding the contract method 0x77c6a715.
//
// Solidity: function reservesBaseValue(address ) view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairSession) ReservesBaseValue(arg0 common.Address) (*big.Int, error) {
	return _VirtuSwapPair.Contract.ReservesBaseValue(&_VirtuSwapPair.CallOpts, arg0)
}

// ReservesBaseValue is a free data retrieval call binding the contract method 0x77c6a715.
//
// Solidity: function reservesBaseValue(address ) view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) ReservesBaseValue(arg0 common.Address) (*big.Int, error) {
	return _VirtuSwapPair.Contract.ReservesBaseValue(&_VirtuSwapPair.CallOpts, arg0)
}

// ReservesBaseValueSum is a free data retrieval call binding the contract method 0x9860691c.
//
// Solidity: function reservesBaseValueSum() view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairCaller) ReservesBaseValueSum(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "reservesBaseValueSum")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ReservesBaseValueSum is a free data retrieval call binding the contract method 0x9860691c.
//
// Solidity: function reservesBaseValueSum() view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairSession) ReservesBaseValueSum() (*big.Int, error) {
	return _VirtuSwapPair.Contract.ReservesBaseValueSum(&_VirtuSwapPair.CallOpts)
}

// ReservesBaseValueSum is a free data retrieval call binding the contract method 0x9860691c.
//
// Solidity: function reservesBaseValueSum() view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) ReservesBaseValueSum() (*big.Int, error) {
	return _VirtuSwapPair.Contract.ReservesBaseValueSum(&_VirtuSwapPair.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_VirtuSwapPair *VirtuSwapPairCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_VirtuSwapPair *VirtuSwapPairSession) Symbol() (string, error) {
	return _VirtuSwapPair.Contract.Symbol(&_VirtuSwapPair.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) Symbol() (string, error) {
	return _VirtuSwapPair.Contract.Symbol(&_VirtuSwapPair.CallOpts)
}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_VirtuSwapPair *VirtuSwapPairCaller) Token0(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "token0")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_VirtuSwapPair *VirtuSwapPairSession) Token0() (common.Address, error) {
	return _VirtuSwapPair.Contract.Token0(&_VirtuSwapPair.CallOpts)
}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) Token0() (common.Address, error) {
	return _VirtuSwapPair.Contract.Token0(&_VirtuSwapPair.CallOpts)
}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_VirtuSwapPair *VirtuSwapPairCaller) Token1(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "token1")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_VirtuSwapPair *VirtuSwapPairSession) Token1() (common.Address, error) {
	return _VirtuSwapPair.Contract.Token1(&_VirtuSwapPair.CallOpts)
}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) Token1() (common.Address, error) {
	return _VirtuSwapPair.Contract.Token1(&_VirtuSwapPair.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairSession) TotalSupply() (*big.Int, error) {
	return _VirtuSwapPair.Contract.TotalSupply(&_VirtuSwapPair.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) TotalSupply() (*big.Int, error) {
	return _VirtuSwapPair.Contract.TotalSupply(&_VirtuSwapPair.CallOpts)
}

// VFee is a free data retrieval call binding the contract method 0x4e44c32e.
//
// Solidity: function vFee() view returns(uint16)
func (_VirtuSwapPair *VirtuSwapPairCaller) VFee(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _VirtuSwapPair.contract.Call(opts, &out, "vFee")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// VFee is a free data retrieval call binding the contract method 0x4e44c32e.
//
// Solidity: function vFee() view returns(uint16)
func (_VirtuSwapPair *VirtuSwapPairSession) VFee() (uint16, error) {
	return _VirtuSwapPair.Contract.VFee(&_VirtuSwapPair.CallOpts)
}

// VFee is a free data retrieval call binding the contract method 0x4e44c32e.
//
// Solidity: function vFee() view returns(uint16)
func (_VirtuSwapPair *VirtuSwapPairCallerSession) VFee() (uint16, error) {
	return _VirtuSwapPair.Contract.VFee(&_VirtuSwapPair.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_VirtuSwapPair *VirtuSwapPairTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_VirtuSwapPair *VirtuSwapPairSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.Approve(&_VirtuSwapPair.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_VirtuSwapPair *VirtuSwapPairTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.Approve(&_VirtuSwapPair.TransactOpts, spender, amount)
}

// Burn is a paid mutator transaction binding the contract method 0x89afcb44.
//
// Solidity: function burn(address to) returns(uint256 amount0, uint256 amount1)
func (_VirtuSwapPair *VirtuSwapPairTransactor) Burn(opts *bind.TransactOpts, to common.Address) (*types.Transaction, error) {
	return _VirtuSwapPair.contract.Transact(opts, "burn", to)
}

// Burn is a paid mutator transaction binding the contract method 0x89afcb44.
//
// Solidity: function burn(address to) returns(uint256 amount0, uint256 amount1)
func (_VirtuSwapPair *VirtuSwapPairSession) Burn(to common.Address) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.Burn(&_VirtuSwapPair.TransactOpts, to)
}

// Burn is a paid mutator transaction binding the contract method 0x89afcb44.
//
// Solidity: function burn(address to) returns(uint256 amount0, uint256 amount1)
func (_VirtuSwapPair *VirtuSwapPairTransactorSession) Burn(to common.Address) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.Burn(&_VirtuSwapPair.TransactOpts, to)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_VirtuSwapPair *VirtuSwapPairTransactor) DecreaseAllowance(opts *bind.TransactOpts, spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.contract.Transact(opts, "decreaseAllowance", spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_VirtuSwapPair *VirtuSwapPairSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.DecreaseAllowance(&_VirtuSwapPair.TransactOpts, spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_VirtuSwapPair *VirtuSwapPairTransactorSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.DecreaseAllowance(&_VirtuSwapPair.TransactOpts, spender, subtractedValue)
}

// EmergencyToggle is a paid mutator transaction binding the contract method 0x00a53598.
//
// Solidity: function emergencyToggle() returns()
func (_VirtuSwapPair *VirtuSwapPairTransactor) EmergencyToggle(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtuSwapPair.contract.Transact(opts, "emergencyToggle")
}

// EmergencyToggle is a paid mutator transaction binding the contract method 0x00a53598.
//
// Solidity: function emergencyToggle() returns()
func (_VirtuSwapPair *VirtuSwapPairSession) EmergencyToggle() (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.EmergencyToggle(&_VirtuSwapPair.TransactOpts)
}

// EmergencyToggle is a paid mutator transaction binding the contract method 0x00a53598.
//
// Solidity: function emergencyToggle() returns()
func (_VirtuSwapPair *VirtuSwapPairTransactorSession) EmergencyToggle() (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.EmergencyToggle(&_VirtuSwapPair.TransactOpts)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_VirtuSwapPair *VirtuSwapPairTransactor) IncreaseAllowance(opts *bind.TransactOpts, spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.contract.Transact(opts, "increaseAllowance", spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_VirtuSwapPair *VirtuSwapPairSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.IncreaseAllowance(&_VirtuSwapPair.TransactOpts, spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_VirtuSwapPair *VirtuSwapPairTransactorSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.IncreaseAllowance(&_VirtuSwapPair.TransactOpts, spender, addedValue)
}

// LiquidateReserve is a paid mutator transaction binding the contract method 0xb5093541.
//
// Solidity: function liquidateReserve(address reserveToken, address nativePool) returns()
func (_VirtuSwapPair *VirtuSwapPairTransactor) LiquidateReserve(opts *bind.TransactOpts, reserveToken common.Address, nativePool common.Address) (*types.Transaction, error) {
	return _VirtuSwapPair.contract.Transact(opts, "liquidateReserve", reserveToken, nativePool)
}

// LiquidateReserve is a paid mutator transaction binding the contract method 0xb5093541.
//
// Solidity: function liquidateReserve(address reserveToken, address nativePool) returns()
func (_VirtuSwapPair *VirtuSwapPairSession) LiquidateReserve(reserveToken common.Address, nativePool common.Address) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.LiquidateReserve(&_VirtuSwapPair.TransactOpts, reserveToken, nativePool)
}

// LiquidateReserve is a paid mutator transaction binding the contract method 0xb5093541.
//
// Solidity: function liquidateReserve(address reserveToken, address nativePool) returns()
func (_VirtuSwapPair *VirtuSwapPairTransactorSession) LiquidateReserve(reserveToken common.Address, nativePool common.Address) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.LiquidateReserve(&_VirtuSwapPair.TransactOpts, reserveToken, nativePool)
}

// Mint is a paid mutator transaction binding the contract method 0x6a627842.
//
// Solidity: function mint(address to) returns(uint256 liquidity)
func (_VirtuSwapPair *VirtuSwapPairTransactor) Mint(opts *bind.TransactOpts, to common.Address) (*types.Transaction, error) {
	return _VirtuSwapPair.contract.Transact(opts, "mint", to)
}

// Mint is a paid mutator transaction binding the contract method 0x6a627842.
//
// Solidity: function mint(address to) returns(uint256 liquidity)
func (_VirtuSwapPair *VirtuSwapPairSession) Mint(to common.Address) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.Mint(&_VirtuSwapPair.TransactOpts, to)
}

// Mint is a paid mutator transaction binding the contract method 0x6a627842.
//
// Solidity: function mint(address to) returns(uint256 liquidity)
func (_VirtuSwapPair *VirtuSwapPairTransactorSession) Mint(to common.Address) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.Mint(&_VirtuSwapPair.TransactOpts, to)
}

// SetAllowList is a paid mutator transaction binding the contract method 0x6447c35d.
//
// Solidity: function setAllowList(address[] _allowList) returns()
func (_VirtuSwapPair *VirtuSwapPairTransactor) SetAllowList(opts *bind.TransactOpts, _allowList []common.Address) (*types.Transaction, error) {
	return _VirtuSwapPair.contract.Transact(opts, "setAllowList", _allowList)
}

// SetAllowList is a paid mutator transaction binding the contract method 0x6447c35d.
//
// Solidity: function setAllowList(address[] _allowList) returns()
func (_VirtuSwapPair *VirtuSwapPairSession) SetAllowList(_allowList []common.Address) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.SetAllowList(&_VirtuSwapPair.TransactOpts, _allowList)
}

// SetAllowList is a paid mutator transaction binding the contract method 0x6447c35d.
//
// Solidity: function setAllowList(address[] _allowList) returns()
func (_VirtuSwapPair *VirtuSwapPairTransactorSession) SetAllowList(_allowList []common.Address) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.SetAllowList(&_VirtuSwapPair.TransactOpts, _allowList)
}

// SetBlocksDelay is a paid mutator transaction binding the contract method 0x11d14c6b.
//
// Solidity: function setBlocksDelay(uint128 _newBlocksDelay) returns()
func (_VirtuSwapPair *VirtuSwapPairTransactor) SetBlocksDelay(opts *bind.TransactOpts, _newBlocksDelay *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.contract.Transact(opts, "setBlocksDelay", _newBlocksDelay)
}

// SetBlocksDelay is a paid mutator transaction binding the contract method 0x11d14c6b.
//
// Solidity: function setBlocksDelay(uint128 _newBlocksDelay) returns()
func (_VirtuSwapPair *VirtuSwapPairSession) SetBlocksDelay(_newBlocksDelay *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.SetBlocksDelay(&_VirtuSwapPair.TransactOpts, _newBlocksDelay)
}

// SetBlocksDelay is a paid mutator transaction binding the contract method 0x11d14c6b.
//
// Solidity: function setBlocksDelay(uint128 _newBlocksDelay) returns()
func (_VirtuSwapPair *VirtuSwapPairTransactorSession) SetBlocksDelay(_newBlocksDelay *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.SetBlocksDelay(&_VirtuSwapPair.TransactOpts, _newBlocksDelay)
}

// SetFee is a paid mutator transaction binding the contract method 0x99b64de1.
//
// Solidity: function setFee(uint16 _fee, uint16 _vFee) returns()
func (_VirtuSwapPair *VirtuSwapPairTransactor) SetFee(opts *bind.TransactOpts, _fee uint16, _vFee uint16) (*types.Transaction, error) {
	return _VirtuSwapPair.contract.Transact(opts, "setFee", _fee, _vFee)
}

// SetFee is a paid mutator transaction binding the contract method 0x99b64de1.
//
// Solidity: function setFee(uint16 _fee, uint16 _vFee) returns()
func (_VirtuSwapPair *VirtuSwapPairSession) SetFee(_fee uint16, _vFee uint16) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.SetFee(&_VirtuSwapPair.TransactOpts, _fee, _vFee)
}

// SetFee is a paid mutator transaction binding the contract method 0x99b64de1.
//
// Solidity: function setFee(uint16 _fee, uint16 _vFee) returns()
func (_VirtuSwapPair *VirtuSwapPairTransactorSession) SetFee(_fee uint16, _vFee uint16) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.SetFee(&_VirtuSwapPair.TransactOpts, _fee, _vFee)
}

// SetMaxReserveThreshold is a paid mutator transaction binding the contract method 0xa66395e6.
//
// Solidity: function setMaxReserveThreshold(uint256 threshold) returns()
func (_VirtuSwapPair *VirtuSwapPairTransactor) SetMaxReserveThreshold(opts *bind.TransactOpts, threshold *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.contract.Transact(opts, "setMaxReserveThreshold", threshold)
}

// SetMaxReserveThreshold is a paid mutator transaction binding the contract method 0xa66395e6.
//
// Solidity: function setMaxReserveThreshold(uint256 threshold) returns()
func (_VirtuSwapPair *VirtuSwapPairSession) SetMaxReserveThreshold(threshold *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.SetMaxReserveThreshold(&_VirtuSwapPair.TransactOpts, threshold)
}

// SetMaxReserveThreshold is a paid mutator transaction binding the contract method 0xa66395e6.
//
// Solidity: function setMaxReserveThreshold(uint256 threshold) returns()
func (_VirtuSwapPair *VirtuSwapPairTransactorSession) SetMaxReserveThreshold(threshold *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.SetMaxReserveThreshold(&_VirtuSwapPair.TransactOpts, threshold)
}

// SetReserveRatioWarningThreshold is a paid mutator transaction binding the contract method 0x63f19ea1.
//
// Solidity: function setReserveRatioWarningThreshold(uint256 _reserveRatioWarningThreshold) returns()
func (_VirtuSwapPair *VirtuSwapPairTransactor) SetReserveRatioWarningThreshold(opts *bind.TransactOpts, _reserveRatioWarningThreshold *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.contract.Transact(opts, "setReserveRatioWarningThreshold", _reserveRatioWarningThreshold)
}

// SetReserveRatioWarningThreshold is a paid mutator transaction binding the contract method 0x63f19ea1.
//
// Solidity: function setReserveRatioWarningThreshold(uint256 _reserveRatioWarningThreshold) returns()
func (_VirtuSwapPair *VirtuSwapPairSession) SetReserveRatioWarningThreshold(_reserveRatioWarningThreshold *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.SetReserveRatioWarningThreshold(&_VirtuSwapPair.TransactOpts, _reserveRatioWarningThreshold)
}

// SetReserveRatioWarningThreshold is a paid mutator transaction binding the contract method 0x63f19ea1.
//
// Solidity: function setReserveRatioWarningThreshold(uint256 _reserveRatioWarningThreshold) returns()
func (_VirtuSwapPair *VirtuSwapPairTransactorSession) SetReserveRatioWarningThreshold(_reserveRatioWarningThreshold *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.SetReserveRatioWarningThreshold(&_VirtuSwapPair.TransactOpts, _reserveRatioWarningThreshold)
}

// SwapNative is a paid mutator transaction binding the contract method 0xe9dcafaa.
//
// Solidity: function swapNative(uint256 amountOut, address tokenOut, address to, bytes data) returns(uint256 _amountIn)
func (_VirtuSwapPair *VirtuSwapPairTransactor) SwapNative(opts *bind.TransactOpts, amountOut *big.Int, tokenOut common.Address, to common.Address, data []byte) (*types.Transaction, error) {
	return _VirtuSwapPair.contract.Transact(opts, "swapNative", amountOut, tokenOut, to, data)
}

// SwapNative is a paid mutator transaction binding the contract method 0xe9dcafaa.
//
// Solidity: function swapNative(uint256 amountOut, address tokenOut, address to, bytes data) returns(uint256 _amountIn)
func (_VirtuSwapPair *VirtuSwapPairSession) SwapNative(amountOut *big.Int, tokenOut common.Address, to common.Address, data []byte) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.SwapNative(&_VirtuSwapPair.TransactOpts, amountOut, tokenOut, to, data)
}

// SwapNative is a paid mutator transaction binding the contract method 0xe9dcafaa.
//
// Solidity: function swapNative(uint256 amountOut, address tokenOut, address to, bytes data) returns(uint256 _amountIn)
func (_VirtuSwapPair *VirtuSwapPairTransactorSession) SwapNative(amountOut *big.Int, tokenOut common.Address, to common.Address, data []byte) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.SwapNative(&_VirtuSwapPair.TransactOpts, amountOut, tokenOut, to, data)
}

// SwapNativeToReserve is a paid mutator transaction binding the contract method 0x2a635b4e.
//
// Solidity: function swapNativeToReserve(uint256 amountOut, address ikPair, address to, uint256 incentivesLimitPct, bytes data) returns(address _leftoverToken, uint256 _leftoverAmount)
func (_VirtuSwapPair *VirtuSwapPairTransactor) SwapNativeToReserve(opts *bind.TransactOpts, amountOut *big.Int, ikPair common.Address, to common.Address, incentivesLimitPct *big.Int, data []byte) (*types.Transaction, error) {
	return _VirtuSwapPair.contract.Transact(opts, "swapNativeToReserve", amountOut, ikPair, to, incentivesLimitPct, data)
}

// SwapNativeToReserve is a paid mutator transaction binding the contract method 0x2a635b4e.
//
// Solidity: function swapNativeToReserve(uint256 amountOut, address ikPair, address to, uint256 incentivesLimitPct, bytes data) returns(address _leftoverToken, uint256 _leftoverAmount)
func (_VirtuSwapPair *VirtuSwapPairSession) SwapNativeToReserve(amountOut *big.Int, ikPair common.Address, to common.Address, incentivesLimitPct *big.Int, data []byte) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.SwapNativeToReserve(&_VirtuSwapPair.TransactOpts, amountOut, ikPair, to, incentivesLimitPct, data)
}

// SwapNativeToReserve is a paid mutator transaction binding the contract method 0x2a635b4e.
//
// Solidity: function swapNativeToReserve(uint256 amountOut, address ikPair, address to, uint256 incentivesLimitPct, bytes data) returns(address _leftoverToken, uint256 _leftoverAmount)
func (_VirtuSwapPair *VirtuSwapPairTransactorSession) SwapNativeToReserve(amountOut *big.Int, ikPair common.Address, to common.Address, incentivesLimitPct *big.Int, data []byte) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.SwapNativeToReserve(&_VirtuSwapPair.TransactOpts, amountOut, ikPair, to, incentivesLimitPct, data)
}

// SwapReserveToNative is a paid mutator transaction binding the contract method 0x300c947a.
//
// Solidity: function swapReserveToNative(uint256 amountOut, address ikPair, address to, bytes data) returns(uint256 amountIn)
func (_VirtuSwapPair *VirtuSwapPairTransactor) SwapReserveToNative(opts *bind.TransactOpts, amountOut *big.Int, ikPair common.Address, to common.Address, data []byte) (*types.Transaction, error) {
	return _VirtuSwapPair.contract.Transact(opts, "swapReserveToNative", amountOut, ikPair, to, data)
}

// SwapReserveToNative is a paid mutator transaction binding the contract method 0x300c947a.
//
// Solidity: function swapReserveToNative(uint256 amountOut, address ikPair, address to, bytes data) returns(uint256 amountIn)
func (_VirtuSwapPair *VirtuSwapPairSession) SwapReserveToNative(amountOut *big.Int, ikPair common.Address, to common.Address, data []byte) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.SwapReserveToNative(&_VirtuSwapPair.TransactOpts, amountOut, ikPair, to, data)
}

// SwapReserveToNative is a paid mutator transaction binding the contract method 0x300c947a.
//
// Solidity: function swapReserveToNative(uint256 amountOut, address ikPair, address to, bytes data) returns(uint256 amountIn)
func (_VirtuSwapPair *VirtuSwapPairTransactorSession) SwapReserveToNative(amountOut *big.Int, ikPair common.Address, to common.Address, data []byte) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.SwapReserveToNative(&_VirtuSwapPair.TransactOpts, amountOut, ikPair, to, data)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_VirtuSwapPair *VirtuSwapPairTransactor) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.contract.Transact(opts, "transfer", to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_VirtuSwapPair *VirtuSwapPairSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.Transfer(&_VirtuSwapPair.TransactOpts, to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_VirtuSwapPair *VirtuSwapPairTransactorSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.Transfer(&_VirtuSwapPair.TransactOpts, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_VirtuSwapPair *VirtuSwapPairTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.contract.Transact(opts, "transferFrom", from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_VirtuSwapPair *VirtuSwapPairSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.TransferFrom(&_VirtuSwapPair.TransactOpts, from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_VirtuSwapPair *VirtuSwapPairTransactorSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtuSwapPair.Contract.TransferFrom(&_VirtuSwapPair.TransactOpts, from, to, amount)
}

// VirtuSwapPairAllowListChangedIterator is returned from FilterAllowListChanged and is used to iterate over the raw logs and unpacked data for AllowListChanged events raised by the VirtuSwapPair contract.
type VirtuSwapPairAllowListChangedIterator struct {
	Event *VirtuSwapPairAllowListChanged // Event containing the contract specifics and raw log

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
func (it *VirtuSwapPairAllowListChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapPairAllowListChanged)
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
		it.Event = new(VirtuSwapPairAllowListChanged)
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
func (it *VirtuSwapPairAllowListChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapPairAllowListChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapPairAllowListChanged represents a AllowListChanged event raised by the VirtuSwapPair contract.
type VirtuSwapPairAllowListChanged struct {
	Tokens []common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterAllowListChanged is a free log retrieval operation binding the contract event 0xc2d08e7ae40f88bd169469bbcfa69c8213cb98772e0bab7de792256c59139eec.
//
// Solidity: event AllowListChanged(address[] tokens)
func (_VirtuSwapPair *VirtuSwapPairFilterer) FilterAllowListChanged(opts *bind.FilterOpts) (*VirtuSwapPairAllowListChangedIterator, error) {

	logs, sub, err := _VirtuSwapPair.contract.FilterLogs(opts, "AllowListChanged")
	if err != nil {
		return nil, err
	}
	return &VirtuSwapPairAllowListChangedIterator{contract: _VirtuSwapPair.contract, event: "AllowListChanged", logs: logs, sub: sub}, nil
}

// WatchAllowListChanged is a free log subscription operation binding the contract event 0xc2d08e7ae40f88bd169469bbcfa69c8213cb98772e0bab7de792256c59139eec.
//
// Solidity: event AllowListChanged(address[] tokens)
func (_VirtuSwapPair *VirtuSwapPairFilterer) WatchAllowListChanged(opts *bind.WatchOpts, sink chan<- *VirtuSwapPairAllowListChanged) (event.Subscription, error) {

	logs, sub, err := _VirtuSwapPair.contract.WatchLogs(opts, "AllowListChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapPairAllowListChanged)
				if err := _VirtuSwapPair.contract.UnpackLog(event, "AllowListChanged", log); err != nil {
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

// ParseAllowListChanged is a log parse operation binding the contract event 0xc2d08e7ae40f88bd169469bbcfa69c8213cb98772e0bab7de792256c59139eec.
//
// Solidity: event AllowListChanged(address[] tokens)
func (_VirtuSwapPair *VirtuSwapPairFilterer) ParseAllowListChanged(log types.Log) (*VirtuSwapPairAllowListChanged, error) {
	event := new(VirtuSwapPairAllowListChanged)
	if err := _VirtuSwapPair.contract.UnpackLog(event, "AllowListChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapPairApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the VirtuSwapPair contract.
type VirtuSwapPairApprovalIterator struct {
	Event *VirtuSwapPairApproval // Event containing the contract specifics and raw log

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
func (it *VirtuSwapPairApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapPairApproval)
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
		it.Event = new(VirtuSwapPairApproval)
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
func (it *VirtuSwapPairApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapPairApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapPairApproval represents a Approval event raised by the VirtuSwapPair contract.
type VirtuSwapPairApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_VirtuSwapPair *VirtuSwapPairFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*VirtuSwapPairApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _VirtuSwapPair.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &VirtuSwapPairApprovalIterator{contract: _VirtuSwapPair.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_VirtuSwapPair *VirtuSwapPairFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *VirtuSwapPairApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _VirtuSwapPair.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapPairApproval)
				if err := _VirtuSwapPair.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_VirtuSwapPair *VirtuSwapPairFilterer) ParseApproval(log types.Log) (*VirtuSwapPairApproval, error) {
	event := new(VirtuSwapPairApproval)
	if err := _VirtuSwapPair.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapPairBlocksDelayChangedIterator is returned from FilterBlocksDelayChanged and is used to iterate over the raw logs and unpacked data for BlocksDelayChanged events raised by the VirtuSwapPair contract.
type VirtuSwapPairBlocksDelayChangedIterator struct {
	Event *VirtuSwapPairBlocksDelayChanged // Event containing the contract specifics and raw log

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
func (it *VirtuSwapPairBlocksDelayChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapPairBlocksDelayChanged)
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
		it.Event = new(VirtuSwapPairBlocksDelayChanged)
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
func (it *VirtuSwapPairBlocksDelayChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapPairBlocksDelayChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapPairBlocksDelayChanged represents a BlocksDelayChanged event raised by the VirtuSwapPair contract.
type VirtuSwapPairBlocksDelayChanged struct {
	NewBlocksDelay *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterBlocksDelayChanged is a free log retrieval operation binding the contract event 0xcaaa7d3acc870fbbecd0fd5b1b5318711a76bc6beee2883e7c8d6bbf3c77b3ad.
//
// Solidity: event BlocksDelayChanged(uint256 _newBlocksDelay)
func (_VirtuSwapPair *VirtuSwapPairFilterer) FilterBlocksDelayChanged(opts *bind.FilterOpts) (*VirtuSwapPairBlocksDelayChangedIterator, error) {

	logs, sub, err := _VirtuSwapPair.contract.FilterLogs(opts, "BlocksDelayChanged")
	if err != nil {
		return nil, err
	}
	return &VirtuSwapPairBlocksDelayChangedIterator{contract: _VirtuSwapPair.contract, event: "BlocksDelayChanged", logs: logs, sub: sub}, nil
}

// WatchBlocksDelayChanged is a free log subscription operation binding the contract event 0xcaaa7d3acc870fbbecd0fd5b1b5318711a76bc6beee2883e7c8d6bbf3c77b3ad.
//
// Solidity: event BlocksDelayChanged(uint256 _newBlocksDelay)
func (_VirtuSwapPair *VirtuSwapPairFilterer) WatchBlocksDelayChanged(opts *bind.WatchOpts, sink chan<- *VirtuSwapPairBlocksDelayChanged) (event.Subscription, error) {

	logs, sub, err := _VirtuSwapPair.contract.WatchLogs(opts, "BlocksDelayChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapPairBlocksDelayChanged)
				if err := _VirtuSwapPair.contract.UnpackLog(event, "BlocksDelayChanged", log); err != nil {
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

// ParseBlocksDelayChanged is a log parse operation binding the contract event 0xcaaa7d3acc870fbbecd0fd5b1b5318711a76bc6beee2883e7c8d6bbf3c77b3ad.
//
// Solidity: event BlocksDelayChanged(uint256 _newBlocksDelay)
func (_VirtuSwapPair *VirtuSwapPairFilterer) ParseBlocksDelayChanged(log types.Log) (*VirtuSwapPairBlocksDelayChanged, error) {
	event := new(VirtuSwapPairBlocksDelayChanged)
	if err := _VirtuSwapPair.contract.UnpackLog(event, "BlocksDelayChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapPairBurnIterator is returned from FilterBurn and is used to iterate over the raw logs and unpacked data for Burn events raised by the VirtuSwapPair contract.
type VirtuSwapPairBurnIterator struct {
	Event *VirtuSwapPairBurn // Event containing the contract specifics and raw log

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
func (it *VirtuSwapPairBurnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapPairBurn)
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
		it.Event = new(VirtuSwapPairBurn)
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
func (it *VirtuSwapPairBurnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapPairBurnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapPairBurn represents a Burn event raised by the VirtuSwapPair contract.
type VirtuSwapPairBurn struct {
	Sender      common.Address
	Amount0     *big.Int
	Amount1     *big.Int
	To          common.Address
	TotalSupply *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterBurn is a free log retrieval operation binding the contract event 0xa476cebfbe7485684f5578d84d8a64a8afe93a0a2a3047bd6f3e681e108b8f11.
//
// Solidity: event Burn(address indexed sender, uint256 amount0, uint256 amount1, address indexed to, uint256 totalSupply)
func (_VirtuSwapPair *VirtuSwapPairFilterer) FilterBurn(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*VirtuSwapPairBurnIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VirtuSwapPair.contract.FilterLogs(opts, "Burn", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &VirtuSwapPairBurnIterator{contract: _VirtuSwapPair.contract, event: "Burn", logs: logs, sub: sub}, nil
}

// WatchBurn is a free log subscription operation binding the contract event 0xa476cebfbe7485684f5578d84d8a64a8afe93a0a2a3047bd6f3e681e108b8f11.
//
// Solidity: event Burn(address indexed sender, uint256 amount0, uint256 amount1, address indexed to, uint256 totalSupply)
func (_VirtuSwapPair *VirtuSwapPairFilterer) WatchBurn(opts *bind.WatchOpts, sink chan<- *VirtuSwapPairBurn, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VirtuSwapPair.contract.WatchLogs(opts, "Burn", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapPairBurn)
				if err := _VirtuSwapPair.contract.UnpackLog(event, "Burn", log); err != nil {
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

// ParseBurn is a log parse operation binding the contract event 0xa476cebfbe7485684f5578d84d8a64a8afe93a0a2a3047bd6f3e681e108b8f11.
//
// Solidity: event Burn(address indexed sender, uint256 amount0, uint256 amount1, address indexed to, uint256 totalSupply)
func (_VirtuSwapPair *VirtuSwapPairFilterer) ParseBurn(log types.Log) (*VirtuSwapPairBurn, error) {
	event := new(VirtuSwapPairBurn)
	if err := _VirtuSwapPair.contract.UnpackLog(event, "Burn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapPairFeeChangedIterator is returned from FilterFeeChanged and is used to iterate over the raw logs and unpacked data for FeeChanged events raised by the VirtuSwapPair contract.
type VirtuSwapPairFeeChangedIterator struct {
	Event *VirtuSwapPairFeeChanged // Event containing the contract specifics and raw log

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
func (it *VirtuSwapPairFeeChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapPairFeeChanged)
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
		it.Event = new(VirtuSwapPairFeeChanged)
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
func (it *VirtuSwapPairFeeChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapPairFeeChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapPairFeeChanged represents a FeeChanged event raised by the VirtuSwapPair contract.
type VirtuSwapPairFeeChanged struct {
	Fee  uint16
	VFee uint16
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterFeeChanged is a free log retrieval operation binding the contract event 0xaa1ebd1f8841401ae5e1a0f2febc87d5f597ae458fca8277cd0e43b92633183c.
//
// Solidity: event FeeChanged(uint16 fee, uint16 vFee)
func (_VirtuSwapPair *VirtuSwapPairFilterer) FilterFeeChanged(opts *bind.FilterOpts) (*VirtuSwapPairFeeChangedIterator, error) {

	logs, sub, err := _VirtuSwapPair.contract.FilterLogs(opts, "FeeChanged")
	if err != nil {
		return nil, err
	}
	return &VirtuSwapPairFeeChangedIterator{contract: _VirtuSwapPair.contract, event: "FeeChanged", logs: logs, sub: sub}, nil
}

// WatchFeeChanged is a free log subscription operation binding the contract event 0xaa1ebd1f8841401ae5e1a0f2febc87d5f597ae458fca8277cd0e43b92633183c.
//
// Solidity: event FeeChanged(uint16 fee, uint16 vFee)
func (_VirtuSwapPair *VirtuSwapPairFilterer) WatchFeeChanged(opts *bind.WatchOpts, sink chan<- *VirtuSwapPairFeeChanged) (event.Subscription, error) {

	logs, sub, err := _VirtuSwapPair.contract.WatchLogs(opts, "FeeChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapPairFeeChanged)
				if err := _VirtuSwapPair.contract.UnpackLog(event, "FeeChanged", log); err != nil {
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

// ParseFeeChanged is a log parse operation binding the contract event 0xaa1ebd1f8841401ae5e1a0f2febc87d5f597ae458fca8277cd0e43b92633183c.
//
// Solidity: event FeeChanged(uint16 fee, uint16 vFee)
func (_VirtuSwapPair *VirtuSwapPairFilterer) ParseFeeChanged(log types.Log) (*VirtuSwapPairFeeChanged, error) {
	event := new(VirtuSwapPairFeeChanged)
	if err := _VirtuSwapPair.contract.UnpackLog(event, "FeeChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapPairMintIterator is returned from FilterMint and is used to iterate over the raw logs and unpacked data for Mint events raised by the VirtuSwapPair contract.
type VirtuSwapPairMintIterator struct {
	Event *VirtuSwapPairMint // Event containing the contract specifics and raw log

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
func (it *VirtuSwapPairMintIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapPairMint)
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
		it.Event = new(VirtuSwapPairMint)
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
func (it *VirtuSwapPairMintIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapPairMintIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapPairMint represents a Mint event raised by the VirtuSwapPair contract.
type VirtuSwapPairMint struct {
	Sender       common.Address
	Amount0      *big.Int
	Amount1      *big.Int
	LpTokens     *big.Int
	PoolLPTokens *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterMint is a free log retrieval operation binding the contract event 0x94c792774c59479f7bd68442f3af3691c02123a5aabee8b6f9116d8af8aa6669.
//
// Solidity: event Mint(address indexed sender, uint256 amount0, uint256 amount1, uint256 lpTokens, uint256 poolLPTokens)
func (_VirtuSwapPair *VirtuSwapPairFilterer) FilterMint(opts *bind.FilterOpts, sender []common.Address) (*VirtuSwapPairMintIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _VirtuSwapPair.contract.FilterLogs(opts, "Mint", senderRule)
	if err != nil {
		return nil, err
	}
	return &VirtuSwapPairMintIterator{contract: _VirtuSwapPair.contract, event: "Mint", logs: logs, sub: sub}, nil
}

// WatchMint is a free log subscription operation binding the contract event 0x94c792774c59479f7bd68442f3af3691c02123a5aabee8b6f9116d8af8aa6669.
//
// Solidity: event Mint(address indexed sender, uint256 amount0, uint256 amount1, uint256 lpTokens, uint256 poolLPTokens)
func (_VirtuSwapPair *VirtuSwapPairFilterer) WatchMint(opts *bind.WatchOpts, sink chan<- *VirtuSwapPairMint, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _VirtuSwapPair.contract.WatchLogs(opts, "Mint", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapPairMint)
				if err := _VirtuSwapPair.contract.UnpackLog(event, "Mint", log); err != nil {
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

// ParseMint is a log parse operation binding the contract event 0x94c792774c59479f7bd68442f3af3691c02123a5aabee8b6f9116d8af8aa6669.
//
// Solidity: event Mint(address indexed sender, uint256 amount0, uint256 amount1, uint256 lpTokens, uint256 poolLPTokens)
func (_VirtuSwapPair *VirtuSwapPairFilterer) ParseMint(log types.Log) (*VirtuSwapPairMint, error) {
	event := new(VirtuSwapPairMint)
	if err := _VirtuSwapPair.contract.UnpackLog(event, "Mint", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapPairReserveRatioWarningThresholdChangedIterator is returned from FilterReserveRatioWarningThresholdChanged and is used to iterate over the raw logs and unpacked data for ReserveRatioWarningThresholdChanged events raised by the VirtuSwapPair contract.
type VirtuSwapPairReserveRatioWarningThresholdChangedIterator struct {
	Event *VirtuSwapPairReserveRatioWarningThresholdChanged // Event containing the contract specifics and raw log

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
func (it *VirtuSwapPairReserveRatioWarningThresholdChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapPairReserveRatioWarningThresholdChanged)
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
		it.Event = new(VirtuSwapPairReserveRatioWarningThresholdChanged)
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
func (it *VirtuSwapPairReserveRatioWarningThresholdChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapPairReserveRatioWarningThresholdChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapPairReserveRatioWarningThresholdChanged represents a ReserveRatioWarningThresholdChanged event raised by the VirtuSwapPair contract.
type VirtuSwapPairReserveRatioWarningThresholdChanged struct {
	NewReserveRatioWarningThreshold *big.Int
	Raw                             types.Log // Blockchain specific contextual infos
}

// FilterReserveRatioWarningThresholdChanged is a free log retrieval operation binding the contract event 0x77f0773cce90b3c7a365117b2463a279ec138c4ab7a241d604f91ebabd8fc256.
//
// Solidity: event ReserveRatioWarningThresholdChanged(uint256 _newReserveRatioWarningThreshold)
func (_VirtuSwapPair *VirtuSwapPairFilterer) FilterReserveRatioWarningThresholdChanged(opts *bind.FilterOpts) (*VirtuSwapPairReserveRatioWarningThresholdChangedIterator, error) {

	logs, sub, err := _VirtuSwapPair.contract.FilterLogs(opts, "ReserveRatioWarningThresholdChanged")
	if err != nil {
		return nil, err
	}
	return &VirtuSwapPairReserveRatioWarningThresholdChangedIterator{contract: _VirtuSwapPair.contract, event: "ReserveRatioWarningThresholdChanged", logs: logs, sub: sub}, nil
}

// WatchReserveRatioWarningThresholdChanged is a free log subscription operation binding the contract event 0x77f0773cce90b3c7a365117b2463a279ec138c4ab7a241d604f91ebabd8fc256.
//
// Solidity: event ReserveRatioWarningThresholdChanged(uint256 _newReserveRatioWarningThreshold)
func (_VirtuSwapPair *VirtuSwapPairFilterer) WatchReserveRatioWarningThresholdChanged(opts *bind.WatchOpts, sink chan<- *VirtuSwapPairReserveRatioWarningThresholdChanged) (event.Subscription, error) {

	logs, sub, err := _VirtuSwapPair.contract.WatchLogs(opts, "ReserveRatioWarningThresholdChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapPairReserveRatioWarningThresholdChanged)
				if err := _VirtuSwapPair.contract.UnpackLog(event, "ReserveRatioWarningThresholdChanged", log); err != nil {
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

// ParseReserveRatioWarningThresholdChanged is a log parse operation binding the contract event 0x77f0773cce90b3c7a365117b2463a279ec138c4ab7a241d604f91ebabd8fc256.
//
// Solidity: event ReserveRatioWarningThresholdChanged(uint256 _newReserveRatioWarningThreshold)
func (_VirtuSwapPair *VirtuSwapPairFilterer) ParseReserveRatioWarningThresholdChanged(log types.Log) (*VirtuSwapPairReserveRatioWarningThresholdChanged, error) {
	event := new(VirtuSwapPairReserveRatioWarningThresholdChanged)
	if err := _VirtuSwapPair.contract.UnpackLog(event, "ReserveRatioWarningThresholdChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapPairReserveSyncIterator is returned from FilterReserveSync and is used to iterate over the raw logs and unpacked data for ReserveSync events raised by the VirtuSwapPair contract.
type VirtuSwapPairReserveSyncIterator struct {
	Event *VirtuSwapPairReserveSync // Event containing the contract specifics and raw log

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
func (it *VirtuSwapPairReserveSyncIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapPairReserveSync)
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
		it.Event = new(VirtuSwapPairReserveSync)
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
func (it *VirtuSwapPairReserveSyncIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapPairReserveSyncIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapPairReserveSync represents a ReserveSync event raised by the VirtuSwapPair contract.
type VirtuSwapPairReserveSync struct {
	Asset   common.Address
	Balance *big.Int
	RRatio  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterReserveSync is a free log retrieval operation binding the contract event 0x3f78f965596026d67092e66b7de2aaf2c33839a6b15485c4dec57f03e35e8a3e.
//
// Solidity: event ReserveSync(address asset, uint256 balance, uint256 rRatio)
func (_VirtuSwapPair *VirtuSwapPairFilterer) FilterReserveSync(opts *bind.FilterOpts) (*VirtuSwapPairReserveSyncIterator, error) {

	logs, sub, err := _VirtuSwapPair.contract.FilterLogs(opts, "ReserveSync")
	if err != nil {
		return nil, err
	}
	return &VirtuSwapPairReserveSyncIterator{contract: _VirtuSwapPair.contract, event: "ReserveSync", logs: logs, sub: sub}, nil
}

// WatchReserveSync is a free log subscription operation binding the contract event 0x3f78f965596026d67092e66b7de2aaf2c33839a6b15485c4dec57f03e35e8a3e.
//
// Solidity: event ReserveSync(address asset, uint256 balance, uint256 rRatio)
func (_VirtuSwapPair *VirtuSwapPairFilterer) WatchReserveSync(opts *bind.WatchOpts, sink chan<- *VirtuSwapPairReserveSync) (event.Subscription, error) {

	logs, sub, err := _VirtuSwapPair.contract.WatchLogs(opts, "ReserveSync")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapPairReserveSync)
				if err := _VirtuSwapPair.contract.UnpackLog(event, "ReserveSync", log); err != nil {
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

// ParseReserveSync is a log parse operation binding the contract event 0x3f78f965596026d67092e66b7de2aaf2c33839a6b15485c4dec57f03e35e8a3e.
//
// Solidity: event ReserveSync(address asset, uint256 balance, uint256 rRatio)
func (_VirtuSwapPair *VirtuSwapPairFilterer) ParseReserveSync(log types.Log) (*VirtuSwapPairReserveSync, error) {
	event := new(VirtuSwapPairReserveSync)
	if err := _VirtuSwapPair.contract.UnpackLog(event, "ReserveSync", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapPairReserveThresholdChangedIterator is returned from FilterReserveThresholdChanged and is used to iterate over the raw logs and unpacked data for ReserveThresholdChanged events raised by the VirtuSwapPair contract.
type VirtuSwapPairReserveThresholdChangedIterator struct {
	Event *VirtuSwapPairReserveThresholdChanged // Event containing the contract specifics and raw log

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
func (it *VirtuSwapPairReserveThresholdChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapPairReserveThresholdChanged)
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
		it.Event = new(VirtuSwapPairReserveThresholdChanged)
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
func (it *VirtuSwapPairReserveThresholdChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapPairReserveThresholdChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapPairReserveThresholdChanged represents a ReserveThresholdChanged event raised by the VirtuSwapPair contract.
type VirtuSwapPairReserveThresholdChanged struct {
	NewThreshold *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterReserveThresholdChanged is a free log retrieval operation binding the contract event 0x047f24f47d2c93ef7523cb3c84c3b367df61e4899214a2a48784cfa09da91fdf.
//
// Solidity: event ReserveThresholdChanged(uint256 newThreshold)
func (_VirtuSwapPair *VirtuSwapPairFilterer) FilterReserveThresholdChanged(opts *bind.FilterOpts) (*VirtuSwapPairReserveThresholdChangedIterator, error) {

	logs, sub, err := _VirtuSwapPair.contract.FilterLogs(opts, "ReserveThresholdChanged")
	if err != nil {
		return nil, err
	}
	return &VirtuSwapPairReserveThresholdChangedIterator{contract: _VirtuSwapPair.contract, event: "ReserveThresholdChanged", logs: logs, sub: sub}, nil
}

// WatchReserveThresholdChanged is a free log subscription operation binding the contract event 0x047f24f47d2c93ef7523cb3c84c3b367df61e4899214a2a48784cfa09da91fdf.
//
// Solidity: event ReserveThresholdChanged(uint256 newThreshold)
func (_VirtuSwapPair *VirtuSwapPairFilterer) WatchReserveThresholdChanged(opts *bind.WatchOpts, sink chan<- *VirtuSwapPairReserveThresholdChanged) (event.Subscription, error) {

	logs, sub, err := _VirtuSwapPair.contract.WatchLogs(opts, "ReserveThresholdChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapPairReserveThresholdChanged)
				if err := _VirtuSwapPair.contract.UnpackLog(event, "ReserveThresholdChanged", log); err != nil {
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

// ParseReserveThresholdChanged is a log parse operation binding the contract event 0x047f24f47d2c93ef7523cb3c84c3b367df61e4899214a2a48784cfa09da91fdf.
//
// Solidity: event ReserveThresholdChanged(uint256 newThreshold)
func (_VirtuSwapPair *VirtuSwapPairFilterer) ParseReserveThresholdChanged(log types.Log) (*VirtuSwapPairReserveThresholdChanged, error) {
	event := new(VirtuSwapPairReserveThresholdChanged)
	if err := _VirtuSwapPair.contract.UnpackLog(event, "ReserveThresholdChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapPairSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the VirtuSwapPair contract.
type VirtuSwapPairSwapIterator struct {
	Event *VirtuSwapPairSwap // Event containing the contract specifics and raw log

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
func (it *VirtuSwapPairSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapPairSwap)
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
		it.Event = new(VirtuSwapPairSwap)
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
func (it *VirtuSwapPairSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapPairSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapPairSwap represents a Swap event raised by the VirtuSwapPair contract.
type VirtuSwapPairSwap struct {
	Sender    common.Address
	TokenIn   common.Address
	TokenOut  common.Address
	AmountIn  *big.Int
	AmountOut *big.Int
	To        common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0x54787c404bb33c88e86f4baf88183a3b0141d0a848e6a9f7a13b66ae3a9b73d1.
//
// Solidity: event Swap(address indexed sender, address tokenIn, address tokenOut, uint256 amountIn, uint256 amountOut, address indexed to)
func (_VirtuSwapPair *VirtuSwapPairFilterer) FilterSwap(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*VirtuSwapPairSwapIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VirtuSwapPair.contract.FilterLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &VirtuSwapPairSwapIterator{contract: _VirtuSwapPair.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0x54787c404bb33c88e86f4baf88183a3b0141d0a848e6a9f7a13b66ae3a9b73d1.
//
// Solidity: event Swap(address indexed sender, address tokenIn, address tokenOut, uint256 amountIn, uint256 amountOut, address indexed to)
func (_VirtuSwapPair *VirtuSwapPairFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *VirtuSwapPairSwap, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VirtuSwapPair.contract.WatchLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapPairSwap)
				if err := _VirtuSwapPair.contract.UnpackLog(event, "Swap", log); err != nil {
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
// Solidity: event Swap(address indexed sender, address tokenIn, address tokenOut, uint256 amountIn, uint256 amountOut, address indexed to)
func (_VirtuSwapPair *VirtuSwapPairFilterer) ParseSwap(log types.Log) (*VirtuSwapPairSwap, error) {
	event := new(VirtuSwapPairSwap)
	if err := _VirtuSwapPair.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapPairSwapReserveIterator is returned from FilterSwapReserve and is used to iterate over the raw logs and unpacked data for SwapReserve events raised by the VirtuSwapPair contract.
type VirtuSwapPairSwapReserveIterator struct {
	Event *VirtuSwapPairSwapReserve // Event containing the contract specifics and raw log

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
func (it *VirtuSwapPairSwapReserveIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapPairSwapReserve)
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
		it.Event = new(VirtuSwapPairSwapReserve)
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
func (it *VirtuSwapPairSwapReserveIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapPairSwapReserveIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapPairSwapReserve represents a SwapReserve event raised by the VirtuSwapPair contract.
type VirtuSwapPairSwapReserve struct {
	Sender    common.Address
	TokenIn   common.Address
	TokenOut  common.Address
	AmountIn  *big.Int
	AmountOut *big.Int
	IkPool    common.Address
	To        common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterSwapReserve is a free log retrieval operation binding the contract event 0x84e4b114d7cc75c5991508169b879228cf0ae428ba30144d51b8fc6a674aa9a8.
//
// Solidity: event SwapReserve(address indexed sender, address tokenIn, address tokenOut, uint256 amountIn, uint256 amountOut, address ikPool, address indexed to)
func (_VirtuSwapPair *VirtuSwapPairFilterer) FilterSwapReserve(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*VirtuSwapPairSwapReserveIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VirtuSwapPair.contract.FilterLogs(opts, "SwapReserve", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &VirtuSwapPairSwapReserveIterator{contract: _VirtuSwapPair.contract, event: "SwapReserve", logs: logs, sub: sub}, nil
}

// WatchSwapReserve is a free log subscription operation binding the contract event 0x84e4b114d7cc75c5991508169b879228cf0ae428ba30144d51b8fc6a674aa9a8.
//
// Solidity: event SwapReserve(address indexed sender, address tokenIn, address tokenOut, uint256 amountIn, uint256 amountOut, address ikPool, address indexed to)
func (_VirtuSwapPair *VirtuSwapPairFilterer) WatchSwapReserve(opts *bind.WatchOpts, sink chan<- *VirtuSwapPairSwapReserve, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VirtuSwapPair.contract.WatchLogs(opts, "SwapReserve", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapPairSwapReserve)
				if err := _VirtuSwapPair.contract.UnpackLog(event, "SwapReserve", log); err != nil {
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

// ParseSwapReserve is a log parse operation binding the contract event 0x84e4b114d7cc75c5991508169b879228cf0ae428ba30144d51b8fc6a674aa9a8.
//
// Solidity: event SwapReserve(address indexed sender, address tokenIn, address tokenOut, uint256 amountIn, uint256 amountOut, address ikPool, address indexed to)
func (_VirtuSwapPair *VirtuSwapPairFilterer) ParseSwapReserve(log types.Log) (*VirtuSwapPairSwapReserve, error) {
	event := new(VirtuSwapPairSwapReserve)
	if err := _VirtuSwapPair.contract.UnpackLog(event, "SwapReserve", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapPairTestEventIterator is returned from FilterTestEvent and is used to iterate over the raw logs and unpacked data for TestEvent events raised by the VirtuSwapPair contract.
type VirtuSwapPairTestEventIterator struct {
	Event *VirtuSwapPairTestEvent // Event containing the contract specifics and raw log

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
func (it *VirtuSwapPairTestEventIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapPairTestEvent)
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
		it.Event = new(VirtuSwapPairTestEvent)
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
func (it *VirtuSwapPairTestEventIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapPairTestEventIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapPairTestEvent represents a TestEvent event raised by the VirtuSwapPair contract.
type VirtuSwapPairTestEvent struct {
	VPool          VirtualPoolModel
	AmountIn       *big.Int
	MaxTradeAmount *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterTestEvent is a free log retrieval operation binding the contract event 0x01038c21268430b694e2cd99e76a8dcd14dc5aae88dc0707cfae1668424ce541.
//
// Solidity: event TestEvent((uint24,address,address,uint256,uint256,address,address,address) vPool, uint256 amountIn, uint256 maxTradeAmount)
func (_VirtuSwapPair *VirtuSwapPairFilterer) FilterTestEvent(opts *bind.FilterOpts) (*VirtuSwapPairTestEventIterator, error) {

	logs, sub, err := _VirtuSwapPair.contract.FilterLogs(opts, "TestEvent")
	if err != nil {
		return nil, err
	}
	return &VirtuSwapPairTestEventIterator{contract: _VirtuSwapPair.contract, event: "TestEvent", logs: logs, sub: sub}, nil
}

// WatchTestEvent is a free log subscription operation binding the contract event 0x01038c21268430b694e2cd99e76a8dcd14dc5aae88dc0707cfae1668424ce541.
//
// Solidity: event TestEvent((uint24,address,address,uint256,uint256,address,address,address) vPool, uint256 amountIn, uint256 maxTradeAmount)
func (_VirtuSwapPair *VirtuSwapPairFilterer) WatchTestEvent(opts *bind.WatchOpts, sink chan<- *VirtuSwapPairTestEvent) (event.Subscription, error) {

	logs, sub, err := _VirtuSwapPair.contract.WatchLogs(opts, "TestEvent")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapPairTestEvent)
				if err := _VirtuSwapPair.contract.UnpackLog(event, "TestEvent", log); err != nil {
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

// ParseTestEvent is a log parse operation binding the contract event 0x01038c21268430b694e2cd99e76a8dcd14dc5aae88dc0707cfae1668424ce541.
//
// Solidity: event TestEvent((uint24,address,address,uint256,uint256,address,address,address) vPool, uint256 amountIn, uint256 maxTradeAmount)
func (_VirtuSwapPair *VirtuSwapPairFilterer) ParseTestEvent(log types.Log) (*VirtuSwapPairTestEvent, error) {
	event := new(VirtuSwapPairTestEvent)
	if err := _VirtuSwapPair.contract.UnpackLog(event, "TestEvent", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapPairTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the VirtuSwapPair contract.
type VirtuSwapPairTransferIterator struct {
	Event *VirtuSwapPairTransfer // Event containing the contract specifics and raw log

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
func (it *VirtuSwapPairTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapPairTransfer)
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
		it.Event = new(VirtuSwapPairTransfer)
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
func (it *VirtuSwapPairTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapPairTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapPairTransfer represents a Transfer event raised by the VirtuSwapPair contract.
type VirtuSwapPairTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_VirtuSwapPair *VirtuSwapPairFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*VirtuSwapPairTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VirtuSwapPair.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &VirtuSwapPairTransferIterator{contract: _VirtuSwapPair.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_VirtuSwapPair *VirtuSwapPairFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *VirtuSwapPairTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VirtuSwapPair.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapPairTransfer)
				if err := _VirtuSwapPair.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_VirtuSwapPair *VirtuSwapPairFilterer) ParseTransfer(log types.Log) (*VirtuSwapPairTransfer, error) {
	event := new(VirtuSwapPairTransfer)
	if err := _VirtuSwapPair.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapPairVSyncIterator is returned from FilterVSync and is used to iterate over the raw logs and unpacked data for VSync events raised by the VirtuSwapPair contract.
type VirtuSwapPairVSyncIterator struct {
	Event *VirtuSwapPairVSync // Event containing the contract specifics and raw log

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
func (it *VirtuSwapPairVSyncIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapPairVSync)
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
		it.Event = new(VirtuSwapPairVSync)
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
func (it *VirtuSwapPairVSyncIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapPairVSyncIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapPairVSync represents a VSync event raised by the VirtuSwapPair contract.
type VirtuSwapPairVSync struct {
	Balance0 *big.Int
	Balance1 *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterVSync is a free log retrieval operation binding the contract event 0xa74621c1abba1dca03b6708d02443d60ddfd3f4273745060c4355afc9daa52c6.
//
// Solidity: event vSync(uint112 balance0, uint112 balance1)
func (_VirtuSwapPair *VirtuSwapPairFilterer) FilterVSync(opts *bind.FilterOpts) (*VirtuSwapPairVSyncIterator, error) {

	logs, sub, err := _VirtuSwapPair.contract.FilterLogs(opts, "vSync")
	if err != nil {
		return nil, err
	}
	return &VirtuSwapPairVSyncIterator{contract: _VirtuSwapPair.contract, event: "vSync", logs: logs, sub: sub}, nil
}

// WatchVSync is a free log subscription operation binding the contract event 0xa74621c1abba1dca03b6708d02443d60ddfd3f4273745060c4355afc9daa52c6.
//
// Solidity: event vSync(uint112 balance0, uint112 balance1)
func (_VirtuSwapPair *VirtuSwapPairFilterer) WatchVSync(opts *bind.WatchOpts, sink chan<- *VirtuSwapPairVSync) (event.Subscription, error) {

	logs, sub, err := _VirtuSwapPair.contract.WatchLogs(opts, "vSync")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapPairVSync)
				if err := _VirtuSwapPair.contract.UnpackLog(event, "vSync", log); err != nil {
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

// ParseVSync is a log parse operation binding the contract event 0xa74621c1abba1dca03b6708d02443d60ddfd3f4273745060c4355afc9daa52c6.
//
// Solidity: event vSync(uint112 balance0, uint112 balance1)
func (_VirtuSwapPair *VirtuSwapPairFilterer) ParseVSync(log types.Log) (*VirtuSwapPairVSync, error) {
	event := new(VirtuSwapPairVSync)
	if err := _VirtuSwapPair.contract.UnpackLog(event, "vSync", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
