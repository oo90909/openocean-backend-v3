// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package woo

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

// WooPPV2DecimalInfo is an auto generated low-level Go binding around an user-defined struct.
type WooPPV2DecimalInfo struct {
	PriceDec uint64
	QuoteDec uint64
	BaseDec  uint64
}

// WooPoolV2MetaData contains all meta data concerning the WooPoolV2 contract.
var WooPoolV2MetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_quoteToken\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"flag\",\"type\":\"bool\"}],\"name\":\"AdminUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Deposit\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newFeeAddr\",\"type\":\"address\"}],\"name\":\"FeeAddrUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Migrate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"flag\",\"type\":\"bool\"}],\"name\":\"PauseRoleUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Withdraw\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"toToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fromAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"toAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"rebateTo\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"swapVol\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"swapFee\",\"type\":\"uint256\"}],\"name\":\"WooSwap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newWooracle\",\"type\":\"address\"}],\"name\":\"WooracleUpdated\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"balance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"claimFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"baseToken\",\"type\":\"address\"}],\"name\":\"decimalInfo\",\"outputs\":[{\"components\":[{\"internalType\":\"uint64\",\"name\":\"priceDec\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"quoteDec\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"baseDec\",\"type\":\"uint64\"}],\"internalType\":\"structWooPPV2.DecimalInfo\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"deposit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"depositAll\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeAddr\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"stuckToken\",\"type\":\"address\"}],\"name\":\"inCaseTokenGotStuck\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_wooracle\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_feeAddr\",\"type\":\"address\"}],\"name\":\"init\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"isAdmin\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"isPauseRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"lendManagers\",\"outputs\":[{\"internalType\":\"contractIWooLendingManager\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"newPool\",\"type\":\"address\"}],\"name\":\"migrateToNewPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"poolSize\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"toToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"fromAmount\",\"type\":\"uint256\"}],\"name\":\"query\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"toAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"quoteToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"repaidToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"repayLegacy\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"repaidToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"principalAmount\",\"type\":\"uint256\"}],\"name\":\"repayPrincipal\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"repaidAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"wantToken\",\"type\":\"address\"}],\"name\":\"repayWeeklyLending\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"repaidAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"flag\",\"type\":\"bool\"}],\"name\":\"setAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_feeAddr\",\"type\":\"address\"}],\"name\":\"setFeeAddr\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint16\",\"name\":\"rate\",\"type\":\"uint16\"}],\"name\":\"setFeeRate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIWooLendingManager\",\"name\":\"_lendManager\",\"type\":\"address\"}],\"name\":\"setLendManager\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"maxGamma\",\"type\":\"uint128\"}],\"name\":\"setMaxGamma\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"maxNotionalSwap\",\"type\":\"uint128\"}],\"name\":\"setMaxNotionalSwap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"flag\",\"type\":\"bool\"}],\"name\":\"setPauseRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint16\",\"name\":\"_feeRate\",\"type\":\"uint16\"},{\"internalType\":\"uint128\",\"name\":\"_maxGamma\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"_maxNotionalSwap\",\"type\":\"uint128\"}],\"name\":\"setTokenInfo\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_wooracle\",\"type\":\"address\"}],\"name\":\"setWooracle\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"skim\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"}],\"name\":\"skimMulTokens\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"toToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"fromAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minToAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"rebateTo\",\"type\":\"address\"}],\"name\":\"swap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"realToAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"sync\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"tokenInfos\",\"outputs\":[{\"internalType\":\"uint192\",\"name\":\"reserve\",\"type\":\"uint192\"},{\"internalType\":\"uint16\",\"name\":\"feeRate\",\"type\":\"uint16\"},{\"internalType\":\"uint128\",\"name\":\"maxGamma\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"maxNotionalSwap\",\"type\":\"uint128\"},{\"internalType\":\"uint192\",\"name\":\"capBal\",\"type\":\"uint192\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"toToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"fromAmount\",\"type\":\"uint256\"}],\"name\":\"tryQuery\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"toAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unclaimedFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"withdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"withdrawAll\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"wooracle\",\"outputs\":[{\"internalType\":\"contractIWooracleV2_2\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// WooPoolV2ABI is the input ABI used to generate the binding from.
// Deprecated: Use WooPoolV2MetaData.ABI instead.
var WooPoolV2ABI = WooPoolV2MetaData.ABI

// WooPoolV2 is an auto generated Go binding around an Ethereum contract.
type WooPoolV2 struct {
	WooPoolV2Caller     // Read-only binding to the contract
	WooPoolV2Transactor // Write-only binding to the contract
	WooPoolV2Filterer   // Log filterer for contract events
}

// WooPoolV2Caller is an auto generated read-only Go binding around an Ethereum contract.
type WooPoolV2Caller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WooPoolV2Transactor is an auto generated write-only Go binding around an Ethereum contract.
type WooPoolV2Transactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WooPoolV2Filterer is an auto generated log filtering Go binding around an Ethereum contract events.
type WooPoolV2Filterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WooPoolV2Session is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type WooPoolV2Session struct {
	Contract     *WooPoolV2        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// WooPoolV2CallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type WooPoolV2CallerSession struct {
	Contract *WooPoolV2Caller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// WooPoolV2TransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type WooPoolV2TransactorSession struct {
	Contract     *WooPoolV2Transactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// WooPoolV2Raw is an auto generated low-level Go binding around an Ethereum contract.
type WooPoolV2Raw struct {
	Contract *WooPoolV2 // Generic contract binding to access the raw methods on
}

// WooPoolV2CallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type WooPoolV2CallerRaw struct {
	Contract *WooPoolV2Caller // Generic read-only contract binding to access the raw methods on
}

// WooPoolV2TransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type WooPoolV2TransactorRaw struct {
	Contract *WooPoolV2Transactor // Generic write-only contract binding to access the raw methods on
}

// NewWooPoolV2 creates a new instance of WooPoolV2, bound to a specific deployed contract.
func NewWooPoolV2(address common.Address, backend bind.ContractBackend) (*WooPoolV2, error) {
	contract, err := bindWooPoolV2(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &WooPoolV2{WooPoolV2Caller: WooPoolV2Caller{contract: contract}, WooPoolV2Transactor: WooPoolV2Transactor{contract: contract}, WooPoolV2Filterer: WooPoolV2Filterer{contract: contract}}, nil
}

// NewWooPoolV2Caller creates a new read-only instance of WooPoolV2, bound to a specific deployed contract.
func NewWooPoolV2Caller(address common.Address, caller bind.ContractCaller) (*WooPoolV2Caller, error) {
	contract, err := bindWooPoolV2(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &WooPoolV2Caller{contract: contract}, nil
}

// NewWooPoolV2Transactor creates a new write-only instance of WooPoolV2, bound to a specific deployed contract.
func NewWooPoolV2Transactor(address common.Address, transactor bind.ContractTransactor) (*WooPoolV2Transactor, error) {
	contract, err := bindWooPoolV2(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &WooPoolV2Transactor{contract: contract}, nil
}

// NewWooPoolV2Filterer creates a new log filterer instance of WooPoolV2, bound to a specific deployed contract.
func NewWooPoolV2Filterer(address common.Address, filterer bind.ContractFilterer) (*WooPoolV2Filterer, error) {
	contract, err := bindWooPoolV2(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &WooPoolV2Filterer{contract: contract}, nil
}

// bindWooPoolV2 binds a generic wrapper to an already deployed contract.
func bindWooPoolV2(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := WooPoolV2MetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_WooPoolV2 *WooPoolV2Raw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _WooPoolV2.Contract.WooPoolV2Caller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_WooPoolV2 *WooPoolV2Raw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WooPoolV2.Contract.WooPoolV2Transactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_WooPoolV2 *WooPoolV2Raw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _WooPoolV2.Contract.WooPoolV2Transactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_WooPoolV2 *WooPoolV2CallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _WooPoolV2.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_WooPoolV2 *WooPoolV2TransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WooPoolV2.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_WooPoolV2 *WooPoolV2TransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _WooPoolV2.Contract.contract.Transact(opts, method, params...)
}

// Balance is a free data retrieval call binding the contract method 0xe3d670d7.
//
// Solidity: function balance(address token) view returns(uint256)
func (_WooPoolV2 *WooPoolV2Caller) Balance(opts *bind.CallOpts, token common.Address) (*big.Int, error) {
	var out []interface{}
	err := _WooPoolV2.contract.Call(opts, &out, "balance", token)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Balance is a free data retrieval call binding the contract method 0xe3d670d7.
//
// Solidity: function balance(address token) view returns(uint256)
func (_WooPoolV2 *WooPoolV2Session) Balance(token common.Address) (*big.Int, error) {
	return _WooPoolV2.Contract.Balance(&_WooPoolV2.CallOpts, token)
}

// Balance is a free data retrieval call binding the contract method 0xe3d670d7.
//
// Solidity: function balance(address token) view returns(uint256)
func (_WooPoolV2 *WooPoolV2CallerSession) Balance(token common.Address) (*big.Int, error) {
	return _WooPoolV2.Contract.Balance(&_WooPoolV2.CallOpts, token)
}

// DecimalInfo is a free data retrieval call binding the contract method 0xa26db1a7.
//
// Solidity: function decimalInfo(address baseToken) view returns((uint64,uint64,uint64))
func (_WooPoolV2 *WooPoolV2Caller) DecimalInfo(opts *bind.CallOpts, baseToken common.Address) (WooPPV2DecimalInfo, error) {
	var out []interface{}
	err := _WooPoolV2.contract.Call(opts, &out, "decimalInfo", baseToken)

	if err != nil {
		return *new(WooPPV2DecimalInfo), err
	}

	out0 := *abi.ConvertType(out[0], new(WooPPV2DecimalInfo)).(*WooPPV2DecimalInfo)

	return out0, err

}

// DecimalInfo is a free data retrieval call binding the contract method 0xa26db1a7.
//
// Solidity: function decimalInfo(address baseToken) view returns((uint64,uint64,uint64))
func (_WooPoolV2 *WooPoolV2Session) DecimalInfo(baseToken common.Address) (WooPPV2DecimalInfo, error) {
	return _WooPoolV2.Contract.DecimalInfo(&_WooPoolV2.CallOpts, baseToken)
}

// DecimalInfo is a free data retrieval call binding the contract method 0xa26db1a7.
//
// Solidity: function decimalInfo(address baseToken) view returns((uint64,uint64,uint64))
func (_WooPoolV2 *WooPoolV2CallerSession) DecimalInfo(baseToken common.Address) (WooPPV2DecimalInfo, error) {
	return _WooPoolV2.Contract.DecimalInfo(&_WooPoolV2.CallOpts, baseToken)
}

// FeeAddr is a free data retrieval call binding the contract method 0x39e7fddc.
//
// Solidity: function feeAddr() view returns(address)
func (_WooPoolV2 *WooPoolV2Caller) FeeAddr(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WooPoolV2.contract.Call(opts, &out, "feeAddr")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FeeAddr is a free data retrieval call binding the contract method 0x39e7fddc.
//
// Solidity: function feeAddr() view returns(address)
func (_WooPoolV2 *WooPoolV2Session) FeeAddr() (common.Address, error) {
	return _WooPoolV2.Contract.FeeAddr(&_WooPoolV2.CallOpts)
}

// FeeAddr is a free data retrieval call binding the contract method 0x39e7fddc.
//
// Solidity: function feeAddr() view returns(address)
func (_WooPoolV2 *WooPoolV2CallerSession) FeeAddr() (common.Address, error) {
	return _WooPoolV2.Contract.FeeAddr(&_WooPoolV2.CallOpts)
}

// IsAdmin is a free data retrieval call binding the contract method 0x24d7806c.
//
// Solidity: function isAdmin(address ) view returns(bool)
func (_WooPoolV2 *WooPoolV2Caller) IsAdmin(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _WooPoolV2.contract.Call(opts, &out, "isAdmin", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAdmin is a free data retrieval call binding the contract method 0x24d7806c.
//
// Solidity: function isAdmin(address ) view returns(bool)
func (_WooPoolV2 *WooPoolV2Session) IsAdmin(arg0 common.Address) (bool, error) {
	return _WooPoolV2.Contract.IsAdmin(&_WooPoolV2.CallOpts, arg0)
}

// IsAdmin is a free data retrieval call binding the contract method 0x24d7806c.
//
// Solidity: function isAdmin(address ) view returns(bool)
func (_WooPoolV2 *WooPoolV2CallerSession) IsAdmin(arg0 common.Address) (bool, error) {
	return _WooPoolV2.Contract.IsAdmin(&_WooPoolV2.CallOpts, arg0)
}

// IsPauseRole is a free data retrieval call binding the contract method 0x002259b4.
//
// Solidity: function isPauseRole(address ) view returns(bool)
func (_WooPoolV2 *WooPoolV2Caller) IsPauseRole(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _WooPoolV2.contract.Call(opts, &out, "isPauseRole", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPauseRole is a free data retrieval call binding the contract method 0x002259b4.
//
// Solidity: function isPauseRole(address ) view returns(bool)
func (_WooPoolV2 *WooPoolV2Session) IsPauseRole(arg0 common.Address) (bool, error) {
	return _WooPoolV2.Contract.IsPauseRole(&_WooPoolV2.CallOpts, arg0)
}

// IsPauseRole is a free data retrieval call binding the contract method 0x002259b4.
//
// Solidity: function isPauseRole(address ) view returns(bool)
func (_WooPoolV2 *WooPoolV2CallerSession) IsPauseRole(arg0 common.Address) (bool, error) {
	return _WooPoolV2.Contract.IsPauseRole(&_WooPoolV2.CallOpts, arg0)
}

// LendManagers is a free data retrieval call binding the contract method 0xb2e693d3.
//
// Solidity: function lendManagers(address ) view returns(address)
func (_WooPoolV2 *WooPoolV2Caller) LendManagers(opts *bind.CallOpts, arg0 common.Address) (common.Address, error) {
	var out []interface{}
	err := _WooPoolV2.contract.Call(opts, &out, "lendManagers", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// LendManagers is a free data retrieval call binding the contract method 0xb2e693d3.
//
// Solidity: function lendManagers(address ) view returns(address)
func (_WooPoolV2 *WooPoolV2Session) LendManagers(arg0 common.Address) (common.Address, error) {
	return _WooPoolV2.Contract.LendManagers(&_WooPoolV2.CallOpts, arg0)
}

// LendManagers is a free data retrieval call binding the contract method 0xb2e693d3.
//
// Solidity: function lendManagers(address ) view returns(address)
func (_WooPoolV2 *WooPoolV2CallerSession) LendManagers(arg0 common.Address) (common.Address, error) {
	return _WooPoolV2.Contract.LendManagers(&_WooPoolV2.CallOpts, arg0)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_WooPoolV2 *WooPoolV2Caller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WooPoolV2.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_WooPoolV2 *WooPoolV2Session) Owner() (common.Address, error) {
	return _WooPoolV2.Contract.Owner(&_WooPoolV2.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_WooPoolV2 *WooPoolV2CallerSession) Owner() (common.Address, error) {
	return _WooPoolV2.Contract.Owner(&_WooPoolV2.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_WooPoolV2 *WooPoolV2Caller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _WooPoolV2.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_WooPoolV2 *WooPoolV2Session) Paused() (bool, error) {
	return _WooPoolV2.Contract.Paused(&_WooPoolV2.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_WooPoolV2 *WooPoolV2CallerSession) Paused() (bool, error) {
	return _WooPoolV2.Contract.Paused(&_WooPoolV2.CallOpts)
}

// PoolSize is a free data retrieval call binding the contract method 0xfa75d160.
//
// Solidity: function poolSize(address token) view returns(uint256)
func (_WooPoolV2 *WooPoolV2Caller) PoolSize(opts *bind.CallOpts, token common.Address) (*big.Int, error) {
	var out []interface{}
	err := _WooPoolV2.contract.Call(opts, &out, "poolSize", token)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PoolSize is a free data retrieval call binding the contract method 0xfa75d160.
//
// Solidity: function poolSize(address token) view returns(uint256)
func (_WooPoolV2 *WooPoolV2Session) PoolSize(token common.Address) (*big.Int, error) {
	return _WooPoolV2.Contract.PoolSize(&_WooPoolV2.CallOpts, token)
}

// PoolSize is a free data retrieval call binding the contract method 0xfa75d160.
//
// Solidity: function poolSize(address token) view returns(uint256)
func (_WooPoolV2 *WooPoolV2CallerSession) PoolSize(token common.Address) (*big.Int, error) {
	return _WooPoolV2.Contract.PoolSize(&_WooPoolV2.CallOpts, token)
}

// Query is a free data retrieval call binding the contract method 0xf58a435f.
//
// Solidity: function query(address fromToken, address toToken, uint256 fromAmount) view returns(uint256 toAmount)
func (_WooPoolV2 *WooPoolV2Caller) Query(opts *bind.CallOpts, fromToken common.Address, toToken common.Address, fromAmount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _WooPoolV2.contract.Call(opts, &out, "query", fromToken, toToken, fromAmount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Query is a free data retrieval call binding the contract method 0xf58a435f.
//
// Solidity: function query(address fromToken, address toToken, uint256 fromAmount) view returns(uint256 toAmount)
func (_WooPoolV2 *WooPoolV2Session) Query(fromToken common.Address, toToken common.Address, fromAmount *big.Int) (*big.Int, error) {
	return _WooPoolV2.Contract.Query(&_WooPoolV2.CallOpts, fromToken, toToken, fromAmount)
}

// Query is a free data retrieval call binding the contract method 0xf58a435f.
//
// Solidity: function query(address fromToken, address toToken, uint256 fromAmount) view returns(uint256 toAmount)
func (_WooPoolV2 *WooPoolV2CallerSession) Query(fromToken common.Address, toToken common.Address, fromAmount *big.Int) (*big.Int, error) {
	return _WooPoolV2.Contract.Query(&_WooPoolV2.CallOpts, fromToken, toToken, fromAmount)
}

// QuoteToken is a free data retrieval call binding the contract method 0x217a4b70.
//
// Solidity: function quoteToken() view returns(address)
func (_WooPoolV2 *WooPoolV2Caller) QuoteToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WooPoolV2.contract.Call(opts, &out, "quoteToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// QuoteToken is a free data retrieval call binding the contract method 0x217a4b70.
//
// Solidity: function quoteToken() view returns(address)
func (_WooPoolV2 *WooPoolV2Session) QuoteToken() (common.Address, error) {
	return _WooPoolV2.Contract.QuoteToken(&_WooPoolV2.CallOpts)
}

// QuoteToken is a free data retrieval call binding the contract method 0x217a4b70.
//
// Solidity: function quoteToken() view returns(address)
func (_WooPoolV2 *WooPoolV2CallerSession) QuoteToken() (common.Address, error) {
	return _WooPoolV2.Contract.QuoteToken(&_WooPoolV2.CallOpts)
}

// TokenInfos is a free data retrieval call binding the contract method 0xba46ae72.
//
// Solidity: function tokenInfos(address ) view returns(uint192 reserve, uint16 feeRate, uint128 maxGamma, uint128 maxNotionalSwap, uint192 capBal)
func (_WooPoolV2 *WooPoolV2Caller) TokenInfos(opts *bind.CallOpts, arg0 common.Address) (struct {
	Reserve         *big.Int
	FeeRate         uint16
	MaxGamma        *big.Int
	MaxNotionalSwap *big.Int
	CapBal          *big.Int
}, error) {
	var out []interface{}
	err := _WooPoolV2.contract.Call(opts, &out, "tokenInfos", arg0)

	outstruct := new(struct {
		Reserve         *big.Int
		FeeRate         uint16
		MaxGamma        *big.Int
		MaxNotionalSwap *big.Int
		CapBal          *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Reserve = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.FeeRate = *abi.ConvertType(out[1], new(uint16)).(*uint16)
	outstruct.MaxGamma = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.MaxNotionalSwap = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.CapBal = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// TokenInfos is a free data retrieval call binding the contract method 0xba46ae72.
//
// Solidity: function tokenInfos(address ) view returns(uint192 reserve, uint16 feeRate, uint128 maxGamma, uint128 maxNotionalSwap, uint192 capBal)
func (_WooPoolV2 *WooPoolV2Session) TokenInfos(arg0 common.Address) (struct {
	Reserve         *big.Int
	FeeRate         uint16
	MaxGamma        *big.Int
	MaxNotionalSwap *big.Int
	CapBal          *big.Int
}, error) {
	return _WooPoolV2.Contract.TokenInfos(&_WooPoolV2.CallOpts, arg0)
}

// TokenInfos is a free data retrieval call binding the contract method 0xba46ae72.
//
// Solidity: function tokenInfos(address ) view returns(uint192 reserve, uint16 feeRate, uint128 maxGamma, uint128 maxNotionalSwap, uint192 capBal)
func (_WooPoolV2 *WooPoolV2CallerSession) TokenInfos(arg0 common.Address) (struct {
	Reserve         *big.Int
	FeeRate         uint16
	MaxGamma        *big.Int
	MaxNotionalSwap *big.Int
	CapBal          *big.Int
}, error) {
	return _WooPoolV2.Contract.TokenInfos(&_WooPoolV2.CallOpts, arg0)
}

// TryQuery is a free data retrieval call binding the contract method 0xce824f19.
//
// Solidity: function tryQuery(address fromToken, address toToken, uint256 fromAmount) view returns(uint256 toAmount)
func (_WooPoolV2 *WooPoolV2Caller) TryQuery(opts *bind.CallOpts, fromToken common.Address, toToken common.Address, fromAmount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _WooPoolV2.contract.Call(opts, &out, "tryQuery", fromToken, toToken, fromAmount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TryQuery is a free data retrieval call binding the contract method 0xce824f19.
//
// Solidity: function tryQuery(address fromToken, address toToken, uint256 fromAmount) view returns(uint256 toAmount)
func (_WooPoolV2 *WooPoolV2Session) TryQuery(fromToken common.Address, toToken common.Address, fromAmount *big.Int) (*big.Int, error) {
	return _WooPoolV2.Contract.TryQuery(&_WooPoolV2.CallOpts, fromToken, toToken, fromAmount)
}

// TryQuery is a free data retrieval call binding the contract method 0xce824f19.
//
// Solidity: function tryQuery(address fromToken, address toToken, uint256 fromAmount) view returns(uint256 toAmount)
func (_WooPoolV2 *WooPoolV2CallerSession) TryQuery(fromToken common.Address, toToken common.Address, fromAmount *big.Int) (*big.Int, error) {
	return _WooPoolV2.Contract.TryQuery(&_WooPoolV2.CallOpts, fromToken, toToken, fromAmount)
}

// UnclaimedFee is a free data retrieval call binding the contract method 0xe4d43ec1.
//
// Solidity: function unclaimedFee() view returns(uint256)
func (_WooPoolV2 *WooPoolV2Caller) UnclaimedFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _WooPoolV2.contract.Call(opts, &out, "unclaimedFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// UnclaimedFee is a free data retrieval call binding the contract method 0xe4d43ec1.
//
// Solidity: function unclaimedFee() view returns(uint256)
func (_WooPoolV2 *WooPoolV2Session) UnclaimedFee() (*big.Int, error) {
	return _WooPoolV2.Contract.UnclaimedFee(&_WooPoolV2.CallOpts)
}

// UnclaimedFee is a free data retrieval call binding the contract method 0xe4d43ec1.
//
// Solidity: function unclaimedFee() view returns(uint256)
func (_WooPoolV2 *WooPoolV2CallerSession) UnclaimedFee() (*big.Int, error) {
	return _WooPoolV2.Contract.UnclaimedFee(&_WooPoolV2.CallOpts)
}

// Wooracle is a free data retrieval call binding the contract method 0xbc8530f9.
//
// Solidity: function wooracle() view returns(address)
func (_WooPoolV2 *WooPoolV2Caller) Wooracle(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WooPoolV2.contract.Call(opts, &out, "wooracle")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Wooracle is a free data retrieval call binding the contract method 0xbc8530f9.
//
// Solidity: function wooracle() view returns(address)
func (_WooPoolV2 *WooPoolV2Session) Wooracle() (common.Address, error) {
	return _WooPoolV2.Contract.Wooracle(&_WooPoolV2.CallOpts)
}

// Wooracle is a free data retrieval call binding the contract method 0xbc8530f9.
//
// Solidity: function wooracle() view returns(address)
func (_WooPoolV2 *WooPoolV2CallerSession) Wooracle() (common.Address, error) {
	return _WooPoolV2.Contract.Wooracle(&_WooPoolV2.CallOpts)
}

// ClaimFee is a paid mutator transaction binding the contract method 0x99d32fc4.
//
// Solidity: function claimFee() returns()
func (_WooPoolV2 *WooPoolV2Transactor) ClaimFee(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "claimFee")
}

// ClaimFee is a paid mutator transaction binding the contract method 0x99d32fc4.
//
// Solidity: function claimFee() returns()
func (_WooPoolV2 *WooPoolV2Session) ClaimFee() (*types.Transaction, error) {
	return _WooPoolV2.Contract.ClaimFee(&_WooPoolV2.TransactOpts)
}

// ClaimFee is a paid mutator transaction binding the contract method 0x99d32fc4.
//
// Solidity: function claimFee() returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) ClaimFee() (*types.Transaction, error) {
	return _WooPoolV2.Contract.ClaimFee(&_WooPoolV2.TransactOpts)
}

// Deposit is a paid mutator transaction binding the contract method 0x47e7ef24.
//
// Solidity: function deposit(address token, uint256 amount) returns()
func (_WooPoolV2 *WooPoolV2Transactor) Deposit(opts *bind.TransactOpts, token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "deposit", token, amount)
}

// Deposit is a paid mutator transaction binding the contract method 0x47e7ef24.
//
// Solidity: function deposit(address token, uint256 amount) returns()
func (_WooPoolV2 *WooPoolV2Session) Deposit(token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.Contract.Deposit(&_WooPoolV2.TransactOpts, token, amount)
}

// Deposit is a paid mutator transaction binding the contract method 0x47e7ef24.
//
// Solidity: function deposit(address token, uint256 amount) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) Deposit(token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.Contract.Deposit(&_WooPoolV2.TransactOpts, token, amount)
}

// DepositAll is a paid mutator transaction binding the contract method 0x9f0d5f27.
//
// Solidity: function depositAll(address token) returns()
func (_WooPoolV2 *WooPoolV2Transactor) DepositAll(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "depositAll", token)
}

// DepositAll is a paid mutator transaction binding the contract method 0x9f0d5f27.
//
// Solidity: function depositAll(address token) returns()
func (_WooPoolV2 *WooPoolV2Session) DepositAll(token common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.DepositAll(&_WooPoolV2.TransactOpts, token)
}

// DepositAll is a paid mutator transaction binding the contract method 0x9f0d5f27.
//
// Solidity: function depositAll(address token) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) DepositAll(token common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.DepositAll(&_WooPoolV2.TransactOpts, token)
}

// InCaseTokenGotStuck is a paid mutator transaction binding the contract method 0xe1a4e72a.
//
// Solidity: function inCaseTokenGotStuck(address stuckToken) returns()
func (_WooPoolV2 *WooPoolV2Transactor) InCaseTokenGotStuck(opts *bind.TransactOpts, stuckToken common.Address) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "inCaseTokenGotStuck", stuckToken)
}

// InCaseTokenGotStuck is a paid mutator transaction binding the contract method 0xe1a4e72a.
//
// Solidity: function inCaseTokenGotStuck(address stuckToken) returns()
func (_WooPoolV2 *WooPoolV2Session) InCaseTokenGotStuck(stuckToken common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.InCaseTokenGotStuck(&_WooPoolV2.TransactOpts, stuckToken)
}

// InCaseTokenGotStuck is a paid mutator transaction binding the contract method 0xe1a4e72a.
//
// Solidity: function inCaseTokenGotStuck(address stuckToken) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) InCaseTokenGotStuck(stuckToken common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.InCaseTokenGotStuck(&_WooPoolV2.TransactOpts, stuckToken)
}

// Init is a paid mutator transaction binding the contract method 0xf09a4016.
//
// Solidity: function init(address _wooracle, address _feeAddr) returns()
func (_WooPoolV2 *WooPoolV2Transactor) Init(opts *bind.TransactOpts, _wooracle common.Address, _feeAddr common.Address) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "init", _wooracle, _feeAddr)
}

// Init is a paid mutator transaction binding the contract method 0xf09a4016.
//
// Solidity: function init(address _wooracle, address _feeAddr) returns()
func (_WooPoolV2 *WooPoolV2Session) Init(_wooracle common.Address, _feeAddr common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.Init(&_WooPoolV2.TransactOpts, _wooracle, _feeAddr)
}

// Init is a paid mutator transaction binding the contract method 0xf09a4016.
//
// Solidity: function init(address _wooracle, address _feeAddr) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) Init(_wooracle common.Address, _feeAddr common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.Init(&_WooPoolV2.TransactOpts, _wooracle, _feeAddr)
}

// MigrateToNewPool is a paid mutator transaction binding the contract method 0x0426d975.
//
// Solidity: function migrateToNewPool(address token, address newPool) returns()
func (_WooPoolV2 *WooPoolV2Transactor) MigrateToNewPool(opts *bind.TransactOpts, token common.Address, newPool common.Address) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "migrateToNewPool", token, newPool)
}

// MigrateToNewPool is a paid mutator transaction binding the contract method 0x0426d975.
//
// Solidity: function migrateToNewPool(address token, address newPool) returns()
func (_WooPoolV2 *WooPoolV2Session) MigrateToNewPool(token common.Address, newPool common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.MigrateToNewPool(&_WooPoolV2.TransactOpts, token, newPool)
}

// MigrateToNewPool is a paid mutator transaction binding the contract method 0x0426d975.
//
// Solidity: function migrateToNewPool(address token, address newPool) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) MigrateToNewPool(token common.Address, newPool common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.MigrateToNewPool(&_WooPoolV2.TransactOpts, token, newPool)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_WooPoolV2 *WooPoolV2Transactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_WooPoolV2 *WooPoolV2Session) Pause() (*types.Transaction, error) {
	return _WooPoolV2.Contract.Pause(&_WooPoolV2.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) Pause() (*types.Transaction, error) {
	return _WooPoolV2.Contract.Pause(&_WooPoolV2.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_WooPoolV2 *WooPoolV2Transactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_WooPoolV2 *WooPoolV2Session) RenounceOwnership() (*types.Transaction, error) {
	return _WooPoolV2.Contract.RenounceOwnership(&_WooPoolV2.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _WooPoolV2.Contract.RenounceOwnership(&_WooPoolV2.TransactOpts)
}

// RepayLegacy is a paid mutator transaction binding the contract method 0x637e10cb.
//
// Solidity: function repayLegacy(address repaidToken, uint256 amount) returns()
func (_WooPoolV2 *WooPoolV2Transactor) RepayLegacy(opts *bind.TransactOpts, repaidToken common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "repayLegacy", repaidToken, amount)
}

// RepayLegacy is a paid mutator transaction binding the contract method 0x637e10cb.
//
// Solidity: function repayLegacy(address repaidToken, uint256 amount) returns()
func (_WooPoolV2 *WooPoolV2Session) RepayLegacy(repaidToken common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.Contract.RepayLegacy(&_WooPoolV2.TransactOpts, repaidToken, amount)
}

// RepayLegacy is a paid mutator transaction binding the contract method 0x637e10cb.
//
// Solidity: function repayLegacy(address repaidToken, uint256 amount) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) RepayLegacy(repaidToken common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.Contract.RepayLegacy(&_WooPoolV2.TransactOpts, repaidToken, amount)
}

// RepayPrincipal is a paid mutator transaction binding the contract method 0xfc60fb5d.
//
// Solidity: function repayPrincipal(address repaidToken, uint256 principalAmount) returns(uint256 repaidAmount)
func (_WooPoolV2 *WooPoolV2Transactor) RepayPrincipal(opts *bind.TransactOpts, repaidToken common.Address, principalAmount *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "repayPrincipal", repaidToken, principalAmount)
}

// RepayPrincipal is a paid mutator transaction binding the contract method 0xfc60fb5d.
//
// Solidity: function repayPrincipal(address repaidToken, uint256 principalAmount) returns(uint256 repaidAmount)
func (_WooPoolV2 *WooPoolV2Session) RepayPrincipal(repaidToken common.Address, principalAmount *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.Contract.RepayPrincipal(&_WooPoolV2.TransactOpts, repaidToken, principalAmount)
}

// RepayPrincipal is a paid mutator transaction binding the contract method 0xfc60fb5d.
//
// Solidity: function repayPrincipal(address repaidToken, uint256 principalAmount) returns(uint256 repaidAmount)
func (_WooPoolV2 *WooPoolV2TransactorSession) RepayPrincipal(repaidToken common.Address, principalAmount *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.Contract.RepayPrincipal(&_WooPoolV2.TransactOpts, repaidToken, principalAmount)
}

// RepayWeeklyLending is a paid mutator transaction binding the contract method 0xebc80f13.
//
// Solidity: function repayWeeklyLending(address wantToken) returns(uint256 repaidAmount)
func (_WooPoolV2 *WooPoolV2Transactor) RepayWeeklyLending(opts *bind.TransactOpts, wantToken common.Address) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "repayWeeklyLending", wantToken)
}

// RepayWeeklyLending is a paid mutator transaction binding the contract method 0xebc80f13.
//
// Solidity: function repayWeeklyLending(address wantToken) returns(uint256 repaidAmount)
func (_WooPoolV2 *WooPoolV2Session) RepayWeeklyLending(wantToken common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.RepayWeeklyLending(&_WooPoolV2.TransactOpts, wantToken)
}

// RepayWeeklyLending is a paid mutator transaction binding the contract method 0xebc80f13.
//
// Solidity: function repayWeeklyLending(address wantToken) returns(uint256 repaidAmount)
func (_WooPoolV2 *WooPoolV2TransactorSession) RepayWeeklyLending(wantToken common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.RepayWeeklyLending(&_WooPoolV2.TransactOpts, wantToken)
}

// SetAdmin is a paid mutator transaction binding the contract method 0x4b0bddd2.
//
// Solidity: function setAdmin(address addr, bool flag) returns()
func (_WooPoolV2 *WooPoolV2Transactor) SetAdmin(opts *bind.TransactOpts, addr common.Address, flag bool) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "setAdmin", addr, flag)
}

// SetAdmin is a paid mutator transaction binding the contract method 0x4b0bddd2.
//
// Solidity: function setAdmin(address addr, bool flag) returns()
func (_WooPoolV2 *WooPoolV2Session) SetAdmin(addr common.Address, flag bool) (*types.Transaction, error) {
	return _WooPoolV2.Contract.SetAdmin(&_WooPoolV2.TransactOpts, addr, flag)
}

// SetAdmin is a paid mutator transaction binding the contract method 0x4b0bddd2.
//
// Solidity: function setAdmin(address addr, bool flag) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) SetAdmin(addr common.Address, flag bool) (*types.Transaction, error) {
	return _WooPoolV2.Contract.SetAdmin(&_WooPoolV2.TransactOpts, addr, flag)
}

// SetFeeAddr is a paid mutator transaction binding the contract method 0xb2855b4f.
//
// Solidity: function setFeeAddr(address _feeAddr) returns()
func (_WooPoolV2 *WooPoolV2Transactor) SetFeeAddr(opts *bind.TransactOpts, _feeAddr common.Address) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "setFeeAddr", _feeAddr)
}

// SetFeeAddr is a paid mutator transaction binding the contract method 0xb2855b4f.
//
// Solidity: function setFeeAddr(address _feeAddr) returns()
func (_WooPoolV2 *WooPoolV2Session) SetFeeAddr(_feeAddr common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.SetFeeAddr(&_WooPoolV2.TransactOpts, _feeAddr)
}

// SetFeeAddr is a paid mutator transaction binding the contract method 0xb2855b4f.
//
// Solidity: function setFeeAddr(address _feeAddr) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) SetFeeAddr(_feeAddr common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.SetFeeAddr(&_WooPoolV2.TransactOpts, _feeAddr)
}

// SetFeeRate is a paid mutator transaction binding the contract method 0x68078eed.
//
// Solidity: function setFeeRate(address token, uint16 rate) returns()
func (_WooPoolV2 *WooPoolV2Transactor) SetFeeRate(opts *bind.TransactOpts, token common.Address, rate uint16) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "setFeeRate", token, rate)
}

// SetFeeRate is a paid mutator transaction binding the contract method 0x68078eed.
//
// Solidity: function setFeeRate(address token, uint16 rate) returns()
func (_WooPoolV2 *WooPoolV2Session) SetFeeRate(token common.Address, rate uint16) (*types.Transaction, error) {
	return _WooPoolV2.Contract.SetFeeRate(&_WooPoolV2.TransactOpts, token, rate)
}

// SetFeeRate is a paid mutator transaction binding the contract method 0x68078eed.
//
// Solidity: function setFeeRate(address token, uint16 rate) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) SetFeeRate(token common.Address, rate uint16) (*types.Transaction, error) {
	return _WooPoolV2.Contract.SetFeeRate(&_WooPoolV2.TransactOpts, token, rate)
}

// SetLendManager is a paid mutator transaction binding the contract method 0xd6285b7f.
//
// Solidity: function setLendManager(address _lendManager) returns()
func (_WooPoolV2 *WooPoolV2Transactor) SetLendManager(opts *bind.TransactOpts, _lendManager common.Address) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "setLendManager", _lendManager)
}

// SetLendManager is a paid mutator transaction binding the contract method 0xd6285b7f.
//
// Solidity: function setLendManager(address _lendManager) returns()
func (_WooPoolV2 *WooPoolV2Session) SetLendManager(_lendManager common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.SetLendManager(&_WooPoolV2.TransactOpts, _lendManager)
}

// SetLendManager is a paid mutator transaction binding the contract method 0xd6285b7f.
//
// Solidity: function setLendManager(address _lendManager) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) SetLendManager(_lendManager common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.SetLendManager(&_WooPoolV2.TransactOpts, _lendManager)
}

// SetMaxGamma is a paid mutator transaction binding the contract method 0x686f30b0.
//
// Solidity: function setMaxGamma(address token, uint128 maxGamma) returns()
func (_WooPoolV2 *WooPoolV2Transactor) SetMaxGamma(opts *bind.TransactOpts, token common.Address, maxGamma *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "setMaxGamma", token, maxGamma)
}

// SetMaxGamma is a paid mutator transaction binding the contract method 0x686f30b0.
//
// Solidity: function setMaxGamma(address token, uint128 maxGamma) returns()
func (_WooPoolV2 *WooPoolV2Session) SetMaxGamma(token common.Address, maxGamma *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.Contract.SetMaxGamma(&_WooPoolV2.TransactOpts, token, maxGamma)
}

// SetMaxGamma is a paid mutator transaction binding the contract method 0x686f30b0.
//
// Solidity: function setMaxGamma(address token, uint128 maxGamma) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) SetMaxGamma(token common.Address, maxGamma *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.Contract.SetMaxGamma(&_WooPoolV2.TransactOpts, token, maxGamma)
}

// SetMaxNotionalSwap is a paid mutator transaction binding the contract method 0xa8a4ff6a.
//
// Solidity: function setMaxNotionalSwap(address token, uint128 maxNotionalSwap) returns()
func (_WooPoolV2 *WooPoolV2Transactor) SetMaxNotionalSwap(opts *bind.TransactOpts, token common.Address, maxNotionalSwap *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "setMaxNotionalSwap", token, maxNotionalSwap)
}

// SetMaxNotionalSwap is a paid mutator transaction binding the contract method 0xa8a4ff6a.
//
// Solidity: function setMaxNotionalSwap(address token, uint128 maxNotionalSwap) returns()
func (_WooPoolV2 *WooPoolV2Session) SetMaxNotionalSwap(token common.Address, maxNotionalSwap *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.Contract.SetMaxNotionalSwap(&_WooPoolV2.TransactOpts, token, maxNotionalSwap)
}

// SetMaxNotionalSwap is a paid mutator transaction binding the contract method 0xa8a4ff6a.
//
// Solidity: function setMaxNotionalSwap(address token, uint128 maxNotionalSwap) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) SetMaxNotionalSwap(token common.Address, maxNotionalSwap *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.Contract.SetMaxNotionalSwap(&_WooPoolV2.TransactOpts, token, maxNotionalSwap)
}

// SetPauseRole is a paid mutator transaction binding the contract method 0x5905d23c.
//
// Solidity: function setPauseRole(address addr, bool flag) returns()
func (_WooPoolV2 *WooPoolV2Transactor) SetPauseRole(opts *bind.TransactOpts, addr common.Address, flag bool) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "setPauseRole", addr, flag)
}

// SetPauseRole is a paid mutator transaction binding the contract method 0x5905d23c.
//
// Solidity: function setPauseRole(address addr, bool flag) returns()
func (_WooPoolV2 *WooPoolV2Session) SetPauseRole(addr common.Address, flag bool) (*types.Transaction, error) {
	return _WooPoolV2.Contract.SetPauseRole(&_WooPoolV2.TransactOpts, addr, flag)
}

// SetPauseRole is a paid mutator transaction binding the contract method 0x5905d23c.
//
// Solidity: function setPauseRole(address addr, bool flag) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) SetPauseRole(addr common.Address, flag bool) (*types.Transaction, error) {
	return _WooPoolV2.Contract.SetPauseRole(&_WooPoolV2.TransactOpts, addr, flag)
}

// SetTokenInfo is a paid mutator transaction binding the contract method 0x966fb4c3.
//
// Solidity: function setTokenInfo(address token, uint16 _feeRate, uint128 _maxGamma, uint128 _maxNotionalSwap) returns()
func (_WooPoolV2 *WooPoolV2Transactor) SetTokenInfo(opts *bind.TransactOpts, token common.Address, _feeRate uint16, _maxGamma *big.Int, _maxNotionalSwap *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "setTokenInfo", token, _feeRate, _maxGamma, _maxNotionalSwap)
}

// SetTokenInfo is a paid mutator transaction binding the contract method 0x966fb4c3.
//
// Solidity: function setTokenInfo(address token, uint16 _feeRate, uint128 _maxGamma, uint128 _maxNotionalSwap) returns()
func (_WooPoolV2 *WooPoolV2Session) SetTokenInfo(token common.Address, _feeRate uint16, _maxGamma *big.Int, _maxNotionalSwap *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.Contract.SetTokenInfo(&_WooPoolV2.TransactOpts, token, _feeRate, _maxGamma, _maxNotionalSwap)
}

// SetTokenInfo is a paid mutator transaction binding the contract method 0x966fb4c3.
//
// Solidity: function setTokenInfo(address token, uint16 _feeRate, uint128 _maxGamma, uint128 _maxNotionalSwap) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) SetTokenInfo(token common.Address, _feeRate uint16, _maxGamma *big.Int, _maxNotionalSwap *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.Contract.SetTokenInfo(&_WooPoolV2.TransactOpts, token, _feeRate, _maxGamma, _maxNotionalSwap)
}

// SetWooracle is a paid mutator transaction binding the contract method 0xa1ae8490.
//
// Solidity: function setWooracle(address _wooracle) returns()
func (_WooPoolV2 *WooPoolV2Transactor) SetWooracle(opts *bind.TransactOpts, _wooracle common.Address) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "setWooracle", _wooracle)
}

// SetWooracle is a paid mutator transaction binding the contract method 0xa1ae8490.
//
// Solidity: function setWooracle(address _wooracle) returns()
func (_WooPoolV2 *WooPoolV2Session) SetWooracle(_wooracle common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.SetWooracle(&_WooPoolV2.TransactOpts, _wooracle)
}

// SetWooracle is a paid mutator transaction binding the contract method 0xa1ae8490.
//
// Solidity: function setWooracle(address _wooracle) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) SetWooracle(_wooracle common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.SetWooracle(&_WooPoolV2.TransactOpts, _wooracle)
}

// Skim is a paid mutator transaction binding the contract method 0xbc25cf77.
//
// Solidity: function skim(address token) returns()
func (_WooPoolV2 *WooPoolV2Transactor) Skim(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "skim", token)
}

// Skim is a paid mutator transaction binding the contract method 0xbc25cf77.
//
// Solidity: function skim(address token) returns()
func (_WooPoolV2 *WooPoolV2Session) Skim(token common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.Skim(&_WooPoolV2.TransactOpts, token)
}

// Skim is a paid mutator transaction binding the contract method 0xbc25cf77.
//
// Solidity: function skim(address token) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) Skim(token common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.Skim(&_WooPoolV2.TransactOpts, token)
}

// SkimMulTokens is a paid mutator transaction binding the contract method 0x7f0eec02.
//
// Solidity: function skimMulTokens(address[] tokens) returns()
func (_WooPoolV2 *WooPoolV2Transactor) SkimMulTokens(opts *bind.TransactOpts, tokens []common.Address) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "skimMulTokens", tokens)
}

// SkimMulTokens is a paid mutator transaction binding the contract method 0x7f0eec02.
//
// Solidity: function skimMulTokens(address[] tokens) returns()
func (_WooPoolV2 *WooPoolV2Session) SkimMulTokens(tokens []common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.SkimMulTokens(&_WooPoolV2.TransactOpts, tokens)
}

// SkimMulTokens is a paid mutator transaction binding the contract method 0x7f0eec02.
//
// Solidity: function skimMulTokens(address[] tokens) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) SkimMulTokens(tokens []common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.SkimMulTokens(&_WooPoolV2.TransactOpts, tokens)
}

// Swap is a paid mutator transaction binding the contract method 0x7dc20382.
//
// Solidity: function swap(address fromToken, address toToken, uint256 fromAmount, uint256 minToAmount, address to, address rebateTo) returns(uint256 realToAmount)
func (_WooPoolV2 *WooPoolV2Transactor) Swap(opts *bind.TransactOpts, fromToken common.Address, toToken common.Address, fromAmount *big.Int, minToAmount *big.Int, to common.Address, rebateTo common.Address) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "swap", fromToken, toToken, fromAmount, minToAmount, to, rebateTo)
}

// Swap is a paid mutator transaction binding the contract method 0x7dc20382.
//
// Solidity: function swap(address fromToken, address toToken, uint256 fromAmount, uint256 minToAmount, address to, address rebateTo) returns(uint256 realToAmount)
func (_WooPoolV2 *WooPoolV2Session) Swap(fromToken common.Address, toToken common.Address, fromAmount *big.Int, minToAmount *big.Int, to common.Address, rebateTo common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.Swap(&_WooPoolV2.TransactOpts, fromToken, toToken, fromAmount, minToAmount, to, rebateTo)
}

// Swap is a paid mutator transaction binding the contract method 0x7dc20382.
//
// Solidity: function swap(address fromToken, address toToken, uint256 fromAmount, uint256 minToAmount, address to, address rebateTo) returns(uint256 realToAmount)
func (_WooPoolV2 *WooPoolV2TransactorSession) Swap(fromToken common.Address, toToken common.Address, fromAmount *big.Int, minToAmount *big.Int, to common.Address, rebateTo common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.Swap(&_WooPoolV2.TransactOpts, fromToken, toToken, fromAmount, minToAmount, to, rebateTo)
}

// Sync is a paid mutator transaction binding the contract method 0xa5841194.
//
// Solidity: function sync(address token) returns()
func (_WooPoolV2 *WooPoolV2Transactor) Sync(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "sync", token)
}

// Sync is a paid mutator transaction binding the contract method 0xa5841194.
//
// Solidity: function sync(address token) returns()
func (_WooPoolV2 *WooPoolV2Session) Sync(token common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.Sync(&_WooPoolV2.TransactOpts, token)
}

// Sync is a paid mutator transaction binding the contract method 0xa5841194.
//
// Solidity: function sync(address token) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) Sync(token common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.Sync(&_WooPoolV2.TransactOpts, token)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_WooPoolV2 *WooPoolV2Transactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_WooPoolV2 *WooPoolV2Session) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.TransferOwnership(&_WooPoolV2.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.TransferOwnership(&_WooPoolV2.TransactOpts, newOwner)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_WooPoolV2 *WooPoolV2Transactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_WooPoolV2 *WooPoolV2Session) Unpause() (*types.Transaction, error) {
	return _WooPoolV2.Contract.Unpause(&_WooPoolV2.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) Unpause() (*types.Transaction, error) {
	return _WooPoolV2.Contract.Unpause(&_WooPoolV2.TransactOpts)
}

// Withdraw is a paid mutator transaction binding the contract method 0xf3fef3a3.
//
// Solidity: function withdraw(address token, uint256 amount) returns()
func (_WooPoolV2 *WooPoolV2Transactor) Withdraw(opts *bind.TransactOpts, token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "withdraw", token, amount)
}

// Withdraw is a paid mutator transaction binding the contract method 0xf3fef3a3.
//
// Solidity: function withdraw(address token, uint256 amount) returns()
func (_WooPoolV2 *WooPoolV2Session) Withdraw(token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.Contract.Withdraw(&_WooPoolV2.TransactOpts, token, amount)
}

// Withdraw is a paid mutator transaction binding the contract method 0xf3fef3a3.
//
// Solidity: function withdraw(address token, uint256 amount) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) Withdraw(token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WooPoolV2.Contract.Withdraw(&_WooPoolV2.TransactOpts, token, amount)
}

// WithdrawAll is a paid mutator transaction binding the contract method 0xfa09e630.
//
// Solidity: function withdrawAll(address token) returns()
func (_WooPoolV2 *WooPoolV2Transactor) WithdrawAll(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _WooPoolV2.contract.Transact(opts, "withdrawAll", token)
}

// WithdrawAll is a paid mutator transaction binding the contract method 0xfa09e630.
//
// Solidity: function withdrawAll(address token) returns()
func (_WooPoolV2 *WooPoolV2Session) WithdrawAll(token common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.WithdrawAll(&_WooPoolV2.TransactOpts, token)
}

// WithdrawAll is a paid mutator transaction binding the contract method 0xfa09e630.
//
// Solidity: function withdrawAll(address token) returns()
func (_WooPoolV2 *WooPoolV2TransactorSession) WithdrawAll(token common.Address) (*types.Transaction, error) {
	return _WooPoolV2.Contract.WithdrawAll(&_WooPoolV2.TransactOpts, token)
}

// WooPoolV2AdminUpdatedIterator is returned from FilterAdminUpdated and is used to iterate over the raw logs and unpacked data for AdminUpdated events raised by the WooPoolV2 contract.
type WooPoolV2AdminUpdatedIterator struct {
	Event *WooPoolV2AdminUpdated // Event containing the contract specifics and raw log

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
func (it *WooPoolV2AdminUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WooPoolV2AdminUpdated)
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
		it.Event = new(WooPoolV2AdminUpdated)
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
func (it *WooPoolV2AdminUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WooPoolV2AdminUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WooPoolV2AdminUpdated represents a AdminUpdated event raised by the WooPoolV2 contract.
type WooPoolV2AdminUpdated struct {
	Addr common.Address
	Flag bool
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterAdminUpdated is a free log retrieval operation binding the contract event 0x235bc17e7930760029e9f4d860a2a8089976de5b381cf8380fc11c1d88a11133.
//
// Solidity: event AdminUpdated(address indexed addr, bool flag)
func (_WooPoolV2 *WooPoolV2Filterer) FilterAdminUpdated(opts *bind.FilterOpts, addr []common.Address) (*WooPoolV2AdminUpdatedIterator, error) {

	var addrRule []interface{}
	for _, addrItem := range addr {
		addrRule = append(addrRule, addrItem)
	}

	logs, sub, err := _WooPoolV2.contract.FilterLogs(opts, "AdminUpdated", addrRule)
	if err != nil {
		return nil, err
	}
	return &WooPoolV2AdminUpdatedIterator{contract: _WooPoolV2.contract, event: "AdminUpdated", logs: logs, sub: sub}, nil
}

// WatchAdminUpdated is a free log subscription operation binding the contract event 0x235bc17e7930760029e9f4d860a2a8089976de5b381cf8380fc11c1d88a11133.
//
// Solidity: event AdminUpdated(address indexed addr, bool flag)
func (_WooPoolV2 *WooPoolV2Filterer) WatchAdminUpdated(opts *bind.WatchOpts, sink chan<- *WooPoolV2AdminUpdated, addr []common.Address) (event.Subscription, error) {

	var addrRule []interface{}
	for _, addrItem := range addr {
		addrRule = append(addrRule, addrItem)
	}

	logs, sub, err := _WooPoolV2.contract.WatchLogs(opts, "AdminUpdated", addrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WooPoolV2AdminUpdated)
				if err := _WooPoolV2.contract.UnpackLog(event, "AdminUpdated", log); err != nil {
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

// ParseAdminUpdated is a log parse operation binding the contract event 0x235bc17e7930760029e9f4d860a2a8089976de5b381cf8380fc11c1d88a11133.
//
// Solidity: event AdminUpdated(address indexed addr, bool flag)
func (_WooPoolV2 *WooPoolV2Filterer) ParseAdminUpdated(log types.Log) (*WooPoolV2AdminUpdated, error) {
	event := new(WooPoolV2AdminUpdated)
	if err := _WooPoolV2.contract.UnpackLog(event, "AdminUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WooPoolV2DepositIterator is returned from FilterDeposit and is used to iterate over the raw logs and unpacked data for Deposit events raised by the WooPoolV2 contract.
type WooPoolV2DepositIterator struct {
	Event *WooPoolV2Deposit // Event containing the contract specifics and raw log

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
func (it *WooPoolV2DepositIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WooPoolV2Deposit)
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
		it.Event = new(WooPoolV2Deposit)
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
func (it *WooPoolV2DepositIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WooPoolV2DepositIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WooPoolV2Deposit represents a Deposit event raised by the WooPoolV2 contract.
type WooPoolV2Deposit struct {
	Token  common.Address
	Sender common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterDeposit is a free log retrieval operation binding the contract event 0x5548c837ab068cf56a2c2479df0882a4922fd203edb7517321831d95078c5f62.
//
// Solidity: event Deposit(address indexed token, address indexed sender, uint256 amount)
func (_WooPoolV2 *WooPoolV2Filterer) FilterDeposit(opts *bind.FilterOpts, token []common.Address, sender []common.Address) (*WooPoolV2DepositIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _WooPoolV2.contract.FilterLogs(opts, "Deposit", tokenRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &WooPoolV2DepositIterator{contract: _WooPoolV2.contract, event: "Deposit", logs: logs, sub: sub}, nil
}

// WatchDeposit is a free log subscription operation binding the contract event 0x5548c837ab068cf56a2c2479df0882a4922fd203edb7517321831d95078c5f62.
//
// Solidity: event Deposit(address indexed token, address indexed sender, uint256 amount)
func (_WooPoolV2 *WooPoolV2Filterer) WatchDeposit(opts *bind.WatchOpts, sink chan<- *WooPoolV2Deposit, token []common.Address, sender []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _WooPoolV2.contract.WatchLogs(opts, "Deposit", tokenRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WooPoolV2Deposit)
				if err := _WooPoolV2.contract.UnpackLog(event, "Deposit", log); err != nil {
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

// ParseDeposit is a log parse operation binding the contract event 0x5548c837ab068cf56a2c2479df0882a4922fd203edb7517321831d95078c5f62.
//
// Solidity: event Deposit(address indexed token, address indexed sender, uint256 amount)
func (_WooPoolV2 *WooPoolV2Filterer) ParseDeposit(log types.Log) (*WooPoolV2Deposit, error) {
	event := new(WooPoolV2Deposit)
	if err := _WooPoolV2.contract.UnpackLog(event, "Deposit", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WooPoolV2FeeAddrUpdatedIterator is returned from FilterFeeAddrUpdated and is used to iterate over the raw logs and unpacked data for FeeAddrUpdated events raised by the WooPoolV2 contract.
type WooPoolV2FeeAddrUpdatedIterator struct {
	Event *WooPoolV2FeeAddrUpdated // Event containing the contract specifics and raw log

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
func (it *WooPoolV2FeeAddrUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WooPoolV2FeeAddrUpdated)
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
		it.Event = new(WooPoolV2FeeAddrUpdated)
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
func (it *WooPoolV2FeeAddrUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WooPoolV2FeeAddrUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WooPoolV2FeeAddrUpdated represents a FeeAddrUpdated event raised by the WooPoolV2 contract.
type WooPoolV2FeeAddrUpdated struct {
	NewFeeAddr common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterFeeAddrUpdated is a free log retrieval operation binding the contract event 0x76f97b3f5ffcc8d8d9577d141751a7bed446b46d837fbc81b5c01c165bbfbbf4.
//
// Solidity: event FeeAddrUpdated(address indexed newFeeAddr)
func (_WooPoolV2 *WooPoolV2Filterer) FilterFeeAddrUpdated(opts *bind.FilterOpts, newFeeAddr []common.Address) (*WooPoolV2FeeAddrUpdatedIterator, error) {

	var newFeeAddrRule []interface{}
	for _, newFeeAddrItem := range newFeeAddr {
		newFeeAddrRule = append(newFeeAddrRule, newFeeAddrItem)
	}

	logs, sub, err := _WooPoolV2.contract.FilterLogs(opts, "FeeAddrUpdated", newFeeAddrRule)
	if err != nil {
		return nil, err
	}
	return &WooPoolV2FeeAddrUpdatedIterator{contract: _WooPoolV2.contract, event: "FeeAddrUpdated", logs: logs, sub: sub}, nil
}

// WatchFeeAddrUpdated is a free log subscription operation binding the contract event 0x76f97b3f5ffcc8d8d9577d141751a7bed446b46d837fbc81b5c01c165bbfbbf4.
//
// Solidity: event FeeAddrUpdated(address indexed newFeeAddr)
func (_WooPoolV2 *WooPoolV2Filterer) WatchFeeAddrUpdated(opts *bind.WatchOpts, sink chan<- *WooPoolV2FeeAddrUpdated, newFeeAddr []common.Address) (event.Subscription, error) {

	var newFeeAddrRule []interface{}
	for _, newFeeAddrItem := range newFeeAddr {
		newFeeAddrRule = append(newFeeAddrRule, newFeeAddrItem)
	}

	logs, sub, err := _WooPoolV2.contract.WatchLogs(opts, "FeeAddrUpdated", newFeeAddrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WooPoolV2FeeAddrUpdated)
				if err := _WooPoolV2.contract.UnpackLog(event, "FeeAddrUpdated", log); err != nil {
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

// ParseFeeAddrUpdated is a log parse operation binding the contract event 0x76f97b3f5ffcc8d8d9577d141751a7bed446b46d837fbc81b5c01c165bbfbbf4.
//
// Solidity: event FeeAddrUpdated(address indexed newFeeAddr)
func (_WooPoolV2 *WooPoolV2Filterer) ParseFeeAddrUpdated(log types.Log) (*WooPoolV2FeeAddrUpdated, error) {
	event := new(WooPoolV2FeeAddrUpdated)
	if err := _WooPoolV2.contract.UnpackLog(event, "FeeAddrUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WooPoolV2MigrateIterator is returned from FilterMigrate and is used to iterate over the raw logs and unpacked data for Migrate events raised by the WooPoolV2 contract.
type WooPoolV2MigrateIterator struct {
	Event *WooPoolV2Migrate // Event containing the contract specifics and raw log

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
func (it *WooPoolV2MigrateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WooPoolV2Migrate)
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
		it.Event = new(WooPoolV2Migrate)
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
func (it *WooPoolV2MigrateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WooPoolV2MigrateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WooPoolV2Migrate represents a Migrate event raised by the WooPoolV2 contract.
type WooPoolV2Migrate struct {
	Token    common.Address
	Receiver common.Address
	Amount   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterMigrate is a free log retrieval operation binding the contract event 0x18df02dcc52b9c494f391df09661519c0069bd8540141946280399408205ca1a.
//
// Solidity: event Migrate(address indexed token, address indexed receiver, uint256 amount)
func (_WooPoolV2 *WooPoolV2Filterer) FilterMigrate(opts *bind.FilterOpts, token []common.Address, receiver []common.Address) (*WooPoolV2MigrateIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _WooPoolV2.contract.FilterLogs(opts, "Migrate", tokenRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &WooPoolV2MigrateIterator{contract: _WooPoolV2.contract, event: "Migrate", logs: logs, sub: sub}, nil
}

// WatchMigrate is a free log subscription operation binding the contract event 0x18df02dcc52b9c494f391df09661519c0069bd8540141946280399408205ca1a.
//
// Solidity: event Migrate(address indexed token, address indexed receiver, uint256 amount)
func (_WooPoolV2 *WooPoolV2Filterer) WatchMigrate(opts *bind.WatchOpts, sink chan<- *WooPoolV2Migrate, token []common.Address, receiver []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _WooPoolV2.contract.WatchLogs(opts, "Migrate", tokenRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WooPoolV2Migrate)
				if err := _WooPoolV2.contract.UnpackLog(event, "Migrate", log); err != nil {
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

// ParseMigrate is a log parse operation binding the contract event 0x18df02dcc52b9c494f391df09661519c0069bd8540141946280399408205ca1a.
//
// Solidity: event Migrate(address indexed token, address indexed receiver, uint256 amount)
func (_WooPoolV2 *WooPoolV2Filterer) ParseMigrate(log types.Log) (*WooPoolV2Migrate, error) {
	event := new(WooPoolV2Migrate)
	if err := _WooPoolV2.contract.UnpackLog(event, "Migrate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WooPoolV2OwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the WooPoolV2 contract.
type WooPoolV2OwnershipTransferredIterator struct {
	Event *WooPoolV2OwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *WooPoolV2OwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WooPoolV2OwnershipTransferred)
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
		it.Event = new(WooPoolV2OwnershipTransferred)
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
func (it *WooPoolV2OwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WooPoolV2OwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WooPoolV2OwnershipTransferred represents a OwnershipTransferred event raised by the WooPoolV2 contract.
type WooPoolV2OwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_WooPoolV2 *WooPoolV2Filterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*WooPoolV2OwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _WooPoolV2.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &WooPoolV2OwnershipTransferredIterator{contract: _WooPoolV2.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_WooPoolV2 *WooPoolV2Filterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *WooPoolV2OwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _WooPoolV2.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WooPoolV2OwnershipTransferred)
				if err := _WooPoolV2.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_WooPoolV2 *WooPoolV2Filterer) ParseOwnershipTransferred(log types.Log) (*WooPoolV2OwnershipTransferred, error) {
	event := new(WooPoolV2OwnershipTransferred)
	if err := _WooPoolV2.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WooPoolV2PauseRoleUpdatedIterator is returned from FilterPauseRoleUpdated and is used to iterate over the raw logs and unpacked data for PauseRoleUpdated events raised by the WooPoolV2 contract.
type WooPoolV2PauseRoleUpdatedIterator struct {
	Event *WooPoolV2PauseRoleUpdated // Event containing the contract specifics and raw log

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
func (it *WooPoolV2PauseRoleUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WooPoolV2PauseRoleUpdated)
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
		it.Event = new(WooPoolV2PauseRoleUpdated)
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
func (it *WooPoolV2PauseRoleUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WooPoolV2PauseRoleUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WooPoolV2PauseRoleUpdated represents a PauseRoleUpdated event raised by the WooPoolV2 contract.
type WooPoolV2PauseRoleUpdated struct {
	Addr common.Address
	Flag bool
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterPauseRoleUpdated is a free log retrieval operation binding the contract event 0x949c0260fa3a6145f57958b7bf0efeb5edb4d3e1e573353a16e69aea2450883d.
//
// Solidity: event PauseRoleUpdated(address indexed addr, bool flag)
func (_WooPoolV2 *WooPoolV2Filterer) FilterPauseRoleUpdated(opts *bind.FilterOpts, addr []common.Address) (*WooPoolV2PauseRoleUpdatedIterator, error) {

	var addrRule []interface{}
	for _, addrItem := range addr {
		addrRule = append(addrRule, addrItem)
	}

	logs, sub, err := _WooPoolV2.contract.FilterLogs(opts, "PauseRoleUpdated", addrRule)
	if err != nil {
		return nil, err
	}
	return &WooPoolV2PauseRoleUpdatedIterator{contract: _WooPoolV2.contract, event: "PauseRoleUpdated", logs: logs, sub: sub}, nil
}

// WatchPauseRoleUpdated is a free log subscription operation binding the contract event 0x949c0260fa3a6145f57958b7bf0efeb5edb4d3e1e573353a16e69aea2450883d.
//
// Solidity: event PauseRoleUpdated(address indexed addr, bool flag)
func (_WooPoolV2 *WooPoolV2Filterer) WatchPauseRoleUpdated(opts *bind.WatchOpts, sink chan<- *WooPoolV2PauseRoleUpdated, addr []common.Address) (event.Subscription, error) {

	var addrRule []interface{}
	for _, addrItem := range addr {
		addrRule = append(addrRule, addrItem)
	}

	logs, sub, err := _WooPoolV2.contract.WatchLogs(opts, "PauseRoleUpdated", addrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WooPoolV2PauseRoleUpdated)
				if err := _WooPoolV2.contract.UnpackLog(event, "PauseRoleUpdated", log); err != nil {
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

// ParsePauseRoleUpdated is a log parse operation binding the contract event 0x949c0260fa3a6145f57958b7bf0efeb5edb4d3e1e573353a16e69aea2450883d.
//
// Solidity: event PauseRoleUpdated(address indexed addr, bool flag)
func (_WooPoolV2 *WooPoolV2Filterer) ParsePauseRoleUpdated(log types.Log) (*WooPoolV2PauseRoleUpdated, error) {
	event := new(WooPoolV2PauseRoleUpdated)
	if err := _WooPoolV2.contract.UnpackLog(event, "PauseRoleUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WooPoolV2PausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the WooPoolV2 contract.
type WooPoolV2PausedIterator struct {
	Event *WooPoolV2Paused // Event containing the contract specifics and raw log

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
func (it *WooPoolV2PausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WooPoolV2Paused)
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
		it.Event = new(WooPoolV2Paused)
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
func (it *WooPoolV2PausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WooPoolV2PausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WooPoolV2Paused represents a Paused event raised by the WooPoolV2 contract.
type WooPoolV2Paused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_WooPoolV2 *WooPoolV2Filterer) FilterPaused(opts *bind.FilterOpts) (*WooPoolV2PausedIterator, error) {

	logs, sub, err := _WooPoolV2.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &WooPoolV2PausedIterator{contract: _WooPoolV2.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_WooPoolV2 *WooPoolV2Filterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *WooPoolV2Paused) (event.Subscription, error) {

	logs, sub, err := _WooPoolV2.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WooPoolV2Paused)
				if err := _WooPoolV2.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_WooPoolV2 *WooPoolV2Filterer) ParsePaused(log types.Log) (*WooPoolV2Paused, error) {
	event := new(WooPoolV2Paused)
	if err := _WooPoolV2.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WooPoolV2UnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the WooPoolV2 contract.
type WooPoolV2UnpausedIterator struct {
	Event *WooPoolV2Unpaused // Event containing the contract specifics and raw log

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
func (it *WooPoolV2UnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WooPoolV2Unpaused)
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
		it.Event = new(WooPoolV2Unpaused)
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
func (it *WooPoolV2UnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WooPoolV2UnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WooPoolV2Unpaused represents a Unpaused event raised by the WooPoolV2 contract.
type WooPoolV2Unpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_WooPoolV2 *WooPoolV2Filterer) FilterUnpaused(opts *bind.FilterOpts) (*WooPoolV2UnpausedIterator, error) {

	logs, sub, err := _WooPoolV2.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &WooPoolV2UnpausedIterator{contract: _WooPoolV2.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_WooPoolV2 *WooPoolV2Filterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *WooPoolV2Unpaused) (event.Subscription, error) {

	logs, sub, err := _WooPoolV2.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WooPoolV2Unpaused)
				if err := _WooPoolV2.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_WooPoolV2 *WooPoolV2Filterer) ParseUnpaused(log types.Log) (*WooPoolV2Unpaused, error) {
	event := new(WooPoolV2Unpaused)
	if err := _WooPoolV2.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WooPoolV2WithdrawIterator is returned from FilterWithdraw and is used to iterate over the raw logs and unpacked data for Withdraw events raised by the WooPoolV2 contract.
type WooPoolV2WithdrawIterator struct {
	Event *WooPoolV2Withdraw // Event containing the contract specifics and raw log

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
func (it *WooPoolV2WithdrawIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WooPoolV2Withdraw)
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
		it.Event = new(WooPoolV2Withdraw)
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
func (it *WooPoolV2WithdrawIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WooPoolV2WithdrawIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WooPoolV2Withdraw represents a Withdraw event raised by the WooPoolV2 contract.
type WooPoolV2Withdraw struct {
	Token    common.Address
	Receiver common.Address
	Amount   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterWithdraw is a free log retrieval operation binding the contract event 0x9b1bfa7fa9ee420a16e124f794c35ac9f90472acc99140eb2f6447c714cad8eb.
//
// Solidity: event Withdraw(address indexed token, address indexed receiver, uint256 amount)
func (_WooPoolV2 *WooPoolV2Filterer) FilterWithdraw(opts *bind.FilterOpts, token []common.Address, receiver []common.Address) (*WooPoolV2WithdrawIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _WooPoolV2.contract.FilterLogs(opts, "Withdraw", tokenRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &WooPoolV2WithdrawIterator{contract: _WooPoolV2.contract, event: "Withdraw", logs: logs, sub: sub}, nil
}

// WatchWithdraw is a free log subscription operation binding the contract event 0x9b1bfa7fa9ee420a16e124f794c35ac9f90472acc99140eb2f6447c714cad8eb.
//
// Solidity: event Withdraw(address indexed token, address indexed receiver, uint256 amount)
func (_WooPoolV2 *WooPoolV2Filterer) WatchWithdraw(opts *bind.WatchOpts, sink chan<- *WooPoolV2Withdraw, token []common.Address, receiver []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _WooPoolV2.contract.WatchLogs(opts, "Withdraw", tokenRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WooPoolV2Withdraw)
				if err := _WooPoolV2.contract.UnpackLog(event, "Withdraw", log); err != nil {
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

// ParseWithdraw is a log parse operation binding the contract event 0x9b1bfa7fa9ee420a16e124f794c35ac9f90472acc99140eb2f6447c714cad8eb.
//
// Solidity: event Withdraw(address indexed token, address indexed receiver, uint256 amount)
func (_WooPoolV2 *WooPoolV2Filterer) ParseWithdraw(log types.Log) (*WooPoolV2Withdraw, error) {
	event := new(WooPoolV2Withdraw)
	if err := _WooPoolV2.contract.UnpackLog(event, "Withdraw", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WooPoolV2WooSwapIterator is returned from FilterWooSwap and is used to iterate over the raw logs and unpacked data for WooSwap events raised by the WooPoolV2 contract.
type WooPoolV2WooSwapIterator struct {
	Event *WooPoolV2WooSwap // Event containing the contract specifics and raw log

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
func (it *WooPoolV2WooSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WooPoolV2WooSwap)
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
		it.Event = new(WooPoolV2WooSwap)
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
func (it *WooPoolV2WooSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WooPoolV2WooSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WooPoolV2WooSwap represents a WooSwap event raised by the WooPoolV2 contract.
type WooPoolV2WooSwap struct {
	FromToken  common.Address
	ToToken    common.Address
	FromAmount *big.Int
	ToAmount   *big.Int
	From       common.Address
	To         common.Address
	RebateTo   common.Address
	SwapVol    *big.Int
	SwapFee    *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterWooSwap is a free log retrieval operation binding the contract event 0x0e8e403c2d36126272b08c75823e988381d9dc47f2f0a9a080d95f891d95c469.
//
// Solidity: event WooSwap(address indexed fromToken, address indexed toToken, uint256 fromAmount, uint256 toAmount, address from, address indexed to, address rebateTo, uint256 swapVol, uint256 swapFee)
func (_WooPoolV2 *WooPoolV2Filterer) FilterWooSwap(opts *bind.FilterOpts, fromToken []common.Address, toToken []common.Address, to []common.Address) (*WooPoolV2WooSwapIterator, error) {

	var fromTokenRule []interface{}
	for _, fromTokenItem := range fromToken {
		fromTokenRule = append(fromTokenRule, fromTokenItem)
	}
	var toTokenRule []interface{}
	for _, toTokenItem := range toToken {
		toTokenRule = append(toTokenRule, toTokenItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _WooPoolV2.contract.FilterLogs(opts, "WooSwap", fromTokenRule, toTokenRule, toRule)
	if err != nil {
		return nil, err
	}
	return &WooPoolV2WooSwapIterator{contract: _WooPoolV2.contract, event: "WooSwap", logs: logs, sub: sub}, nil
}

// WatchWooSwap is a free log subscription operation binding the contract event 0x0e8e403c2d36126272b08c75823e988381d9dc47f2f0a9a080d95f891d95c469.
//
// Solidity: event WooSwap(address indexed fromToken, address indexed toToken, uint256 fromAmount, uint256 toAmount, address from, address indexed to, address rebateTo, uint256 swapVol, uint256 swapFee)
func (_WooPoolV2 *WooPoolV2Filterer) WatchWooSwap(opts *bind.WatchOpts, sink chan<- *WooPoolV2WooSwap, fromToken []common.Address, toToken []common.Address, to []common.Address) (event.Subscription, error) {

	var fromTokenRule []interface{}
	for _, fromTokenItem := range fromToken {
		fromTokenRule = append(fromTokenRule, fromTokenItem)
	}
	var toTokenRule []interface{}
	for _, toTokenItem := range toToken {
		toTokenRule = append(toTokenRule, toTokenItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _WooPoolV2.contract.WatchLogs(opts, "WooSwap", fromTokenRule, toTokenRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WooPoolV2WooSwap)
				if err := _WooPoolV2.contract.UnpackLog(event, "WooSwap", log); err != nil {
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

// ParseWooSwap is a log parse operation binding the contract event 0x0e8e403c2d36126272b08c75823e988381d9dc47f2f0a9a080d95f891d95c469.
//
// Solidity: event WooSwap(address indexed fromToken, address indexed toToken, uint256 fromAmount, uint256 toAmount, address from, address indexed to, address rebateTo, uint256 swapVol, uint256 swapFee)
func (_WooPoolV2 *WooPoolV2Filterer) ParseWooSwap(log types.Log) (*WooPoolV2WooSwap, error) {
	event := new(WooPoolV2WooSwap)
	if err := _WooPoolV2.contract.UnpackLog(event, "WooSwap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WooPoolV2WooracleUpdatedIterator is returned from FilterWooracleUpdated and is used to iterate over the raw logs and unpacked data for WooracleUpdated events raised by the WooPoolV2 contract.
type WooPoolV2WooracleUpdatedIterator struct {
	Event *WooPoolV2WooracleUpdated // Event containing the contract specifics and raw log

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
func (it *WooPoolV2WooracleUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WooPoolV2WooracleUpdated)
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
		it.Event = new(WooPoolV2WooracleUpdated)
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
func (it *WooPoolV2WooracleUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WooPoolV2WooracleUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WooPoolV2WooracleUpdated represents a WooracleUpdated event raised by the WooPoolV2 contract.
type WooPoolV2WooracleUpdated struct {
	NewWooracle common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterWooracleUpdated is a free log retrieval operation binding the contract event 0x59ddfdd1bf7e3ea08a07e8aaa1fe2ce9c840fab69fe5ede6ea727a45eb42fc66.
//
// Solidity: event WooracleUpdated(address indexed newWooracle)
func (_WooPoolV2 *WooPoolV2Filterer) FilterWooracleUpdated(opts *bind.FilterOpts, newWooracle []common.Address) (*WooPoolV2WooracleUpdatedIterator, error) {

	var newWooracleRule []interface{}
	for _, newWooracleItem := range newWooracle {
		newWooracleRule = append(newWooracleRule, newWooracleItem)
	}

	logs, sub, err := _WooPoolV2.contract.FilterLogs(opts, "WooracleUpdated", newWooracleRule)
	if err != nil {
		return nil, err
	}
	return &WooPoolV2WooracleUpdatedIterator{contract: _WooPoolV2.contract, event: "WooracleUpdated", logs: logs, sub: sub}, nil
}

// WatchWooracleUpdated is a free log subscription operation binding the contract event 0x59ddfdd1bf7e3ea08a07e8aaa1fe2ce9c840fab69fe5ede6ea727a45eb42fc66.
//
// Solidity: event WooracleUpdated(address indexed newWooracle)
func (_WooPoolV2 *WooPoolV2Filterer) WatchWooracleUpdated(opts *bind.WatchOpts, sink chan<- *WooPoolV2WooracleUpdated, newWooracle []common.Address) (event.Subscription, error) {

	var newWooracleRule []interface{}
	for _, newWooracleItem := range newWooracle {
		newWooracleRule = append(newWooracleRule, newWooracleItem)
	}

	logs, sub, err := _WooPoolV2.contract.WatchLogs(opts, "WooracleUpdated", newWooracleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WooPoolV2WooracleUpdated)
				if err := _WooPoolV2.contract.UnpackLog(event, "WooracleUpdated", log); err != nil {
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

// ParseWooracleUpdated is a log parse operation binding the contract event 0x59ddfdd1bf7e3ea08a07e8aaa1fe2ce9c840fab69fe5ede6ea727a45eb42fc66.
//
// Solidity: event WooracleUpdated(address indexed newWooracle)
func (_WooPoolV2 *WooPoolV2Filterer) ParseWooracleUpdated(log types.Log) (*WooPoolV2WooracleUpdated, error) {
	event := new(WooPoolV2WooracleUpdated)
	if err := _WooPoolV2.contract.UnpackLog(event, "WooracleUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
