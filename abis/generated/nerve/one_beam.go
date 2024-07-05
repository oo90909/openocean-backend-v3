// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package nerve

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

// OneBeamMetaData contains all meta data concerning the OneBeam contract.
var OneBeamMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"tokenAmounts\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"fees\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"invariant\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"tokenSupply\",\"type\":\"uint256\"}],\"name\":\"AddLiquidity\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"CollectProtocolFee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newController\",\"type\":\"address\"}],\"name\":\"FeeControllerChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newController\",\"type\":\"address\"}],\"name\":\"FeeDistributorChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"adminFee\",\"type\":\"uint256\"}],\"name\":\"NewFee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldA\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newA\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"initialTime\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"futureTime\",\"type\":\"uint256\"}],\"name\":\"RampA\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"tokenAmounts\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"fees\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"tokenSupply\",\"type\":\"uint256\"}],\"name\":\"RemoveLiquidity\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"tokenAmounts\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"fees\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"invariant\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"tokenSupply\",\"type\":\"uint256\"}],\"name\":\"RemoveLiquidityImbalance\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"tokenIndex\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"tokenAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"coinAmount\",\"type\":\"uint256\"}],\"name\":\"RemoveLiquidityOne\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"A\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"StopRampA\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"buyer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"soldId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"tokensSold\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"boughtId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"tokensBought\",\"type\":\"uint256\"}],\"name\":\"TokenExchange\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"MAX_A\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_ADMIN_FEE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_A_CHANGE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_SWAP_FEE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MIN_RAMP_TIME\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amounts\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"minMintAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"addLiquidity\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"calculateRemoveLiquidity\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"index\",\"type\":\"uint8\"}],\"name\":\"calculateRemoveLiquidityOneToken\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"inIndex\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"outIndex\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"inAmount\",\"type\":\"uint256\"}],\"name\":\"calculateSwap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amounts\",\"type\":\"uint256[]\"},{\"internalType\":\"bool\",\"name\":\"deposit\",\"type\":\"bool\"}],\"name\":\"calculateTokenAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeController\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeDistributor\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getA\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAPrecise\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"index\",\"type\":\"uint8\"}],\"name\":\"getAdminBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAdminBalances\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"adminBalances\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLpToken\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNumberOfTokens\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"index\",\"type\":\"uint8\"}],\"name\":\"getToken\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"index\",\"type\":\"uint8\"}],\"name\":\"getTokenBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTokenBalances\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"getTokenIndex\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"index\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTokenPrecisionMultipliers\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTokens\",\"outputs\":[{\"internalType\":\"contractIERC20[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVirtualPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_coins\",\"type\":\"address[]\"},{\"internalType\":\"uint8[]\",\"name\":\"_decimals\",\"type\":\"uint8[]\"},{\"internalType\":\"string\",\"name\":\"lpTokenName\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"lpTokenSymbol\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_A\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_fee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_adminFee\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_feeDistributor\",\"type\":\"address\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"futureA\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"futureATime\",\"type\":\"uint256\"}],\"name\":\"rampA\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"lpAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"minAmounts\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"removeLiquidity\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amounts\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"maxBurnAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"removeLiquidityImbalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"lpAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"index\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"minAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"removeLiquidityOneToken\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newSwapFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"newAdminFee\",\"type\":\"uint256\"}],\"name\":\"setFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_feeController\",\"type\":\"address\"}],\"name\":\"setFeeController\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_feeDistributor\",\"type\":\"address\"}],\"name\":\"setFeeDistributor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stopRampA\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"fromIndex\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"toIndex\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"inAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minOutAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"swap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"swapStorage\",\"outputs\":[{\"internalType\":\"contractLPToken\",\"name\":\"lpToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"adminFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"initialA\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"futureA\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"initialATime\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"futureATime\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"tokenIndexes\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdrawAdminFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// OneBeamABI is the input ABI used to generate the binding from.
// Deprecated: Use OneBeamMetaData.ABI instead.
var OneBeamABI = OneBeamMetaData.ABI

// OneBeam is an auto generated Go binding around an Ethereum contract.
type OneBeam struct {
	OneBeamCaller     // Read-only binding to the contract
	OneBeamTransactor // Write-only binding to the contract
	OneBeamFilterer   // Log filterer for contract events
}

// OneBeamCaller is an auto generated read-only Go binding around an Ethereum contract.
type OneBeamCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OneBeamTransactor is an auto generated write-only Go binding around an Ethereum contract.
type OneBeamTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OneBeamFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type OneBeamFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OneBeamSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type OneBeamSession struct {
	Contract     *OneBeam          // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// OneBeamCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type OneBeamCallerSession struct {
	Contract *OneBeamCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts  // Call options to use throughout this session
}

// OneBeamTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type OneBeamTransactorSession struct {
	Contract     *OneBeamTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// OneBeamRaw is an auto generated low-level Go binding around an Ethereum contract.
type OneBeamRaw struct {
	Contract *OneBeam // Generic contract binding to access the raw methods on
}

// OneBeamCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type OneBeamCallerRaw struct {
	Contract *OneBeamCaller // Generic read-only contract binding to access the raw methods on
}

// OneBeamTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type OneBeamTransactorRaw struct {
	Contract *OneBeamTransactor // Generic write-only contract binding to access the raw methods on
}

// NewOneBeam creates a new instance of OneBeam, bound to a specific deployed contract.
func NewOneBeam(address common.Address, backend bind.ContractBackend) (*OneBeam, error) {
	contract, err := bindOneBeam(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &OneBeam{OneBeamCaller: OneBeamCaller{contract: contract}, OneBeamTransactor: OneBeamTransactor{contract: contract}, OneBeamFilterer: OneBeamFilterer{contract: contract}}, nil
}

// NewOneBeamCaller creates a new read-only instance of OneBeam, bound to a specific deployed contract.
func NewOneBeamCaller(address common.Address, caller bind.ContractCaller) (*OneBeamCaller, error) {
	contract, err := bindOneBeam(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &OneBeamCaller{contract: contract}, nil
}

// NewOneBeamTransactor creates a new write-only instance of OneBeam, bound to a specific deployed contract.
func NewOneBeamTransactor(address common.Address, transactor bind.ContractTransactor) (*OneBeamTransactor, error) {
	contract, err := bindOneBeam(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &OneBeamTransactor{contract: contract}, nil
}

// NewOneBeamFilterer creates a new log filterer instance of OneBeam, bound to a specific deployed contract.
func NewOneBeamFilterer(address common.Address, filterer bind.ContractFilterer) (*OneBeamFilterer, error) {
	contract, err := bindOneBeam(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &OneBeamFilterer{contract: contract}, nil
}

// bindOneBeam binds a generic wrapper to an already deployed contract.
func bindOneBeam(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := OneBeamMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_OneBeam *OneBeamRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _OneBeam.Contract.OneBeamCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_OneBeam *OneBeamRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OneBeam.Contract.OneBeamTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_OneBeam *OneBeamRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _OneBeam.Contract.OneBeamTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_OneBeam *OneBeamCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _OneBeam.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_OneBeam *OneBeamTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OneBeam.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_OneBeam *OneBeamTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _OneBeam.Contract.contract.Transact(opts, method, params...)
}

// MAXA is a free data retrieval call binding the contract method 0x39698415.
//
// Solidity: function MAX_A() view returns(uint256)
func (_OneBeam *OneBeamCaller) MAXA(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "MAX_A")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXA is a free data retrieval call binding the contract method 0x39698415.
//
// Solidity: function MAX_A() view returns(uint256)
func (_OneBeam *OneBeamSession) MAXA() (*big.Int, error) {
	return _OneBeam.Contract.MAXA(&_OneBeam.CallOpts)
}

// MAXA is a free data retrieval call binding the contract method 0x39698415.
//
// Solidity: function MAX_A() view returns(uint256)
func (_OneBeam *OneBeamCallerSession) MAXA() (*big.Int, error) {
	return _OneBeam.Contract.MAXA(&_OneBeam.CallOpts)
}

// MAXADMINFEE is a free data retrieval call binding the contract method 0xf3de0362.
//
// Solidity: function MAX_ADMIN_FEE() view returns(uint256)
func (_OneBeam *OneBeamCaller) MAXADMINFEE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "MAX_ADMIN_FEE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXADMINFEE is a free data retrieval call binding the contract method 0xf3de0362.
//
// Solidity: function MAX_ADMIN_FEE() view returns(uint256)
func (_OneBeam *OneBeamSession) MAXADMINFEE() (*big.Int, error) {
	return _OneBeam.Contract.MAXADMINFEE(&_OneBeam.CallOpts)
}

// MAXADMINFEE is a free data retrieval call binding the contract method 0xf3de0362.
//
// Solidity: function MAX_ADMIN_FEE() view returns(uint256)
func (_OneBeam *OneBeamCallerSession) MAXADMINFEE() (*big.Int, error) {
	return _OneBeam.Contract.MAXADMINFEE(&_OneBeam.CallOpts)
}

// MAXACHANGE is a free data retrieval call binding the contract method 0xab5ac061.
//
// Solidity: function MAX_A_CHANGE() view returns(uint256)
func (_OneBeam *OneBeamCaller) MAXACHANGE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "MAX_A_CHANGE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXACHANGE is a free data retrieval call binding the contract method 0xab5ac061.
//
// Solidity: function MAX_A_CHANGE() view returns(uint256)
func (_OneBeam *OneBeamSession) MAXACHANGE() (*big.Int, error) {
	return _OneBeam.Contract.MAXACHANGE(&_OneBeam.CallOpts)
}

// MAXACHANGE is a free data retrieval call binding the contract method 0xab5ac061.
//
// Solidity: function MAX_A_CHANGE() view returns(uint256)
func (_OneBeam *OneBeamCallerSession) MAXACHANGE() (*big.Int, error) {
	return _OneBeam.Contract.MAXACHANGE(&_OneBeam.CallOpts)
}

// MAXSWAPFEE is a free data retrieval call binding the contract method 0xab3d8544.
//
// Solidity: function MAX_SWAP_FEE() view returns(uint256)
func (_OneBeam *OneBeamCaller) MAXSWAPFEE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "MAX_SWAP_FEE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXSWAPFEE is a free data retrieval call binding the contract method 0xab3d8544.
//
// Solidity: function MAX_SWAP_FEE() view returns(uint256)
func (_OneBeam *OneBeamSession) MAXSWAPFEE() (*big.Int, error) {
	return _OneBeam.Contract.MAXSWAPFEE(&_OneBeam.CallOpts)
}

// MAXSWAPFEE is a free data retrieval call binding the contract method 0xab3d8544.
//
// Solidity: function MAX_SWAP_FEE() view returns(uint256)
func (_OneBeam *OneBeamCallerSession) MAXSWAPFEE() (*big.Int, error) {
	return _OneBeam.Contract.MAXSWAPFEE(&_OneBeam.CallOpts)
}

// MINRAMPTIME is a free data retrieval call binding the contract method 0x06e9481c.
//
// Solidity: function MIN_RAMP_TIME() view returns(uint256)
func (_OneBeam *OneBeamCaller) MINRAMPTIME(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "MIN_RAMP_TIME")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MINRAMPTIME is a free data retrieval call binding the contract method 0x06e9481c.
//
// Solidity: function MIN_RAMP_TIME() view returns(uint256)
func (_OneBeam *OneBeamSession) MINRAMPTIME() (*big.Int, error) {
	return _OneBeam.Contract.MINRAMPTIME(&_OneBeam.CallOpts)
}

// MINRAMPTIME is a free data retrieval call binding the contract method 0x06e9481c.
//
// Solidity: function MIN_RAMP_TIME() view returns(uint256)
func (_OneBeam *OneBeamCallerSession) MINRAMPTIME() (*big.Int, error) {
	return _OneBeam.Contract.MINRAMPTIME(&_OneBeam.CallOpts)
}

// CalculateRemoveLiquidity is a free data retrieval call binding the contract method 0xf2fad2b6.
//
// Solidity: function calculateRemoveLiquidity(uint256 amount) view returns(uint256[])
func (_OneBeam *OneBeamCaller) CalculateRemoveLiquidity(opts *bind.CallOpts, amount *big.Int) ([]*big.Int, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "calculateRemoveLiquidity", amount)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// CalculateRemoveLiquidity is a free data retrieval call binding the contract method 0xf2fad2b6.
//
// Solidity: function calculateRemoveLiquidity(uint256 amount) view returns(uint256[])
func (_OneBeam *OneBeamSession) CalculateRemoveLiquidity(amount *big.Int) ([]*big.Int, error) {
	return _OneBeam.Contract.CalculateRemoveLiquidity(&_OneBeam.CallOpts, amount)
}

// CalculateRemoveLiquidity is a free data retrieval call binding the contract method 0xf2fad2b6.
//
// Solidity: function calculateRemoveLiquidity(uint256 amount) view returns(uint256[])
func (_OneBeam *OneBeamCallerSession) CalculateRemoveLiquidity(amount *big.Int) ([]*big.Int, error) {
	return _OneBeam.Contract.CalculateRemoveLiquidity(&_OneBeam.CallOpts, amount)
}

// CalculateRemoveLiquidityOneToken is a free data retrieval call binding the contract method 0x342a87a1.
//
// Solidity: function calculateRemoveLiquidityOneToken(uint256 amount, uint8 index) view returns(uint256)
func (_OneBeam *OneBeamCaller) CalculateRemoveLiquidityOneToken(opts *bind.CallOpts, amount *big.Int, index uint8) (*big.Int, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "calculateRemoveLiquidityOneToken", amount, index)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CalculateRemoveLiquidityOneToken is a free data retrieval call binding the contract method 0x342a87a1.
//
// Solidity: function calculateRemoveLiquidityOneToken(uint256 amount, uint8 index) view returns(uint256)
func (_OneBeam *OneBeamSession) CalculateRemoveLiquidityOneToken(amount *big.Int, index uint8) (*big.Int, error) {
	return _OneBeam.Contract.CalculateRemoveLiquidityOneToken(&_OneBeam.CallOpts, amount, index)
}

// CalculateRemoveLiquidityOneToken is a free data retrieval call binding the contract method 0x342a87a1.
//
// Solidity: function calculateRemoveLiquidityOneToken(uint256 amount, uint8 index) view returns(uint256)
func (_OneBeam *OneBeamCallerSession) CalculateRemoveLiquidityOneToken(amount *big.Int, index uint8) (*big.Int, error) {
	return _OneBeam.Contract.CalculateRemoveLiquidityOneToken(&_OneBeam.CallOpts, amount, index)
}

// CalculateSwap is a free data retrieval call binding the contract method 0xa95b089f.
//
// Solidity: function calculateSwap(uint8 inIndex, uint8 outIndex, uint256 inAmount) view returns(uint256)
func (_OneBeam *OneBeamCaller) CalculateSwap(opts *bind.CallOpts, inIndex uint8, outIndex uint8, inAmount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "calculateSwap", inIndex, outIndex, inAmount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CalculateSwap is a free data retrieval call binding the contract method 0xa95b089f.
//
// Solidity: function calculateSwap(uint8 inIndex, uint8 outIndex, uint256 inAmount) view returns(uint256)
func (_OneBeam *OneBeamSession) CalculateSwap(inIndex uint8, outIndex uint8, inAmount *big.Int) (*big.Int, error) {
	return _OneBeam.Contract.CalculateSwap(&_OneBeam.CallOpts, inIndex, outIndex, inAmount)
}

// CalculateSwap is a free data retrieval call binding the contract method 0xa95b089f.
//
// Solidity: function calculateSwap(uint8 inIndex, uint8 outIndex, uint256 inAmount) view returns(uint256)
func (_OneBeam *OneBeamCallerSession) CalculateSwap(inIndex uint8, outIndex uint8, inAmount *big.Int) (*big.Int, error) {
	return _OneBeam.Contract.CalculateSwap(&_OneBeam.CallOpts, inIndex, outIndex, inAmount)
}

// CalculateTokenAmount is a free data retrieval call binding the contract method 0xe6ab2806.
//
// Solidity: function calculateTokenAmount(uint256[] amounts, bool deposit) view returns(uint256)
func (_OneBeam *OneBeamCaller) CalculateTokenAmount(opts *bind.CallOpts, amounts []*big.Int, deposit bool) (*big.Int, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "calculateTokenAmount", amounts, deposit)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CalculateTokenAmount is a free data retrieval call binding the contract method 0xe6ab2806.
//
// Solidity: function calculateTokenAmount(uint256[] amounts, bool deposit) view returns(uint256)
func (_OneBeam *OneBeamSession) CalculateTokenAmount(amounts []*big.Int, deposit bool) (*big.Int, error) {
	return _OneBeam.Contract.CalculateTokenAmount(&_OneBeam.CallOpts, amounts, deposit)
}

// CalculateTokenAmount is a free data retrieval call binding the contract method 0xe6ab2806.
//
// Solidity: function calculateTokenAmount(uint256[] amounts, bool deposit) view returns(uint256)
func (_OneBeam *OneBeamCallerSession) CalculateTokenAmount(amounts []*big.Int, deposit bool) (*big.Int, error) {
	return _OneBeam.Contract.CalculateTokenAmount(&_OneBeam.CallOpts, amounts, deposit)
}

// FeeController is a free data retrieval call binding the contract method 0x6999b377.
//
// Solidity: function feeController() view returns(address)
func (_OneBeam *OneBeamCaller) FeeController(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "feeController")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FeeController is a free data retrieval call binding the contract method 0x6999b377.
//
// Solidity: function feeController() view returns(address)
func (_OneBeam *OneBeamSession) FeeController() (common.Address, error) {
	return _OneBeam.Contract.FeeController(&_OneBeam.CallOpts)
}

// FeeController is a free data retrieval call binding the contract method 0x6999b377.
//
// Solidity: function feeController() view returns(address)
func (_OneBeam *OneBeamCallerSession) FeeController() (common.Address, error) {
	return _OneBeam.Contract.FeeController(&_OneBeam.CallOpts)
}

// FeeDistributor is a free data retrieval call binding the contract method 0x0d43e8ad.
//
// Solidity: function feeDistributor() view returns(address)
func (_OneBeam *OneBeamCaller) FeeDistributor(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "feeDistributor")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FeeDistributor is a free data retrieval call binding the contract method 0x0d43e8ad.
//
// Solidity: function feeDistributor() view returns(address)
func (_OneBeam *OneBeamSession) FeeDistributor() (common.Address, error) {
	return _OneBeam.Contract.FeeDistributor(&_OneBeam.CallOpts)
}

// FeeDistributor is a free data retrieval call binding the contract method 0x0d43e8ad.
//
// Solidity: function feeDistributor() view returns(address)
func (_OneBeam *OneBeamCallerSession) FeeDistributor() (common.Address, error) {
	return _OneBeam.Contract.FeeDistributor(&_OneBeam.CallOpts)
}

// GetA is a free data retrieval call binding the contract method 0xd46300fd.
//
// Solidity: function getA() view returns(uint256)
func (_OneBeam *OneBeamCaller) GetA(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "getA")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetA is a free data retrieval call binding the contract method 0xd46300fd.
//
// Solidity: function getA() view returns(uint256)
func (_OneBeam *OneBeamSession) GetA() (*big.Int, error) {
	return _OneBeam.Contract.GetA(&_OneBeam.CallOpts)
}

// GetA is a free data retrieval call binding the contract method 0xd46300fd.
//
// Solidity: function getA() view returns(uint256)
func (_OneBeam *OneBeamCallerSession) GetA() (*big.Int, error) {
	return _OneBeam.Contract.GetA(&_OneBeam.CallOpts)
}

// GetAPrecise is a free data retrieval call binding the contract method 0x0ba81959.
//
// Solidity: function getAPrecise() view returns(uint256)
func (_OneBeam *OneBeamCaller) GetAPrecise(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "getAPrecise")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAPrecise is a free data retrieval call binding the contract method 0x0ba81959.
//
// Solidity: function getAPrecise() view returns(uint256)
func (_OneBeam *OneBeamSession) GetAPrecise() (*big.Int, error) {
	return _OneBeam.Contract.GetAPrecise(&_OneBeam.CallOpts)
}

// GetAPrecise is a free data retrieval call binding the contract method 0x0ba81959.
//
// Solidity: function getAPrecise() view returns(uint256)
func (_OneBeam *OneBeamCallerSession) GetAPrecise() (*big.Int, error) {
	return _OneBeam.Contract.GetAPrecise(&_OneBeam.CallOpts)
}

// GetAdminBalance is a free data retrieval call binding the contract method 0x8554a7d4.
//
// Solidity: function getAdminBalance(uint8 index) view returns(uint256)
func (_OneBeam *OneBeamCaller) GetAdminBalance(opts *bind.CallOpts, index uint8) (*big.Int, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "getAdminBalance", index)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAdminBalance is a free data retrieval call binding the contract method 0x8554a7d4.
//
// Solidity: function getAdminBalance(uint8 index) view returns(uint256)
func (_OneBeam *OneBeamSession) GetAdminBalance(index uint8) (*big.Int, error) {
	return _OneBeam.Contract.GetAdminBalance(&_OneBeam.CallOpts, index)
}

// GetAdminBalance is a free data retrieval call binding the contract method 0x8554a7d4.
//
// Solidity: function getAdminBalance(uint8 index) view returns(uint256)
func (_OneBeam *OneBeamCallerSession) GetAdminBalance(index uint8) (*big.Int, error) {
	return _OneBeam.Contract.GetAdminBalance(&_OneBeam.CallOpts, index)
}

// GetAdminBalances is a free data retrieval call binding the contract method 0x18f52ce2.
//
// Solidity: function getAdminBalances() view returns(uint256[] adminBalances)
func (_OneBeam *OneBeamCaller) GetAdminBalances(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "getAdminBalances")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetAdminBalances is a free data retrieval call binding the contract method 0x18f52ce2.
//
// Solidity: function getAdminBalances() view returns(uint256[] adminBalances)
func (_OneBeam *OneBeamSession) GetAdminBalances() ([]*big.Int, error) {
	return _OneBeam.Contract.GetAdminBalances(&_OneBeam.CallOpts)
}

// GetAdminBalances is a free data retrieval call binding the contract method 0x18f52ce2.
//
// Solidity: function getAdminBalances() view returns(uint256[] adminBalances)
func (_OneBeam *OneBeamCallerSession) GetAdminBalances() ([]*big.Int, error) {
	return _OneBeam.Contract.GetAdminBalances(&_OneBeam.CallOpts)
}

// GetLpToken is a free data retrieval call binding the contract method 0x8214f5a4.
//
// Solidity: function getLpToken() view returns(address)
func (_OneBeam *OneBeamCaller) GetLpToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "getLpToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetLpToken is a free data retrieval call binding the contract method 0x8214f5a4.
//
// Solidity: function getLpToken() view returns(address)
func (_OneBeam *OneBeamSession) GetLpToken() (common.Address, error) {
	return _OneBeam.Contract.GetLpToken(&_OneBeam.CallOpts)
}

// GetLpToken is a free data retrieval call binding the contract method 0x8214f5a4.
//
// Solidity: function getLpToken() view returns(address)
func (_OneBeam *OneBeamCallerSession) GetLpToken() (common.Address, error) {
	return _OneBeam.Contract.GetLpToken(&_OneBeam.CallOpts)
}

// GetNumberOfTokens is a free data retrieval call binding the contract method 0xefeecb51.
//
// Solidity: function getNumberOfTokens() view returns(uint256)
func (_OneBeam *OneBeamCaller) GetNumberOfTokens(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "getNumberOfTokens")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetNumberOfTokens is a free data retrieval call binding the contract method 0xefeecb51.
//
// Solidity: function getNumberOfTokens() view returns(uint256)
func (_OneBeam *OneBeamSession) GetNumberOfTokens() (*big.Int, error) {
	return _OneBeam.Contract.GetNumberOfTokens(&_OneBeam.CallOpts)
}

// GetNumberOfTokens is a free data retrieval call binding the contract method 0xefeecb51.
//
// Solidity: function getNumberOfTokens() view returns(uint256)
func (_OneBeam *OneBeamCallerSession) GetNumberOfTokens() (*big.Int, error) {
	return _OneBeam.Contract.GetNumberOfTokens(&_OneBeam.CallOpts)
}

// GetToken is a free data retrieval call binding the contract method 0x82b86600.
//
// Solidity: function getToken(uint8 index) view returns(address)
func (_OneBeam *OneBeamCaller) GetToken(opts *bind.CallOpts, index uint8) (common.Address, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "getToken", index)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetToken is a free data retrieval call binding the contract method 0x82b86600.
//
// Solidity: function getToken(uint8 index) view returns(address)
func (_OneBeam *OneBeamSession) GetToken(index uint8) (common.Address, error) {
	return _OneBeam.Contract.GetToken(&_OneBeam.CallOpts, index)
}

// GetToken is a free data retrieval call binding the contract method 0x82b86600.
//
// Solidity: function getToken(uint8 index) view returns(address)
func (_OneBeam *OneBeamCallerSession) GetToken(index uint8) (common.Address, error) {
	return _OneBeam.Contract.GetToken(&_OneBeam.CallOpts, index)
}

// GetTokenBalance is a free data retrieval call binding the contract method 0x91ceb3eb.
//
// Solidity: function getTokenBalance(uint8 index) view returns(uint256)
func (_OneBeam *OneBeamCaller) GetTokenBalance(opts *bind.CallOpts, index uint8) (*big.Int, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "getTokenBalance", index)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTokenBalance is a free data retrieval call binding the contract method 0x91ceb3eb.
//
// Solidity: function getTokenBalance(uint8 index) view returns(uint256)
func (_OneBeam *OneBeamSession) GetTokenBalance(index uint8) (*big.Int, error) {
	return _OneBeam.Contract.GetTokenBalance(&_OneBeam.CallOpts, index)
}

// GetTokenBalance is a free data retrieval call binding the contract method 0x91ceb3eb.
//
// Solidity: function getTokenBalance(uint8 index) view returns(uint256)
func (_OneBeam *OneBeamCallerSession) GetTokenBalance(index uint8) (*big.Int, error) {
	return _OneBeam.Contract.GetTokenBalance(&_OneBeam.CallOpts, index)
}

// GetTokenBalances is a free data retrieval call binding the contract method 0xa1dc9031.
//
// Solidity: function getTokenBalances() view returns(uint256[])
func (_OneBeam *OneBeamCaller) GetTokenBalances(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "getTokenBalances")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetTokenBalances is a free data retrieval call binding the contract method 0xa1dc9031.
//
// Solidity: function getTokenBalances() view returns(uint256[])
func (_OneBeam *OneBeamSession) GetTokenBalances() ([]*big.Int, error) {
	return _OneBeam.Contract.GetTokenBalances(&_OneBeam.CallOpts)
}

// GetTokenBalances is a free data retrieval call binding the contract method 0xa1dc9031.
//
// Solidity: function getTokenBalances() view returns(uint256[])
func (_OneBeam *OneBeamCallerSession) GetTokenBalances() ([]*big.Int, error) {
	return _OneBeam.Contract.GetTokenBalances(&_OneBeam.CallOpts)
}

// GetTokenIndex is a free data retrieval call binding the contract method 0x66c0bd24.
//
// Solidity: function getTokenIndex(address token) view returns(uint8 index)
func (_OneBeam *OneBeamCaller) GetTokenIndex(opts *bind.CallOpts, token common.Address) (uint8, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "getTokenIndex", token)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// GetTokenIndex is a free data retrieval call binding the contract method 0x66c0bd24.
//
// Solidity: function getTokenIndex(address token) view returns(uint8 index)
func (_OneBeam *OneBeamSession) GetTokenIndex(token common.Address) (uint8, error) {
	return _OneBeam.Contract.GetTokenIndex(&_OneBeam.CallOpts, token)
}

// GetTokenIndex is a free data retrieval call binding the contract method 0x66c0bd24.
//
// Solidity: function getTokenIndex(address token) view returns(uint8 index)
func (_OneBeam *OneBeamCallerSession) GetTokenIndex(token common.Address) (uint8, error) {
	return _OneBeam.Contract.GetTokenIndex(&_OneBeam.CallOpts, token)
}

// GetTokenPrecisionMultipliers is a free data retrieval call binding the contract method 0xd41f6568.
//
// Solidity: function getTokenPrecisionMultipliers() view returns(uint256[])
func (_OneBeam *OneBeamCaller) GetTokenPrecisionMultipliers(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "getTokenPrecisionMultipliers")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetTokenPrecisionMultipliers is a free data retrieval call binding the contract method 0xd41f6568.
//
// Solidity: function getTokenPrecisionMultipliers() view returns(uint256[])
func (_OneBeam *OneBeamSession) GetTokenPrecisionMultipliers() ([]*big.Int, error) {
	return _OneBeam.Contract.GetTokenPrecisionMultipliers(&_OneBeam.CallOpts)
}

// GetTokenPrecisionMultipliers is a free data retrieval call binding the contract method 0xd41f6568.
//
// Solidity: function getTokenPrecisionMultipliers() view returns(uint256[])
func (_OneBeam *OneBeamCallerSession) GetTokenPrecisionMultipliers() ([]*big.Int, error) {
	return _OneBeam.Contract.GetTokenPrecisionMultipliers(&_OneBeam.CallOpts)
}

// GetTokens is a free data retrieval call binding the contract method 0xaa6ca808.
//
// Solidity: function getTokens() view returns(address[])
func (_OneBeam *OneBeamCaller) GetTokens(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "getTokens")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetTokens is a free data retrieval call binding the contract method 0xaa6ca808.
//
// Solidity: function getTokens() view returns(address[])
func (_OneBeam *OneBeamSession) GetTokens() ([]common.Address, error) {
	return _OneBeam.Contract.GetTokens(&_OneBeam.CallOpts)
}

// GetTokens is a free data retrieval call binding the contract method 0xaa6ca808.
//
// Solidity: function getTokens() view returns(address[])
func (_OneBeam *OneBeamCallerSession) GetTokens() ([]common.Address, error) {
	return _OneBeam.Contract.GetTokens(&_OneBeam.CallOpts)
}

// GetVirtualPrice is a free data retrieval call binding the contract method 0xe25aa5fa.
//
// Solidity: function getVirtualPrice() view returns(uint256)
func (_OneBeam *OneBeamCaller) GetVirtualPrice(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "getVirtualPrice")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetVirtualPrice is a free data retrieval call binding the contract method 0xe25aa5fa.
//
// Solidity: function getVirtualPrice() view returns(uint256)
func (_OneBeam *OneBeamSession) GetVirtualPrice() (*big.Int, error) {
	return _OneBeam.Contract.GetVirtualPrice(&_OneBeam.CallOpts)
}

// GetVirtualPrice is a free data retrieval call binding the contract method 0xe25aa5fa.
//
// Solidity: function getVirtualPrice() view returns(uint256)
func (_OneBeam *OneBeamCallerSession) GetVirtualPrice() (*big.Int, error) {
	return _OneBeam.Contract.GetVirtualPrice(&_OneBeam.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_OneBeam *OneBeamCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_OneBeam *OneBeamSession) Owner() (common.Address, error) {
	return _OneBeam.Contract.Owner(&_OneBeam.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_OneBeam *OneBeamCallerSession) Owner() (common.Address, error) {
	return _OneBeam.Contract.Owner(&_OneBeam.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_OneBeam *OneBeamCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_OneBeam *OneBeamSession) Paused() (bool, error) {
	return _OneBeam.Contract.Paused(&_OneBeam.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_OneBeam *OneBeamCallerSession) Paused() (bool, error) {
	return _OneBeam.Contract.Paused(&_OneBeam.CallOpts)
}

// SwapStorage is a free data retrieval call binding the contract method 0x5fd65f0f.
//
// Solidity: function swapStorage() view returns(address lpToken, uint256 fee, uint256 adminFee, uint256 initialA, uint256 futureA, uint256 initialATime, uint256 futureATime)
func (_OneBeam *OneBeamCaller) SwapStorage(opts *bind.CallOpts) (struct {
	LpToken      common.Address
	Fee          *big.Int
	AdminFee     *big.Int
	InitialA     *big.Int
	FutureA      *big.Int
	InitialATime *big.Int
	FutureATime  *big.Int
}, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "swapStorage")

	outstruct := new(struct {
		LpToken      common.Address
		Fee          *big.Int
		AdminFee     *big.Int
		InitialA     *big.Int
		FutureA      *big.Int
		InitialATime *big.Int
		FutureATime  *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.LpToken = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Fee = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.AdminFee = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.InitialA = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.FutureA = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.InitialATime = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)
	outstruct.FutureATime = *abi.ConvertType(out[6], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// SwapStorage is a free data retrieval call binding the contract method 0x5fd65f0f.
//
// Solidity: function swapStorage() view returns(address lpToken, uint256 fee, uint256 adminFee, uint256 initialA, uint256 futureA, uint256 initialATime, uint256 futureATime)
func (_OneBeam *OneBeamSession) SwapStorage() (struct {
	LpToken      common.Address
	Fee          *big.Int
	AdminFee     *big.Int
	InitialA     *big.Int
	FutureA      *big.Int
	InitialATime *big.Int
	FutureATime  *big.Int
}, error) {
	return _OneBeam.Contract.SwapStorage(&_OneBeam.CallOpts)
}

// SwapStorage is a free data retrieval call binding the contract method 0x5fd65f0f.
//
// Solidity: function swapStorage() view returns(address lpToken, uint256 fee, uint256 adminFee, uint256 initialA, uint256 futureA, uint256 initialATime, uint256 futureATime)
func (_OneBeam *OneBeamCallerSession) SwapStorage() (struct {
	LpToken      common.Address
	Fee          *big.Int
	AdminFee     *big.Int
	InitialA     *big.Int
	FutureA      *big.Int
	InitialATime *big.Int
	FutureATime  *big.Int
}, error) {
	return _OneBeam.Contract.SwapStorage(&_OneBeam.CallOpts)
}

// TokenIndexes is a free data retrieval call binding the contract method 0x04bc3b1c.
//
// Solidity: function tokenIndexes(address ) view returns(uint8)
func (_OneBeam *OneBeamCaller) TokenIndexes(opts *bind.CallOpts, arg0 common.Address) (uint8, error) {
	var out []interface{}
	err := _OneBeam.contract.Call(opts, &out, "tokenIndexes", arg0)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// TokenIndexes is a free data retrieval call binding the contract method 0x04bc3b1c.
//
// Solidity: function tokenIndexes(address ) view returns(uint8)
func (_OneBeam *OneBeamSession) TokenIndexes(arg0 common.Address) (uint8, error) {
	return _OneBeam.Contract.TokenIndexes(&_OneBeam.CallOpts, arg0)
}

// TokenIndexes is a free data retrieval call binding the contract method 0x04bc3b1c.
//
// Solidity: function tokenIndexes(address ) view returns(uint8)
func (_OneBeam *OneBeamCallerSession) TokenIndexes(arg0 common.Address) (uint8, error) {
	return _OneBeam.Contract.TokenIndexes(&_OneBeam.CallOpts, arg0)
}

// AddLiquidity is a paid mutator transaction binding the contract method 0x4d49e87d.
//
// Solidity: function addLiquidity(uint256[] amounts, uint256 minMintAmount, uint256 deadline) returns(uint256)
func (_OneBeam *OneBeamTransactor) AddLiquidity(opts *bind.TransactOpts, amounts []*big.Int, minMintAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _OneBeam.contract.Transact(opts, "addLiquidity", amounts, minMintAmount, deadline)
}

// AddLiquidity is a paid mutator transaction binding the contract method 0x4d49e87d.
//
// Solidity: function addLiquidity(uint256[] amounts, uint256 minMintAmount, uint256 deadline) returns(uint256)
func (_OneBeam *OneBeamSession) AddLiquidity(amounts []*big.Int, minMintAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _OneBeam.Contract.AddLiquidity(&_OneBeam.TransactOpts, amounts, minMintAmount, deadline)
}

// AddLiquidity is a paid mutator transaction binding the contract method 0x4d49e87d.
//
// Solidity: function addLiquidity(uint256[] amounts, uint256 minMintAmount, uint256 deadline) returns(uint256)
func (_OneBeam *OneBeamTransactorSession) AddLiquidity(amounts []*big.Int, minMintAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _OneBeam.Contract.AddLiquidity(&_OneBeam.TransactOpts, amounts, minMintAmount, deadline)
}

// Initialize is a paid mutator transaction binding the contract method 0xb28cb6dc.
//
// Solidity: function initialize(address[] _coins, uint8[] _decimals, string lpTokenName, string lpTokenSymbol, uint256 _A, uint256 _fee, uint256 _adminFee, address _feeDistributor) returns()
func (_OneBeam *OneBeamTransactor) Initialize(opts *bind.TransactOpts, _coins []common.Address, _decimals []uint8, lpTokenName string, lpTokenSymbol string, _A *big.Int, _fee *big.Int, _adminFee *big.Int, _feeDistributor common.Address) (*types.Transaction, error) {
	return _OneBeam.contract.Transact(opts, "initialize", _coins, _decimals, lpTokenName, lpTokenSymbol, _A, _fee, _adminFee, _feeDistributor)
}

// Initialize is a paid mutator transaction binding the contract method 0xb28cb6dc.
//
// Solidity: function initialize(address[] _coins, uint8[] _decimals, string lpTokenName, string lpTokenSymbol, uint256 _A, uint256 _fee, uint256 _adminFee, address _feeDistributor) returns()
func (_OneBeam *OneBeamSession) Initialize(_coins []common.Address, _decimals []uint8, lpTokenName string, lpTokenSymbol string, _A *big.Int, _fee *big.Int, _adminFee *big.Int, _feeDistributor common.Address) (*types.Transaction, error) {
	return _OneBeam.Contract.Initialize(&_OneBeam.TransactOpts, _coins, _decimals, lpTokenName, lpTokenSymbol, _A, _fee, _adminFee, _feeDistributor)
}

// Initialize is a paid mutator transaction binding the contract method 0xb28cb6dc.
//
// Solidity: function initialize(address[] _coins, uint8[] _decimals, string lpTokenName, string lpTokenSymbol, uint256 _A, uint256 _fee, uint256 _adminFee, address _feeDistributor) returns()
func (_OneBeam *OneBeamTransactorSession) Initialize(_coins []common.Address, _decimals []uint8, lpTokenName string, lpTokenSymbol string, _A *big.Int, _fee *big.Int, _adminFee *big.Int, _feeDistributor common.Address) (*types.Transaction, error) {
	return _OneBeam.Contract.Initialize(&_OneBeam.TransactOpts, _coins, _decimals, lpTokenName, lpTokenSymbol, _A, _fee, _adminFee, _feeDistributor)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_OneBeam *OneBeamTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OneBeam.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_OneBeam *OneBeamSession) Pause() (*types.Transaction, error) {
	return _OneBeam.Contract.Pause(&_OneBeam.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_OneBeam *OneBeamTransactorSession) Pause() (*types.Transaction, error) {
	return _OneBeam.Contract.Pause(&_OneBeam.TransactOpts)
}

// RampA is a paid mutator transaction binding the contract method 0x593d132c.
//
// Solidity: function rampA(uint256 futureA, uint256 futureATime) returns()
func (_OneBeam *OneBeamTransactor) RampA(opts *bind.TransactOpts, futureA *big.Int, futureATime *big.Int) (*types.Transaction, error) {
	return _OneBeam.contract.Transact(opts, "rampA", futureA, futureATime)
}

// RampA is a paid mutator transaction binding the contract method 0x593d132c.
//
// Solidity: function rampA(uint256 futureA, uint256 futureATime) returns()
func (_OneBeam *OneBeamSession) RampA(futureA *big.Int, futureATime *big.Int) (*types.Transaction, error) {
	return _OneBeam.Contract.RampA(&_OneBeam.TransactOpts, futureA, futureATime)
}

// RampA is a paid mutator transaction binding the contract method 0x593d132c.
//
// Solidity: function rampA(uint256 futureA, uint256 futureATime) returns()
func (_OneBeam *OneBeamTransactorSession) RampA(futureA *big.Int, futureATime *big.Int) (*types.Transaction, error) {
	return _OneBeam.Contract.RampA(&_OneBeam.TransactOpts, futureA, futureATime)
}

// RemoveLiquidity is a paid mutator transaction binding the contract method 0x31cd52b0.
//
// Solidity: function removeLiquidity(uint256 lpAmount, uint256[] minAmounts, uint256 deadline) returns(uint256[])
func (_OneBeam *OneBeamTransactor) RemoveLiquidity(opts *bind.TransactOpts, lpAmount *big.Int, minAmounts []*big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _OneBeam.contract.Transact(opts, "removeLiquidity", lpAmount, minAmounts, deadline)
}

// RemoveLiquidity is a paid mutator transaction binding the contract method 0x31cd52b0.
//
// Solidity: function removeLiquidity(uint256 lpAmount, uint256[] minAmounts, uint256 deadline) returns(uint256[])
func (_OneBeam *OneBeamSession) RemoveLiquidity(lpAmount *big.Int, minAmounts []*big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _OneBeam.Contract.RemoveLiquidity(&_OneBeam.TransactOpts, lpAmount, minAmounts, deadline)
}

// RemoveLiquidity is a paid mutator transaction binding the contract method 0x31cd52b0.
//
// Solidity: function removeLiquidity(uint256 lpAmount, uint256[] minAmounts, uint256 deadline) returns(uint256[])
func (_OneBeam *OneBeamTransactorSession) RemoveLiquidity(lpAmount *big.Int, minAmounts []*big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _OneBeam.Contract.RemoveLiquidity(&_OneBeam.TransactOpts, lpAmount, minAmounts, deadline)
}

// RemoveLiquidityImbalance is a paid mutator transaction binding the contract method 0x84cdd9bc.
//
// Solidity: function removeLiquidityImbalance(uint256[] amounts, uint256 maxBurnAmount, uint256 deadline) returns(uint256)
func (_OneBeam *OneBeamTransactor) RemoveLiquidityImbalance(opts *bind.TransactOpts, amounts []*big.Int, maxBurnAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _OneBeam.contract.Transact(opts, "removeLiquidityImbalance", amounts, maxBurnAmount, deadline)
}

// RemoveLiquidityImbalance is a paid mutator transaction binding the contract method 0x84cdd9bc.
//
// Solidity: function removeLiquidityImbalance(uint256[] amounts, uint256 maxBurnAmount, uint256 deadline) returns(uint256)
func (_OneBeam *OneBeamSession) RemoveLiquidityImbalance(amounts []*big.Int, maxBurnAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _OneBeam.Contract.RemoveLiquidityImbalance(&_OneBeam.TransactOpts, amounts, maxBurnAmount, deadline)
}

// RemoveLiquidityImbalance is a paid mutator transaction binding the contract method 0x84cdd9bc.
//
// Solidity: function removeLiquidityImbalance(uint256[] amounts, uint256 maxBurnAmount, uint256 deadline) returns(uint256)
func (_OneBeam *OneBeamTransactorSession) RemoveLiquidityImbalance(amounts []*big.Int, maxBurnAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _OneBeam.Contract.RemoveLiquidityImbalance(&_OneBeam.TransactOpts, amounts, maxBurnAmount, deadline)
}

// RemoveLiquidityOneToken is a paid mutator transaction binding the contract method 0x3e3a1560.
//
// Solidity: function removeLiquidityOneToken(uint256 lpAmount, uint8 index, uint256 minAmount, uint256 deadline) returns(uint256)
func (_OneBeam *OneBeamTransactor) RemoveLiquidityOneToken(opts *bind.TransactOpts, lpAmount *big.Int, index uint8, minAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _OneBeam.contract.Transact(opts, "removeLiquidityOneToken", lpAmount, index, minAmount, deadline)
}

// RemoveLiquidityOneToken is a paid mutator transaction binding the contract method 0x3e3a1560.
//
// Solidity: function removeLiquidityOneToken(uint256 lpAmount, uint8 index, uint256 minAmount, uint256 deadline) returns(uint256)
func (_OneBeam *OneBeamSession) RemoveLiquidityOneToken(lpAmount *big.Int, index uint8, minAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _OneBeam.Contract.RemoveLiquidityOneToken(&_OneBeam.TransactOpts, lpAmount, index, minAmount, deadline)
}

// RemoveLiquidityOneToken is a paid mutator transaction binding the contract method 0x3e3a1560.
//
// Solidity: function removeLiquidityOneToken(uint256 lpAmount, uint8 index, uint256 minAmount, uint256 deadline) returns(uint256)
func (_OneBeam *OneBeamTransactorSession) RemoveLiquidityOneToken(lpAmount *big.Int, index uint8, minAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _OneBeam.Contract.RemoveLiquidityOneToken(&_OneBeam.TransactOpts, lpAmount, index, minAmount, deadline)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_OneBeam *OneBeamTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OneBeam.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_OneBeam *OneBeamSession) RenounceOwnership() (*types.Transaction, error) {
	return _OneBeam.Contract.RenounceOwnership(&_OneBeam.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_OneBeam *OneBeamTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _OneBeam.Contract.RenounceOwnership(&_OneBeam.TransactOpts)
}

// SetFee is a paid mutator transaction binding the contract method 0x52f7c988.
//
// Solidity: function setFee(uint256 newSwapFee, uint256 newAdminFee) returns()
func (_OneBeam *OneBeamTransactor) SetFee(opts *bind.TransactOpts, newSwapFee *big.Int, newAdminFee *big.Int) (*types.Transaction, error) {
	return _OneBeam.contract.Transact(opts, "setFee", newSwapFee, newAdminFee)
}

// SetFee is a paid mutator transaction binding the contract method 0x52f7c988.
//
// Solidity: function setFee(uint256 newSwapFee, uint256 newAdminFee) returns()
func (_OneBeam *OneBeamSession) SetFee(newSwapFee *big.Int, newAdminFee *big.Int) (*types.Transaction, error) {
	return _OneBeam.Contract.SetFee(&_OneBeam.TransactOpts, newSwapFee, newAdminFee)
}

// SetFee is a paid mutator transaction binding the contract method 0x52f7c988.
//
// Solidity: function setFee(uint256 newSwapFee, uint256 newAdminFee) returns()
func (_OneBeam *OneBeamTransactorSession) SetFee(newSwapFee *big.Int, newAdminFee *big.Int) (*types.Transaction, error) {
	return _OneBeam.Contract.SetFee(&_OneBeam.TransactOpts, newSwapFee, newAdminFee)
}

// SetFeeController is a paid mutator transaction binding the contract method 0x3ed4c678.
//
// Solidity: function setFeeController(address _feeController) returns()
func (_OneBeam *OneBeamTransactor) SetFeeController(opts *bind.TransactOpts, _feeController common.Address) (*types.Transaction, error) {
	return _OneBeam.contract.Transact(opts, "setFeeController", _feeController)
}

// SetFeeController is a paid mutator transaction binding the contract method 0x3ed4c678.
//
// Solidity: function setFeeController(address _feeController) returns()
func (_OneBeam *OneBeamSession) SetFeeController(_feeController common.Address) (*types.Transaction, error) {
	return _OneBeam.Contract.SetFeeController(&_OneBeam.TransactOpts, _feeController)
}

// SetFeeController is a paid mutator transaction binding the contract method 0x3ed4c678.
//
// Solidity: function setFeeController(address _feeController) returns()
func (_OneBeam *OneBeamTransactorSession) SetFeeController(_feeController common.Address) (*types.Transaction, error) {
	return _OneBeam.Contract.SetFeeController(&_OneBeam.TransactOpts, _feeController)
}

// SetFeeDistributor is a paid mutator transaction binding the contract method 0xccfc2e8d.
//
// Solidity: function setFeeDistributor(address _feeDistributor) returns()
func (_OneBeam *OneBeamTransactor) SetFeeDistributor(opts *bind.TransactOpts, _feeDistributor common.Address) (*types.Transaction, error) {
	return _OneBeam.contract.Transact(opts, "setFeeDistributor", _feeDistributor)
}

// SetFeeDistributor is a paid mutator transaction binding the contract method 0xccfc2e8d.
//
// Solidity: function setFeeDistributor(address _feeDistributor) returns()
func (_OneBeam *OneBeamSession) SetFeeDistributor(_feeDistributor common.Address) (*types.Transaction, error) {
	return _OneBeam.Contract.SetFeeDistributor(&_OneBeam.TransactOpts, _feeDistributor)
}

// SetFeeDistributor is a paid mutator transaction binding the contract method 0xccfc2e8d.
//
// Solidity: function setFeeDistributor(address _feeDistributor) returns()
func (_OneBeam *OneBeamTransactorSession) SetFeeDistributor(_feeDistributor common.Address) (*types.Transaction, error) {
	return _OneBeam.Contract.SetFeeDistributor(&_OneBeam.TransactOpts, _feeDistributor)
}

// StopRampA is a paid mutator transaction binding the contract method 0xc4db7fa0.
//
// Solidity: function stopRampA() returns()
func (_OneBeam *OneBeamTransactor) StopRampA(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OneBeam.contract.Transact(opts, "stopRampA")
}

// StopRampA is a paid mutator transaction binding the contract method 0xc4db7fa0.
//
// Solidity: function stopRampA() returns()
func (_OneBeam *OneBeamSession) StopRampA() (*types.Transaction, error) {
	return _OneBeam.Contract.StopRampA(&_OneBeam.TransactOpts)
}

// StopRampA is a paid mutator transaction binding the contract method 0xc4db7fa0.
//
// Solidity: function stopRampA() returns()
func (_OneBeam *OneBeamTransactorSession) StopRampA() (*types.Transaction, error) {
	return _OneBeam.Contract.StopRampA(&_OneBeam.TransactOpts)
}

// Swap is a paid mutator transaction binding the contract method 0x91695586.
//
// Solidity: function swap(uint8 fromIndex, uint8 toIndex, uint256 inAmount, uint256 minOutAmount, uint256 deadline) returns(uint256)
func (_OneBeam *OneBeamTransactor) Swap(opts *bind.TransactOpts, fromIndex uint8, toIndex uint8, inAmount *big.Int, minOutAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _OneBeam.contract.Transact(opts, "swap", fromIndex, toIndex, inAmount, minOutAmount, deadline)
}

// Swap is a paid mutator transaction binding the contract method 0x91695586.
//
// Solidity: function swap(uint8 fromIndex, uint8 toIndex, uint256 inAmount, uint256 minOutAmount, uint256 deadline) returns(uint256)
func (_OneBeam *OneBeamSession) Swap(fromIndex uint8, toIndex uint8, inAmount *big.Int, minOutAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _OneBeam.Contract.Swap(&_OneBeam.TransactOpts, fromIndex, toIndex, inAmount, minOutAmount, deadline)
}

// Swap is a paid mutator transaction binding the contract method 0x91695586.
//
// Solidity: function swap(uint8 fromIndex, uint8 toIndex, uint256 inAmount, uint256 minOutAmount, uint256 deadline) returns(uint256)
func (_OneBeam *OneBeamTransactorSession) Swap(fromIndex uint8, toIndex uint8, inAmount *big.Int, minOutAmount *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _OneBeam.Contract.Swap(&_OneBeam.TransactOpts, fromIndex, toIndex, inAmount, minOutAmount, deadline)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_OneBeam *OneBeamTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _OneBeam.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_OneBeam *OneBeamSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _OneBeam.Contract.TransferOwnership(&_OneBeam.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_OneBeam *OneBeamTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _OneBeam.Contract.TransferOwnership(&_OneBeam.TransactOpts, newOwner)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_OneBeam *OneBeamTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OneBeam.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_OneBeam *OneBeamSession) Unpause() (*types.Transaction, error) {
	return _OneBeam.Contract.Unpause(&_OneBeam.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_OneBeam *OneBeamTransactorSession) Unpause() (*types.Transaction, error) {
	return _OneBeam.Contract.Unpause(&_OneBeam.TransactOpts)
}

// WithdrawAdminFee is a paid mutator transaction binding the contract method 0xfe49abe3.
//
// Solidity: function withdrawAdminFee() returns()
func (_OneBeam *OneBeamTransactor) WithdrawAdminFee(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OneBeam.contract.Transact(opts, "withdrawAdminFee")
}

// WithdrawAdminFee is a paid mutator transaction binding the contract method 0xfe49abe3.
//
// Solidity: function withdrawAdminFee() returns()
func (_OneBeam *OneBeamSession) WithdrawAdminFee() (*types.Transaction, error) {
	return _OneBeam.Contract.WithdrawAdminFee(&_OneBeam.TransactOpts)
}

// WithdrawAdminFee is a paid mutator transaction binding the contract method 0xfe49abe3.
//
// Solidity: function withdrawAdminFee() returns()
func (_OneBeam *OneBeamTransactorSession) WithdrawAdminFee() (*types.Transaction, error) {
	return _OneBeam.Contract.WithdrawAdminFee(&_OneBeam.TransactOpts)
}

// OneBeamAddLiquidityIterator is returned from FilterAddLiquidity and is used to iterate over the raw logs and unpacked data for AddLiquidity events raised by the OneBeam contract.
type OneBeamAddLiquidityIterator struct {
	Event *OneBeamAddLiquidity // Event containing the contract specifics and raw log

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
func (it *OneBeamAddLiquidityIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OneBeamAddLiquidity)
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
		it.Event = new(OneBeamAddLiquidity)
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
func (it *OneBeamAddLiquidityIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OneBeamAddLiquidityIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OneBeamAddLiquidity represents a AddLiquidity event raised by the OneBeam contract.
type OneBeamAddLiquidity struct {
	Provider     common.Address
	TokenAmounts []*big.Int
	Fees         []*big.Int
	Invariant    *big.Int
	TokenSupply  *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterAddLiquidity is a free log retrieval operation binding the contract event 0x189c623b666b1b45b83d7178f39b8c087cb09774317ca2f53c2d3c3726f222a2.
//
// Solidity: event AddLiquidity(address indexed provider, uint256[] tokenAmounts, uint256[] fees, uint256 invariant, uint256 tokenSupply)
func (_OneBeam *OneBeamFilterer) FilterAddLiquidity(opts *bind.FilterOpts, provider []common.Address) (*OneBeamAddLiquidityIterator, error) {

	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _OneBeam.contract.FilterLogs(opts, "AddLiquidity", providerRule)
	if err != nil {
		return nil, err
	}
	return &OneBeamAddLiquidityIterator{contract: _OneBeam.contract, event: "AddLiquidity", logs: logs, sub: sub}, nil
}

// WatchAddLiquidity is a free log subscription operation binding the contract event 0x189c623b666b1b45b83d7178f39b8c087cb09774317ca2f53c2d3c3726f222a2.
//
// Solidity: event AddLiquidity(address indexed provider, uint256[] tokenAmounts, uint256[] fees, uint256 invariant, uint256 tokenSupply)
func (_OneBeam *OneBeamFilterer) WatchAddLiquidity(opts *bind.WatchOpts, sink chan<- *OneBeamAddLiquidity, provider []common.Address) (event.Subscription, error) {

	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _OneBeam.contract.WatchLogs(opts, "AddLiquidity", providerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OneBeamAddLiquidity)
				if err := _OneBeam.contract.UnpackLog(event, "AddLiquidity", log); err != nil {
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

// ParseAddLiquidity is a log parse operation binding the contract event 0x189c623b666b1b45b83d7178f39b8c087cb09774317ca2f53c2d3c3726f222a2.
//
// Solidity: event AddLiquidity(address indexed provider, uint256[] tokenAmounts, uint256[] fees, uint256 invariant, uint256 tokenSupply)
func (_OneBeam *OneBeamFilterer) ParseAddLiquidity(log types.Log) (*OneBeamAddLiquidity, error) {
	event := new(OneBeamAddLiquidity)
	if err := _OneBeam.contract.UnpackLog(event, "AddLiquidity", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OneBeamCollectProtocolFeeIterator is returned from FilterCollectProtocolFee and is used to iterate over the raw logs and unpacked data for CollectProtocolFee events raised by the OneBeam contract.
type OneBeamCollectProtocolFeeIterator struct {
	Event *OneBeamCollectProtocolFee // Event containing the contract specifics and raw log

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
func (it *OneBeamCollectProtocolFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OneBeamCollectProtocolFee)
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
		it.Event = new(OneBeamCollectProtocolFee)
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
func (it *OneBeamCollectProtocolFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OneBeamCollectProtocolFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OneBeamCollectProtocolFee represents a CollectProtocolFee event raised by the OneBeam contract.
type OneBeamCollectProtocolFee struct {
	Token  common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterCollectProtocolFee is a free log retrieval operation binding the contract event 0xee3859efa95e525bc2bcb149b51b60a8bb4e89c647392d9d4112e03c3e73bdd6.
//
// Solidity: event CollectProtocolFee(address token, uint256 amount)
func (_OneBeam *OneBeamFilterer) FilterCollectProtocolFee(opts *bind.FilterOpts) (*OneBeamCollectProtocolFeeIterator, error) {

	logs, sub, err := _OneBeam.contract.FilterLogs(opts, "CollectProtocolFee")
	if err != nil {
		return nil, err
	}
	return &OneBeamCollectProtocolFeeIterator{contract: _OneBeam.contract, event: "CollectProtocolFee", logs: logs, sub: sub}, nil
}

// WatchCollectProtocolFee is a free log subscription operation binding the contract event 0xee3859efa95e525bc2bcb149b51b60a8bb4e89c647392d9d4112e03c3e73bdd6.
//
// Solidity: event CollectProtocolFee(address token, uint256 amount)
func (_OneBeam *OneBeamFilterer) WatchCollectProtocolFee(opts *bind.WatchOpts, sink chan<- *OneBeamCollectProtocolFee) (event.Subscription, error) {

	logs, sub, err := _OneBeam.contract.WatchLogs(opts, "CollectProtocolFee")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OneBeamCollectProtocolFee)
				if err := _OneBeam.contract.UnpackLog(event, "CollectProtocolFee", log); err != nil {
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

// ParseCollectProtocolFee is a log parse operation binding the contract event 0xee3859efa95e525bc2bcb149b51b60a8bb4e89c647392d9d4112e03c3e73bdd6.
//
// Solidity: event CollectProtocolFee(address token, uint256 amount)
func (_OneBeam *OneBeamFilterer) ParseCollectProtocolFee(log types.Log) (*OneBeamCollectProtocolFee, error) {
	event := new(OneBeamCollectProtocolFee)
	if err := _OneBeam.contract.UnpackLog(event, "CollectProtocolFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OneBeamFeeControllerChangedIterator is returned from FilterFeeControllerChanged and is used to iterate over the raw logs and unpacked data for FeeControllerChanged events raised by the OneBeam contract.
type OneBeamFeeControllerChangedIterator struct {
	Event *OneBeamFeeControllerChanged // Event containing the contract specifics and raw log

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
func (it *OneBeamFeeControllerChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OneBeamFeeControllerChanged)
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
		it.Event = new(OneBeamFeeControllerChanged)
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
func (it *OneBeamFeeControllerChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OneBeamFeeControllerChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OneBeamFeeControllerChanged represents a FeeControllerChanged event raised by the OneBeam contract.
type OneBeamFeeControllerChanged struct {
	NewController common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterFeeControllerChanged is a free log retrieval operation binding the contract event 0x4c3f3b9852ccceadd50f16518f348e2624c8f0240acdd5bc81911c0fba83ec67.
//
// Solidity: event FeeControllerChanged(address newController)
func (_OneBeam *OneBeamFilterer) FilterFeeControllerChanged(opts *bind.FilterOpts) (*OneBeamFeeControllerChangedIterator, error) {

	logs, sub, err := _OneBeam.contract.FilterLogs(opts, "FeeControllerChanged")
	if err != nil {
		return nil, err
	}
	return &OneBeamFeeControllerChangedIterator{contract: _OneBeam.contract, event: "FeeControllerChanged", logs: logs, sub: sub}, nil
}

// WatchFeeControllerChanged is a free log subscription operation binding the contract event 0x4c3f3b9852ccceadd50f16518f348e2624c8f0240acdd5bc81911c0fba83ec67.
//
// Solidity: event FeeControllerChanged(address newController)
func (_OneBeam *OneBeamFilterer) WatchFeeControllerChanged(opts *bind.WatchOpts, sink chan<- *OneBeamFeeControllerChanged) (event.Subscription, error) {

	logs, sub, err := _OneBeam.contract.WatchLogs(opts, "FeeControllerChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OneBeamFeeControllerChanged)
				if err := _OneBeam.contract.UnpackLog(event, "FeeControllerChanged", log); err != nil {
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

// ParseFeeControllerChanged is a log parse operation binding the contract event 0x4c3f3b9852ccceadd50f16518f348e2624c8f0240acdd5bc81911c0fba83ec67.
//
// Solidity: event FeeControllerChanged(address newController)
func (_OneBeam *OneBeamFilterer) ParseFeeControllerChanged(log types.Log) (*OneBeamFeeControllerChanged, error) {
	event := new(OneBeamFeeControllerChanged)
	if err := _OneBeam.contract.UnpackLog(event, "FeeControllerChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OneBeamFeeDistributorChangedIterator is returned from FilterFeeDistributorChanged and is used to iterate over the raw logs and unpacked data for FeeDistributorChanged events raised by the OneBeam contract.
type OneBeamFeeDistributorChangedIterator struct {
	Event *OneBeamFeeDistributorChanged // Event containing the contract specifics and raw log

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
func (it *OneBeamFeeDistributorChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OneBeamFeeDistributorChanged)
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
		it.Event = new(OneBeamFeeDistributorChanged)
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
func (it *OneBeamFeeDistributorChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OneBeamFeeDistributorChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OneBeamFeeDistributorChanged represents a FeeDistributorChanged event raised by the OneBeam contract.
type OneBeamFeeDistributorChanged struct {
	NewController common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterFeeDistributorChanged is a free log retrieval operation binding the contract event 0xae5a12c29e496b092467a620746b9eaf4e0e231a631a4370c233b1fac38e8e26.
//
// Solidity: event FeeDistributorChanged(address newController)
func (_OneBeam *OneBeamFilterer) FilterFeeDistributorChanged(opts *bind.FilterOpts) (*OneBeamFeeDistributorChangedIterator, error) {

	logs, sub, err := _OneBeam.contract.FilterLogs(opts, "FeeDistributorChanged")
	if err != nil {
		return nil, err
	}
	return &OneBeamFeeDistributorChangedIterator{contract: _OneBeam.contract, event: "FeeDistributorChanged", logs: logs, sub: sub}, nil
}

// WatchFeeDistributorChanged is a free log subscription operation binding the contract event 0xae5a12c29e496b092467a620746b9eaf4e0e231a631a4370c233b1fac38e8e26.
//
// Solidity: event FeeDistributorChanged(address newController)
func (_OneBeam *OneBeamFilterer) WatchFeeDistributorChanged(opts *bind.WatchOpts, sink chan<- *OneBeamFeeDistributorChanged) (event.Subscription, error) {

	logs, sub, err := _OneBeam.contract.WatchLogs(opts, "FeeDistributorChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OneBeamFeeDistributorChanged)
				if err := _OneBeam.contract.UnpackLog(event, "FeeDistributorChanged", log); err != nil {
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

// ParseFeeDistributorChanged is a log parse operation binding the contract event 0xae5a12c29e496b092467a620746b9eaf4e0e231a631a4370c233b1fac38e8e26.
//
// Solidity: event FeeDistributorChanged(address newController)
func (_OneBeam *OneBeamFilterer) ParseFeeDistributorChanged(log types.Log) (*OneBeamFeeDistributorChanged, error) {
	event := new(OneBeamFeeDistributorChanged)
	if err := _OneBeam.contract.UnpackLog(event, "FeeDistributorChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OneBeamNewFeeIterator is returned from FilterNewFee and is used to iterate over the raw logs and unpacked data for NewFee events raised by the OneBeam contract.
type OneBeamNewFeeIterator struct {
	Event *OneBeamNewFee // Event containing the contract specifics and raw log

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
func (it *OneBeamNewFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OneBeamNewFee)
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
		it.Event = new(OneBeamNewFee)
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
func (it *OneBeamNewFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OneBeamNewFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OneBeamNewFee represents a NewFee event raised by the OneBeam contract.
type OneBeamNewFee struct {
	Fee      *big.Int
	AdminFee *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterNewFee is a free log retrieval operation binding the contract event 0xbe12859b636aed607d5230b2cc2711f68d70e51060e6cca1f575ef5d2fcc95d1.
//
// Solidity: event NewFee(uint256 fee, uint256 adminFee)
func (_OneBeam *OneBeamFilterer) FilterNewFee(opts *bind.FilterOpts) (*OneBeamNewFeeIterator, error) {

	logs, sub, err := _OneBeam.contract.FilterLogs(opts, "NewFee")
	if err != nil {
		return nil, err
	}
	return &OneBeamNewFeeIterator{contract: _OneBeam.contract, event: "NewFee", logs: logs, sub: sub}, nil
}

// WatchNewFee is a free log subscription operation binding the contract event 0xbe12859b636aed607d5230b2cc2711f68d70e51060e6cca1f575ef5d2fcc95d1.
//
// Solidity: event NewFee(uint256 fee, uint256 adminFee)
func (_OneBeam *OneBeamFilterer) WatchNewFee(opts *bind.WatchOpts, sink chan<- *OneBeamNewFee) (event.Subscription, error) {

	logs, sub, err := _OneBeam.contract.WatchLogs(opts, "NewFee")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OneBeamNewFee)
				if err := _OneBeam.contract.UnpackLog(event, "NewFee", log); err != nil {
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

// ParseNewFee is a log parse operation binding the contract event 0xbe12859b636aed607d5230b2cc2711f68d70e51060e6cca1f575ef5d2fcc95d1.
//
// Solidity: event NewFee(uint256 fee, uint256 adminFee)
func (_OneBeam *OneBeamFilterer) ParseNewFee(log types.Log) (*OneBeamNewFee, error) {
	event := new(OneBeamNewFee)
	if err := _OneBeam.contract.UnpackLog(event, "NewFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OneBeamOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the OneBeam contract.
type OneBeamOwnershipTransferredIterator struct {
	Event *OneBeamOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *OneBeamOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OneBeamOwnershipTransferred)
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
		it.Event = new(OneBeamOwnershipTransferred)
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
func (it *OneBeamOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OneBeamOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OneBeamOwnershipTransferred represents a OwnershipTransferred event raised by the OneBeam contract.
type OneBeamOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_OneBeam *OneBeamFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*OneBeamOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _OneBeam.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &OneBeamOwnershipTransferredIterator{contract: _OneBeam.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_OneBeam *OneBeamFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *OneBeamOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _OneBeam.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OneBeamOwnershipTransferred)
				if err := _OneBeam.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_OneBeam *OneBeamFilterer) ParseOwnershipTransferred(log types.Log) (*OneBeamOwnershipTransferred, error) {
	event := new(OneBeamOwnershipTransferred)
	if err := _OneBeam.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OneBeamPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the OneBeam contract.
type OneBeamPausedIterator struct {
	Event *OneBeamPaused // Event containing the contract specifics and raw log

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
func (it *OneBeamPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OneBeamPaused)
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
		it.Event = new(OneBeamPaused)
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
func (it *OneBeamPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OneBeamPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OneBeamPaused represents a Paused event raised by the OneBeam contract.
type OneBeamPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_OneBeam *OneBeamFilterer) FilterPaused(opts *bind.FilterOpts) (*OneBeamPausedIterator, error) {

	logs, sub, err := _OneBeam.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &OneBeamPausedIterator{contract: _OneBeam.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_OneBeam *OneBeamFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *OneBeamPaused) (event.Subscription, error) {

	logs, sub, err := _OneBeam.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OneBeamPaused)
				if err := _OneBeam.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_OneBeam *OneBeamFilterer) ParsePaused(log types.Log) (*OneBeamPaused, error) {
	event := new(OneBeamPaused)
	if err := _OneBeam.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OneBeamRampAIterator is returned from FilterRampA and is used to iterate over the raw logs and unpacked data for RampA events raised by the OneBeam contract.
type OneBeamRampAIterator struct {
	Event *OneBeamRampA // Event containing the contract specifics and raw log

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
func (it *OneBeamRampAIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OneBeamRampA)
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
		it.Event = new(OneBeamRampA)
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
func (it *OneBeamRampAIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OneBeamRampAIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OneBeamRampA represents a RampA event raised by the OneBeam contract.
type OneBeamRampA struct {
	OldA        *big.Int
	NewA        *big.Int
	InitialTime *big.Int
	FutureTime  *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterRampA is a free log retrieval operation binding the contract event 0xa2b71ec6df949300b59aab36b55e189697b750119dd349fcfa8c0f779e83c254.
//
// Solidity: event RampA(uint256 oldA, uint256 newA, uint256 initialTime, uint256 futureTime)
func (_OneBeam *OneBeamFilterer) FilterRampA(opts *bind.FilterOpts) (*OneBeamRampAIterator, error) {

	logs, sub, err := _OneBeam.contract.FilterLogs(opts, "RampA")
	if err != nil {
		return nil, err
	}
	return &OneBeamRampAIterator{contract: _OneBeam.contract, event: "RampA", logs: logs, sub: sub}, nil
}

// WatchRampA is a free log subscription operation binding the contract event 0xa2b71ec6df949300b59aab36b55e189697b750119dd349fcfa8c0f779e83c254.
//
// Solidity: event RampA(uint256 oldA, uint256 newA, uint256 initialTime, uint256 futureTime)
func (_OneBeam *OneBeamFilterer) WatchRampA(opts *bind.WatchOpts, sink chan<- *OneBeamRampA) (event.Subscription, error) {

	logs, sub, err := _OneBeam.contract.WatchLogs(opts, "RampA")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OneBeamRampA)
				if err := _OneBeam.contract.UnpackLog(event, "RampA", log); err != nil {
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

// ParseRampA is a log parse operation binding the contract event 0xa2b71ec6df949300b59aab36b55e189697b750119dd349fcfa8c0f779e83c254.
//
// Solidity: event RampA(uint256 oldA, uint256 newA, uint256 initialTime, uint256 futureTime)
func (_OneBeam *OneBeamFilterer) ParseRampA(log types.Log) (*OneBeamRampA, error) {
	event := new(OneBeamRampA)
	if err := _OneBeam.contract.UnpackLog(event, "RampA", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OneBeamRemoveLiquidityIterator is returned from FilterRemoveLiquidity and is used to iterate over the raw logs and unpacked data for RemoveLiquidity events raised by the OneBeam contract.
type OneBeamRemoveLiquidityIterator struct {
	Event *OneBeamRemoveLiquidity // Event containing the contract specifics and raw log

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
func (it *OneBeamRemoveLiquidityIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OneBeamRemoveLiquidity)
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
		it.Event = new(OneBeamRemoveLiquidity)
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
func (it *OneBeamRemoveLiquidityIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OneBeamRemoveLiquidityIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OneBeamRemoveLiquidity represents a RemoveLiquidity event raised by the OneBeam contract.
type OneBeamRemoveLiquidity struct {
	Provider     common.Address
	TokenAmounts []*big.Int
	Fees         []*big.Int
	TokenSupply  *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterRemoveLiquidity is a free log retrieval operation binding the contract event 0x347ad828e58cbe534d8f6b67985d791360756b18f0d95fd9f197a66cc46480ea.
//
// Solidity: event RemoveLiquidity(address indexed provider, uint256[] tokenAmounts, uint256[] fees, uint256 tokenSupply)
func (_OneBeam *OneBeamFilterer) FilterRemoveLiquidity(opts *bind.FilterOpts, provider []common.Address) (*OneBeamRemoveLiquidityIterator, error) {

	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _OneBeam.contract.FilterLogs(opts, "RemoveLiquidity", providerRule)
	if err != nil {
		return nil, err
	}
	return &OneBeamRemoveLiquidityIterator{contract: _OneBeam.contract, event: "RemoveLiquidity", logs: logs, sub: sub}, nil
}

// WatchRemoveLiquidity is a free log subscription operation binding the contract event 0x347ad828e58cbe534d8f6b67985d791360756b18f0d95fd9f197a66cc46480ea.
//
// Solidity: event RemoveLiquidity(address indexed provider, uint256[] tokenAmounts, uint256[] fees, uint256 tokenSupply)
func (_OneBeam *OneBeamFilterer) WatchRemoveLiquidity(opts *bind.WatchOpts, sink chan<- *OneBeamRemoveLiquidity, provider []common.Address) (event.Subscription, error) {

	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _OneBeam.contract.WatchLogs(opts, "RemoveLiquidity", providerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OneBeamRemoveLiquidity)
				if err := _OneBeam.contract.UnpackLog(event, "RemoveLiquidity", log); err != nil {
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

// ParseRemoveLiquidity is a log parse operation binding the contract event 0x347ad828e58cbe534d8f6b67985d791360756b18f0d95fd9f197a66cc46480ea.
//
// Solidity: event RemoveLiquidity(address indexed provider, uint256[] tokenAmounts, uint256[] fees, uint256 tokenSupply)
func (_OneBeam *OneBeamFilterer) ParseRemoveLiquidity(log types.Log) (*OneBeamRemoveLiquidity, error) {
	event := new(OneBeamRemoveLiquidity)
	if err := _OneBeam.contract.UnpackLog(event, "RemoveLiquidity", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OneBeamRemoveLiquidityImbalanceIterator is returned from FilterRemoveLiquidityImbalance and is used to iterate over the raw logs and unpacked data for RemoveLiquidityImbalance events raised by the OneBeam contract.
type OneBeamRemoveLiquidityImbalanceIterator struct {
	Event *OneBeamRemoveLiquidityImbalance // Event containing the contract specifics and raw log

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
func (it *OneBeamRemoveLiquidityImbalanceIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OneBeamRemoveLiquidityImbalance)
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
		it.Event = new(OneBeamRemoveLiquidityImbalance)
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
func (it *OneBeamRemoveLiquidityImbalanceIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OneBeamRemoveLiquidityImbalanceIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OneBeamRemoveLiquidityImbalance represents a RemoveLiquidityImbalance event raised by the OneBeam contract.
type OneBeamRemoveLiquidityImbalance struct {
	Provider     common.Address
	TokenAmounts []*big.Int
	Fees         []*big.Int
	Invariant    *big.Int
	TokenSupply  *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterRemoveLiquidityImbalance is a free log retrieval operation binding the contract event 0x3631c28b1f9dd213e0319fb167b554d76b6c283a41143eb400a0d1adb1af1755.
//
// Solidity: event RemoveLiquidityImbalance(address indexed provider, uint256[] tokenAmounts, uint256[] fees, uint256 invariant, uint256 tokenSupply)
func (_OneBeam *OneBeamFilterer) FilterRemoveLiquidityImbalance(opts *bind.FilterOpts, provider []common.Address) (*OneBeamRemoveLiquidityImbalanceIterator, error) {

	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _OneBeam.contract.FilterLogs(opts, "RemoveLiquidityImbalance", providerRule)
	if err != nil {
		return nil, err
	}
	return &OneBeamRemoveLiquidityImbalanceIterator{contract: _OneBeam.contract, event: "RemoveLiquidityImbalance", logs: logs, sub: sub}, nil
}

// WatchRemoveLiquidityImbalance is a free log subscription operation binding the contract event 0x3631c28b1f9dd213e0319fb167b554d76b6c283a41143eb400a0d1adb1af1755.
//
// Solidity: event RemoveLiquidityImbalance(address indexed provider, uint256[] tokenAmounts, uint256[] fees, uint256 invariant, uint256 tokenSupply)
func (_OneBeam *OneBeamFilterer) WatchRemoveLiquidityImbalance(opts *bind.WatchOpts, sink chan<- *OneBeamRemoveLiquidityImbalance, provider []common.Address) (event.Subscription, error) {

	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _OneBeam.contract.WatchLogs(opts, "RemoveLiquidityImbalance", providerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OneBeamRemoveLiquidityImbalance)
				if err := _OneBeam.contract.UnpackLog(event, "RemoveLiquidityImbalance", log); err != nil {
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

// ParseRemoveLiquidityImbalance is a log parse operation binding the contract event 0x3631c28b1f9dd213e0319fb167b554d76b6c283a41143eb400a0d1adb1af1755.
//
// Solidity: event RemoveLiquidityImbalance(address indexed provider, uint256[] tokenAmounts, uint256[] fees, uint256 invariant, uint256 tokenSupply)
func (_OneBeam *OneBeamFilterer) ParseRemoveLiquidityImbalance(log types.Log) (*OneBeamRemoveLiquidityImbalance, error) {
	event := new(OneBeamRemoveLiquidityImbalance)
	if err := _OneBeam.contract.UnpackLog(event, "RemoveLiquidityImbalance", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OneBeamRemoveLiquidityOneIterator is returned from FilterRemoveLiquidityOne and is used to iterate over the raw logs and unpacked data for RemoveLiquidityOne events raised by the OneBeam contract.
type OneBeamRemoveLiquidityOneIterator struct {
	Event *OneBeamRemoveLiquidityOne // Event containing the contract specifics and raw log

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
func (it *OneBeamRemoveLiquidityOneIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OneBeamRemoveLiquidityOne)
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
		it.Event = new(OneBeamRemoveLiquidityOne)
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
func (it *OneBeamRemoveLiquidityOneIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OneBeamRemoveLiquidityOneIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OneBeamRemoveLiquidityOne represents a RemoveLiquidityOne event raised by the OneBeam contract.
type OneBeamRemoveLiquidityOne struct {
	Provider    common.Address
	TokenIndex  *big.Int
	TokenAmount *big.Int
	CoinAmount  *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterRemoveLiquidityOne is a free log retrieval operation binding the contract event 0x5ad056f2e28a8cec232015406b843668c1e36cda598127ec3b8c59b8c72773a0.
//
// Solidity: event RemoveLiquidityOne(address indexed provider, uint256 tokenIndex, uint256 tokenAmount, uint256 coinAmount)
func (_OneBeam *OneBeamFilterer) FilterRemoveLiquidityOne(opts *bind.FilterOpts, provider []common.Address) (*OneBeamRemoveLiquidityOneIterator, error) {

	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _OneBeam.contract.FilterLogs(opts, "RemoveLiquidityOne", providerRule)
	if err != nil {
		return nil, err
	}
	return &OneBeamRemoveLiquidityOneIterator{contract: _OneBeam.contract, event: "RemoveLiquidityOne", logs: logs, sub: sub}, nil
}

// WatchRemoveLiquidityOne is a free log subscription operation binding the contract event 0x5ad056f2e28a8cec232015406b843668c1e36cda598127ec3b8c59b8c72773a0.
//
// Solidity: event RemoveLiquidityOne(address indexed provider, uint256 tokenIndex, uint256 tokenAmount, uint256 coinAmount)
func (_OneBeam *OneBeamFilterer) WatchRemoveLiquidityOne(opts *bind.WatchOpts, sink chan<- *OneBeamRemoveLiquidityOne, provider []common.Address) (event.Subscription, error) {

	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _OneBeam.contract.WatchLogs(opts, "RemoveLiquidityOne", providerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OneBeamRemoveLiquidityOne)
				if err := _OneBeam.contract.UnpackLog(event, "RemoveLiquidityOne", log); err != nil {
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

// ParseRemoveLiquidityOne is a log parse operation binding the contract event 0x5ad056f2e28a8cec232015406b843668c1e36cda598127ec3b8c59b8c72773a0.
//
// Solidity: event RemoveLiquidityOne(address indexed provider, uint256 tokenIndex, uint256 tokenAmount, uint256 coinAmount)
func (_OneBeam *OneBeamFilterer) ParseRemoveLiquidityOne(log types.Log) (*OneBeamRemoveLiquidityOne, error) {
	event := new(OneBeamRemoveLiquidityOne)
	if err := _OneBeam.contract.UnpackLog(event, "RemoveLiquidityOne", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OneBeamStopRampAIterator is returned from FilterStopRampA and is used to iterate over the raw logs and unpacked data for StopRampA events raised by the OneBeam contract.
type OneBeamStopRampAIterator struct {
	Event *OneBeamStopRampA // Event containing the contract specifics and raw log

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
func (it *OneBeamStopRampAIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OneBeamStopRampA)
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
		it.Event = new(OneBeamStopRampA)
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
func (it *OneBeamStopRampAIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OneBeamStopRampAIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OneBeamStopRampA represents a StopRampA event raised by the OneBeam contract.
type OneBeamStopRampA struct {
	A         *big.Int
	Timestamp *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterStopRampA is a free log retrieval operation binding the contract event 0x46e22fb3709ad289f62ce63d469248536dbc78d82b84a3d7e74ad606dc201938.
//
// Solidity: event StopRampA(uint256 A, uint256 timestamp)
func (_OneBeam *OneBeamFilterer) FilterStopRampA(opts *bind.FilterOpts) (*OneBeamStopRampAIterator, error) {

	logs, sub, err := _OneBeam.contract.FilterLogs(opts, "StopRampA")
	if err != nil {
		return nil, err
	}
	return &OneBeamStopRampAIterator{contract: _OneBeam.contract, event: "StopRampA", logs: logs, sub: sub}, nil
}

// WatchStopRampA is a free log subscription operation binding the contract event 0x46e22fb3709ad289f62ce63d469248536dbc78d82b84a3d7e74ad606dc201938.
//
// Solidity: event StopRampA(uint256 A, uint256 timestamp)
func (_OneBeam *OneBeamFilterer) WatchStopRampA(opts *bind.WatchOpts, sink chan<- *OneBeamStopRampA) (event.Subscription, error) {

	logs, sub, err := _OneBeam.contract.WatchLogs(opts, "StopRampA")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OneBeamStopRampA)
				if err := _OneBeam.contract.UnpackLog(event, "StopRampA", log); err != nil {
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

// ParseStopRampA is a log parse operation binding the contract event 0x46e22fb3709ad289f62ce63d469248536dbc78d82b84a3d7e74ad606dc201938.
//
// Solidity: event StopRampA(uint256 A, uint256 timestamp)
func (_OneBeam *OneBeamFilterer) ParseStopRampA(log types.Log) (*OneBeamStopRampA, error) {
	event := new(OneBeamStopRampA)
	if err := _OneBeam.contract.UnpackLog(event, "StopRampA", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OneBeamTokenExchangeIterator is returned from FilterTokenExchange and is used to iterate over the raw logs and unpacked data for TokenExchange events raised by the OneBeam contract.
type OneBeamTokenExchangeIterator struct {
	Event *OneBeamTokenExchange // Event containing the contract specifics and raw log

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
func (it *OneBeamTokenExchangeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OneBeamTokenExchange)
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
		it.Event = new(OneBeamTokenExchange)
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
func (it *OneBeamTokenExchangeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OneBeamTokenExchangeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OneBeamTokenExchange represents a TokenExchange event raised by the OneBeam contract.
type OneBeamTokenExchange struct {
	Buyer        common.Address
	SoldId       *big.Int
	TokensSold   *big.Int
	BoughtId     *big.Int
	TokensBought *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterTokenExchange is a free log retrieval operation binding the contract event 0xb2e76ae99761dc136e598d4a629bb347eccb9532a5f8bbd72e18467c3c34cc98.
//
// Solidity: event TokenExchange(address indexed buyer, uint256 soldId, uint256 tokensSold, uint256 boughtId, uint256 tokensBought)
func (_OneBeam *OneBeamFilterer) FilterTokenExchange(opts *bind.FilterOpts, buyer []common.Address) (*OneBeamTokenExchangeIterator, error) {

	var buyerRule []interface{}
	for _, buyerItem := range buyer {
		buyerRule = append(buyerRule, buyerItem)
	}

	logs, sub, err := _OneBeam.contract.FilterLogs(opts, "TokenExchange", buyerRule)
	if err != nil {
		return nil, err
	}
	return &OneBeamTokenExchangeIterator{contract: _OneBeam.contract, event: "TokenExchange", logs: logs, sub: sub}, nil
}

// WatchTokenExchange is a free log subscription operation binding the contract event 0xb2e76ae99761dc136e598d4a629bb347eccb9532a5f8bbd72e18467c3c34cc98.
//
// Solidity: event TokenExchange(address indexed buyer, uint256 soldId, uint256 tokensSold, uint256 boughtId, uint256 tokensBought)
func (_OneBeam *OneBeamFilterer) WatchTokenExchange(opts *bind.WatchOpts, sink chan<- *OneBeamTokenExchange, buyer []common.Address) (event.Subscription, error) {

	var buyerRule []interface{}
	for _, buyerItem := range buyer {
		buyerRule = append(buyerRule, buyerItem)
	}

	logs, sub, err := _OneBeam.contract.WatchLogs(opts, "TokenExchange", buyerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OneBeamTokenExchange)
				if err := _OneBeam.contract.UnpackLog(event, "TokenExchange", log); err != nil {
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

// ParseTokenExchange is a log parse operation binding the contract event 0xb2e76ae99761dc136e598d4a629bb347eccb9532a5f8bbd72e18467c3c34cc98.
//
// Solidity: event TokenExchange(address indexed buyer, uint256 soldId, uint256 tokensSold, uint256 boughtId, uint256 tokensBought)
func (_OneBeam *OneBeamFilterer) ParseTokenExchange(log types.Log) (*OneBeamTokenExchange, error) {
	event := new(OneBeamTokenExchange)
	if err := _OneBeam.contract.UnpackLog(event, "TokenExchange", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OneBeamUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the OneBeam contract.
type OneBeamUnpausedIterator struct {
	Event *OneBeamUnpaused // Event containing the contract specifics and raw log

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
func (it *OneBeamUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OneBeamUnpaused)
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
		it.Event = new(OneBeamUnpaused)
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
func (it *OneBeamUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OneBeamUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OneBeamUnpaused represents a Unpaused event raised by the OneBeam contract.
type OneBeamUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_OneBeam *OneBeamFilterer) FilterUnpaused(opts *bind.FilterOpts) (*OneBeamUnpausedIterator, error) {

	logs, sub, err := _OneBeam.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &OneBeamUnpausedIterator{contract: _OneBeam.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_OneBeam *OneBeamFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *OneBeamUnpaused) (event.Subscription, error) {

	logs, sub, err := _OneBeam.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OneBeamUnpaused)
				if err := _OneBeam.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_OneBeam *OneBeamFilterer) ParseUnpaused(log types.Log) (*OneBeamUnpaused, error) {
	event := new(OneBeamUnpaused)
	if err := _OneBeam.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
