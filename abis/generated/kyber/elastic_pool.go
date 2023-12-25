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

// KyberElasticPoolMetaData contains all meta data concerning the KyberElasticPool contract.
var KyberElasticPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"indexed\":true,\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"},{\"indexed\":false,\"internalType\":\"uint128\",\"name\":\"qty\",\"type\":\"uint128\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"qty0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"qty1\",\"type\":\"uint256\"}],\"name\":\"Burn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"qty\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"qty0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"qty1\",\"type\":\"uint256\"}],\"name\":\"BurnRTokens\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"qty0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"qty1\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"paid0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"paid1\",\"type\":\"uint256\"}],\"name\":\"Flash\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint160\",\"name\":\"sqrtP\",\"type\":\"uint160\"},{\"indexed\":false,\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"}],\"name\":\"Initialize\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"indexed\":true,\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"},{\"indexed\":false,\"internalType\":\"uint128\",\"name\":\"qty\",\"type\":\"uint128\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"qty0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"qty1\",\"type\":\"uint256\"}],\"name\":\"Mint\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"deltaQty0\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"deltaQty1\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"uint160\",\"name\":\"sqrtP\",\"type\":\"uint160\"},{\"indexed\":false,\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"indexed\":false,\"internalType\":\"int24\",\"name\":\"currentTick\",\"type\":\"int24\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"qty\",\"type\":\"uint128\"}],\"name\":\"burn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"qty0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"qty1\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"feeGrowthInsideLast\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_qty\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"isLogicalBurn\",\"type\":\"bool\"}],\"name\":\"burnRTokens\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"qty0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"qty1\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"subtractedValue\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"factory\",\"outputs\":[{\"internalType\":\"contractIFactory\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"qty0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"qty1\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"flash\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFeeGrowthGlobal\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLiquidityState\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"baseL\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"reinvestL\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"reinvestLLast\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPoolState\",\"outputs\":[{\"internalType\":\"uint160\",\"name\":\"sqrtP\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"currentTick\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"nearestCurrentTick\",\"type\":\"int24\"},{\"internalType\":\"bool\",\"name\":\"locked\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"}],\"name\":\"getPositions\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"uint256\",\"name\":\"feeGrowthInsideLast\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSecondsPerLiquidityData\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"secondsPerLiquidityGlobal\",\"type\":\"uint128\"},{\"internalType\":\"uint32\",\"name\":\"lastUpdateTime\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"}],\"name\":\"getSecondsPerLiquidityInside\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"secondsPerLiquidityInside\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"name\":\"initializedTicks\",\"outputs\":[{\"internalType\":\"int24\",\"name\":\"previous\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"next\",\"type\":\"int24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"maxTickLiquidity\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"},{\"internalType\":\"int24[2]\",\"name\":\"ticksPrevious\",\"type\":\"int24[2]\"},{\"internalType\":\"uint128\",\"name\":\"qty\",\"type\":\"uint128\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"qty0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"qty1\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"feeGrowthInsideLast\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolOracle\",\"outputs\":[{\"internalType\":\"contractIPoolOracle\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"int256\",\"name\":\"swapQty\",\"type\":\"int256\"},{\"internalType\":\"bool\",\"name\":\"isToken0\",\"type\":\"bool\"},{\"internalType\":\"uint160\",\"name\":\"limitSqrtP\",\"type\":\"uint160\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swap\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"deltaQty0\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"deltaQty1\",\"type\":\"int256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"swapFeeUnits\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tickDistance\",\"outputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"name\":\"ticks\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"uint256\",\"name\":\"feeGrowthOutside\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"secondsPerLiquidityOutside\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token0\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token1\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"}],\"name\":\"tweakPosZeroLiq\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"feeGrowthInsideLast\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint160\",\"name\":\"initialSqrtP\",\"type\":\"uint160\"}],\"name\":\"unlockPool\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"qty0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"qty1\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// KyberElasticPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use KyberElasticPoolMetaData.ABI instead.
var KyberElasticPoolABI = KyberElasticPoolMetaData.ABI

// KyberElasticPool is an auto generated Go binding around an Ethereum contract.
type KyberElasticPool struct {
	KyberElasticPoolCaller     // Read-only binding to the contract
	KyberElasticPoolTransactor // Write-only binding to the contract
	KyberElasticPoolFilterer   // Log filterer for contract events
}

// KyberElasticPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type KyberElasticPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// KyberElasticPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type KyberElasticPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// KyberElasticPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type KyberElasticPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// KyberElasticPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type KyberElasticPoolSession struct {
	Contract     *KyberElasticPool // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// KyberElasticPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type KyberElasticPoolCallerSession struct {
	Contract *KyberElasticPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts           // Call options to use throughout this session
}

// KyberElasticPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type KyberElasticPoolTransactorSession struct {
	Contract     *KyberElasticPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts           // Transaction auth options to use throughout this session
}

// KyberElasticPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type KyberElasticPoolRaw struct {
	Contract *KyberElasticPool // Generic contract binding to access the raw methods on
}

// KyberElasticPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type KyberElasticPoolCallerRaw struct {
	Contract *KyberElasticPoolCaller // Generic read-only contract binding to access the raw methods on
}

// KyberElasticPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type KyberElasticPoolTransactorRaw struct {
	Contract *KyberElasticPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewKyberElasticPool creates a new instance of KyberElasticPool, bound to a specific deployed contract.
func NewKyberElasticPool(address common.Address, backend bind.ContractBackend) (*KyberElasticPool, error) {
	contract, err := bindKyberElasticPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &KyberElasticPool{KyberElasticPoolCaller: KyberElasticPoolCaller{contract: contract}, KyberElasticPoolTransactor: KyberElasticPoolTransactor{contract: contract}, KyberElasticPoolFilterer: KyberElasticPoolFilterer{contract: contract}}, nil
}

// NewKyberElasticPoolCaller creates a new read-only instance of KyberElasticPool, bound to a specific deployed contract.
func NewKyberElasticPoolCaller(address common.Address, caller bind.ContractCaller) (*KyberElasticPoolCaller, error) {
	contract, err := bindKyberElasticPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &KyberElasticPoolCaller{contract: contract}, nil
}

// NewKyberElasticPoolTransactor creates a new write-only instance of KyberElasticPool, bound to a specific deployed contract.
func NewKyberElasticPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*KyberElasticPoolTransactor, error) {
	contract, err := bindKyberElasticPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &KyberElasticPoolTransactor{contract: contract}, nil
}

// NewKyberElasticPoolFilterer creates a new log filterer instance of KyberElasticPool, bound to a specific deployed contract.
func NewKyberElasticPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*KyberElasticPoolFilterer, error) {
	contract, err := bindKyberElasticPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &KyberElasticPoolFilterer{contract: contract}, nil
}

// bindKyberElasticPool binds a generic wrapper to an already deployed contract.
func bindKyberElasticPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := KyberElasticPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_KyberElasticPool *KyberElasticPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _KyberElasticPool.Contract.KyberElasticPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_KyberElasticPool *KyberElasticPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.KyberElasticPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_KyberElasticPool *KyberElasticPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.KyberElasticPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_KyberElasticPool *KyberElasticPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _KyberElasticPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_KyberElasticPool *KyberElasticPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_KyberElasticPool *KyberElasticPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.contract.Transact(opts, method, params...)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_KyberElasticPool *KyberElasticPoolCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_KyberElasticPool *KyberElasticPoolSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _KyberElasticPool.Contract.Allowance(&_KyberElasticPool.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_KyberElasticPool *KyberElasticPoolCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _KyberElasticPool.Contract.Allowance(&_KyberElasticPool.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_KyberElasticPool *KyberElasticPoolCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_KyberElasticPool *KyberElasticPoolSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _KyberElasticPool.Contract.BalanceOf(&_KyberElasticPool.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_KyberElasticPool *KyberElasticPoolCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _KyberElasticPool.Contract.BalanceOf(&_KyberElasticPool.CallOpts, account)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_KyberElasticPool *KyberElasticPoolCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_KyberElasticPool *KyberElasticPoolSession) Decimals() (uint8, error) {
	return _KyberElasticPool.Contract.Decimals(&_KyberElasticPool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_KyberElasticPool *KyberElasticPoolCallerSession) Decimals() (uint8, error) {
	return _KyberElasticPool.Contract.Decimals(&_KyberElasticPool.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_KyberElasticPool *KyberElasticPoolCaller) Factory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "factory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_KyberElasticPool *KyberElasticPoolSession) Factory() (common.Address, error) {
	return _KyberElasticPool.Contract.Factory(&_KyberElasticPool.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_KyberElasticPool *KyberElasticPoolCallerSession) Factory() (common.Address, error) {
	return _KyberElasticPool.Contract.Factory(&_KyberElasticPool.CallOpts)
}

// GetFeeGrowthGlobal is a free data retrieval call binding the contract method 0x72cc5148.
//
// Solidity: function getFeeGrowthGlobal() view returns(uint256)
func (_KyberElasticPool *KyberElasticPoolCaller) GetFeeGrowthGlobal(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "getFeeGrowthGlobal")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetFeeGrowthGlobal is a free data retrieval call binding the contract method 0x72cc5148.
//
// Solidity: function getFeeGrowthGlobal() view returns(uint256)
func (_KyberElasticPool *KyberElasticPoolSession) GetFeeGrowthGlobal() (*big.Int, error) {
	return _KyberElasticPool.Contract.GetFeeGrowthGlobal(&_KyberElasticPool.CallOpts)
}

// GetFeeGrowthGlobal is a free data retrieval call binding the contract method 0x72cc5148.
//
// Solidity: function getFeeGrowthGlobal() view returns(uint256)
func (_KyberElasticPool *KyberElasticPoolCallerSession) GetFeeGrowthGlobal() (*big.Int, error) {
	return _KyberElasticPool.Contract.GetFeeGrowthGlobal(&_KyberElasticPool.CallOpts)
}

// GetLiquidityState is a free data retrieval call binding the contract method 0xab612f2b.
//
// Solidity: function getLiquidityState() view returns(uint128 baseL, uint128 reinvestL, uint128 reinvestLLast)
func (_KyberElasticPool *KyberElasticPoolCaller) GetLiquidityState(opts *bind.CallOpts) (struct {
	BaseL         *big.Int
	ReinvestL     *big.Int
	ReinvestLLast *big.Int
}, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "getLiquidityState")

	outstruct := new(struct {
		BaseL         *big.Int
		ReinvestL     *big.Int
		ReinvestLLast *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.BaseL = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.ReinvestL = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.ReinvestLLast = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetLiquidityState is a free data retrieval call binding the contract method 0xab612f2b.
//
// Solidity: function getLiquidityState() view returns(uint128 baseL, uint128 reinvestL, uint128 reinvestLLast)
func (_KyberElasticPool *KyberElasticPoolSession) GetLiquidityState() (struct {
	BaseL         *big.Int
	ReinvestL     *big.Int
	ReinvestLLast *big.Int
}, error) {
	return _KyberElasticPool.Contract.GetLiquidityState(&_KyberElasticPool.CallOpts)
}

// GetLiquidityState is a free data retrieval call binding the contract method 0xab612f2b.
//
// Solidity: function getLiquidityState() view returns(uint128 baseL, uint128 reinvestL, uint128 reinvestLLast)
func (_KyberElasticPool *KyberElasticPoolCallerSession) GetLiquidityState() (struct {
	BaseL         *big.Int
	ReinvestL     *big.Int
	ReinvestLLast *big.Int
}, error) {
	return _KyberElasticPool.Contract.GetLiquidityState(&_KyberElasticPool.CallOpts)
}

// GetPoolState is a free data retrieval call binding the contract method 0x217ac237.
//
// Solidity: function getPoolState() view returns(uint160 sqrtP, int24 currentTick, int24 nearestCurrentTick, bool locked)
func (_KyberElasticPool *KyberElasticPoolCaller) GetPoolState(opts *bind.CallOpts) (struct {
	SqrtP              *big.Int
	CurrentTick        *big.Int
	NearestCurrentTick *big.Int
	Locked             bool
}, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "getPoolState")

	outstruct := new(struct {
		SqrtP              *big.Int
		CurrentTick        *big.Int
		NearestCurrentTick *big.Int
		Locked             bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.SqrtP = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.CurrentTick = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.NearestCurrentTick = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.Locked = *abi.ConvertType(out[3], new(bool)).(*bool)

	return *outstruct, err

}

// GetPoolState is a free data retrieval call binding the contract method 0x217ac237.
//
// Solidity: function getPoolState() view returns(uint160 sqrtP, int24 currentTick, int24 nearestCurrentTick, bool locked)
func (_KyberElasticPool *KyberElasticPoolSession) GetPoolState() (struct {
	SqrtP              *big.Int
	CurrentTick        *big.Int
	NearestCurrentTick *big.Int
	Locked             bool
}, error) {
	return _KyberElasticPool.Contract.GetPoolState(&_KyberElasticPool.CallOpts)
}

// GetPoolState is a free data retrieval call binding the contract method 0x217ac237.
//
// Solidity: function getPoolState() view returns(uint160 sqrtP, int24 currentTick, int24 nearestCurrentTick, bool locked)
func (_KyberElasticPool *KyberElasticPoolCallerSession) GetPoolState() (struct {
	SqrtP              *big.Int
	CurrentTick        *big.Int
	NearestCurrentTick *big.Int
	Locked             bool
}, error) {
	return _KyberElasticPool.Contract.GetPoolState(&_KyberElasticPool.CallOpts)
}

// GetPositions is a free data retrieval call binding the contract method 0xf2843d1e.
//
// Solidity: function getPositions(address owner, int24 tickLower, int24 tickUpper) view returns(uint128 liquidity, uint256 feeGrowthInsideLast)
func (_KyberElasticPool *KyberElasticPoolCaller) GetPositions(opts *bind.CallOpts, owner common.Address, tickLower *big.Int, tickUpper *big.Int) (struct {
	Liquidity           *big.Int
	FeeGrowthInsideLast *big.Int
}, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "getPositions", owner, tickLower, tickUpper)

	outstruct := new(struct {
		Liquidity           *big.Int
		FeeGrowthInsideLast *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Liquidity = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.FeeGrowthInsideLast = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetPositions is a free data retrieval call binding the contract method 0xf2843d1e.
//
// Solidity: function getPositions(address owner, int24 tickLower, int24 tickUpper) view returns(uint128 liquidity, uint256 feeGrowthInsideLast)
func (_KyberElasticPool *KyberElasticPoolSession) GetPositions(owner common.Address, tickLower *big.Int, tickUpper *big.Int) (struct {
	Liquidity           *big.Int
	FeeGrowthInsideLast *big.Int
}, error) {
	return _KyberElasticPool.Contract.GetPositions(&_KyberElasticPool.CallOpts, owner, tickLower, tickUpper)
}

// GetPositions is a free data retrieval call binding the contract method 0xf2843d1e.
//
// Solidity: function getPositions(address owner, int24 tickLower, int24 tickUpper) view returns(uint128 liquidity, uint256 feeGrowthInsideLast)
func (_KyberElasticPool *KyberElasticPoolCallerSession) GetPositions(owner common.Address, tickLower *big.Int, tickUpper *big.Int) (struct {
	Liquidity           *big.Int
	FeeGrowthInsideLast *big.Int
}, error) {
	return _KyberElasticPool.Contract.GetPositions(&_KyberElasticPool.CallOpts, owner, tickLower, tickUpper)
}

// GetSecondsPerLiquidityData is a free data retrieval call binding the contract method 0xaff67f55.
//
// Solidity: function getSecondsPerLiquidityData() view returns(uint128 secondsPerLiquidityGlobal, uint32 lastUpdateTime)
func (_KyberElasticPool *KyberElasticPoolCaller) GetSecondsPerLiquidityData(opts *bind.CallOpts) (struct {
	SecondsPerLiquidityGlobal *big.Int
	LastUpdateTime            uint32
}, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "getSecondsPerLiquidityData")

	outstruct := new(struct {
		SecondsPerLiquidityGlobal *big.Int
		LastUpdateTime            uint32
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.SecondsPerLiquidityGlobal = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.LastUpdateTime = *abi.ConvertType(out[1], new(uint32)).(*uint32)

	return *outstruct, err

}

// GetSecondsPerLiquidityData is a free data retrieval call binding the contract method 0xaff67f55.
//
// Solidity: function getSecondsPerLiquidityData() view returns(uint128 secondsPerLiquidityGlobal, uint32 lastUpdateTime)
func (_KyberElasticPool *KyberElasticPoolSession) GetSecondsPerLiquidityData() (struct {
	SecondsPerLiquidityGlobal *big.Int
	LastUpdateTime            uint32
}, error) {
	return _KyberElasticPool.Contract.GetSecondsPerLiquidityData(&_KyberElasticPool.CallOpts)
}

// GetSecondsPerLiquidityData is a free data retrieval call binding the contract method 0xaff67f55.
//
// Solidity: function getSecondsPerLiquidityData() view returns(uint128 secondsPerLiquidityGlobal, uint32 lastUpdateTime)
func (_KyberElasticPool *KyberElasticPoolCallerSession) GetSecondsPerLiquidityData() (struct {
	SecondsPerLiquidityGlobal *big.Int
	LastUpdateTime            uint32
}, error) {
	return _KyberElasticPool.Contract.GetSecondsPerLiquidityData(&_KyberElasticPool.CallOpts)
}

// GetSecondsPerLiquidityInside is a free data retrieval call binding the contract method 0xb231a3b8.
//
// Solidity: function getSecondsPerLiquidityInside(int24 tickLower, int24 tickUpper) view returns(uint128 secondsPerLiquidityInside)
func (_KyberElasticPool *KyberElasticPoolCaller) GetSecondsPerLiquidityInside(opts *bind.CallOpts, tickLower *big.Int, tickUpper *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "getSecondsPerLiquidityInside", tickLower, tickUpper)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetSecondsPerLiquidityInside is a free data retrieval call binding the contract method 0xb231a3b8.
//
// Solidity: function getSecondsPerLiquidityInside(int24 tickLower, int24 tickUpper) view returns(uint128 secondsPerLiquidityInside)
func (_KyberElasticPool *KyberElasticPoolSession) GetSecondsPerLiquidityInside(tickLower *big.Int, tickUpper *big.Int) (*big.Int, error) {
	return _KyberElasticPool.Contract.GetSecondsPerLiquidityInside(&_KyberElasticPool.CallOpts, tickLower, tickUpper)
}

// GetSecondsPerLiquidityInside is a free data retrieval call binding the contract method 0xb231a3b8.
//
// Solidity: function getSecondsPerLiquidityInside(int24 tickLower, int24 tickUpper) view returns(uint128 secondsPerLiquidityInside)
func (_KyberElasticPool *KyberElasticPoolCallerSession) GetSecondsPerLiquidityInside(tickLower *big.Int, tickUpper *big.Int) (*big.Int, error) {
	return _KyberElasticPool.Contract.GetSecondsPerLiquidityInside(&_KyberElasticPool.CallOpts, tickLower, tickUpper)
}

// InitializedTicks is a free data retrieval call binding the contract method 0xc0ac75cf.
//
// Solidity: function initializedTicks(int24 ) view returns(int24 previous, int24 next)
func (_KyberElasticPool *KyberElasticPoolCaller) InitializedTicks(opts *bind.CallOpts, arg0 *big.Int) (struct {
	Previous *big.Int
	Next     *big.Int
}, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "initializedTicks", arg0)

	outstruct := new(struct {
		Previous *big.Int
		Next     *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Previous = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Next = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// InitializedTicks is a free data retrieval call binding the contract method 0xc0ac75cf.
//
// Solidity: function initializedTicks(int24 ) view returns(int24 previous, int24 next)
func (_KyberElasticPool *KyberElasticPoolSession) InitializedTicks(arg0 *big.Int) (struct {
	Previous *big.Int
	Next     *big.Int
}, error) {
	return _KyberElasticPool.Contract.InitializedTicks(&_KyberElasticPool.CallOpts, arg0)
}

// InitializedTicks is a free data retrieval call binding the contract method 0xc0ac75cf.
//
// Solidity: function initializedTicks(int24 ) view returns(int24 previous, int24 next)
func (_KyberElasticPool *KyberElasticPoolCallerSession) InitializedTicks(arg0 *big.Int) (struct {
	Previous *big.Int
	Next     *big.Int
}, error) {
	return _KyberElasticPool.Contract.InitializedTicks(&_KyberElasticPool.CallOpts, arg0)
}

// MaxTickLiquidity is a free data retrieval call binding the contract method 0xc5611c60.
//
// Solidity: function maxTickLiquidity() view returns(uint128)
func (_KyberElasticPool *KyberElasticPoolCaller) MaxTickLiquidity(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "maxTickLiquidity")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxTickLiquidity is a free data retrieval call binding the contract method 0xc5611c60.
//
// Solidity: function maxTickLiquidity() view returns(uint128)
func (_KyberElasticPool *KyberElasticPoolSession) MaxTickLiquidity() (*big.Int, error) {
	return _KyberElasticPool.Contract.MaxTickLiquidity(&_KyberElasticPool.CallOpts)
}

// MaxTickLiquidity is a free data retrieval call binding the contract method 0xc5611c60.
//
// Solidity: function maxTickLiquidity() view returns(uint128)
func (_KyberElasticPool *KyberElasticPoolCallerSession) MaxTickLiquidity() (*big.Int, error) {
	return _KyberElasticPool.Contract.MaxTickLiquidity(&_KyberElasticPool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_KyberElasticPool *KyberElasticPoolCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_KyberElasticPool *KyberElasticPoolSession) Name() (string, error) {
	return _KyberElasticPool.Contract.Name(&_KyberElasticPool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_KyberElasticPool *KyberElasticPoolCallerSession) Name() (string, error) {
	return _KyberElasticPool.Contract.Name(&_KyberElasticPool.CallOpts)
}

// PoolOracle is a free data retrieval call binding the contract method 0x6efff33b.
//
// Solidity: function poolOracle() view returns(address)
func (_KyberElasticPool *KyberElasticPoolCaller) PoolOracle(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "poolOracle")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PoolOracle is a free data retrieval call binding the contract method 0x6efff33b.
//
// Solidity: function poolOracle() view returns(address)
func (_KyberElasticPool *KyberElasticPoolSession) PoolOracle() (common.Address, error) {
	return _KyberElasticPool.Contract.PoolOracle(&_KyberElasticPool.CallOpts)
}

// PoolOracle is a free data retrieval call binding the contract method 0x6efff33b.
//
// Solidity: function poolOracle() view returns(address)
func (_KyberElasticPool *KyberElasticPoolCallerSession) PoolOracle() (common.Address, error) {
	return _KyberElasticPool.Contract.PoolOracle(&_KyberElasticPool.CallOpts)
}

// SwapFeeUnits is a free data retrieval call binding the contract method 0xc79a590e.
//
// Solidity: function swapFeeUnits() view returns(uint24)
func (_KyberElasticPool *KyberElasticPoolCaller) SwapFeeUnits(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "swapFeeUnits")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SwapFeeUnits is a free data retrieval call binding the contract method 0xc79a590e.
//
// Solidity: function swapFeeUnits() view returns(uint24)
func (_KyberElasticPool *KyberElasticPoolSession) SwapFeeUnits() (*big.Int, error) {
	return _KyberElasticPool.Contract.SwapFeeUnits(&_KyberElasticPool.CallOpts)
}

// SwapFeeUnits is a free data retrieval call binding the contract method 0xc79a590e.
//
// Solidity: function swapFeeUnits() view returns(uint24)
func (_KyberElasticPool *KyberElasticPoolCallerSession) SwapFeeUnits() (*big.Int, error) {
	return _KyberElasticPool.Contract.SwapFeeUnits(&_KyberElasticPool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_KyberElasticPool *KyberElasticPoolCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_KyberElasticPool *KyberElasticPoolSession) Symbol() (string, error) {
	return _KyberElasticPool.Contract.Symbol(&_KyberElasticPool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_KyberElasticPool *KyberElasticPoolCallerSession) Symbol() (string, error) {
	return _KyberElasticPool.Contract.Symbol(&_KyberElasticPool.CallOpts)
}

// TickDistance is a free data retrieval call binding the contract method 0x48626a8c.
//
// Solidity: function tickDistance() view returns(int24)
func (_KyberElasticPool *KyberElasticPoolCaller) TickDistance(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "tickDistance")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TickDistance is a free data retrieval call binding the contract method 0x48626a8c.
//
// Solidity: function tickDistance() view returns(int24)
func (_KyberElasticPool *KyberElasticPoolSession) TickDistance() (*big.Int, error) {
	return _KyberElasticPool.Contract.TickDistance(&_KyberElasticPool.CallOpts)
}

// TickDistance is a free data retrieval call binding the contract method 0x48626a8c.
//
// Solidity: function tickDistance() view returns(int24)
func (_KyberElasticPool *KyberElasticPoolCallerSession) TickDistance() (*big.Int, error) {
	return _KyberElasticPool.Contract.TickDistance(&_KyberElasticPool.CallOpts)
}

// Ticks is a free data retrieval call binding the contract method 0xf30dba93.
//
// Solidity: function ticks(int24 ) view returns(uint128 liquidityGross, int128 liquidityNet, uint256 feeGrowthOutside, uint128 secondsPerLiquidityOutside)
func (_KyberElasticPool *KyberElasticPoolCaller) Ticks(opts *bind.CallOpts, arg0 *big.Int) (struct {
	LiquidityGross             *big.Int
	LiquidityNet               *big.Int
	FeeGrowthOutside           *big.Int
	SecondsPerLiquidityOutside *big.Int
}, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "ticks", arg0)

	outstruct := new(struct {
		LiquidityGross             *big.Int
		LiquidityNet               *big.Int
		FeeGrowthOutside           *big.Int
		SecondsPerLiquidityOutside *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.LiquidityGross = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.LiquidityNet = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.FeeGrowthOutside = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.SecondsPerLiquidityOutside = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Ticks is a free data retrieval call binding the contract method 0xf30dba93.
//
// Solidity: function ticks(int24 ) view returns(uint128 liquidityGross, int128 liquidityNet, uint256 feeGrowthOutside, uint128 secondsPerLiquidityOutside)
func (_KyberElasticPool *KyberElasticPoolSession) Ticks(arg0 *big.Int) (struct {
	LiquidityGross             *big.Int
	LiquidityNet               *big.Int
	FeeGrowthOutside           *big.Int
	SecondsPerLiquidityOutside *big.Int
}, error) {
	return _KyberElasticPool.Contract.Ticks(&_KyberElasticPool.CallOpts, arg0)
}

// Ticks is a free data retrieval call binding the contract method 0xf30dba93.
//
// Solidity: function ticks(int24 ) view returns(uint128 liquidityGross, int128 liquidityNet, uint256 feeGrowthOutside, uint128 secondsPerLiquidityOutside)
func (_KyberElasticPool *KyberElasticPoolCallerSession) Ticks(arg0 *big.Int) (struct {
	LiquidityGross             *big.Int
	LiquidityNet               *big.Int
	FeeGrowthOutside           *big.Int
	SecondsPerLiquidityOutside *big.Int
}, error) {
	return _KyberElasticPool.Contract.Ticks(&_KyberElasticPool.CallOpts, arg0)
}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_KyberElasticPool *KyberElasticPoolCaller) Token0(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "token0")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_KyberElasticPool *KyberElasticPoolSession) Token0() (common.Address, error) {
	return _KyberElasticPool.Contract.Token0(&_KyberElasticPool.CallOpts)
}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_KyberElasticPool *KyberElasticPoolCallerSession) Token0() (common.Address, error) {
	return _KyberElasticPool.Contract.Token0(&_KyberElasticPool.CallOpts)
}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_KyberElasticPool *KyberElasticPoolCaller) Token1(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "token1")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_KyberElasticPool *KyberElasticPoolSession) Token1() (common.Address, error) {
	return _KyberElasticPool.Contract.Token1(&_KyberElasticPool.CallOpts)
}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_KyberElasticPool *KyberElasticPoolCallerSession) Token1() (common.Address, error) {
	return _KyberElasticPool.Contract.Token1(&_KyberElasticPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_KyberElasticPool *KyberElasticPoolCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _KyberElasticPool.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_KyberElasticPool *KyberElasticPoolSession) TotalSupply() (*big.Int, error) {
	return _KyberElasticPool.Contract.TotalSupply(&_KyberElasticPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_KyberElasticPool *KyberElasticPoolCallerSession) TotalSupply() (*big.Int, error) {
	return _KyberElasticPool.Contract.TotalSupply(&_KyberElasticPool.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_KyberElasticPool *KyberElasticPoolTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_KyberElasticPool *KyberElasticPoolSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.Approve(&_KyberElasticPool.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_KyberElasticPool *KyberElasticPoolTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.Approve(&_KyberElasticPool.TransactOpts, spender, amount)
}

// Burn is a paid mutator transaction binding the contract method 0xa34123a7.
//
// Solidity: function burn(int24 tickLower, int24 tickUpper, uint128 qty) returns(uint256 qty0, uint256 qty1, uint256 feeGrowthInsideLast)
func (_KyberElasticPool *KyberElasticPoolTransactor) Burn(opts *bind.TransactOpts, tickLower *big.Int, tickUpper *big.Int, qty *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.contract.Transact(opts, "burn", tickLower, tickUpper, qty)
}

// Burn is a paid mutator transaction binding the contract method 0xa34123a7.
//
// Solidity: function burn(int24 tickLower, int24 tickUpper, uint128 qty) returns(uint256 qty0, uint256 qty1, uint256 feeGrowthInsideLast)
func (_KyberElasticPool *KyberElasticPoolSession) Burn(tickLower *big.Int, tickUpper *big.Int, qty *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.Burn(&_KyberElasticPool.TransactOpts, tickLower, tickUpper, qty)
}

// Burn is a paid mutator transaction binding the contract method 0xa34123a7.
//
// Solidity: function burn(int24 tickLower, int24 tickUpper, uint128 qty) returns(uint256 qty0, uint256 qty1, uint256 feeGrowthInsideLast)
func (_KyberElasticPool *KyberElasticPoolTransactorSession) Burn(tickLower *big.Int, tickUpper *big.Int, qty *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.Burn(&_KyberElasticPool.TransactOpts, tickLower, tickUpper, qty)
}

// BurnRTokens is a paid mutator transaction binding the contract method 0xc20830d7.
//
// Solidity: function burnRTokens(uint256 _qty, bool isLogicalBurn) returns(uint256 qty0, uint256 qty1)
func (_KyberElasticPool *KyberElasticPoolTransactor) BurnRTokens(opts *bind.TransactOpts, _qty *big.Int, isLogicalBurn bool) (*types.Transaction, error) {
	return _KyberElasticPool.contract.Transact(opts, "burnRTokens", _qty, isLogicalBurn)
}

// BurnRTokens is a paid mutator transaction binding the contract method 0xc20830d7.
//
// Solidity: function burnRTokens(uint256 _qty, bool isLogicalBurn) returns(uint256 qty0, uint256 qty1)
func (_KyberElasticPool *KyberElasticPoolSession) BurnRTokens(_qty *big.Int, isLogicalBurn bool) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.BurnRTokens(&_KyberElasticPool.TransactOpts, _qty, isLogicalBurn)
}

// BurnRTokens is a paid mutator transaction binding the contract method 0xc20830d7.
//
// Solidity: function burnRTokens(uint256 _qty, bool isLogicalBurn) returns(uint256 qty0, uint256 qty1)
func (_KyberElasticPool *KyberElasticPoolTransactorSession) BurnRTokens(_qty *big.Int, isLogicalBurn bool) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.BurnRTokens(&_KyberElasticPool.TransactOpts, _qty, isLogicalBurn)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_KyberElasticPool *KyberElasticPoolTransactor) DecreaseAllowance(opts *bind.TransactOpts, spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.contract.Transact(opts, "decreaseAllowance", spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_KyberElasticPool *KyberElasticPoolSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.DecreaseAllowance(&_KyberElasticPool.TransactOpts, spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_KyberElasticPool *KyberElasticPoolTransactorSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.DecreaseAllowance(&_KyberElasticPool.TransactOpts, spender, subtractedValue)
}

// Flash is a paid mutator transaction binding the contract method 0x490e6cbc.
//
// Solidity: function flash(address recipient, uint256 qty0, uint256 qty1, bytes data) returns()
func (_KyberElasticPool *KyberElasticPoolTransactor) Flash(opts *bind.TransactOpts, recipient common.Address, qty0 *big.Int, qty1 *big.Int, data []byte) (*types.Transaction, error) {
	return _KyberElasticPool.contract.Transact(opts, "flash", recipient, qty0, qty1, data)
}

// Flash is a paid mutator transaction binding the contract method 0x490e6cbc.
//
// Solidity: function flash(address recipient, uint256 qty0, uint256 qty1, bytes data) returns()
func (_KyberElasticPool *KyberElasticPoolSession) Flash(recipient common.Address, qty0 *big.Int, qty1 *big.Int, data []byte) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.Flash(&_KyberElasticPool.TransactOpts, recipient, qty0, qty1, data)
}

// Flash is a paid mutator transaction binding the contract method 0x490e6cbc.
//
// Solidity: function flash(address recipient, uint256 qty0, uint256 qty1, bytes data) returns()
func (_KyberElasticPool *KyberElasticPoolTransactorSession) Flash(recipient common.Address, qty0 *big.Int, qty1 *big.Int, data []byte) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.Flash(&_KyberElasticPool.TransactOpts, recipient, qty0, qty1, data)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_KyberElasticPool *KyberElasticPoolTransactor) IncreaseAllowance(opts *bind.TransactOpts, spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.contract.Transact(opts, "increaseAllowance", spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_KyberElasticPool *KyberElasticPoolSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.IncreaseAllowance(&_KyberElasticPool.TransactOpts, spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_KyberElasticPool *KyberElasticPoolTransactorSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.IncreaseAllowance(&_KyberElasticPool.TransactOpts, spender, addedValue)
}

// Mint is a paid mutator transaction binding the contract method 0x0c1225b7.
//
// Solidity: function mint(address recipient, int24 tickLower, int24 tickUpper, int24[2] ticksPrevious, uint128 qty, bytes data) returns(uint256 qty0, uint256 qty1, uint256 feeGrowthInsideLast)
func (_KyberElasticPool *KyberElasticPoolTransactor) Mint(opts *bind.TransactOpts, recipient common.Address, tickLower *big.Int, tickUpper *big.Int, ticksPrevious [2]*big.Int, qty *big.Int, data []byte) (*types.Transaction, error) {
	return _KyberElasticPool.contract.Transact(opts, "mint", recipient, tickLower, tickUpper, ticksPrevious, qty, data)
}

// Mint is a paid mutator transaction binding the contract method 0x0c1225b7.
//
// Solidity: function mint(address recipient, int24 tickLower, int24 tickUpper, int24[2] ticksPrevious, uint128 qty, bytes data) returns(uint256 qty0, uint256 qty1, uint256 feeGrowthInsideLast)
func (_KyberElasticPool *KyberElasticPoolSession) Mint(recipient common.Address, tickLower *big.Int, tickUpper *big.Int, ticksPrevious [2]*big.Int, qty *big.Int, data []byte) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.Mint(&_KyberElasticPool.TransactOpts, recipient, tickLower, tickUpper, ticksPrevious, qty, data)
}

// Mint is a paid mutator transaction binding the contract method 0x0c1225b7.
//
// Solidity: function mint(address recipient, int24 tickLower, int24 tickUpper, int24[2] ticksPrevious, uint128 qty, bytes data) returns(uint256 qty0, uint256 qty1, uint256 feeGrowthInsideLast)
func (_KyberElasticPool *KyberElasticPoolTransactorSession) Mint(recipient common.Address, tickLower *big.Int, tickUpper *big.Int, ticksPrevious [2]*big.Int, qty *big.Int, data []byte) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.Mint(&_KyberElasticPool.TransactOpts, recipient, tickLower, tickUpper, ticksPrevious, qty, data)
}

// Swap is a paid mutator transaction binding the contract method 0x24b31a0c.
//
// Solidity: function swap(address recipient, int256 swapQty, bool isToken0, uint160 limitSqrtP, bytes data) returns(int256 deltaQty0, int256 deltaQty1)
func (_KyberElasticPool *KyberElasticPoolTransactor) Swap(opts *bind.TransactOpts, recipient common.Address, swapQty *big.Int, isToken0 bool, limitSqrtP *big.Int, data []byte) (*types.Transaction, error) {
	return _KyberElasticPool.contract.Transact(opts, "swap", recipient, swapQty, isToken0, limitSqrtP, data)
}

// Swap is a paid mutator transaction binding the contract method 0x24b31a0c.
//
// Solidity: function swap(address recipient, int256 swapQty, bool isToken0, uint160 limitSqrtP, bytes data) returns(int256 deltaQty0, int256 deltaQty1)
func (_KyberElasticPool *KyberElasticPoolSession) Swap(recipient common.Address, swapQty *big.Int, isToken0 bool, limitSqrtP *big.Int, data []byte) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.Swap(&_KyberElasticPool.TransactOpts, recipient, swapQty, isToken0, limitSqrtP, data)
}

// Swap is a paid mutator transaction binding the contract method 0x24b31a0c.
//
// Solidity: function swap(address recipient, int256 swapQty, bool isToken0, uint160 limitSqrtP, bytes data) returns(int256 deltaQty0, int256 deltaQty1)
func (_KyberElasticPool *KyberElasticPoolTransactorSession) Swap(recipient common.Address, swapQty *big.Int, isToken0 bool, limitSqrtP *big.Int, data []byte) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.Swap(&_KyberElasticPool.TransactOpts, recipient, swapQty, isToken0, limitSqrtP, data)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_KyberElasticPool *KyberElasticPoolTransactor) Transfer(opts *bind.TransactOpts, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.contract.Transact(opts, "transfer", recipient, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_KyberElasticPool *KyberElasticPoolSession) Transfer(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.Transfer(&_KyberElasticPool.TransactOpts, recipient, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_KyberElasticPool *KyberElasticPoolTransactorSession) Transfer(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.Transfer(&_KyberElasticPool.TransactOpts, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_KyberElasticPool *KyberElasticPoolTransactor) TransferFrom(opts *bind.TransactOpts, sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.contract.Transact(opts, "transferFrom", sender, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_KyberElasticPool *KyberElasticPoolSession) TransferFrom(sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.TransferFrom(&_KyberElasticPool.TransactOpts, sender, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_KyberElasticPool *KyberElasticPoolTransactorSession) TransferFrom(sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.TransferFrom(&_KyberElasticPool.TransactOpts, sender, recipient, amount)
}

// TweakPosZeroLiq is a paid mutator transaction binding the contract method 0xc7333e94.
//
// Solidity: function tweakPosZeroLiq(int24 tickLower, int24 tickUpper) returns(uint256 feeGrowthInsideLast)
func (_KyberElasticPool *KyberElasticPoolTransactor) TweakPosZeroLiq(opts *bind.TransactOpts, tickLower *big.Int, tickUpper *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.contract.Transact(opts, "tweakPosZeroLiq", tickLower, tickUpper)
}

// TweakPosZeroLiq is a paid mutator transaction binding the contract method 0xc7333e94.
//
// Solidity: function tweakPosZeroLiq(int24 tickLower, int24 tickUpper) returns(uint256 feeGrowthInsideLast)
func (_KyberElasticPool *KyberElasticPoolSession) TweakPosZeroLiq(tickLower *big.Int, tickUpper *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.TweakPosZeroLiq(&_KyberElasticPool.TransactOpts, tickLower, tickUpper)
}

// TweakPosZeroLiq is a paid mutator transaction binding the contract method 0xc7333e94.
//
// Solidity: function tweakPosZeroLiq(int24 tickLower, int24 tickUpper) returns(uint256 feeGrowthInsideLast)
func (_KyberElasticPool *KyberElasticPoolTransactorSession) TweakPosZeroLiq(tickLower *big.Int, tickUpper *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.TweakPosZeroLiq(&_KyberElasticPool.TransactOpts, tickLower, tickUpper)
}

// UnlockPool is a paid mutator transaction binding the contract method 0x7caae870.
//
// Solidity: function unlockPool(uint160 initialSqrtP) returns(uint256 qty0, uint256 qty1)
func (_KyberElasticPool *KyberElasticPoolTransactor) UnlockPool(opts *bind.TransactOpts, initialSqrtP *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.contract.Transact(opts, "unlockPool", initialSqrtP)
}

// UnlockPool is a paid mutator transaction binding the contract method 0x7caae870.
//
// Solidity: function unlockPool(uint160 initialSqrtP) returns(uint256 qty0, uint256 qty1)
func (_KyberElasticPool *KyberElasticPoolSession) UnlockPool(initialSqrtP *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.UnlockPool(&_KyberElasticPool.TransactOpts, initialSqrtP)
}

// UnlockPool is a paid mutator transaction binding the contract method 0x7caae870.
//
// Solidity: function unlockPool(uint160 initialSqrtP) returns(uint256 qty0, uint256 qty1)
func (_KyberElasticPool *KyberElasticPoolTransactorSession) UnlockPool(initialSqrtP *big.Int) (*types.Transaction, error) {
	return _KyberElasticPool.Contract.UnlockPool(&_KyberElasticPool.TransactOpts, initialSqrtP)
}

// KyberElasticPoolApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the KyberElasticPool contract.
type KyberElasticPoolApprovalIterator struct {
	Event *KyberElasticPoolApproval // Event containing the contract specifics and raw log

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
func (it *KyberElasticPoolApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberElasticPoolApproval)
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
		it.Event = new(KyberElasticPoolApproval)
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
func (it *KyberElasticPoolApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberElasticPoolApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberElasticPoolApproval represents a Approval event raised by the KyberElasticPool contract.
type KyberElasticPoolApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_KyberElasticPool *KyberElasticPoolFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*KyberElasticPoolApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _KyberElasticPool.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &KyberElasticPoolApprovalIterator{contract: _KyberElasticPool.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_KyberElasticPool *KyberElasticPoolFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *KyberElasticPoolApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _KyberElasticPool.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberElasticPoolApproval)
				if err := _KyberElasticPool.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_KyberElasticPool *KyberElasticPoolFilterer) ParseApproval(log types.Log) (*KyberElasticPoolApproval, error) {
	event := new(KyberElasticPoolApproval)
	if err := _KyberElasticPool.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberElasticPoolBurnIterator is returned from FilterBurn and is used to iterate over the raw logs and unpacked data for Burn events raised by the KyberElasticPool contract.
type KyberElasticPoolBurnIterator struct {
	Event *KyberElasticPoolBurn // Event containing the contract specifics and raw log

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
func (it *KyberElasticPoolBurnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberElasticPoolBurn)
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
		it.Event = new(KyberElasticPoolBurn)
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
func (it *KyberElasticPoolBurnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberElasticPoolBurnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberElasticPoolBurn represents a Burn event raised by the KyberElasticPool contract.
type KyberElasticPoolBurn struct {
	Owner     common.Address
	TickLower *big.Int
	TickUpper *big.Int
	Qty       *big.Int
	Qty0      *big.Int
	Qty1      *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterBurn is a free log retrieval operation binding the contract event 0x0c396cd989a39f4459b5fa1aed6a9a8dcdbc45908acfd67e028cd568da98982c.
//
// Solidity: event Burn(address indexed owner, int24 indexed tickLower, int24 indexed tickUpper, uint128 qty, uint256 qty0, uint256 qty1)
func (_KyberElasticPool *KyberElasticPoolFilterer) FilterBurn(opts *bind.FilterOpts, owner []common.Address, tickLower []*big.Int, tickUpper []*big.Int) (*KyberElasticPoolBurnIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var tickLowerRule []interface{}
	for _, tickLowerItem := range tickLower {
		tickLowerRule = append(tickLowerRule, tickLowerItem)
	}
	var tickUpperRule []interface{}
	for _, tickUpperItem := range tickUpper {
		tickUpperRule = append(tickUpperRule, tickUpperItem)
	}

	logs, sub, err := _KyberElasticPool.contract.FilterLogs(opts, "Burn", ownerRule, tickLowerRule, tickUpperRule)
	if err != nil {
		return nil, err
	}
	return &KyberElasticPoolBurnIterator{contract: _KyberElasticPool.contract, event: "Burn", logs: logs, sub: sub}, nil
}

// WatchBurn is a free log subscription operation binding the contract event 0x0c396cd989a39f4459b5fa1aed6a9a8dcdbc45908acfd67e028cd568da98982c.
//
// Solidity: event Burn(address indexed owner, int24 indexed tickLower, int24 indexed tickUpper, uint128 qty, uint256 qty0, uint256 qty1)
func (_KyberElasticPool *KyberElasticPoolFilterer) WatchBurn(opts *bind.WatchOpts, sink chan<- *KyberElasticPoolBurn, owner []common.Address, tickLower []*big.Int, tickUpper []*big.Int) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var tickLowerRule []interface{}
	for _, tickLowerItem := range tickLower {
		tickLowerRule = append(tickLowerRule, tickLowerItem)
	}
	var tickUpperRule []interface{}
	for _, tickUpperItem := range tickUpper {
		tickUpperRule = append(tickUpperRule, tickUpperItem)
	}

	logs, sub, err := _KyberElasticPool.contract.WatchLogs(opts, "Burn", ownerRule, tickLowerRule, tickUpperRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberElasticPoolBurn)
				if err := _KyberElasticPool.contract.UnpackLog(event, "Burn", log); err != nil {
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

// ParseBurn is a log parse operation binding the contract event 0x0c396cd989a39f4459b5fa1aed6a9a8dcdbc45908acfd67e028cd568da98982c.
//
// Solidity: event Burn(address indexed owner, int24 indexed tickLower, int24 indexed tickUpper, uint128 qty, uint256 qty0, uint256 qty1)
func (_KyberElasticPool *KyberElasticPoolFilterer) ParseBurn(log types.Log) (*KyberElasticPoolBurn, error) {
	event := new(KyberElasticPoolBurn)
	if err := _KyberElasticPool.contract.UnpackLog(event, "Burn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberElasticPoolBurnRTokensIterator is returned from FilterBurnRTokens and is used to iterate over the raw logs and unpacked data for BurnRTokens events raised by the KyberElasticPool contract.
type KyberElasticPoolBurnRTokensIterator struct {
	Event *KyberElasticPoolBurnRTokens // Event containing the contract specifics and raw log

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
func (it *KyberElasticPoolBurnRTokensIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberElasticPoolBurnRTokens)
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
		it.Event = new(KyberElasticPoolBurnRTokens)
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
func (it *KyberElasticPoolBurnRTokensIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberElasticPoolBurnRTokensIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberElasticPoolBurnRTokens represents a BurnRTokens event raised by the KyberElasticPool contract.
type KyberElasticPoolBurnRTokens struct {
	Owner common.Address
	Qty   *big.Int
	Qty0  *big.Int
	Qty1  *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterBurnRTokens is a free log retrieval operation binding the contract event 0x324487c99a1f7f0e3127499a548452d3a198e78ccd07add913cb93d59f0f039b.
//
// Solidity: event BurnRTokens(address indexed owner, uint256 qty, uint256 qty0, uint256 qty1)
func (_KyberElasticPool *KyberElasticPoolFilterer) FilterBurnRTokens(opts *bind.FilterOpts, owner []common.Address) (*KyberElasticPoolBurnRTokensIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _KyberElasticPool.contract.FilterLogs(opts, "BurnRTokens", ownerRule)
	if err != nil {
		return nil, err
	}
	return &KyberElasticPoolBurnRTokensIterator{contract: _KyberElasticPool.contract, event: "BurnRTokens", logs: logs, sub: sub}, nil
}

// WatchBurnRTokens is a free log subscription operation binding the contract event 0x324487c99a1f7f0e3127499a548452d3a198e78ccd07add913cb93d59f0f039b.
//
// Solidity: event BurnRTokens(address indexed owner, uint256 qty, uint256 qty0, uint256 qty1)
func (_KyberElasticPool *KyberElasticPoolFilterer) WatchBurnRTokens(opts *bind.WatchOpts, sink chan<- *KyberElasticPoolBurnRTokens, owner []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _KyberElasticPool.contract.WatchLogs(opts, "BurnRTokens", ownerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberElasticPoolBurnRTokens)
				if err := _KyberElasticPool.contract.UnpackLog(event, "BurnRTokens", log); err != nil {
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

// ParseBurnRTokens is a log parse operation binding the contract event 0x324487c99a1f7f0e3127499a548452d3a198e78ccd07add913cb93d59f0f039b.
//
// Solidity: event BurnRTokens(address indexed owner, uint256 qty, uint256 qty0, uint256 qty1)
func (_KyberElasticPool *KyberElasticPoolFilterer) ParseBurnRTokens(log types.Log) (*KyberElasticPoolBurnRTokens, error) {
	event := new(KyberElasticPoolBurnRTokens)
	if err := _KyberElasticPool.contract.UnpackLog(event, "BurnRTokens", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberElasticPoolFlashIterator is returned from FilterFlash and is used to iterate over the raw logs and unpacked data for Flash events raised by the KyberElasticPool contract.
type KyberElasticPoolFlashIterator struct {
	Event *KyberElasticPoolFlash // Event containing the contract specifics and raw log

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
func (it *KyberElasticPoolFlashIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberElasticPoolFlash)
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
		it.Event = new(KyberElasticPoolFlash)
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
func (it *KyberElasticPoolFlashIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberElasticPoolFlashIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberElasticPoolFlash represents a Flash event raised by the KyberElasticPool contract.
type KyberElasticPoolFlash struct {
	Sender    common.Address
	Recipient common.Address
	Qty0      *big.Int
	Qty1      *big.Int
	Paid0     *big.Int
	Paid1     *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterFlash is a free log retrieval operation binding the contract event 0xbdbdb71d7860376ba52b25a5028beea23581364a40522f6bcfb86bb1f2dca633.
//
// Solidity: event Flash(address indexed sender, address indexed recipient, uint256 qty0, uint256 qty1, uint256 paid0, uint256 paid1)
func (_KyberElasticPool *KyberElasticPoolFilterer) FilterFlash(opts *bind.FilterOpts, sender []common.Address, recipient []common.Address) (*KyberElasticPoolFlashIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _KyberElasticPool.contract.FilterLogs(opts, "Flash", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return &KyberElasticPoolFlashIterator{contract: _KyberElasticPool.contract, event: "Flash", logs: logs, sub: sub}, nil
}

// WatchFlash is a free log subscription operation binding the contract event 0xbdbdb71d7860376ba52b25a5028beea23581364a40522f6bcfb86bb1f2dca633.
//
// Solidity: event Flash(address indexed sender, address indexed recipient, uint256 qty0, uint256 qty1, uint256 paid0, uint256 paid1)
func (_KyberElasticPool *KyberElasticPoolFilterer) WatchFlash(opts *bind.WatchOpts, sink chan<- *KyberElasticPoolFlash, sender []common.Address, recipient []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _KyberElasticPool.contract.WatchLogs(opts, "Flash", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberElasticPoolFlash)
				if err := _KyberElasticPool.contract.UnpackLog(event, "Flash", log); err != nil {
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

// ParseFlash is a log parse operation binding the contract event 0xbdbdb71d7860376ba52b25a5028beea23581364a40522f6bcfb86bb1f2dca633.
//
// Solidity: event Flash(address indexed sender, address indexed recipient, uint256 qty0, uint256 qty1, uint256 paid0, uint256 paid1)
func (_KyberElasticPool *KyberElasticPoolFilterer) ParseFlash(log types.Log) (*KyberElasticPoolFlash, error) {
	event := new(KyberElasticPoolFlash)
	if err := _KyberElasticPool.contract.UnpackLog(event, "Flash", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberElasticPoolInitializeIterator is returned from FilterInitialize and is used to iterate over the raw logs and unpacked data for Initialize events raised by the KyberElasticPool contract.
type KyberElasticPoolInitializeIterator struct {
	Event *KyberElasticPoolInitialize // Event containing the contract specifics and raw log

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
func (it *KyberElasticPoolInitializeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberElasticPoolInitialize)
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
		it.Event = new(KyberElasticPoolInitialize)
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
func (it *KyberElasticPoolInitializeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberElasticPoolInitializeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberElasticPoolInitialize represents a Initialize event raised by the KyberElasticPool contract.
type KyberElasticPoolInitialize struct {
	SqrtP *big.Int
	Tick  *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterInitialize is a free log retrieval operation binding the contract event 0x98636036cb66a9c19a37435efc1e90142190214e8abeb821bdba3f2990dd4c95.
//
// Solidity: event Initialize(uint160 sqrtP, int24 tick)
func (_KyberElasticPool *KyberElasticPoolFilterer) FilterInitialize(opts *bind.FilterOpts) (*KyberElasticPoolInitializeIterator, error) {

	logs, sub, err := _KyberElasticPool.contract.FilterLogs(opts, "Initialize")
	if err != nil {
		return nil, err
	}
	return &KyberElasticPoolInitializeIterator{contract: _KyberElasticPool.contract, event: "Initialize", logs: logs, sub: sub}, nil
}

// WatchInitialize is a free log subscription operation binding the contract event 0x98636036cb66a9c19a37435efc1e90142190214e8abeb821bdba3f2990dd4c95.
//
// Solidity: event Initialize(uint160 sqrtP, int24 tick)
func (_KyberElasticPool *KyberElasticPoolFilterer) WatchInitialize(opts *bind.WatchOpts, sink chan<- *KyberElasticPoolInitialize) (event.Subscription, error) {

	logs, sub, err := _KyberElasticPool.contract.WatchLogs(opts, "Initialize")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberElasticPoolInitialize)
				if err := _KyberElasticPool.contract.UnpackLog(event, "Initialize", log); err != nil {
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

// ParseInitialize is a log parse operation binding the contract event 0x98636036cb66a9c19a37435efc1e90142190214e8abeb821bdba3f2990dd4c95.
//
// Solidity: event Initialize(uint160 sqrtP, int24 tick)
func (_KyberElasticPool *KyberElasticPoolFilterer) ParseInitialize(log types.Log) (*KyberElasticPoolInitialize, error) {
	event := new(KyberElasticPoolInitialize)
	if err := _KyberElasticPool.contract.UnpackLog(event, "Initialize", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberElasticPoolMintIterator is returned from FilterMint and is used to iterate over the raw logs and unpacked data for Mint events raised by the KyberElasticPool contract.
type KyberElasticPoolMintIterator struct {
	Event *KyberElasticPoolMint // Event containing the contract specifics and raw log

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
func (it *KyberElasticPoolMintIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberElasticPoolMint)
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
		it.Event = new(KyberElasticPoolMint)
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
func (it *KyberElasticPoolMintIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberElasticPoolMintIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberElasticPoolMint represents a Mint event raised by the KyberElasticPool contract.
type KyberElasticPoolMint struct {
	Sender    common.Address
	Owner     common.Address
	TickLower *big.Int
	TickUpper *big.Int
	Qty       *big.Int
	Qty0      *big.Int
	Qty1      *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterMint is a free log retrieval operation binding the contract event 0x7a53080ba414158be7ec69b987b5fb7d07dee101fe85488f0853ae16239d0bde.
//
// Solidity: event Mint(address sender, address indexed owner, int24 indexed tickLower, int24 indexed tickUpper, uint128 qty, uint256 qty0, uint256 qty1)
func (_KyberElasticPool *KyberElasticPoolFilterer) FilterMint(opts *bind.FilterOpts, owner []common.Address, tickLower []*big.Int, tickUpper []*big.Int) (*KyberElasticPoolMintIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var tickLowerRule []interface{}
	for _, tickLowerItem := range tickLower {
		tickLowerRule = append(tickLowerRule, tickLowerItem)
	}
	var tickUpperRule []interface{}
	for _, tickUpperItem := range tickUpper {
		tickUpperRule = append(tickUpperRule, tickUpperItem)
	}

	logs, sub, err := _KyberElasticPool.contract.FilterLogs(opts, "Mint", ownerRule, tickLowerRule, tickUpperRule)
	if err != nil {
		return nil, err
	}
	return &KyberElasticPoolMintIterator{contract: _KyberElasticPool.contract, event: "Mint", logs: logs, sub: sub}, nil
}

// WatchMint is a free log subscription operation binding the contract event 0x7a53080ba414158be7ec69b987b5fb7d07dee101fe85488f0853ae16239d0bde.
//
// Solidity: event Mint(address sender, address indexed owner, int24 indexed tickLower, int24 indexed tickUpper, uint128 qty, uint256 qty0, uint256 qty1)
func (_KyberElasticPool *KyberElasticPoolFilterer) WatchMint(opts *bind.WatchOpts, sink chan<- *KyberElasticPoolMint, owner []common.Address, tickLower []*big.Int, tickUpper []*big.Int) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var tickLowerRule []interface{}
	for _, tickLowerItem := range tickLower {
		tickLowerRule = append(tickLowerRule, tickLowerItem)
	}
	var tickUpperRule []interface{}
	for _, tickUpperItem := range tickUpper {
		tickUpperRule = append(tickUpperRule, tickUpperItem)
	}

	logs, sub, err := _KyberElasticPool.contract.WatchLogs(opts, "Mint", ownerRule, tickLowerRule, tickUpperRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberElasticPoolMint)
				if err := _KyberElasticPool.contract.UnpackLog(event, "Mint", log); err != nil {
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

// ParseMint is a log parse operation binding the contract event 0x7a53080ba414158be7ec69b987b5fb7d07dee101fe85488f0853ae16239d0bde.
//
// Solidity: event Mint(address sender, address indexed owner, int24 indexed tickLower, int24 indexed tickUpper, uint128 qty, uint256 qty0, uint256 qty1)
func (_KyberElasticPool *KyberElasticPoolFilterer) ParseMint(log types.Log) (*KyberElasticPoolMint, error) {
	event := new(KyberElasticPoolMint)
	if err := _KyberElasticPool.contract.UnpackLog(event, "Mint", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberElasticPoolSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the KyberElasticPool contract.
type KyberElasticPoolSwapIterator struct {
	Event *KyberElasticPoolSwap // Event containing the contract specifics and raw log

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
func (it *KyberElasticPoolSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberElasticPoolSwap)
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
		it.Event = new(KyberElasticPoolSwap)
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
func (it *KyberElasticPoolSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberElasticPoolSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberElasticPoolSwap represents a Swap event raised by the KyberElasticPool contract.
type KyberElasticPoolSwap struct {
	Sender      common.Address
	Recipient   common.Address
	DeltaQty0   *big.Int
	DeltaQty1   *big.Int
	SqrtP       *big.Int
	Liquidity   *big.Int
	CurrentTick *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0xc42079f94a6350d7e6235f29174924f928cc2ac818eb64fed8004e115fbcca67.
//
// Solidity: event Swap(address indexed sender, address indexed recipient, int256 deltaQty0, int256 deltaQty1, uint160 sqrtP, uint128 liquidity, int24 currentTick)
func (_KyberElasticPool *KyberElasticPoolFilterer) FilterSwap(opts *bind.FilterOpts, sender []common.Address, recipient []common.Address) (*KyberElasticPoolSwapIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _KyberElasticPool.contract.FilterLogs(opts, "Swap", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return &KyberElasticPoolSwapIterator{contract: _KyberElasticPool.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0xc42079f94a6350d7e6235f29174924f928cc2ac818eb64fed8004e115fbcca67.
//
// Solidity: event Swap(address indexed sender, address indexed recipient, int256 deltaQty0, int256 deltaQty1, uint160 sqrtP, uint128 liquidity, int24 currentTick)
func (_KyberElasticPool *KyberElasticPoolFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *KyberElasticPoolSwap, sender []common.Address, recipient []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _KyberElasticPool.contract.WatchLogs(opts, "Swap", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberElasticPoolSwap)
				if err := _KyberElasticPool.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0xc42079f94a6350d7e6235f29174924f928cc2ac818eb64fed8004e115fbcca67.
//
// Solidity: event Swap(address indexed sender, address indexed recipient, int256 deltaQty0, int256 deltaQty1, uint160 sqrtP, uint128 liquidity, int24 currentTick)
func (_KyberElasticPool *KyberElasticPoolFilterer) ParseSwap(log types.Log) (*KyberElasticPoolSwap, error) {
	event := new(KyberElasticPoolSwap)
	if err := _KyberElasticPool.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberElasticPoolTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the KyberElasticPool contract.
type KyberElasticPoolTransferIterator struct {
	Event *KyberElasticPoolTransfer // Event containing the contract specifics and raw log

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
func (it *KyberElasticPoolTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberElasticPoolTransfer)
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
		it.Event = new(KyberElasticPoolTransfer)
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
func (it *KyberElasticPoolTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberElasticPoolTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberElasticPoolTransfer represents a Transfer event raised by the KyberElasticPool contract.
type KyberElasticPoolTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_KyberElasticPool *KyberElasticPoolFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*KyberElasticPoolTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _KyberElasticPool.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &KyberElasticPoolTransferIterator{contract: _KyberElasticPool.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_KyberElasticPool *KyberElasticPoolFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *KyberElasticPoolTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _KyberElasticPool.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberElasticPoolTransfer)
				if err := _KyberElasticPool.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_KyberElasticPool *KyberElasticPoolFilterer) ParseTransfer(log types.Log) (*KyberElasticPoolTransfer, error) {
	event := new(KyberElasticPoolTransfer)
	if err := _KyberElasticPool.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
