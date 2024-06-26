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
type VirtualPoolModel struct {
	Fee         *big.Int
	Token0      common.Address
	Token1      common.Address
	Balance0    *big.Int
	Balance1    *big.Int
	CommonToken common.Address
	JkPair      common.Address
	IkPair      common.Address
}

// VirtuSwapRouterMetaData contains all meta data concerning the VirtuSwapRouter contract.
var VirtuSwapRouterMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_WETH9\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newFactoryAddress\",\"type\":\"address\"}],\"name\":\"RouterFactoryChanged\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"WETH9\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenB\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountADesired\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountBDesired\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountAMin\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountBMin\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"addLiquidity\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountA\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountB\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"pairAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_factory\",\"type\":\"address\"}],\"name\":\"changeFactory\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"factory\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"name\":\"getAmountIn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"}],\"name\":\"getAmountOut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"path\",\"type\":\"address[]\"},{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"name\":\"getAmountsIn\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"path\",\"type\":\"address[]\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"}],\"name\":\"getAmountsOut\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"jkPair\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ikPair\",\"type\":\"address\"}],\"name\":\"getMaxVirtualTradeAmountRtoN\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"maxAmountIn\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"jkPair\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ikPair\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"name\":\"getVirtualAmountIn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"jkPair\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ikPair\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"}],\"name\":\"getVirtualAmountOut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"jkPair\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ikPair\",\"type\":\"address\"}],\"name\":\"getVirtualPool\",\"outputs\":[{\"components\":[{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"balance0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"balance1\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"commonToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"jkPair\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ikPair\",\"type\":\"address\"}],\"internalType\":\"structVirtualPoolModel\",\"name\":\"vPool\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"}],\"name\":\"getVirtualPools\",\"outputs\":[{\"components\":[{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"balance0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"balance1\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"commonToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"jkPair\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ikPair\",\"type\":\"address\"}],\"internalType\":\"structVirtualPoolModel[]\",\"name\":\"vPools\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes[]\",\"name\":\"data\",\"type\":\"bytes[]\"}],\"name\":\"multicall\",\"outputs\":[{\"internalType\":\"bytes[]\",\"name\":\"results\",\"type\":\"bytes[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"inputToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"outputToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"}],\"name\":\"quote\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenB\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountAMin\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountBMin\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"removeLiquidity\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountA\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountB\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"path\",\"type\":\"address[]\"},{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"swapETHForExactTokens\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"path\",\"type\":\"address[]\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"swapExactETHForTokens\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"path\",\"type\":\"address[]\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"swapExactTokensForETH\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"path\",\"type\":\"address[]\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"swapExactTokensForTokens\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"commonToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ikPair\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"swapReserveETHForExactTokens\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"commonToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ikPair\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"swapReserveExactETHForTokens\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"commonToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ikPair\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"swapReserveExactTokensForETH\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"commonToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ikPair\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"swapReserveExactTokensForTokens\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"commonToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ikPair\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"swapReserveTokensForExactETH\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"commonToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ikPair\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"swapReserveTokensForExactTokens\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"path\",\"type\":\"address[]\"},{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"swapTokensForExactETH\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"path\",\"type\":\"address[]\"},{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"swapTokensForExactTokens\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"sender\",\"internalType\":\"address\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"tokenIn\",\"internalType\":\"address\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"tokenOut\",\"internalType\":\"address\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"amountIn\",\"internalType\":\"uint256\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"amountOut\",\"internalType\":\"uint256\",\"type\":\"uint256\"},{\"indexed\":true,\"name\":\"to\",\"internalType\":\"address\",\"type\":\"address\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// VirtuSwapRouterABI is the input ABI used to generate the binding from.
// Deprecated: Use VirtuSwapRouterMetaData.ABI instead.
var VirtuSwapRouterABI = VirtuSwapRouterMetaData.ABI

// VirtuSwapRouter is an auto generated Go binding around an Ethereum contract.
type VirtuSwapRouter struct {
	VirtuSwapRouterCaller     // Read-only binding to the contract
	VirtuSwapRouterTransactor // Write-only binding to the contract
	VirtuSwapRouterFilterer   // Log filterer for contract events
}

// VirtuSwapRouterCaller is an auto generated read-only Go binding around an Ethereum contract.
type VirtuSwapRouterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtuSwapRouterTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VirtuSwapRouterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtuSwapRouterFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VirtuSwapRouterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtuSwapRouterSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VirtuSwapRouterSession struct {
	Contract     *VirtuSwapRouter  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VirtuSwapRouterCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VirtuSwapRouterCallerSession struct {
	Contract *VirtuSwapRouterCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// VirtuSwapRouterTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VirtuSwapRouterTransactorSession struct {
	Contract     *VirtuSwapRouterTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// VirtuSwapRouterRaw is an auto generated low-level Go binding around an Ethereum contract.
type VirtuSwapRouterRaw struct {
	Contract *VirtuSwapRouter // Generic contract binding to access the raw methods on
}

// VirtuSwapRouterCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VirtuSwapRouterCallerRaw struct {
	Contract *VirtuSwapRouterCaller // Generic read-only contract binding to access the raw methods on
}

// VirtuSwapRouterTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VirtuSwapRouterTransactorRaw struct {
	Contract *VirtuSwapRouterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVirtuSwapRouter creates a new instance of VirtuSwapRouter, bound to a specific deployed contract.
func NewVirtuSwapRouter(address common.Address, backend bind.ContractBackend) (*VirtuSwapRouter, error) {
	contract, err := bindVirtuSwapRouter(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VirtuSwapRouter{VirtuSwapRouterCaller: VirtuSwapRouterCaller{contract: contract}, VirtuSwapRouterTransactor: VirtuSwapRouterTransactor{contract: contract}, VirtuSwapRouterFilterer: VirtuSwapRouterFilterer{contract: contract}}, nil
}

// NewVirtuSwapRouterCaller creates a new read-only instance of VirtuSwapRouter, bound to a specific deployed contract.
func NewVirtuSwapRouterCaller(address common.Address, caller bind.ContractCaller) (*VirtuSwapRouterCaller, error) {
	contract, err := bindVirtuSwapRouter(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VirtuSwapRouterCaller{contract: contract}, nil
}

// NewVirtuSwapRouterTransactor creates a new write-only instance of VirtuSwapRouter, bound to a specific deployed contract.
func NewVirtuSwapRouterTransactor(address common.Address, transactor bind.ContractTransactor) (*VirtuSwapRouterTransactor, error) {
	contract, err := bindVirtuSwapRouter(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VirtuSwapRouterTransactor{contract: contract}, nil
}

// NewVirtuSwapRouterFilterer creates a new log filterer instance of VirtuSwapRouter, bound to a specific deployed contract.
func NewVirtuSwapRouterFilterer(address common.Address, filterer bind.ContractFilterer) (*VirtuSwapRouterFilterer, error) {
	contract, err := bindVirtuSwapRouter(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VirtuSwapRouterFilterer{contract: contract}, nil
}

// bindVirtuSwapRouter binds a generic wrapper to an already deployed contract.
func bindVirtuSwapRouter(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VirtuSwapRouterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VirtuSwapRouter *VirtuSwapRouterRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VirtuSwapRouter.Contract.VirtuSwapRouterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VirtuSwapRouter *VirtuSwapRouterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.VirtuSwapRouterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VirtuSwapRouter *VirtuSwapRouterRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.VirtuSwapRouterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VirtuSwapRouter *VirtuSwapRouterCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VirtuSwapRouter.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VirtuSwapRouter *VirtuSwapRouterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VirtuSwapRouter *VirtuSwapRouterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.contract.Transact(opts, method, params...)
}

// WETH9 is a free data retrieval call binding the contract method 0x4aa4a4fc.
//
// Solidity: function WETH9() view returns(address)
func (_VirtuSwapRouter *VirtuSwapRouterCaller) WETH9(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtuSwapRouter.contract.Call(opts, &out, "WETH9")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WETH9 is a free data retrieval call binding the contract method 0x4aa4a4fc.
//
// Solidity: function WETH9() view returns(address)
func (_VirtuSwapRouter *VirtuSwapRouterSession) WETH9() (common.Address, error) {
	return _VirtuSwapRouter.Contract.WETH9(&_VirtuSwapRouter.CallOpts)
}

// WETH9 is a free data retrieval call binding the contract method 0x4aa4a4fc.
//
// Solidity: function WETH9() view returns(address)
func (_VirtuSwapRouter *VirtuSwapRouterCallerSession) WETH9() (common.Address, error) {
	return _VirtuSwapRouter.Contract.WETH9(&_VirtuSwapRouter.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_VirtuSwapRouter *VirtuSwapRouterCaller) Factory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtuSwapRouter.contract.Call(opts, &out, "factory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_VirtuSwapRouter *VirtuSwapRouterSession) Factory() (common.Address, error) {
	return _VirtuSwapRouter.Contract.Factory(&_VirtuSwapRouter.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_VirtuSwapRouter *VirtuSwapRouterCallerSession) Factory() (common.Address, error) {
	return _VirtuSwapRouter.Contract.Factory(&_VirtuSwapRouter.CallOpts)
}

// GetAmountIn is a free data retrieval call binding the contract method 0x53b609b5.
//
// Solidity: function getAmountIn(address tokenIn, address tokenOut, uint256 amountOut) view returns(uint256 amountIn)
func (_VirtuSwapRouter *VirtuSwapRouterCaller) GetAmountIn(opts *bind.CallOpts, tokenIn common.Address, tokenOut common.Address, amountOut *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapRouter.contract.Call(opts, &out, "getAmountIn", tokenIn, tokenOut, amountOut)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAmountIn is a free data retrieval call binding the contract method 0x53b609b5.
//
// Solidity: function getAmountIn(address tokenIn, address tokenOut, uint256 amountOut) view returns(uint256 amountIn)
func (_VirtuSwapRouter *VirtuSwapRouterSession) GetAmountIn(tokenIn common.Address, tokenOut common.Address, amountOut *big.Int) (*big.Int, error) {
	return _VirtuSwapRouter.Contract.GetAmountIn(&_VirtuSwapRouter.CallOpts, tokenIn, tokenOut, amountOut)
}

// GetAmountIn is a free data retrieval call binding the contract method 0x53b609b5.
//
// Solidity: function getAmountIn(address tokenIn, address tokenOut, uint256 amountOut) view returns(uint256 amountIn)
func (_VirtuSwapRouter *VirtuSwapRouterCallerSession) GetAmountIn(tokenIn common.Address, tokenOut common.Address, amountOut *big.Int) (*big.Int, error) {
	return _VirtuSwapRouter.Contract.GetAmountIn(&_VirtuSwapRouter.CallOpts, tokenIn, tokenOut, amountOut)
}

// GetAmountOut is a free data retrieval call binding the contract method 0x4aa06652.
//
// Solidity: function getAmountOut(address tokenIn, address tokenOut, uint256 amountIn) view returns(uint256 amountOut)
func (_VirtuSwapRouter *VirtuSwapRouterCaller) GetAmountOut(opts *bind.CallOpts, tokenIn common.Address, tokenOut common.Address, amountIn *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapRouter.contract.Call(opts, &out, "getAmountOut", tokenIn, tokenOut, amountIn)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAmountOut is a free data retrieval call binding the contract method 0x4aa06652.
//
// Solidity: function getAmountOut(address tokenIn, address tokenOut, uint256 amountIn) view returns(uint256 amountOut)
func (_VirtuSwapRouter *VirtuSwapRouterSession) GetAmountOut(tokenIn common.Address, tokenOut common.Address, amountIn *big.Int) (*big.Int, error) {
	return _VirtuSwapRouter.Contract.GetAmountOut(&_VirtuSwapRouter.CallOpts, tokenIn, tokenOut, amountIn)
}

// GetAmountOut is a free data retrieval call binding the contract method 0x4aa06652.
//
// Solidity: function getAmountOut(address tokenIn, address tokenOut, uint256 amountIn) view returns(uint256 amountOut)
func (_VirtuSwapRouter *VirtuSwapRouterCallerSession) GetAmountOut(tokenIn common.Address, tokenOut common.Address, amountIn *big.Int) (*big.Int, error) {
	return _VirtuSwapRouter.Contract.GetAmountOut(&_VirtuSwapRouter.CallOpts, tokenIn, tokenOut, amountIn)
}

// GetAmountsIn is a free data retrieval call binding the contract method 0x122c8a4a.
//
// Solidity: function getAmountsIn(address[] path, uint256 amountOut) view returns(uint256[] amountsIn)
func (_VirtuSwapRouter *VirtuSwapRouterCaller) GetAmountsIn(opts *bind.CallOpts, path []common.Address, amountOut *big.Int) ([]*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapRouter.contract.Call(opts, &out, "getAmountsIn", path, amountOut)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetAmountsIn is a free data retrieval call binding the contract method 0x122c8a4a.
//
// Solidity: function getAmountsIn(address[] path, uint256 amountOut) view returns(uint256[] amountsIn)
func (_VirtuSwapRouter *VirtuSwapRouterSession) GetAmountsIn(path []common.Address, amountOut *big.Int) ([]*big.Int, error) {
	return _VirtuSwapRouter.Contract.GetAmountsIn(&_VirtuSwapRouter.CallOpts, path, amountOut)
}

// GetAmountsIn is a free data retrieval call binding the contract method 0x122c8a4a.
//
// Solidity: function getAmountsIn(address[] path, uint256 amountOut) view returns(uint256[] amountsIn)
func (_VirtuSwapRouter *VirtuSwapRouterCallerSession) GetAmountsIn(path []common.Address, amountOut *big.Int) ([]*big.Int, error) {
	return _VirtuSwapRouter.Contract.GetAmountsIn(&_VirtuSwapRouter.CallOpts, path, amountOut)
}

// GetAmountsOut is a free data retrieval call binding the contract method 0x11897c9a.
//
// Solidity: function getAmountsOut(address[] path, uint256 amountIn) view returns(uint256[] amountsOut)
func (_VirtuSwapRouter *VirtuSwapRouterCaller) GetAmountsOut(opts *bind.CallOpts, path []common.Address, amountIn *big.Int) ([]*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapRouter.contract.Call(opts, &out, "getAmountsOut", path, amountIn)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetAmountsOut is a free data retrieval call binding the contract method 0x11897c9a.
//
// Solidity: function getAmountsOut(address[] path, uint256 amountIn) view returns(uint256[] amountsOut)
func (_VirtuSwapRouter *VirtuSwapRouterSession) GetAmountsOut(path []common.Address, amountIn *big.Int) ([]*big.Int, error) {
	return _VirtuSwapRouter.Contract.GetAmountsOut(&_VirtuSwapRouter.CallOpts, path, amountIn)
}

// GetAmountsOut is a free data retrieval call binding the contract method 0x11897c9a.
//
// Solidity: function getAmountsOut(address[] path, uint256 amountIn) view returns(uint256[] amountsOut)
func (_VirtuSwapRouter *VirtuSwapRouterCallerSession) GetAmountsOut(path []common.Address, amountIn *big.Int) ([]*big.Int, error) {
	return _VirtuSwapRouter.Contract.GetAmountsOut(&_VirtuSwapRouter.CallOpts, path, amountIn)
}

// GetMaxVirtualTradeAmountRtoN is a free data retrieval call binding the contract method 0xbfe151a6.
//
// Solidity: function getMaxVirtualTradeAmountRtoN(address jkPair, address ikPair) view returns(uint256 maxAmountIn)
func (_VirtuSwapRouter *VirtuSwapRouterCaller) GetMaxVirtualTradeAmountRtoN(opts *bind.CallOpts, jkPair common.Address, ikPair common.Address) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapRouter.contract.Call(opts, &out, "getMaxVirtualTradeAmountRtoN", jkPair, ikPair)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetMaxVirtualTradeAmountRtoN is a free data retrieval call binding the contract method 0xbfe151a6.
//
// Solidity: function getMaxVirtualTradeAmountRtoN(address jkPair, address ikPair) view returns(uint256 maxAmountIn)
func (_VirtuSwapRouter *VirtuSwapRouterSession) GetMaxVirtualTradeAmountRtoN(jkPair common.Address, ikPair common.Address) (*big.Int, error) {
	return _VirtuSwapRouter.Contract.GetMaxVirtualTradeAmountRtoN(&_VirtuSwapRouter.CallOpts, jkPair, ikPair)
}

// GetMaxVirtualTradeAmountRtoN is a free data retrieval call binding the contract method 0xbfe151a6.
//
// Solidity: function getMaxVirtualTradeAmountRtoN(address jkPair, address ikPair) view returns(uint256 maxAmountIn)
func (_VirtuSwapRouter *VirtuSwapRouterCallerSession) GetMaxVirtualTradeAmountRtoN(jkPair common.Address, ikPair common.Address) (*big.Int, error) {
	return _VirtuSwapRouter.Contract.GetMaxVirtualTradeAmountRtoN(&_VirtuSwapRouter.CallOpts, jkPair, ikPair)
}

// GetVirtualAmountIn is a free data retrieval call binding the contract method 0x3d38ef34.
//
// Solidity: function getVirtualAmountIn(address jkPair, address ikPair, uint256 amountOut) view returns(uint256 amountIn)
func (_VirtuSwapRouter *VirtuSwapRouterCaller) GetVirtualAmountIn(opts *bind.CallOpts, jkPair common.Address, ikPair common.Address, amountOut *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapRouter.contract.Call(opts, &out, "getVirtualAmountIn", jkPair, ikPair, amountOut)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetVirtualAmountIn is a free data retrieval call binding the contract method 0x3d38ef34.
//
// Solidity: function getVirtualAmountIn(address jkPair, address ikPair, uint256 amountOut) view returns(uint256 amountIn)
func (_VirtuSwapRouter *VirtuSwapRouterSession) GetVirtualAmountIn(jkPair common.Address, ikPair common.Address, amountOut *big.Int) (*big.Int, error) {
	return _VirtuSwapRouter.Contract.GetVirtualAmountIn(&_VirtuSwapRouter.CallOpts, jkPair, ikPair, amountOut)
}

// GetVirtualAmountIn is a free data retrieval call binding the contract method 0x3d38ef34.
//
// Solidity: function getVirtualAmountIn(address jkPair, address ikPair, uint256 amountOut) view returns(uint256 amountIn)
func (_VirtuSwapRouter *VirtuSwapRouterCallerSession) GetVirtualAmountIn(jkPair common.Address, ikPair common.Address, amountOut *big.Int) (*big.Int, error) {
	return _VirtuSwapRouter.Contract.GetVirtualAmountIn(&_VirtuSwapRouter.CallOpts, jkPair, ikPair, amountOut)
}

// GetVirtualAmountOut is a free data retrieval call binding the contract method 0x2a8ed2bd.
//
// Solidity: function getVirtualAmountOut(address jkPair, address ikPair, uint256 amountIn) view returns(uint256 amountOut)
func (_VirtuSwapRouter *VirtuSwapRouterCaller) GetVirtualAmountOut(opts *bind.CallOpts, jkPair common.Address, ikPair common.Address, amountIn *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapRouter.contract.Call(opts, &out, "getVirtualAmountOut", jkPair, ikPair, amountIn)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetVirtualAmountOut is a free data retrieval call binding the contract method 0x2a8ed2bd.
//
// Solidity: function getVirtualAmountOut(address jkPair, address ikPair, uint256 amountIn) view returns(uint256 amountOut)
func (_VirtuSwapRouter *VirtuSwapRouterSession) GetVirtualAmountOut(jkPair common.Address, ikPair common.Address, amountIn *big.Int) (*big.Int, error) {
	return _VirtuSwapRouter.Contract.GetVirtualAmountOut(&_VirtuSwapRouter.CallOpts, jkPair, ikPair, amountIn)
}

// GetVirtualAmountOut is a free data retrieval call binding the contract method 0x2a8ed2bd.
//
// Solidity: function getVirtualAmountOut(address jkPair, address ikPair, uint256 amountIn) view returns(uint256 amountOut)
func (_VirtuSwapRouter *VirtuSwapRouterCallerSession) GetVirtualAmountOut(jkPair common.Address, ikPair common.Address, amountIn *big.Int) (*big.Int, error) {
	return _VirtuSwapRouter.Contract.GetVirtualAmountOut(&_VirtuSwapRouter.CallOpts, jkPair, ikPair, amountIn)
}

// GetVirtualPool is a free data retrieval call binding the contract method 0xa8c6edc9.
//
// Solidity: function getVirtualPool(address jkPair, address ikPair) view returns((uint24,address,address,uint256,uint256,address,address,address) vPool)
func (_VirtuSwapRouter *VirtuSwapRouterCaller) GetVirtualPool(opts *bind.CallOpts, jkPair common.Address, ikPair common.Address) (VirtualPoolModel, error) {
	var out []interface{}
	err := _VirtuSwapRouter.contract.Call(opts, &out, "getVirtualPool", jkPair, ikPair)

	if err != nil {
		return *new(VirtualPoolModel), err
	}

	out0 := *abi.ConvertType(out[0], new(VirtualPoolModel)).(*VirtualPoolModel)

	return out0, err

}

// GetVirtualPool is a free data retrieval call binding the contract method 0xa8c6edc9.
//
// Solidity: function getVirtualPool(address jkPair, address ikPair) view returns((uint24,address,address,uint256,uint256,address,address,address) vPool)
func (_VirtuSwapRouter *VirtuSwapRouterSession) GetVirtualPool(jkPair common.Address, ikPair common.Address) (VirtualPoolModel, error) {
	return _VirtuSwapRouter.Contract.GetVirtualPool(&_VirtuSwapRouter.CallOpts, jkPair, ikPair)
}

// GetVirtualPool is a free data retrieval call binding the contract method 0xa8c6edc9.
//
// Solidity: function getVirtualPool(address jkPair, address ikPair) view returns((uint24,address,address,uint256,uint256,address,address,address) vPool)
func (_VirtuSwapRouter *VirtuSwapRouterCallerSession) GetVirtualPool(jkPair common.Address, ikPair common.Address) (VirtualPoolModel, error) {
	return _VirtuSwapRouter.Contract.GetVirtualPool(&_VirtuSwapRouter.CallOpts, jkPair, ikPair)
}

// GetVirtualPools is a free data retrieval call binding the contract method 0x2617cd0e.
//
// Solidity: function getVirtualPools(address token0, address token1) view returns((uint24,address,address,uint256,uint256,address,address,address)[] vPools)
func (_VirtuSwapRouter *VirtuSwapRouterCaller) GetVirtualPools(opts *bind.CallOpts, token0 common.Address, token1 common.Address) ([]VirtualPoolModel, error) {
	var out []interface{}
	err := _VirtuSwapRouter.contract.Call(opts, &out, "getVirtualPools", token0, token1)

	if err != nil {
		return *new([]VirtualPoolModel), err
	}

	out0 := *abi.ConvertType(out[0], new([]VirtualPoolModel)).(*[]VirtualPoolModel)

	return out0, err

}

// GetVirtualPools is a free data retrieval call binding the contract method 0x2617cd0e.
//
// Solidity: function getVirtualPools(address token0, address token1) view returns((uint24,address,address,uint256,uint256,address,address,address)[] vPools)
func (_VirtuSwapRouter *VirtuSwapRouterSession) GetVirtualPools(token0 common.Address, token1 common.Address) ([]VirtualPoolModel, error) {
	return _VirtuSwapRouter.Contract.GetVirtualPools(&_VirtuSwapRouter.CallOpts, token0, token1)
}

// GetVirtualPools is a free data retrieval call binding the contract method 0x2617cd0e.
//
// Solidity: function getVirtualPools(address token0, address token1) view returns((uint24,address,address,uint256,uint256,address,address,address)[] vPools)
func (_VirtuSwapRouter *VirtuSwapRouterCallerSession) GetVirtualPools(token0 common.Address, token1 common.Address) ([]VirtualPoolModel, error) {
	return _VirtuSwapRouter.Contract.GetVirtualPools(&_VirtuSwapRouter.CallOpts, token0, token1)
}

// Quote is a free data retrieval call binding the contract method 0xb6466384.
//
// Solidity: function quote(address inputToken, address outputToken, uint256 amountIn) view returns(uint256 amountOut)
func (_VirtuSwapRouter *VirtuSwapRouterCaller) Quote(opts *bind.CallOpts, inputToken common.Address, outputToken common.Address, amountIn *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _VirtuSwapRouter.contract.Call(opts, &out, "quote", inputToken, outputToken, amountIn)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Quote is a free data retrieval call binding the contract method 0xb6466384.
//
// Solidity: function quote(address inputToken, address outputToken, uint256 amountIn) view returns(uint256 amountOut)
func (_VirtuSwapRouter *VirtuSwapRouterSession) Quote(inputToken common.Address, outputToken common.Address, amountIn *big.Int) (*big.Int, error) {
	return _VirtuSwapRouter.Contract.Quote(&_VirtuSwapRouter.CallOpts, inputToken, outputToken, amountIn)
}

// Quote is a free data retrieval call binding the contract method 0xb6466384.
//
// Solidity: function quote(address inputToken, address outputToken, uint256 amountIn) view returns(uint256 amountOut)
func (_VirtuSwapRouter *VirtuSwapRouterCallerSession) Quote(inputToken common.Address, outputToken common.Address, amountIn *big.Int) (*big.Int, error) {
	return _VirtuSwapRouter.Contract.Quote(&_VirtuSwapRouter.CallOpts, inputToken, outputToken, amountIn)
}

// AddLiquidity is a paid mutator transaction binding the contract method 0xe8e33700.
//
// Solidity: function addLiquidity(address tokenA, address tokenB, uint256 amountADesired, uint256 amountBDesired, uint256 amountAMin, uint256 amountBMin, address to, uint256 deadline) returns(uint256 amountA, uint256 amountB, address pairAddress, uint256 liquidity)
func (_VirtuSwapRouter *VirtuSwapRouterTransactor) AddLiquidity(opts *bind.TransactOpts, tokenA common.Address, tokenB common.Address, amountADesired *big.Int, amountBDesired *big.Int, amountAMin *big.Int, amountBMin *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.contract.Transact(opts, "addLiquidity", tokenA, tokenB, amountADesired, amountBDesired, amountAMin, amountBMin, to, deadline)
}

// AddLiquidity is a paid mutator transaction binding the contract method 0xe8e33700.
//
// Solidity: function addLiquidity(address tokenA, address tokenB, uint256 amountADesired, uint256 amountBDesired, uint256 amountAMin, uint256 amountBMin, address to, uint256 deadline) returns(uint256 amountA, uint256 amountB, address pairAddress, uint256 liquidity)
func (_VirtuSwapRouter *VirtuSwapRouterSession) AddLiquidity(tokenA common.Address, tokenB common.Address, amountADesired *big.Int, amountBDesired *big.Int, amountAMin *big.Int, amountBMin *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.AddLiquidity(&_VirtuSwapRouter.TransactOpts, tokenA, tokenB, amountADesired, amountBDesired, amountAMin, amountBMin, to, deadline)
}

// AddLiquidity is a paid mutator transaction binding the contract method 0xe8e33700.
//
// Solidity: function addLiquidity(address tokenA, address tokenB, uint256 amountADesired, uint256 amountBDesired, uint256 amountAMin, uint256 amountBMin, address to, uint256 deadline) returns(uint256 amountA, uint256 amountB, address pairAddress, uint256 liquidity)
func (_VirtuSwapRouter *VirtuSwapRouterTransactorSession) AddLiquidity(tokenA common.Address, tokenB common.Address, amountADesired *big.Int, amountBDesired *big.Int, amountAMin *big.Int, amountBMin *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.AddLiquidity(&_VirtuSwapRouter.TransactOpts, tokenA, tokenB, amountADesired, amountBDesired, amountAMin, amountBMin, to, deadline)
}

// ChangeFactory is a paid mutator transaction binding the contract method 0x11c6e741.
//
// Solidity: function changeFactory(address _factory) returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactor) ChangeFactory(opts *bind.TransactOpts, _factory common.Address) (*types.Transaction, error) {
	return _VirtuSwapRouter.contract.Transact(opts, "changeFactory", _factory)
}

// ChangeFactory is a paid mutator transaction binding the contract method 0x11c6e741.
//
// Solidity: function changeFactory(address _factory) returns()
func (_VirtuSwapRouter *VirtuSwapRouterSession) ChangeFactory(_factory common.Address) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.ChangeFactory(&_VirtuSwapRouter.TransactOpts, _factory)
}

// ChangeFactory is a paid mutator transaction binding the contract method 0x11c6e741.
//
// Solidity: function changeFactory(address _factory) returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactorSession) ChangeFactory(_factory common.Address) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.ChangeFactory(&_VirtuSwapRouter.TransactOpts, _factory)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (_VirtuSwapRouter *VirtuSwapRouterTransactor) Multicall(opts *bind.TransactOpts, data [][]byte) (*types.Transaction, error) {
	return _VirtuSwapRouter.contract.Transact(opts, "multicall", data)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (_VirtuSwapRouter *VirtuSwapRouterSession) Multicall(data [][]byte) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.Multicall(&_VirtuSwapRouter.TransactOpts, data)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (_VirtuSwapRouter *VirtuSwapRouterTransactorSession) Multicall(data [][]byte) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.Multicall(&_VirtuSwapRouter.TransactOpts, data)
}

// RemoveLiquidity is a paid mutator transaction binding the contract method 0xbaa2abde.
//
// Solidity: function removeLiquidity(address tokenA, address tokenB, uint256 liquidity, uint256 amountAMin, uint256 amountBMin, address to, uint256 deadline) returns(uint256 amountA, uint256 amountB)
func (_VirtuSwapRouter *VirtuSwapRouterTransactor) RemoveLiquidity(opts *bind.TransactOpts, tokenA common.Address, tokenB common.Address, liquidity *big.Int, amountAMin *big.Int, amountBMin *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.contract.Transact(opts, "removeLiquidity", tokenA, tokenB, liquidity, amountAMin, amountBMin, to, deadline)
}

// RemoveLiquidity is a paid mutator transaction binding the contract method 0xbaa2abde.
//
// Solidity: function removeLiquidity(address tokenA, address tokenB, uint256 liquidity, uint256 amountAMin, uint256 amountBMin, address to, uint256 deadline) returns(uint256 amountA, uint256 amountB)
func (_VirtuSwapRouter *VirtuSwapRouterSession) RemoveLiquidity(tokenA common.Address, tokenB common.Address, liquidity *big.Int, amountAMin *big.Int, amountBMin *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.RemoveLiquidity(&_VirtuSwapRouter.TransactOpts, tokenA, tokenB, liquidity, amountAMin, amountBMin, to, deadline)
}

// RemoveLiquidity is a paid mutator transaction binding the contract method 0xbaa2abde.
//
// Solidity: function removeLiquidity(address tokenA, address tokenB, uint256 liquidity, uint256 amountAMin, uint256 amountBMin, address to, uint256 deadline) returns(uint256 amountA, uint256 amountB)
func (_VirtuSwapRouter *VirtuSwapRouterTransactorSession) RemoveLiquidity(tokenA common.Address, tokenB common.Address, liquidity *big.Int, amountAMin *big.Int, amountBMin *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.RemoveLiquidity(&_VirtuSwapRouter.TransactOpts, tokenA, tokenB, liquidity, amountAMin, amountBMin, to, deadline)
}

// SwapETHForExactTokens is a paid mutator transaction binding the contract method 0x420223cf.
//
// Solidity: function swapETHForExactTokens(address[] path, uint256 amountOut, uint256 maxAmountIn, address to, uint256 deadline) payable returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactor) SwapETHForExactTokens(opts *bind.TransactOpts, path []common.Address, amountOut *big.Int, maxAmountIn *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.contract.Transact(opts, "swapETHForExactTokens", path, amountOut, maxAmountIn, to, deadline)
}

// SwapETHForExactTokens is a paid mutator transaction binding the contract method 0x420223cf.
//
// Solidity: function swapETHForExactTokens(address[] path, uint256 amountOut, uint256 maxAmountIn, address to, uint256 deadline) payable returns()
func (_VirtuSwapRouter *VirtuSwapRouterSession) SwapETHForExactTokens(path []common.Address, amountOut *big.Int, maxAmountIn *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapETHForExactTokens(&_VirtuSwapRouter.TransactOpts, path, amountOut, maxAmountIn, to, deadline)
}

// SwapETHForExactTokens is a paid mutator transaction binding the contract method 0x420223cf.
//
// Solidity: function swapETHForExactTokens(address[] path, uint256 amountOut, uint256 maxAmountIn, address to, uint256 deadline) payable returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactorSession) SwapETHForExactTokens(path []common.Address, amountOut *big.Int, maxAmountIn *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapETHForExactTokens(&_VirtuSwapRouter.TransactOpts, path, amountOut, maxAmountIn, to, deadline)
}

// SwapExactETHForTokens is a paid mutator transaction binding the contract method 0x7d890be2.
//
// Solidity: function swapExactETHForTokens(address[] path, uint256 amountIn, uint256 minAmountOut, address to, uint256 deadline) payable returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactor) SwapExactETHForTokens(opts *bind.TransactOpts, path []common.Address, amountIn *big.Int, minAmountOut *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.contract.Transact(opts, "swapExactETHForTokens", path, amountIn, minAmountOut, to, deadline)
}

// SwapExactETHForTokens is a paid mutator transaction binding the contract method 0x7d890be2.
//
// Solidity: function swapExactETHForTokens(address[] path, uint256 amountIn, uint256 minAmountOut, address to, uint256 deadline) payable returns()
func (_VirtuSwapRouter *VirtuSwapRouterSession) SwapExactETHForTokens(path []common.Address, amountIn *big.Int, minAmountOut *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapExactETHForTokens(&_VirtuSwapRouter.TransactOpts, path, amountIn, minAmountOut, to, deadline)
}

// SwapExactETHForTokens is a paid mutator transaction binding the contract method 0x7d890be2.
//
// Solidity: function swapExactETHForTokens(address[] path, uint256 amountIn, uint256 minAmountOut, address to, uint256 deadline) payable returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactorSession) SwapExactETHForTokens(path []common.Address, amountIn *big.Int, minAmountOut *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapExactETHForTokens(&_VirtuSwapRouter.TransactOpts, path, amountIn, minAmountOut, to, deadline)
}

// SwapExactTokensForETH is a paid mutator transaction binding the contract method 0xa0b08685.
//
// Solidity: function swapExactTokensForETH(address[] path, uint256 amountIn, uint256 minAmountOut, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactor) SwapExactTokensForETH(opts *bind.TransactOpts, path []common.Address, amountIn *big.Int, minAmountOut *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.contract.Transact(opts, "swapExactTokensForETH", path, amountIn, minAmountOut, to, deadline)
}

// SwapExactTokensForETH is a paid mutator transaction binding the contract method 0xa0b08685.
//
// Solidity: function swapExactTokensForETH(address[] path, uint256 amountIn, uint256 minAmountOut, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterSession) SwapExactTokensForETH(path []common.Address, amountIn *big.Int, minAmountOut *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapExactTokensForETH(&_VirtuSwapRouter.TransactOpts, path, amountIn, minAmountOut, to, deadline)
}

// SwapExactTokensForETH is a paid mutator transaction binding the contract method 0xa0b08685.
//
// Solidity: function swapExactTokensForETH(address[] path, uint256 amountIn, uint256 minAmountOut, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactorSession) SwapExactTokensForETH(path []common.Address, amountIn *big.Int, minAmountOut *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapExactTokensForETH(&_VirtuSwapRouter.TransactOpts, path, amountIn, minAmountOut, to, deadline)
}

// SwapExactTokensForTokens is a paid mutator transaction binding the contract method 0x58046362.
//
// Solidity: function swapExactTokensForTokens(address[] path, uint256 amountIn, uint256 minAmountOut, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactor) SwapExactTokensForTokens(opts *bind.TransactOpts, path []common.Address, amountIn *big.Int, minAmountOut *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.contract.Transact(opts, "swapExactTokensForTokens", path, amountIn, minAmountOut, to, deadline)
}

// SwapExactTokensForTokens is a paid mutator transaction binding the contract method 0x58046362.
//
// Solidity: function swapExactTokensForTokens(address[] path, uint256 amountIn, uint256 minAmountOut, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterSession) SwapExactTokensForTokens(path []common.Address, amountIn *big.Int, minAmountOut *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapExactTokensForTokens(&_VirtuSwapRouter.TransactOpts, path, amountIn, minAmountOut, to, deadline)
}

// SwapExactTokensForTokens is a paid mutator transaction binding the contract method 0x58046362.
//
// Solidity: function swapExactTokensForTokens(address[] path, uint256 amountIn, uint256 minAmountOut, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactorSession) SwapExactTokensForTokens(path []common.Address, amountIn *big.Int, minAmountOut *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapExactTokensForTokens(&_VirtuSwapRouter.TransactOpts, path, amountIn, minAmountOut, to, deadline)
}

// SwapReserveETHForExactTokens is a paid mutator transaction binding the contract method 0x739bcdbb.
//
// Solidity: function swapReserveETHForExactTokens(address tokenOut, address commonToken, address ikPair, uint256 amountOut, uint256 maxAmountIn, address to, uint256 deadline) payable returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactor) SwapReserveETHForExactTokens(opts *bind.TransactOpts, tokenOut common.Address, commonToken common.Address, ikPair common.Address, amountOut *big.Int, maxAmountIn *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.contract.Transact(opts, "swapReserveETHForExactTokens", tokenOut, commonToken, ikPair, amountOut, maxAmountIn, to, deadline)
}

// SwapReserveETHForExactTokens is a paid mutator transaction binding the contract method 0x739bcdbb.
//
// Solidity: function swapReserveETHForExactTokens(address tokenOut, address commonToken, address ikPair, uint256 amountOut, uint256 maxAmountIn, address to, uint256 deadline) payable returns()
func (_VirtuSwapRouter *VirtuSwapRouterSession) SwapReserveETHForExactTokens(tokenOut common.Address, commonToken common.Address, ikPair common.Address, amountOut *big.Int, maxAmountIn *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapReserveETHForExactTokens(&_VirtuSwapRouter.TransactOpts, tokenOut, commonToken, ikPair, amountOut, maxAmountIn, to, deadline)
}

// SwapReserveETHForExactTokens is a paid mutator transaction binding the contract method 0x739bcdbb.
//
// Solidity: function swapReserveETHForExactTokens(address tokenOut, address commonToken, address ikPair, uint256 amountOut, uint256 maxAmountIn, address to, uint256 deadline) payable returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactorSession) SwapReserveETHForExactTokens(tokenOut common.Address, commonToken common.Address, ikPair common.Address, amountOut *big.Int, maxAmountIn *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapReserveETHForExactTokens(&_VirtuSwapRouter.TransactOpts, tokenOut, commonToken, ikPair, amountOut, maxAmountIn, to, deadline)
}

// SwapReserveExactETHForTokens is a paid mutator transaction binding the contract method 0xf9db40a2.
//
// Solidity: function swapReserveExactETHForTokens(address tokenOut, address commonToken, address ikPair, uint256 amountIn, uint256 minAmountOut, address to, uint256 deadline) payable returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactor) SwapReserveExactETHForTokens(opts *bind.TransactOpts, tokenOut common.Address, commonToken common.Address, ikPair common.Address, amountIn *big.Int, minAmountOut *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.contract.Transact(opts, "swapReserveExactETHForTokens", tokenOut, commonToken, ikPair, amountIn, minAmountOut, to, deadline)
}

// SwapReserveExactETHForTokens is a paid mutator transaction binding the contract method 0xf9db40a2.
//
// Solidity: function swapReserveExactETHForTokens(address tokenOut, address commonToken, address ikPair, uint256 amountIn, uint256 minAmountOut, address to, uint256 deadline) payable returns()
func (_VirtuSwapRouter *VirtuSwapRouterSession) SwapReserveExactETHForTokens(tokenOut common.Address, commonToken common.Address, ikPair common.Address, amountIn *big.Int, minAmountOut *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapReserveExactETHForTokens(&_VirtuSwapRouter.TransactOpts, tokenOut, commonToken, ikPair, amountIn, minAmountOut, to, deadline)
}

// SwapReserveExactETHForTokens is a paid mutator transaction binding the contract method 0xf9db40a2.
//
// Solidity: function swapReserveExactETHForTokens(address tokenOut, address commonToken, address ikPair, uint256 amountIn, uint256 minAmountOut, address to, uint256 deadline) payable returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactorSession) SwapReserveExactETHForTokens(tokenOut common.Address, commonToken common.Address, ikPair common.Address, amountIn *big.Int, minAmountOut *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapReserveExactETHForTokens(&_VirtuSwapRouter.TransactOpts, tokenOut, commonToken, ikPair, amountIn, minAmountOut, to, deadline)
}

// SwapReserveExactTokensForETH is a paid mutator transaction binding the contract method 0x5602a855.
//
// Solidity: function swapReserveExactTokensForETH(address tokenOut, address commonToken, address ikPair, uint256 amountIn, uint256 minAmountOut, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactor) SwapReserveExactTokensForETH(opts *bind.TransactOpts, tokenOut common.Address, commonToken common.Address, ikPair common.Address, amountIn *big.Int, minAmountOut *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.contract.Transact(opts, "swapReserveExactTokensForETH", tokenOut, commonToken, ikPair, amountIn, minAmountOut, to, deadline)
}

// SwapReserveExactTokensForETH is a paid mutator transaction binding the contract method 0x5602a855.
//
// Solidity: function swapReserveExactTokensForETH(address tokenOut, address commonToken, address ikPair, uint256 amountIn, uint256 minAmountOut, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterSession) SwapReserveExactTokensForETH(tokenOut common.Address, commonToken common.Address, ikPair common.Address, amountIn *big.Int, minAmountOut *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapReserveExactTokensForETH(&_VirtuSwapRouter.TransactOpts, tokenOut, commonToken, ikPair, amountIn, minAmountOut, to, deadline)
}

// SwapReserveExactTokensForETH is a paid mutator transaction binding the contract method 0x5602a855.
//
// Solidity: function swapReserveExactTokensForETH(address tokenOut, address commonToken, address ikPair, uint256 amountIn, uint256 minAmountOut, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactorSession) SwapReserveExactTokensForETH(tokenOut common.Address, commonToken common.Address, ikPair common.Address, amountIn *big.Int, minAmountOut *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapReserveExactTokensForETH(&_VirtuSwapRouter.TransactOpts, tokenOut, commonToken, ikPair, amountIn, minAmountOut, to, deadline)
}

// SwapReserveExactTokensForTokens is a paid mutator transaction binding the contract method 0x5caf6ff0.
//
// Solidity: function swapReserveExactTokensForTokens(address tokenOut, address commonToken, address ikPair, uint256 amountIn, uint256 minAmountOut, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactor) SwapReserveExactTokensForTokens(opts *bind.TransactOpts, tokenOut common.Address, commonToken common.Address, ikPair common.Address, amountIn *big.Int, minAmountOut *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.contract.Transact(opts, "swapReserveExactTokensForTokens", tokenOut, commonToken, ikPair, amountIn, minAmountOut, to, deadline)
}

// SwapReserveExactTokensForTokens is a paid mutator transaction binding the contract method 0x5caf6ff0.
//
// Solidity: function swapReserveExactTokensForTokens(address tokenOut, address commonToken, address ikPair, uint256 amountIn, uint256 minAmountOut, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterSession) SwapReserveExactTokensForTokens(tokenOut common.Address, commonToken common.Address, ikPair common.Address, amountIn *big.Int, minAmountOut *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapReserveExactTokensForTokens(&_VirtuSwapRouter.TransactOpts, tokenOut, commonToken, ikPair, amountIn, minAmountOut, to, deadline)
}

// SwapReserveExactTokensForTokens is a paid mutator transaction binding the contract method 0x5caf6ff0.
//
// Solidity: function swapReserveExactTokensForTokens(address tokenOut, address commonToken, address ikPair, uint256 amountIn, uint256 minAmountOut, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactorSession) SwapReserveExactTokensForTokens(tokenOut common.Address, commonToken common.Address, ikPair common.Address, amountIn *big.Int, minAmountOut *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapReserveExactTokensForTokens(&_VirtuSwapRouter.TransactOpts, tokenOut, commonToken, ikPair, amountIn, minAmountOut, to, deadline)
}

// SwapReserveTokensForExactETH is a paid mutator transaction binding the contract method 0x7950024d.
//
// Solidity: function swapReserveTokensForExactETH(address tokenOut, address commonToken, address ikPair, uint256 amountOut, uint256 maxAmountIn, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactor) SwapReserveTokensForExactETH(opts *bind.TransactOpts, tokenOut common.Address, commonToken common.Address, ikPair common.Address, amountOut *big.Int, maxAmountIn *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.contract.Transact(opts, "swapReserveTokensForExactETH", tokenOut, commonToken, ikPair, amountOut, maxAmountIn, to, deadline)
}

// SwapReserveTokensForExactETH is a paid mutator transaction binding the contract method 0x7950024d.
//
// Solidity: function swapReserveTokensForExactETH(address tokenOut, address commonToken, address ikPair, uint256 amountOut, uint256 maxAmountIn, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterSession) SwapReserveTokensForExactETH(tokenOut common.Address, commonToken common.Address, ikPair common.Address, amountOut *big.Int, maxAmountIn *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapReserveTokensForExactETH(&_VirtuSwapRouter.TransactOpts, tokenOut, commonToken, ikPair, amountOut, maxAmountIn, to, deadline)
}

// SwapReserveTokensForExactETH is a paid mutator transaction binding the contract method 0x7950024d.
//
// Solidity: function swapReserveTokensForExactETH(address tokenOut, address commonToken, address ikPair, uint256 amountOut, uint256 maxAmountIn, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactorSession) SwapReserveTokensForExactETH(tokenOut common.Address, commonToken common.Address, ikPair common.Address, amountOut *big.Int, maxAmountIn *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapReserveTokensForExactETH(&_VirtuSwapRouter.TransactOpts, tokenOut, commonToken, ikPair, amountOut, maxAmountIn, to, deadline)
}

// SwapReserveTokensForExactTokens is a paid mutator transaction binding the contract method 0x870822df.
//
// Solidity: function swapReserveTokensForExactTokens(address tokenOut, address commonToken, address ikPair, uint256 amountOut, uint256 maxAmountIn, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactor) SwapReserveTokensForExactTokens(opts *bind.TransactOpts, tokenOut common.Address, commonToken common.Address, ikPair common.Address, amountOut *big.Int, maxAmountIn *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.contract.Transact(opts, "swapReserveTokensForExactTokens", tokenOut, commonToken, ikPair, amountOut, maxAmountIn, to, deadline)
}

// SwapReserveTokensForExactTokens is a paid mutator transaction binding the contract method 0x870822df.
//
// Solidity: function swapReserveTokensForExactTokens(address tokenOut, address commonToken, address ikPair, uint256 amountOut, uint256 maxAmountIn, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterSession) SwapReserveTokensForExactTokens(tokenOut common.Address, commonToken common.Address, ikPair common.Address, amountOut *big.Int, maxAmountIn *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapReserveTokensForExactTokens(&_VirtuSwapRouter.TransactOpts, tokenOut, commonToken, ikPair, amountOut, maxAmountIn, to, deadline)
}

// SwapReserveTokensForExactTokens is a paid mutator transaction binding the contract method 0x870822df.
//
// Solidity: function swapReserveTokensForExactTokens(address tokenOut, address commonToken, address ikPair, uint256 amountOut, uint256 maxAmountIn, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactorSession) SwapReserveTokensForExactTokens(tokenOut common.Address, commonToken common.Address, ikPair common.Address, amountOut *big.Int, maxAmountIn *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapReserveTokensForExactTokens(&_VirtuSwapRouter.TransactOpts, tokenOut, commonToken, ikPair, amountOut, maxAmountIn, to, deadline)
}

// SwapTokensForExactETH is a paid mutator transaction binding the contract method 0x0f9940c2.
//
// Solidity: function swapTokensForExactETH(address[] path, uint256 amountOut, uint256 maxAmountIn, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactor) SwapTokensForExactETH(opts *bind.TransactOpts, path []common.Address, amountOut *big.Int, maxAmountIn *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.contract.Transact(opts, "swapTokensForExactETH", path, amountOut, maxAmountIn, to, deadline)
}

// SwapTokensForExactETH is a paid mutator transaction binding the contract method 0x0f9940c2.
//
// Solidity: function swapTokensForExactETH(address[] path, uint256 amountOut, uint256 maxAmountIn, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterSession) SwapTokensForExactETH(path []common.Address, amountOut *big.Int, maxAmountIn *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapTokensForExactETH(&_VirtuSwapRouter.TransactOpts, path, amountOut, maxAmountIn, to, deadline)
}

// SwapTokensForExactETH is a paid mutator transaction binding the contract method 0x0f9940c2.
//
// Solidity: function swapTokensForExactETH(address[] path, uint256 amountOut, uint256 maxAmountIn, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactorSession) SwapTokensForExactETH(path []common.Address, amountOut *big.Int, maxAmountIn *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapTokensForExactETH(&_VirtuSwapRouter.TransactOpts, path, amountOut, maxAmountIn, to, deadline)
}

// SwapTokensForExactTokens is a paid mutator transaction binding the contract method 0x36b606fa.
//
// Solidity: function swapTokensForExactTokens(address[] path, uint256 amountOut, uint256 maxAmountIn, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactor) SwapTokensForExactTokens(opts *bind.TransactOpts, path []common.Address, amountOut *big.Int, maxAmountIn *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.contract.Transact(opts, "swapTokensForExactTokens", path, amountOut, maxAmountIn, to, deadline)
}

// SwapTokensForExactTokens is a paid mutator transaction binding the contract method 0x36b606fa.
//
// Solidity: function swapTokensForExactTokens(address[] path, uint256 amountOut, uint256 maxAmountIn, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterSession) SwapTokensForExactTokens(path []common.Address, amountOut *big.Int, maxAmountIn *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapTokensForExactTokens(&_VirtuSwapRouter.TransactOpts, path, amountOut, maxAmountIn, to, deadline)
}

// SwapTokensForExactTokens is a paid mutator transaction binding the contract method 0x36b606fa.
//
// Solidity: function swapTokensForExactTokens(address[] path, uint256 amountOut, uint256 maxAmountIn, address to, uint256 deadline) returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactorSession) SwapTokensForExactTokens(path []common.Address, amountOut *big.Int, maxAmountIn *big.Int, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.SwapTokensForExactTokens(&_VirtuSwapRouter.TransactOpts, path, amountOut, maxAmountIn, to, deadline)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtuSwapRouter.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_VirtuSwapRouter *VirtuSwapRouterSession) Receive() (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.Receive(&_VirtuSwapRouter.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_VirtuSwapRouter *VirtuSwapRouterTransactorSession) Receive() (*types.Transaction, error) {
	return _VirtuSwapRouter.Contract.Receive(&_VirtuSwapRouter.TransactOpts)
}

// VirtuSwapRouterRouterFactoryChangedIterator is returned from FilterRouterFactoryChanged and is used to iterate over the raw logs and unpacked data for RouterFactoryChanged events raised by the VirtuSwapRouter contract.
type VirtuSwapRouterRouterFactoryChangedIterator struct {
	Event *VirtuSwapRouterRouterFactoryChanged // Event containing the contract specifics and raw log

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
func (it *VirtuSwapRouterRouterFactoryChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapRouterRouterFactoryChanged)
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
		it.Event = new(VirtuSwapRouterRouterFactoryChanged)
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
func (it *VirtuSwapRouterRouterFactoryChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapRouterRouterFactoryChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapRouterRouterFactoryChanged represents a RouterFactoryChanged event raised by the VirtuSwapRouter contract.
type VirtuSwapRouterRouterFactoryChanged struct {
	NewFactoryAddress common.Address
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRouterFactoryChanged is a free log retrieval operation binding the contract event 0x6167d43c236d17aaa711f8498961fc09fb37c0f1de8cc3f39f1168ddf9a69931.
//
// Solidity: event RouterFactoryChanged(address newFactoryAddress)
func (_VirtuSwapRouter *VirtuSwapRouterFilterer) FilterRouterFactoryChanged(opts *bind.FilterOpts) (*VirtuSwapRouterRouterFactoryChangedIterator, error) {

	logs, sub, err := _VirtuSwapRouter.contract.FilterLogs(opts, "RouterFactoryChanged")
	if err != nil {
		return nil, err
	}
	return &VirtuSwapRouterRouterFactoryChangedIterator{contract: _VirtuSwapRouter.contract, event: "RouterFactoryChanged", logs: logs, sub: sub}, nil
}

// WatchRouterFactoryChanged is a free log subscription operation binding the contract event 0x6167d43c236d17aaa711f8498961fc09fb37c0f1de8cc3f39f1168ddf9a69931.
//
// Solidity: event RouterFactoryChanged(address newFactoryAddress)
func (_VirtuSwapRouter *VirtuSwapRouterFilterer) WatchRouterFactoryChanged(opts *bind.WatchOpts, sink chan<- *VirtuSwapRouterRouterFactoryChanged) (event.Subscription, error) {

	logs, sub, err := _VirtuSwapRouter.contract.WatchLogs(opts, "RouterFactoryChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapRouterRouterFactoryChanged)
				if err := _VirtuSwapRouter.contract.UnpackLog(event, "RouterFactoryChanged", log); err != nil {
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

// ParseRouterFactoryChanged is a log parse operation binding the contract event 0x6167d43c236d17aaa711f8498961fc09fb37c0f1de8cc3f39f1168ddf9a69931.
//
// Solidity: event RouterFactoryChanged(address newFactoryAddress)
func (_VirtuSwapRouter *VirtuSwapRouterFilterer) ParseRouterFactoryChanged(log types.Log) (*VirtuSwapRouterRouterFactoryChanged, error) {
	event := new(VirtuSwapRouterRouterFactoryChanged)
	if err := _VirtuSwapRouter.contract.UnpackLog(event, "RouterFactoryChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtuSwapRouterSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the VirtuSwapRouter contract.
type VirtuSwapRouterSwapIterator struct {
	Event *VirtuSwapRouterSwap // Event containing the contract specifics and raw log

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
func (it *VirtuSwapRouterSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtuSwapRouterSwap)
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
		it.Event = new(VirtuSwapRouterSwap)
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
func (it *VirtuSwapRouterSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtuSwapRouterSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtuSwapRouterSwap represents a Swap event raised by the VirtuSwapRouter contract.
type VirtuSwapRouterSwap struct {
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
func (_VirtuSwapRouter *VirtuSwapRouterFilterer) FilterSwap(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*VirtuSwapRouterSwapIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VirtuSwapRouter.contract.FilterLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &VirtuSwapRouterSwapIterator{contract: _VirtuSwapRouter.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0x54787c404bb33c88e86f4baf88183a3b0141d0a848e6a9f7a13b66ae3a9b73d1.
//
// Solidity: event Swap(address indexed sender, address tokenIn, address tokenOut, uint256 amountIn, uint256 amountOut, address indexed to)
func (_VirtuSwapRouter *VirtuSwapRouterFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *VirtuSwapRouterSwap, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VirtuSwapRouter.contract.WatchLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtuSwapRouterSwap)
				if err := _VirtuSwapRouter.contract.UnpackLog(event, "Swap", log); err != nil {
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
func (_VirtuSwapRouter *VirtuSwapRouterFilterer) ParseSwap(log types.Log) (*VirtuSwapRouterSwap, error) {
	event := new(VirtuSwapRouterSwap)
	if err := _VirtuSwapRouter.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
