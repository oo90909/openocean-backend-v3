// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package stabull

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

// StabullCurveMetaData contains all meta data concerning the StabullCurve contract.
var StabullCurveMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_symbol\",\"type\":\"string\"},{\"internalType\":\"address[]\",\"name\":\"_assets\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"_assetWeights\",\"type\":\"uint256[]\"},{\"internalType\":\"address\",\"name\":\"_factory\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"numeraire\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"reserve\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"weight\",\"type\":\"uint256\"}],\"name\":\"AssetIncluded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"derivative\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"numeraire\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"reserve\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"assimilator\",\"type\":\"address\"}],\"name\":\"AssimilatorIncluded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"isEmergency\",\"type\":\"bool\"}],\"name\":\"EmergencyAlarm\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value1\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"paid0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"paid1\",\"type\":\"uint256\"}],\"name\":\"Flash\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"isFrozen\",\"type\":\"bool\"}],\"name\":\"FrozenSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransfered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"alpha\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"beta\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"delta\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"epsilon\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lambda\",\"type\":\"uint256\"}],\"name\":\"ParametersSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"redeemer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"PartitionRedeemed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"trader\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"origin\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"originAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"targetAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"int128\",\"name\":\"rawProtocolFee\",\"type\":\"int128\"}],\"name\":\"Trade\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"allowance_\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"success_\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_derivative\",\"type\":\"address\"}],\"name\":\"assimilator\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"assimilator_\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"balance_\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"curve\",\"outputs\":[{\"internalType\":\"int128\",\"name\":\"alpha\",\"type\":\"int128\"},{\"internalType\":\"int128\",\"name\":\"beta\",\"type\":\"int128\"},{\"internalType\":\"int128\",\"name\":\"delta\",\"type\":\"int128\"},{\"internalType\":\"int128\",\"name\":\"epsilon\",\"type\":\"int128\"},{\"internalType\":\"int128\",\"name\":\"lambda\",\"type\":\"int128\"},{\"internalType\":\"uint256\",\"name\":\"totalSupply\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_deposit\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_minQuoteAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_minBaseAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_maxQuoteAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_maxBaseAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_deadline\",\"type\":\"uint256\"}],\"name\":\"deposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"derivatives\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"emergency\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_curvesToBurn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_deadline\",\"type\":\"uint256\"}],\"name\":\"emergencyWithdraw\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"withdrawals_\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_derivative\",\"type\":\"address\"}],\"name\":\"excludeDerivative\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"flash\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"frozen\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"liquidity\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"total_\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"individual_\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"numeraires\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_origin\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_target\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_originAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_minTargetAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_deadline\",\"type\":\"uint256\"}],\"name\":\"originSwap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"targetAmount_\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"reserves\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_baseCurrency\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_baseAssim\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_quoteCurrency\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_quoteAssim\",\"type\":\"address\"}],\"name\":\"setAssimilator\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_emergency\",\"type\":\"bool\"}],\"name\":\"setEmergency\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_toFreezeOrNotToFreeze\",\"type\":\"bool\"}],\"name\":\"setFrozen\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_alpha\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_beta\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_feeAtHalt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_epsilon\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_lambda\",\"type\":\"uint256\"}],\"name\":\"setParams\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"_interface\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"supports_\",\"type\":\"bool\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_origin\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_target\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_maxOriginAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_targetAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_deadline\",\"type\":\"uint256\"}],\"name\":\"targetSwap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"originAmount_\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"totalSupply_\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"success_\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"success_\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"viewCurve\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"alpha_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"beta_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"delta_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"epsilon_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lambda_\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_deposit\",\"type\":\"uint256\"}],\"name\":\"viewDeposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_origin\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_target\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_originAmount\",\"type\":\"uint256\"}],\"name\":\"viewOriginSwap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"targetAmount_\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_origin\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_target\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_targetAmount\",\"type\":\"uint256\"}],\"name\":\"viewTargetSwap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"originAmount_\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_curvesToBurn\",\"type\":\"uint256\"}],\"name\":\"viewWithdraw\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_curvesToBurn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_deadline\",\"type\":\"uint256\"}],\"name\":\"withdraw\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"withdrawals_\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// StabullCurveABI is the input ABI used to generate the binding from.
// Deprecated: Use StabullCurveMetaData.ABI instead.
var StabullCurveABI = StabullCurveMetaData.ABI

// StabullCurve is an auto generated Go binding around an Ethereum contract.
type StabullCurve struct {
	StabullCurveCaller     // Read-only binding to the contract
	StabullCurveTransactor // Write-only binding to the contract
	StabullCurveFilterer   // Log filterer for contract events
}

// StabullCurveCaller is an auto generated read-only Go binding around an Ethereum contract.
type StabullCurveCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StabullCurveTransactor is an auto generated write-only Go binding around an Ethereum contract.
type StabullCurveTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StabullCurveFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type StabullCurveFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StabullCurveSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type StabullCurveSession struct {
	Contract     *StabullCurve     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// StabullCurveCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type StabullCurveCallerSession struct {
	Contract *StabullCurveCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// StabullCurveTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type StabullCurveTransactorSession struct {
	Contract     *StabullCurveTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// StabullCurveRaw is an auto generated low-level Go binding around an Ethereum contract.
type StabullCurveRaw struct {
	Contract *StabullCurve // Generic contract binding to access the raw methods on
}

// StabullCurveCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type StabullCurveCallerRaw struct {
	Contract *StabullCurveCaller // Generic read-only contract binding to access the raw methods on
}

// StabullCurveTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type StabullCurveTransactorRaw struct {
	Contract *StabullCurveTransactor // Generic write-only contract binding to access the raw methods on
}

// NewStabullCurve creates a new instance of StabullCurve, bound to a specific deployed contract.
func NewStabullCurve(address common.Address, backend bind.ContractBackend) (*StabullCurve, error) {
	contract, err := bindStabullCurve(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &StabullCurve{StabullCurveCaller: StabullCurveCaller{contract: contract}, StabullCurveTransactor: StabullCurveTransactor{contract: contract}, StabullCurveFilterer: StabullCurveFilterer{contract: contract}}, nil
}

// NewStabullCurveCaller creates a new read-only instance of StabullCurve, bound to a specific deployed contract.
func NewStabullCurveCaller(address common.Address, caller bind.ContractCaller) (*StabullCurveCaller, error) {
	contract, err := bindStabullCurve(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &StabullCurveCaller{contract: contract}, nil
}

// NewStabullCurveTransactor creates a new write-only instance of StabullCurve, bound to a specific deployed contract.
func NewStabullCurveTransactor(address common.Address, transactor bind.ContractTransactor) (*StabullCurveTransactor, error) {
	contract, err := bindStabullCurve(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &StabullCurveTransactor{contract: contract}, nil
}

// NewStabullCurveFilterer creates a new log filterer instance of StabullCurve, bound to a specific deployed contract.
func NewStabullCurveFilterer(address common.Address, filterer bind.ContractFilterer) (*StabullCurveFilterer, error) {
	contract, err := bindStabullCurve(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &StabullCurveFilterer{contract: contract}, nil
}

// bindStabullCurve binds a generic wrapper to an already deployed contract.
func bindStabullCurve(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := StabullCurveMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_StabullCurve *StabullCurveRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _StabullCurve.Contract.StabullCurveCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_StabullCurve *StabullCurveRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StabullCurve.Contract.StabullCurveTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_StabullCurve *StabullCurveRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _StabullCurve.Contract.StabullCurveTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_StabullCurve *StabullCurveCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _StabullCurve.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_StabullCurve *StabullCurveTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StabullCurve.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_StabullCurve *StabullCurveTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _StabullCurve.Contract.contract.Transact(opts, method, params...)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address _owner, address _spender) view returns(uint256 allowance_)
func (_StabullCurve *StabullCurveCaller) Allowance(opts *bind.CallOpts, _owner common.Address, _spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "allowance", _owner, _spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address _owner, address _spender) view returns(uint256 allowance_)
func (_StabullCurve *StabullCurveSession) Allowance(_owner common.Address, _spender common.Address) (*big.Int, error) {
	return _StabullCurve.Contract.Allowance(&_StabullCurve.CallOpts, _owner, _spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address _owner, address _spender) view returns(uint256 allowance_)
func (_StabullCurve *StabullCurveCallerSession) Allowance(_owner common.Address, _spender common.Address) (*big.Int, error) {
	return _StabullCurve.Contract.Allowance(&_StabullCurve.CallOpts, _owner, _spender)
}

// Assimilator is a free data retrieval call binding the contract method 0x3cae77f7.
//
// Solidity: function assimilator(address _derivative) view returns(address assimilator_)
func (_StabullCurve *StabullCurveCaller) Assimilator(opts *bind.CallOpts, _derivative common.Address) (common.Address, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "assimilator", _derivative)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Assimilator is a free data retrieval call binding the contract method 0x3cae77f7.
//
// Solidity: function assimilator(address _derivative) view returns(address assimilator_)
func (_StabullCurve *StabullCurveSession) Assimilator(_derivative common.Address) (common.Address, error) {
	return _StabullCurve.Contract.Assimilator(&_StabullCurve.CallOpts, _derivative)
}

// Assimilator is a free data retrieval call binding the contract method 0x3cae77f7.
//
// Solidity: function assimilator(address _derivative) view returns(address assimilator_)
func (_StabullCurve *StabullCurveCallerSession) Assimilator(_derivative common.Address) (common.Address, error) {
	return _StabullCurve.Contract.Assimilator(&_StabullCurve.CallOpts, _derivative)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address _account) view returns(uint256 balance_)
func (_StabullCurve *StabullCurveCaller) BalanceOf(opts *bind.CallOpts, _account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "balanceOf", _account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address _account) view returns(uint256 balance_)
func (_StabullCurve *StabullCurveSession) BalanceOf(_account common.Address) (*big.Int, error) {
	return _StabullCurve.Contract.BalanceOf(&_StabullCurve.CallOpts, _account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address _account) view returns(uint256 balance_)
func (_StabullCurve *StabullCurveCallerSession) BalanceOf(_account common.Address) (*big.Int, error) {
	return _StabullCurve.Contract.BalanceOf(&_StabullCurve.CallOpts, _account)
}

// Curve is a free data retrieval call binding the contract method 0x7165485d.
//
// Solidity: function curve() view returns(int128 alpha, int128 beta, int128 delta, int128 epsilon, int128 lambda, uint256 totalSupply)
func (_StabullCurve *StabullCurveCaller) Curve(opts *bind.CallOpts) (struct {
	Alpha       *big.Int
	Beta        *big.Int
	Delta       *big.Int
	Epsilon     *big.Int
	Lambda      *big.Int
	TotalSupply *big.Int
}, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "curve")

	outstruct := new(struct {
		Alpha       *big.Int
		Beta        *big.Int
		Delta       *big.Int
		Epsilon     *big.Int
		Lambda      *big.Int
		TotalSupply *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Alpha = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Beta = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Delta = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.Epsilon = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.Lambda = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.TotalSupply = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Curve is a free data retrieval call binding the contract method 0x7165485d.
//
// Solidity: function curve() view returns(int128 alpha, int128 beta, int128 delta, int128 epsilon, int128 lambda, uint256 totalSupply)
func (_StabullCurve *StabullCurveSession) Curve() (struct {
	Alpha       *big.Int
	Beta        *big.Int
	Delta       *big.Int
	Epsilon     *big.Int
	Lambda      *big.Int
	TotalSupply *big.Int
}, error) {
	return _StabullCurve.Contract.Curve(&_StabullCurve.CallOpts)
}

// Curve is a free data retrieval call binding the contract method 0x7165485d.
//
// Solidity: function curve() view returns(int128 alpha, int128 beta, int128 delta, int128 epsilon, int128 lambda, uint256 totalSupply)
func (_StabullCurve *StabullCurveCallerSession) Curve() (struct {
	Alpha       *big.Int
	Beta        *big.Int
	Delta       *big.Int
	Epsilon     *big.Int
	Lambda      *big.Int
	TotalSupply *big.Int
}, error) {
	return _StabullCurve.Contract.Curve(&_StabullCurve.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_StabullCurve *StabullCurveCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_StabullCurve *StabullCurveSession) Decimals() (uint8, error) {
	return _StabullCurve.Contract.Decimals(&_StabullCurve.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_StabullCurve *StabullCurveCallerSession) Decimals() (uint8, error) {
	return _StabullCurve.Contract.Decimals(&_StabullCurve.CallOpts)
}

// Derivatives is a free data retrieval call binding the contract method 0xc0046e39.
//
// Solidity: function derivatives(uint256 ) view returns(address)
func (_StabullCurve *StabullCurveCaller) Derivatives(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "derivatives", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Derivatives is a free data retrieval call binding the contract method 0xc0046e39.
//
// Solidity: function derivatives(uint256 ) view returns(address)
func (_StabullCurve *StabullCurveSession) Derivatives(arg0 *big.Int) (common.Address, error) {
	return _StabullCurve.Contract.Derivatives(&_StabullCurve.CallOpts, arg0)
}

// Derivatives is a free data retrieval call binding the contract method 0xc0046e39.
//
// Solidity: function derivatives(uint256 ) view returns(address)
func (_StabullCurve *StabullCurveCallerSession) Derivatives(arg0 *big.Int) (common.Address, error) {
	return _StabullCurve.Contract.Derivatives(&_StabullCurve.CallOpts, arg0)
}

// Emergency is a free data retrieval call binding the contract method 0xcaa6fea4.
//
// Solidity: function emergency() view returns(bool)
func (_StabullCurve *StabullCurveCaller) Emergency(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "emergency")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Emergency is a free data retrieval call binding the contract method 0xcaa6fea4.
//
// Solidity: function emergency() view returns(bool)
func (_StabullCurve *StabullCurveSession) Emergency() (bool, error) {
	return _StabullCurve.Contract.Emergency(&_StabullCurve.CallOpts)
}

// Emergency is a free data retrieval call binding the contract method 0xcaa6fea4.
//
// Solidity: function emergency() view returns(bool)
func (_StabullCurve *StabullCurveCallerSession) Emergency() (bool, error) {
	return _StabullCurve.Contract.Emergency(&_StabullCurve.CallOpts)
}

// Frozen is a free data retrieval call binding the contract method 0x054f7d9c.
//
// Solidity: function frozen() view returns(bool)
func (_StabullCurve *StabullCurveCaller) Frozen(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "frozen")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Frozen is a free data retrieval call binding the contract method 0x054f7d9c.
//
// Solidity: function frozen() view returns(bool)
func (_StabullCurve *StabullCurveSession) Frozen() (bool, error) {
	return _StabullCurve.Contract.Frozen(&_StabullCurve.CallOpts)
}

// Frozen is a free data retrieval call binding the contract method 0x054f7d9c.
//
// Solidity: function frozen() view returns(bool)
func (_StabullCurve *StabullCurveCallerSession) Frozen() (bool, error) {
	return _StabullCurve.Contract.Frozen(&_StabullCurve.CallOpts)
}

// Liquidity is a free data retrieval call binding the contract method 0x1a686502.
//
// Solidity: function liquidity() view returns(uint256 total_, uint256[] individual_)
func (_StabullCurve *StabullCurveCaller) Liquidity(opts *bind.CallOpts) (struct {
	Total      *big.Int
	Individual []*big.Int
}, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "liquidity")

	outstruct := new(struct {
		Total      *big.Int
		Individual []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Total = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Individual = *abi.ConvertType(out[1], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// Liquidity is a free data retrieval call binding the contract method 0x1a686502.
//
// Solidity: function liquidity() view returns(uint256 total_, uint256[] individual_)
func (_StabullCurve *StabullCurveSession) Liquidity() (struct {
	Total      *big.Int
	Individual []*big.Int
}, error) {
	return _StabullCurve.Contract.Liquidity(&_StabullCurve.CallOpts)
}

// Liquidity is a free data retrieval call binding the contract method 0x1a686502.
//
// Solidity: function liquidity() view returns(uint256 total_, uint256[] individual_)
func (_StabullCurve *StabullCurveCallerSession) Liquidity() (struct {
	Total      *big.Int
	Individual []*big.Int
}, error) {
	return _StabullCurve.Contract.Liquidity(&_StabullCurve.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_StabullCurve *StabullCurveCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_StabullCurve *StabullCurveSession) Name() (string, error) {
	return _StabullCurve.Contract.Name(&_StabullCurve.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_StabullCurve *StabullCurveCallerSession) Name() (string, error) {
	return _StabullCurve.Contract.Name(&_StabullCurve.CallOpts)
}

// Numeraires is a free data retrieval call binding the contract method 0xa8e9d528.
//
// Solidity: function numeraires(uint256 ) view returns(address)
func (_StabullCurve *StabullCurveCaller) Numeraires(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "numeraires", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Numeraires is a free data retrieval call binding the contract method 0xa8e9d528.
//
// Solidity: function numeraires(uint256 ) view returns(address)
func (_StabullCurve *StabullCurveSession) Numeraires(arg0 *big.Int) (common.Address, error) {
	return _StabullCurve.Contract.Numeraires(&_StabullCurve.CallOpts, arg0)
}

// Numeraires is a free data retrieval call binding the contract method 0xa8e9d528.
//
// Solidity: function numeraires(uint256 ) view returns(address)
func (_StabullCurve *StabullCurveCallerSession) Numeraires(arg0 *big.Int) (common.Address, error) {
	return _StabullCurve.Contract.Numeraires(&_StabullCurve.CallOpts, arg0)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_StabullCurve *StabullCurveCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_StabullCurve *StabullCurveSession) Owner() (common.Address, error) {
	return _StabullCurve.Contract.Owner(&_StabullCurve.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_StabullCurve *StabullCurveCallerSession) Owner() (common.Address, error) {
	return _StabullCurve.Contract.Owner(&_StabullCurve.CallOpts)
}

// Reserves is a free data retrieval call binding the contract method 0x8334278d.
//
// Solidity: function reserves(uint256 ) view returns(address)
func (_StabullCurve *StabullCurveCaller) Reserves(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "reserves", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Reserves is a free data retrieval call binding the contract method 0x8334278d.
//
// Solidity: function reserves(uint256 ) view returns(address)
func (_StabullCurve *StabullCurveSession) Reserves(arg0 *big.Int) (common.Address, error) {
	return _StabullCurve.Contract.Reserves(&_StabullCurve.CallOpts, arg0)
}

// Reserves is a free data retrieval call binding the contract method 0x8334278d.
//
// Solidity: function reserves(uint256 ) view returns(address)
func (_StabullCurve *StabullCurveCallerSession) Reserves(arg0 *big.Int) (common.Address, error) {
	return _StabullCurve.Contract.Reserves(&_StabullCurve.CallOpts, arg0)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 _interface) pure returns(bool supports_)
func (_StabullCurve *StabullCurveCaller) SupportsInterface(opts *bind.CallOpts, _interface [4]byte) (bool, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "supportsInterface", _interface)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 _interface) pure returns(bool supports_)
func (_StabullCurve *StabullCurveSession) SupportsInterface(_interface [4]byte) (bool, error) {
	return _StabullCurve.Contract.SupportsInterface(&_StabullCurve.CallOpts, _interface)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 _interface) pure returns(bool supports_)
func (_StabullCurve *StabullCurveCallerSession) SupportsInterface(_interface [4]byte) (bool, error) {
	return _StabullCurve.Contract.SupportsInterface(&_StabullCurve.CallOpts, _interface)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_StabullCurve *StabullCurveCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_StabullCurve *StabullCurveSession) Symbol() (string, error) {
	return _StabullCurve.Contract.Symbol(&_StabullCurve.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_StabullCurve *StabullCurveCallerSession) Symbol() (string, error) {
	return _StabullCurve.Contract.Symbol(&_StabullCurve.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256 totalSupply_)
func (_StabullCurve *StabullCurveCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256 totalSupply_)
func (_StabullCurve *StabullCurveSession) TotalSupply() (*big.Int, error) {
	return _StabullCurve.Contract.TotalSupply(&_StabullCurve.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256 totalSupply_)
func (_StabullCurve *StabullCurveCallerSession) TotalSupply() (*big.Int, error) {
	return _StabullCurve.Contract.TotalSupply(&_StabullCurve.CallOpts)
}

// ViewCurve is a free data retrieval call binding the contract method 0x595520c7.
//
// Solidity: function viewCurve() view returns(uint256 alpha_, uint256 beta_, uint256 delta_, uint256 epsilon_, uint256 lambda_)
func (_StabullCurve *StabullCurveCaller) ViewCurve(opts *bind.CallOpts) (struct {
	Alpha   *big.Int
	Beta    *big.Int
	Delta   *big.Int
	Epsilon *big.Int
	Lambda  *big.Int
}, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "viewCurve")

	outstruct := new(struct {
		Alpha   *big.Int
		Beta    *big.Int
		Delta   *big.Int
		Epsilon *big.Int
		Lambda  *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Alpha = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Beta = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Delta = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.Epsilon = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.Lambda = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// ViewCurve is a free data retrieval call binding the contract method 0x595520c7.
//
// Solidity: function viewCurve() view returns(uint256 alpha_, uint256 beta_, uint256 delta_, uint256 epsilon_, uint256 lambda_)
func (_StabullCurve *StabullCurveSession) ViewCurve() (struct {
	Alpha   *big.Int
	Beta    *big.Int
	Delta   *big.Int
	Epsilon *big.Int
	Lambda  *big.Int
}, error) {
	return _StabullCurve.Contract.ViewCurve(&_StabullCurve.CallOpts)
}

// ViewCurve is a free data retrieval call binding the contract method 0x595520c7.
//
// Solidity: function viewCurve() view returns(uint256 alpha_, uint256 beta_, uint256 delta_, uint256 epsilon_, uint256 lambda_)
func (_StabullCurve *StabullCurveCallerSession) ViewCurve() (struct {
	Alpha   *big.Int
	Beta    *big.Int
	Delta   *big.Int
	Epsilon *big.Int
	Lambda  *big.Int
}, error) {
	return _StabullCurve.Contract.ViewCurve(&_StabullCurve.CallOpts)
}

// ViewDeposit is a free data retrieval call binding the contract method 0x6f2ef95b.
//
// Solidity: function viewDeposit(uint256 _deposit) view returns(uint256, uint256[])
func (_StabullCurve *StabullCurveCaller) ViewDeposit(opts *bind.CallOpts, _deposit *big.Int) (*big.Int, []*big.Int, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "viewDeposit", _deposit)

	if err != nil {
		return *new(*big.Int), *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new([]*big.Int)).(*[]*big.Int)

	return out0, out1, err

}

// ViewDeposit is a free data retrieval call binding the contract method 0x6f2ef95b.
//
// Solidity: function viewDeposit(uint256 _deposit) view returns(uint256, uint256[])
func (_StabullCurve *StabullCurveSession) ViewDeposit(_deposit *big.Int) (*big.Int, []*big.Int, error) {
	return _StabullCurve.Contract.ViewDeposit(&_StabullCurve.CallOpts, _deposit)
}

// ViewDeposit is a free data retrieval call binding the contract method 0x6f2ef95b.
//
// Solidity: function viewDeposit(uint256 _deposit) view returns(uint256, uint256[])
func (_StabullCurve *StabullCurveCallerSession) ViewDeposit(_deposit *big.Int) (*big.Int, []*big.Int, error) {
	return _StabullCurve.Contract.ViewDeposit(&_StabullCurve.CallOpts, _deposit)
}

// ViewOriginSwap is a free data retrieval call binding the contract method 0x838e6a22.
//
// Solidity: function viewOriginSwap(address _origin, address _target, uint256 _originAmount) view returns(uint256 targetAmount_)
func (_StabullCurve *StabullCurveCaller) ViewOriginSwap(opts *bind.CallOpts, _origin common.Address, _target common.Address, _originAmount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "viewOriginSwap", _origin, _target, _originAmount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ViewOriginSwap is a free data retrieval call binding the contract method 0x838e6a22.
//
// Solidity: function viewOriginSwap(address _origin, address _target, uint256 _originAmount) view returns(uint256 targetAmount_)
func (_StabullCurve *StabullCurveSession) ViewOriginSwap(_origin common.Address, _target common.Address, _originAmount *big.Int) (*big.Int, error) {
	return _StabullCurve.Contract.ViewOriginSwap(&_StabullCurve.CallOpts, _origin, _target, _originAmount)
}

// ViewOriginSwap is a free data retrieval call binding the contract method 0x838e6a22.
//
// Solidity: function viewOriginSwap(address _origin, address _target, uint256 _originAmount) view returns(uint256 targetAmount_)
func (_StabullCurve *StabullCurveCallerSession) ViewOriginSwap(_origin common.Address, _target common.Address, _originAmount *big.Int) (*big.Int, error) {
	return _StabullCurve.Contract.ViewOriginSwap(&_StabullCurve.CallOpts, _origin, _target, _originAmount)
}

// ViewTargetSwap is a free data retrieval call binding the contract method 0x525d0da7.
//
// Solidity: function viewTargetSwap(address _origin, address _target, uint256 _targetAmount) view returns(uint256 originAmount_)
func (_StabullCurve *StabullCurveCaller) ViewTargetSwap(opts *bind.CallOpts, _origin common.Address, _target common.Address, _targetAmount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "viewTargetSwap", _origin, _target, _targetAmount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ViewTargetSwap is a free data retrieval call binding the contract method 0x525d0da7.
//
// Solidity: function viewTargetSwap(address _origin, address _target, uint256 _targetAmount) view returns(uint256 originAmount_)
func (_StabullCurve *StabullCurveSession) ViewTargetSwap(_origin common.Address, _target common.Address, _targetAmount *big.Int) (*big.Int, error) {
	return _StabullCurve.Contract.ViewTargetSwap(&_StabullCurve.CallOpts, _origin, _target, _targetAmount)
}

// ViewTargetSwap is a free data retrieval call binding the contract method 0x525d0da7.
//
// Solidity: function viewTargetSwap(address _origin, address _target, uint256 _targetAmount) view returns(uint256 originAmount_)
func (_StabullCurve *StabullCurveCallerSession) ViewTargetSwap(_origin common.Address, _target common.Address, _targetAmount *big.Int) (*big.Int, error) {
	return _StabullCurve.Contract.ViewTargetSwap(&_StabullCurve.CallOpts, _origin, _target, _targetAmount)
}

// ViewWithdraw is a free data retrieval call binding the contract method 0xe5cf8a5c.
//
// Solidity: function viewWithdraw(uint256 _curvesToBurn) view returns(uint256[])
func (_StabullCurve *StabullCurveCaller) ViewWithdraw(opts *bind.CallOpts, _curvesToBurn *big.Int) ([]*big.Int, error) {
	var out []interface{}
	err := _StabullCurve.contract.Call(opts, &out, "viewWithdraw", _curvesToBurn)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// ViewWithdraw is a free data retrieval call binding the contract method 0xe5cf8a5c.
//
// Solidity: function viewWithdraw(uint256 _curvesToBurn) view returns(uint256[])
func (_StabullCurve *StabullCurveSession) ViewWithdraw(_curvesToBurn *big.Int) ([]*big.Int, error) {
	return _StabullCurve.Contract.ViewWithdraw(&_StabullCurve.CallOpts, _curvesToBurn)
}

// ViewWithdraw is a free data retrieval call binding the contract method 0xe5cf8a5c.
//
// Solidity: function viewWithdraw(uint256 _curvesToBurn) view returns(uint256[])
func (_StabullCurve *StabullCurveCallerSession) ViewWithdraw(_curvesToBurn *big.Int) ([]*big.Int, error) {
	return _StabullCurve.Contract.ViewWithdraw(&_StabullCurve.CallOpts, _curvesToBurn)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address _spender, uint256 _amount) returns(bool success_)
func (_StabullCurve *StabullCurveTransactor) Approve(opts *bind.TransactOpts, _spender common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullCurve.contract.Transact(opts, "approve", _spender, _amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address _spender, uint256 _amount) returns(bool success_)
func (_StabullCurve *StabullCurveSession) Approve(_spender common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullCurve.Contract.Approve(&_StabullCurve.TransactOpts, _spender, _amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address _spender, uint256 _amount) returns(bool success_)
func (_StabullCurve *StabullCurveTransactorSession) Approve(_spender common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullCurve.Contract.Approve(&_StabullCurve.TransactOpts, _spender, _amount)
}

// Deposit is a paid mutator transaction binding the contract method 0x5872278a.
//
// Solidity: function deposit(uint256 _deposit, uint256 _minQuoteAmount, uint256 _minBaseAmount, uint256 _maxQuoteAmount, uint256 _maxBaseAmount, uint256 _deadline) returns(uint256, uint256[])
func (_StabullCurve *StabullCurveTransactor) Deposit(opts *bind.TransactOpts, _deposit *big.Int, _minQuoteAmount *big.Int, _minBaseAmount *big.Int, _maxQuoteAmount *big.Int, _maxBaseAmount *big.Int, _deadline *big.Int) (*types.Transaction, error) {
	return _StabullCurve.contract.Transact(opts, "deposit", _deposit, _minQuoteAmount, _minBaseAmount, _maxQuoteAmount, _maxBaseAmount, _deadline)
}

// Deposit is a paid mutator transaction binding the contract method 0x5872278a.
//
// Solidity: function deposit(uint256 _deposit, uint256 _minQuoteAmount, uint256 _minBaseAmount, uint256 _maxQuoteAmount, uint256 _maxBaseAmount, uint256 _deadline) returns(uint256, uint256[])
func (_StabullCurve *StabullCurveSession) Deposit(_deposit *big.Int, _minQuoteAmount *big.Int, _minBaseAmount *big.Int, _maxQuoteAmount *big.Int, _maxBaseAmount *big.Int, _deadline *big.Int) (*types.Transaction, error) {
	return _StabullCurve.Contract.Deposit(&_StabullCurve.TransactOpts, _deposit, _minQuoteAmount, _minBaseAmount, _maxQuoteAmount, _maxBaseAmount, _deadline)
}

// Deposit is a paid mutator transaction binding the contract method 0x5872278a.
//
// Solidity: function deposit(uint256 _deposit, uint256 _minQuoteAmount, uint256 _minBaseAmount, uint256 _maxQuoteAmount, uint256 _maxBaseAmount, uint256 _deadline) returns(uint256, uint256[])
func (_StabullCurve *StabullCurveTransactorSession) Deposit(_deposit *big.Int, _minQuoteAmount *big.Int, _minBaseAmount *big.Int, _maxQuoteAmount *big.Int, _maxBaseAmount *big.Int, _deadline *big.Int) (*types.Transaction, error) {
	return _StabullCurve.Contract.Deposit(&_StabullCurve.TransactOpts, _deposit, _minQuoteAmount, _minBaseAmount, _maxQuoteAmount, _maxBaseAmount, _deadline)
}

// EmergencyWithdraw is a paid mutator transaction binding the contract method 0x1f276b6e.
//
// Solidity: function emergencyWithdraw(uint256 _curvesToBurn, uint256 _deadline) returns(uint256[] withdrawals_)
func (_StabullCurve *StabullCurveTransactor) EmergencyWithdraw(opts *bind.TransactOpts, _curvesToBurn *big.Int, _deadline *big.Int) (*types.Transaction, error) {
	return _StabullCurve.contract.Transact(opts, "emergencyWithdraw", _curvesToBurn, _deadline)
}

// EmergencyWithdraw is a paid mutator transaction binding the contract method 0x1f276b6e.
//
// Solidity: function emergencyWithdraw(uint256 _curvesToBurn, uint256 _deadline) returns(uint256[] withdrawals_)
func (_StabullCurve *StabullCurveSession) EmergencyWithdraw(_curvesToBurn *big.Int, _deadline *big.Int) (*types.Transaction, error) {
	return _StabullCurve.Contract.EmergencyWithdraw(&_StabullCurve.TransactOpts, _curvesToBurn, _deadline)
}

// EmergencyWithdraw is a paid mutator transaction binding the contract method 0x1f276b6e.
//
// Solidity: function emergencyWithdraw(uint256 _curvesToBurn, uint256 _deadline) returns(uint256[] withdrawals_)
func (_StabullCurve *StabullCurveTransactorSession) EmergencyWithdraw(_curvesToBurn *big.Int, _deadline *big.Int) (*types.Transaction, error) {
	return _StabullCurve.Contract.EmergencyWithdraw(&_StabullCurve.TransactOpts, _curvesToBurn, _deadline)
}

// ExcludeDerivative is a paid mutator transaction binding the contract method 0xc912ff7a.
//
// Solidity: function excludeDerivative(address _derivative) returns()
func (_StabullCurve *StabullCurveTransactor) ExcludeDerivative(opts *bind.TransactOpts, _derivative common.Address) (*types.Transaction, error) {
	return _StabullCurve.contract.Transact(opts, "excludeDerivative", _derivative)
}

// ExcludeDerivative is a paid mutator transaction binding the contract method 0xc912ff7a.
//
// Solidity: function excludeDerivative(address _derivative) returns()
func (_StabullCurve *StabullCurveSession) ExcludeDerivative(_derivative common.Address) (*types.Transaction, error) {
	return _StabullCurve.Contract.ExcludeDerivative(&_StabullCurve.TransactOpts, _derivative)
}

// ExcludeDerivative is a paid mutator transaction binding the contract method 0xc912ff7a.
//
// Solidity: function excludeDerivative(address _derivative) returns()
func (_StabullCurve *StabullCurveTransactorSession) ExcludeDerivative(_derivative common.Address) (*types.Transaction, error) {
	return _StabullCurve.Contract.ExcludeDerivative(&_StabullCurve.TransactOpts, _derivative)
}

// Flash is a paid mutator transaction binding the contract method 0x490e6cbc.
//
// Solidity: function flash(address recipient, uint256 amount0, uint256 amount1, bytes data) returns()
func (_StabullCurve *StabullCurveTransactor) Flash(opts *bind.TransactOpts, recipient common.Address, amount0 *big.Int, amount1 *big.Int, data []byte) (*types.Transaction, error) {
	return _StabullCurve.contract.Transact(opts, "flash", recipient, amount0, amount1, data)
}

// Flash is a paid mutator transaction binding the contract method 0x490e6cbc.
//
// Solidity: function flash(address recipient, uint256 amount0, uint256 amount1, bytes data) returns()
func (_StabullCurve *StabullCurveSession) Flash(recipient common.Address, amount0 *big.Int, amount1 *big.Int, data []byte) (*types.Transaction, error) {
	return _StabullCurve.Contract.Flash(&_StabullCurve.TransactOpts, recipient, amount0, amount1, data)
}

// Flash is a paid mutator transaction binding the contract method 0x490e6cbc.
//
// Solidity: function flash(address recipient, uint256 amount0, uint256 amount1, bytes data) returns()
func (_StabullCurve *StabullCurveTransactorSession) Flash(recipient common.Address, amount0 *big.Int, amount1 *big.Int, data []byte) (*types.Transaction, error) {
	return _StabullCurve.Contract.Flash(&_StabullCurve.TransactOpts, recipient, amount0, amount1, data)
}

// OriginSwap is a paid mutator transaction binding the contract method 0x0b2583c8.
//
// Solidity: function originSwap(address _origin, address _target, uint256 _originAmount, uint256 _minTargetAmount, uint256 _deadline) returns(uint256 targetAmount_)
func (_StabullCurve *StabullCurveTransactor) OriginSwap(opts *bind.TransactOpts, _origin common.Address, _target common.Address, _originAmount *big.Int, _minTargetAmount *big.Int, _deadline *big.Int) (*types.Transaction, error) {
	return _StabullCurve.contract.Transact(opts, "originSwap", _origin, _target, _originAmount, _minTargetAmount, _deadline)
}

// OriginSwap is a paid mutator transaction binding the contract method 0x0b2583c8.
//
// Solidity: function originSwap(address _origin, address _target, uint256 _originAmount, uint256 _minTargetAmount, uint256 _deadline) returns(uint256 targetAmount_)
func (_StabullCurve *StabullCurveSession) OriginSwap(_origin common.Address, _target common.Address, _originAmount *big.Int, _minTargetAmount *big.Int, _deadline *big.Int) (*types.Transaction, error) {
	return _StabullCurve.Contract.OriginSwap(&_StabullCurve.TransactOpts, _origin, _target, _originAmount, _minTargetAmount, _deadline)
}

// OriginSwap is a paid mutator transaction binding the contract method 0x0b2583c8.
//
// Solidity: function originSwap(address _origin, address _target, uint256 _originAmount, uint256 _minTargetAmount, uint256 _deadline) returns(uint256 targetAmount_)
func (_StabullCurve *StabullCurveTransactorSession) OriginSwap(_origin common.Address, _target common.Address, _originAmount *big.Int, _minTargetAmount *big.Int, _deadline *big.Int) (*types.Transaction, error) {
	return _StabullCurve.Contract.OriginSwap(&_StabullCurve.TransactOpts, _origin, _target, _originAmount, _minTargetAmount, _deadline)
}

// SetAssimilator is a paid mutator transaction binding the contract method 0x79a390a5.
//
// Solidity: function setAssimilator(address _baseCurrency, address _baseAssim, address _quoteCurrency, address _quoteAssim) returns()
func (_StabullCurve *StabullCurveTransactor) SetAssimilator(opts *bind.TransactOpts, _baseCurrency common.Address, _baseAssim common.Address, _quoteCurrency common.Address, _quoteAssim common.Address) (*types.Transaction, error) {
	return _StabullCurve.contract.Transact(opts, "setAssimilator", _baseCurrency, _baseAssim, _quoteCurrency, _quoteAssim)
}

// SetAssimilator is a paid mutator transaction binding the contract method 0x79a390a5.
//
// Solidity: function setAssimilator(address _baseCurrency, address _baseAssim, address _quoteCurrency, address _quoteAssim) returns()
func (_StabullCurve *StabullCurveSession) SetAssimilator(_baseCurrency common.Address, _baseAssim common.Address, _quoteCurrency common.Address, _quoteAssim common.Address) (*types.Transaction, error) {
	return _StabullCurve.Contract.SetAssimilator(&_StabullCurve.TransactOpts, _baseCurrency, _baseAssim, _quoteCurrency, _quoteAssim)
}

// SetAssimilator is a paid mutator transaction binding the contract method 0x79a390a5.
//
// Solidity: function setAssimilator(address _baseCurrency, address _baseAssim, address _quoteCurrency, address _quoteAssim) returns()
func (_StabullCurve *StabullCurveTransactorSession) SetAssimilator(_baseCurrency common.Address, _baseAssim common.Address, _quoteCurrency common.Address, _quoteAssim common.Address) (*types.Transaction, error) {
	return _StabullCurve.Contract.SetAssimilator(&_StabullCurve.TransactOpts, _baseCurrency, _baseAssim, _quoteCurrency, _quoteAssim)
}

// SetEmergency is a paid mutator transaction binding the contract method 0x0501d556.
//
// Solidity: function setEmergency(bool _emergency) returns()
func (_StabullCurve *StabullCurveTransactor) SetEmergency(opts *bind.TransactOpts, _emergency bool) (*types.Transaction, error) {
	return _StabullCurve.contract.Transact(opts, "setEmergency", _emergency)
}

// SetEmergency is a paid mutator transaction binding the contract method 0x0501d556.
//
// Solidity: function setEmergency(bool _emergency) returns()
func (_StabullCurve *StabullCurveSession) SetEmergency(_emergency bool) (*types.Transaction, error) {
	return _StabullCurve.Contract.SetEmergency(&_StabullCurve.TransactOpts, _emergency)
}

// SetEmergency is a paid mutator transaction binding the contract method 0x0501d556.
//
// Solidity: function setEmergency(bool _emergency) returns()
func (_StabullCurve *StabullCurveTransactorSession) SetEmergency(_emergency bool) (*types.Transaction, error) {
	return _StabullCurve.Contract.SetEmergency(&_StabullCurve.TransactOpts, _emergency)
}

// SetFrozen is a paid mutator transaction binding the contract method 0x7e932d32.
//
// Solidity: function setFrozen(bool _toFreezeOrNotToFreeze) returns()
func (_StabullCurve *StabullCurveTransactor) SetFrozen(opts *bind.TransactOpts, _toFreezeOrNotToFreeze bool) (*types.Transaction, error) {
	return _StabullCurve.contract.Transact(opts, "setFrozen", _toFreezeOrNotToFreeze)
}

// SetFrozen is a paid mutator transaction binding the contract method 0x7e932d32.
//
// Solidity: function setFrozen(bool _toFreezeOrNotToFreeze) returns()
func (_StabullCurve *StabullCurveSession) SetFrozen(_toFreezeOrNotToFreeze bool) (*types.Transaction, error) {
	return _StabullCurve.Contract.SetFrozen(&_StabullCurve.TransactOpts, _toFreezeOrNotToFreeze)
}

// SetFrozen is a paid mutator transaction binding the contract method 0x7e932d32.
//
// Solidity: function setFrozen(bool _toFreezeOrNotToFreeze) returns()
func (_StabullCurve *StabullCurveTransactorSession) SetFrozen(_toFreezeOrNotToFreeze bool) (*types.Transaction, error) {
	return _StabullCurve.Contract.SetFrozen(&_StabullCurve.TransactOpts, _toFreezeOrNotToFreeze)
}

// SetParams is a paid mutator transaction binding the contract method 0xd828bb88.
//
// Solidity: function setParams(uint256 _alpha, uint256 _beta, uint256 _feeAtHalt, uint256 _epsilon, uint256 _lambda) returns()
func (_StabullCurve *StabullCurveTransactor) SetParams(opts *bind.TransactOpts, _alpha *big.Int, _beta *big.Int, _feeAtHalt *big.Int, _epsilon *big.Int, _lambda *big.Int) (*types.Transaction, error) {
	return _StabullCurve.contract.Transact(opts, "setParams", _alpha, _beta, _feeAtHalt, _epsilon, _lambda)
}

// SetParams is a paid mutator transaction binding the contract method 0xd828bb88.
//
// Solidity: function setParams(uint256 _alpha, uint256 _beta, uint256 _feeAtHalt, uint256 _epsilon, uint256 _lambda) returns()
func (_StabullCurve *StabullCurveSession) SetParams(_alpha *big.Int, _beta *big.Int, _feeAtHalt *big.Int, _epsilon *big.Int, _lambda *big.Int) (*types.Transaction, error) {
	return _StabullCurve.Contract.SetParams(&_StabullCurve.TransactOpts, _alpha, _beta, _feeAtHalt, _epsilon, _lambda)
}

// SetParams is a paid mutator transaction binding the contract method 0xd828bb88.
//
// Solidity: function setParams(uint256 _alpha, uint256 _beta, uint256 _feeAtHalt, uint256 _epsilon, uint256 _lambda) returns()
func (_StabullCurve *StabullCurveTransactorSession) SetParams(_alpha *big.Int, _beta *big.Int, _feeAtHalt *big.Int, _epsilon *big.Int, _lambda *big.Int) (*types.Transaction, error) {
	return _StabullCurve.Contract.SetParams(&_StabullCurve.TransactOpts, _alpha, _beta, _feeAtHalt, _epsilon, _lambda)
}

// TargetSwap is a paid mutator transaction binding the contract method 0x72b4129a.
//
// Solidity: function targetSwap(address _origin, address _target, uint256 _maxOriginAmount, uint256 _targetAmount, uint256 _deadline) returns(uint256 originAmount_)
func (_StabullCurve *StabullCurveTransactor) TargetSwap(opts *bind.TransactOpts, _origin common.Address, _target common.Address, _maxOriginAmount *big.Int, _targetAmount *big.Int, _deadline *big.Int) (*types.Transaction, error) {
	return _StabullCurve.contract.Transact(opts, "targetSwap", _origin, _target, _maxOriginAmount, _targetAmount, _deadline)
}

// TargetSwap is a paid mutator transaction binding the contract method 0x72b4129a.
//
// Solidity: function targetSwap(address _origin, address _target, uint256 _maxOriginAmount, uint256 _targetAmount, uint256 _deadline) returns(uint256 originAmount_)
func (_StabullCurve *StabullCurveSession) TargetSwap(_origin common.Address, _target common.Address, _maxOriginAmount *big.Int, _targetAmount *big.Int, _deadline *big.Int) (*types.Transaction, error) {
	return _StabullCurve.Contract.TargetSwap(&_StabullCurve.TransactOpts, _origin, _target, _maxOriginAmount, _targetAmount, _deadline)
}

// TargetSwap is a paid mutator transaction binding the contract method 0x72b4129a.
//
// Solidity: function targetSwap(address _origin, address _target, uint256 _maxOriginAmount, uint256 _targetAmount, uint256 _deadline) returns(uint256 originAmount_)
func (_StabullCurve *StabullCurveTransactorSession) TargetSwap(_origin common.Address, _target common.Address, _maxOriginAmount *big.Int, _targetAmount *big.Int, _deadline *big.Int) (*types.Transaction, error) {
	return _StabullCurve.Contract.TargetSwap(&_StabullCurve.TransactOpts, _origin, _target, _maxOriginAmount, _targetAmount, _deadline)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _recipient, uint256 _amount) returns(bool success_)
func (_StabullCurve *StabullCurveTransactor) Transfer(opts *bind.TransactOpts, _recipient common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullCurve.contract.Transact(opts, "transfer", _recipient, _amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _recipient, uint256 _amount) returns(bool success_)
func (_StabullCurve *StabullCurveSession) Transfer(_recipient common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullCurve.Contract.Transfer(&_StabullCurve.TransactOpts, _recipient, _amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _recipient, uint256 _amount) returns(bool success_)
func (_StabullCurve *StabullCurveTransactorSession) Transfer(_recipient common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullCurve.Contract.Transfer(&_StabullCurve.TransactOpts, _recipient, _amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _sender, address _recipient, uint256 _amount) returns(bool success_)
func (_StabullCurve *StabullCurveTransactor) TransferFrom(opts *bind.TransactOpts, _sender common.Address, _recipient common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullCurve.contract.Transact(opts, "transferFrom", _sender, _recipient, _amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _sender, address _recipient, uint256 _amount) returns(bool success_)
func (_StabullCurve *StabullCurveSession) TransferFrom(_sender common.Address, _recipient common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullCurve.Contract.TransferFrom(&_StabullCurve.TransactOpts, _sender, _recipient, _amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _sender, address _recipient, uint256 _amount) returns(bool success_)
func (_StabullCurve *StabullCurveTransactorSession) TransferFrom(_sender common.Address, _recipient common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullCurve.Contract.TransferFrom(&_StabullCurve.TransactOpts, _sender, _recipient, _amount)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address _newOwner) returns()
func (_StabullCurve *StabullCurveTransactor) TransferOwnership(opts *bind.TransactOpts, _newOwner common.Address) (*types.Transaction, error) {
	return _StabullCurve.contract.Transact(opts, "transferOwnership", _newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address _newOwner) returns()
func (_StabullCurve *StabullCurveSession) TransferOwnership(_newOwner common.Address) (*types.Transaction, error) {
	return _StabullCurve.Contract.TransferOwnership(&_StabullCurve.TransactOpts, _newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address _newOwner) returns()
func (_StabullCurve *StabullCurveTransactorSession) TransferOwnership(_newOwner common.Address) (*types.Transaction, error) {
	return _StabullCurve.Contract.TransferOwnership(&_StabullCurve.TransactOpts, _newOwner)
}

// Withdraw is a paid mutator transaction binding the contract method 0x441a3e70.
//
// Solidity: function withdraw(uint256 _curvesToBurn, uint256 _deadline) returns(uint256[] withdrawals_)
func (_StabullCurve *StabullCurveTransactor) Withdraw(opts *bind.TransactOpts, _curvesToBurn *big.Int, _deadline *big.Int) (*types.Transaction, error) {
	return _StabullCurve.contract.Transact(opts, "withdraw", _curvesToBurn, _deadline)
}

// Withdraw is a paid mutator transaction binding the contract method 0x441a3e70.
//
// Solidity: function withdraw(uint256 _curvesToBurn, uint256 _deadline) returns(uint256[] withdrawals_)
func (_StabullCurve *StabullCurveSession) Withdraw(_curvesToBurn *big.Int, _deadline *big.Int) (*types.Transaction, error) {
	return _StabullCurve.Contract.Withdraw(&_StabullCurve.TransactOpts, _curvesToBurn, _deadline)
}

// Withdraw is a paid mutator transaction binding the contract method 0x441a3e70.
//
// Solidity: function withdraw(uint256 _curvesToBurn, uint256 _deadline) returns(uint256[] withdrawals_)
func (_StabullCurve *StabullCurveTransactorSession) Withdraw(_curvesToBurn *big.Int, _deadline *big.Int) (*types.Transaction, error) {
	return _StabullCurve.Contract.Withdraw(&_StabullCurve.TransactOpts, _curvesToBurn, _deadline)
}

// StabullCurveApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the StabullCurve contract.
type StabullCurveApprovalIterator struct {
	Event *StabullCurveApproval // Event containing the contract specifics and raw log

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
func (it *StabullCurveApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StabullCurveApproval)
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
		it.Event = new(StabullCurveApproval)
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
func (it *StabullCurveApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StabullCurveApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StabullCurveApproval represents a Approval event raised by the StabullCurve contract.
type StabullCurveApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed _owner, address indexed spender, uint256 value)
func (_StabullCurve *StabullCurveFilterer) FilterApproval(opts *bind.FilterOpts, _owner []common.Address, spender []common.Address) (*StabullCurveApprovalIterator, error) {

	var _ownerRule []interface{}
	for _, _ownerItem := range _owner {
		_ownerRule = append(_ownerRule, _ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _StabullCurve.contract.FilterLogs(opts, "Approval", _ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &StabullCurveApprovalIterator{contract: _StabullCurve.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed _owner, address indexed spender, uint256 value)
func (_StabullCurve *StabullCurveFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *StabullCurveApproval, _owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var _ownerRule []interface{}
	for _, _ownerItem := range _owner {
		_ownerRule = append(_ownerRule, _ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _StabullCurve.contract.WatchLogs(opts, "Approval", _ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StabullCurveApproval)
				if err := _StabullCurve.contract.UnpackLog(event, "Approval", log); err != nil {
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
// Solidity: event Approval(address indexed _owner, address indexed spender, uint256 value)
func (_StabullCurve *StabullCurveFilterer) ParseApproval(log types.Log) (*StabullCurveApproval, error) {
	event := new(StabullCurveApproval)
	if err := _StabullCurve.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StabullCurveAssetIncludedIterator is returned from FilterAssetIncluded and is used to iterate over the raw logs and unpacked data for AssetIncluded events raised by the StabullCurve contract.
type StabullCurveAssetIncludedIterator struct {
	Event *StabullCurveAssetIncluded // Event containing the contract specifics and raw log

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
func (it *StabullCurveAssetIncludedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StabullCurveAssetIncluded)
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
		it.Event = new(StabullCurveAssetIncluded)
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
func (it *StabullCurveAssetIncludedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StabullCurveAssetIncludedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StabullCurveAssetIncluded represents a AssetIncluded event raised by the StabullCurve contract.
type StabullCurveAssetIncluded struct {
	Numeraire common.Address
	Reserve   common.Address
	Weight    *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterAssetIncluded is a free log retrieval operation binding the contract event 0x69745294f8c4916d2a4ca68ea4e3be1d5990927ba68481e69368deb3c4395d02.
//
// Solidity: event AssetIncluded(address indexed numeraire, address indexed reserve, uint256 weight)
func (_StabullCurve *StabullCurveFilterer) FilterAssetIncluded(opts *bind.FilterOpts, numeraire []common.Address, reserve []common.Address) (*StabullCurveAssetIncludedIterator, error) {

	var numeraireRule []interface{}
	for _, numeraireItem := range numeraire {
		numeraireRule = append(numeraireRule, numeraireItem)
	}
	var reserveRule []interface{}
	for _, reserveItem := range reserve {
		reserveRule = append(reserveRule, reserveItem)
	}

	logs, sub, err := _StabullCurve.contract.FilterLogs(opts, "AssetIncluded", numeraireRule, reserveRule)
	if err != nil {
		return nil, err
	}
	return &StabullCurveAssetIncludedIterator{contract: _StabullCurve.contract, event: "AssetIncluded", logs: logs, sub: sub}, nil
}

// WatchAssetIncluded is a free log subscription operation binding the contract event 0x69745294f8c4916d2a4ca68ea4e3be1d5990927ba68481e69368deb3c4395d02.
//
// Solidity: event AssetIncluded(address indexed numeraire, address indexed reserve, uint256 weight)
func (_StabullCurve *StabullCurveFilterer) WatchAssetIncluded(opts *bind.WatchOpts, sink chan<- *StabullCurveAssetIncluded, numeraire []common.Address, reserve []common.Address) (event.Subscription, error) {

	var numeraireRule []interface{}
	for _, numeraireItem := range numeraire {
		numeraireRule = append(numeraireRule, numeraireItem)
	}
	var reserveRule []interface{}
	for _, reserveItem := range reserve {
		reserveRule = append(reserveRule, reserveItem)
	}

	logs, sub, err := _StabullCurve.contract.WatchLogs(opts, "AssetIncluded", numeraireRule, reserveRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StabullCurveAssetIncluded)
				if err := _StabullCurve.contract.UnpackLog(event, "AssetIncluded", log); err != nil {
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

// ParseAssetIncluded is a log parse operation binding the contract event 0x69745294f8c4916d2a4ca68ea4e3be1d5990927ba68481e69368deb3c4395d02.
//
// Solidity: event AssetIncluded(address indexed numeraire, address indexed reserve, uint256 weight)
func (_StabullCurve *StabullCurveFilterer) ParseAssetIncluded(log types.Log) (*StabullCurveAssetIncluded, error) {
	event := new(StabullCurveAssetIncluded)
	if err := _StabullCurve.contract.UnpackLog(event, "AssetIncluded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StabullCurveAssimilatorIncludedIterator is returned from FilterAssimilatorIncluded and is used to iterate over the raw logs and unpacked data for AssimilatorIncluded events raised by the StabullCurve contract.
type StabullCurveAssimilatorIncludedIterator struct {
	Event *StabullCurveAssimilatorIncluded // Event containing the contract specifics and raw log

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
func (it *StabullCurveAssimilatorIncludedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StabullCurveAssimilatorIncluded)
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
		it.Event = new(StabullCurveAssimilatorIncluded)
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
func (it *StabullCurveAssimilatorIncludedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StabullCurveAssimilatorIncludedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StabullCurveAssimilatorIncluded represents a AssimilatorIncluded event raised by the StabullCurve contract.
type StabullCurveAssimilatorIncluded struct {
	Derivative  common.Address
	Numeraire   common.Address
	Reserve     common.Address
	Assimilator common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterAssimilatorIncluded is a free log retrieval operation binding the contract event 0x4b18271a7872ab0f9e58e9ca39180e3c710490f802d663f20ae751a8e6b29bc1.
//
// Solidity: event AssimilatorIncluded(address indexed derivative, address indexed numeraire, address indexed reserve, address assimilator)
func (_StabullCurve *StabullCurveFilterer) FilterAssimilatorIncluded(opts *bind.FilterOpts, derivative []common.Address, numeraire []common.Address, reserve []common.Address) (*StabullCurveAssimilatorIncludedIterator, error) {

	var derivativeRule []interface{}
	for _, derivativeItem := range derivative {
		derivativeRule = append(derivativeRule, derivativeItem)
	}
	var numeraireRule []interface{}
	for _, numeraireItem := range numeraire {
		numeraireRule = append(numeraireRule, numeraireItem)
	}
	var reserveRule []interface{}
	for _, reserveItem := range reserve {
		reserveRule = append(reserveRule, reserveItem)
	}

	logs, sub, err := _StabullCurve.contract.FilterLogs(opts, "AssimilatorIncluded", derivativeRule, numeraireRule, reserveRule)
	if err != nil {
		return nil, err
	}
	return &StabullCurveAssimilatorIncludedIterator{contract: _StabullCurve.contract, event: "AssimilatorIncluded", logs: logs, sub: sub}, nil
}

// WatchAssimilatorIncluded is a free log subscription operation binding the contract event 0x4b18271a7872ab0f9e58e9ca39180e3c710490f802d663f20ae751a8e6b29bc1.
//
// Solidity: event AssimilatorIncluded(address indexed derivative, address indexed numeraire, address indexed reserve, address assimilator)
func (_StabullCurve *StabullCurveFilterer) WatchAssimilatorIncluded(opts *bind.WatchOpts, sink chan<- *StabullCurveAssimilatorIncluded, derivative []common.Address, numeraire []common.Address, reserve []common.Address) (event.Subscription, error) {

	var derivativeRule []interface{}
	for _, derivativeItem := range derivative {
		derivativeRule = append(derivativeRule, derivativeItem)
	}
	var numeraireRule []interface{}
	for _, numeraireItem := range numeraire {
		numeraireRule = append(numeraireRule, numeraireItem)
	}
	var reserveRule []interface{}
	for _, reserveItem := range reserve {
		reserveRule = append(reserveRule, reserveItem)
	}

	logs, sub, err := _StabullCurve.contract.WatchLogs(opts, "AssimilatorIncluded", derivativeRule, numeraireRule, reserveRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StabullCurveAssimilatorIncluded)
				if err := _StabullCurve.contract.UnpackLog(event, "AssimilatorIncluded", log); err != nil {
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

// ParseAssimilatorIncluded is a log parse operation binding the contract event 0x4b18271a7872ab0f9e58e9ca39180e3c710490f802d663f20ae751a8e6b29bc1.
//
// Solidity: event AssimilatorIncluded(address indexed derivative, address indexed numeraire, address indexed reserve, address assimilator)
func (_StabullCurve *StabullCurveFilterer) ParseAssimilatorIncluded(log types.Log) (*StabullCurveAssimilatorIncluded, error) {
	event := new(StabullCurveAssimilatorIncluded)
	if err := _StabullCurve.contract.UnpackLog(event, "AssimilatorIncluded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StabullCurveEmergencyAlarmIterator is returned from FilterEmergencyAlarm and is used to iterate over the raw logs and unpacked data for EmergencyAlarm events raised by the StabullCurve contract.
type StabullCurveEmergencyAlarmIterator struct {
	Event *StabullCurveEmergencyAlarm // Event containing the contract specifics and raw log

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
func (it *StabullCurveEmergencyAlarmIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StabullCurveEmergencyAlarm)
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
		it.Event = new(StabullCurveEmergencyAlarm)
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
func (it *StabullCurveEmergencyAlarmIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StabullCurveEmergencyAlarmIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StabullCurveEmergencyAlarm represents a EmergencyAlarm event raised by the StabullCurve contract.
type StabullCurveEmergencyAlarm struct {
	IsEmergency bool
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterEmergencyAlarm is a free log retrieval operation binding the contract event 0xa44450e52bea871e50cfee059fbe027c26ff43fd7534c06b7de61d90b58ab3c1.
//
// Solidity: event EmergencyAlarm(bool isEmergency)
func (_StabullCurve *StabullCurveFilterer) FilterEmergencyAlarm(opts *bind.FilterOpts) (*StabullCurveEmergencyAlarmIterator, error) {

	logs, sub, err := _StabullCurve.contract.FilterLogs(opts, "EmergencyAlarm")
	if err != nil {
		return nil, err
	}
	return &StabullCurveEmergencyAlarmIterator{contract: _StabullCurve.contract, event: "EmergencyAlarm", logs: logs, sub: sub}, nil
}

// WatchEmergencyAlarm is a free log subscription operation binding the contract event 0xa44450e52bea871e50cfee059fbe027c26ff43fd7534c06b7de61d90b58ab3c1.
//
// Solidity: event EmergencyAlarm(bool isEmergency)
func (_StabullCurve *StabullCurveFilterer) WatchEmergencyAlarm(opts *bind.WatchOpts, sink chan<- *StabullCurveEmergencyAlarm) (event.Subscription, error) {

	logs, sub, err := _StabullCurve.contract.WatchLogs(opts, "EmergencyAlarm")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StabullCurveEmergencyAlarm)
				if err := _StabullCurve.contract.UnpackLog(event, "EmergencyAlarm", log); err != nil {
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

// ParseEmergencyAlarm is a log parse operation binding the contract event 0xa44450e52bea871e50cfee059fbe027c26ff43fd7534c06b7de61d90b58ab3c1.
//
// Solidity: event EmergencyAlarm(bool isEmergency)
func (_StabullCurve *StabullCurveFilterer) ParseEmergencyAlarm(log types.Log) (*StabullCurveEmergencyAlarm, error) {
	event := new(StabullCurveEmergencyAlarm)
	if err := _StabullCurve.contract.UnpackLog(event, "EmergencyAlarm", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StabullCurveFlashIterator is returned from FilterFlash and is used to iterate over the raw logs and unpacked data for Flash events raised by the StabullCurve contract.
type StabullCurveFlashIterator struct {
	Event *StabullCurveFlash // Event containing the contract specifics and raw log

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
func (it *StabullCurveFlashIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StabullCurveFlash)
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
		it.Event = new(StabullCurveFlash)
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
func (it *StabullCurveFlashIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StabullCurveFlashIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StabullCurveFlash represents a Flash event raised by the StabullCurve contract.
type StabullCurveFlash struct {
	From   common.Address
	To     common.Address
	Value0 *big.Int
	Value1 *big.Int
	Paid0  *big.Int
	Paid1  *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterFlash is a free log retrieval operation binding the contract event 0xbdbdb71d7860376ba52b25a5028beea23581364a40522f6bcfb86bb1f2dca633.
//
// Solidity: event Flash(address indexed from, address indexed to, uint256 value0, uint256 value1, uint256 paid0, uint256 paid1)
func (_StabullCurve *StabullCurveFilterer) FilterFlash(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*StabullCurveFlashIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _StabullCurve.contract.FilterLogs(opts, "Flash", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &StabullCurveFlashIterator{contract: _StabullCurve.contract, event: "Flash", logs: logs, sub: sub}, nil
}

// WatchFlash is a free log subscription operation binding the contract event 0xbdbdb71d7860376ba52b25a5028beea23581364a40522f6bcfb86bb1f2dca633.
//
// Solidity: event Flash(address indexed from, address indexed to, uint256 value0, uint256 value1, uint256 paid0, uint256 paid1)
func (_StabullCurve *StabullCurveFilterer) WatchFlash(opts *bind.WatchOpts, sink chan<- *StabullCurveFlash, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _StabullCurve.contract.WatchLogs(opts, "Flash", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StabullCurveFlash)
				if err := _StabullCurve.contract.UnpackLog(event, "Flash", log); err != nil {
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
// Solidity: event Flash(address indexed from, address indexed to, uint256 value0, uint256 value1, uint256 paid0, uint256 paid1)
func (_StabullCurve *StabullCurveFilterer) ParseFlash(log types.Log) (*StabullCurveFlash, error) {
	event := new(StabullCurveFlash)
	if err := _StabullCurve.contract.UnpackLog(event, "Flash", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StabullCurveFrozenSetIterator is returned from FilterFrozenSet and is used to iterate over the raw logs and unpacked data for FrozenSet events raised by the StabullCurve contract.
type StabullCurveFrozenSetIterator struct {
	Event *StabullCurveFrozenSet // Event containing the contract specifics and raw log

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
func (it *StabullCurveFrozenSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StabullCurveFrozenSet)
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
		it.Event = new(StabullCurveFrozenSet)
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
func (it *StabullCurveFrozenSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StabullCurveFrozenSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StabullCurveFrozenSet represents a FrozenSet event raised by the StabullCurve contract.
type StabullCurveFrozenSet struct {
	IsFrozen bool
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterFrozenSet is a free log retrieval operation binding the contract event 0x7c029deaca9b6c66abb68e5f874a812822f0fcaa52a890f980a7ab1afb5edba6.
//
// Solidity: event FrozenSet(bool isFrozen)
func (_StabullCurve *StabullCurveFilterer) FilterFrozenSet(opts *bind.FilterOpts) (*StabullCurveFrozenSetIterator, error) {

	logs, sub, err := _StabullCurve.contract.FilterLogs(opts, "FrozenSet")
	if err != nil {
		return nil, err
	}
	return &StabullCurveFrozenSetIterator{contract: _StabullCurve.contract, event: "FrozenSet", logs: logs, sub: sub}, nil
}

// WatchFrozenSet is a free log subscription operation binding the contract event 0x7c029deaca9b6c66abb68e5f874a812822f0fcaa52a890f980a7ab1afb5edba6.
//
// Solidity: event FrozenSet(bool isFrozen)
func (_StabullCurve *StabullCurveFilterer) WatchFrozenSet(opts *bind.WatchOpts, sink chan<- *StabullCurveFrozenSet) (event.Subscription, error) {

	logs, sub, err := _StabullCurve.contract.WatchLogs(opts, "FrozenSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StabullCurveFrozenSet)
				if err := _StabullCurve.contract.UnpackLog(event, "FrozenSet", log); err != nil {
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

// ParseFrozenSet is a log parse operation binding the contract event 0x7c029deaca9b6c66abb68e5f874a812822f0fcaa52a890f980a7ab1afb5edba6.
//
// Solidity: event FrozenSet(bool isFrozen)
func (_StabullCurve *StabullCurveFilterer) ParseFrozenSet(log types.Log) (*StabullCurveFrozenSet, error) {
	event := new(StabullCurveFrozenSet)
	if err := _StabullCurve.contract.UnpackLog(event, "FrozenSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StabullCurveOwnershipTransferedIterator is returned from FilterOwnershipTransfered and is used to iterate over the raw logs and unpacked data for OwnershipTransfered events raised by the StabullCurve contract.
type StabullCurveOwnershipTransferedIterator struct {
	Event *StabullCurveOwnershipTransfered // Event containing the contract specifics and raw log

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
func (it *StabullCurveOwnershipTransferedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StabullCurveOwnershipTransfered)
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
		it.Event = new(StabullCurveOwnershipTransfered)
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
func (it *StabullCurveOwnershipTransferedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StabullCurveOwnershipTransferedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StabullCurveOwnershipTransfered represents a OwnershipTransfered event raised by the StabullCurve contract.
type StabullCurveOwnershipTransfered struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransfered is a free log retrieval operation binding the contract event 0x0d18b5fd22306e373229b9439188228edca81207d1667f604daf6cef8aa3ee67.
//
// Solidity: event OwnershipTransfered(address indexed previousOwner, address indexed newOwner)
func (_StabullCurve *StabullCurveFilterer) FilterOwnershipTransfered(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*StabullCurveOwnershipTransferedIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _StabullCurve.contract.FilterLogs(opts, "OwnershipTransfered", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &StabullCurveOwnershipTransferedIterator{contract: _StabullCurve.contract, event: "OwnershipTransfered", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransfered is a free log subscription operation binding the contract event 0x0d18b5fd22306e373229b9439188228edca81207d1667f604daf6cef8aa3ee67.
//
// Solidity: event OwnershipTransfered(address indexed previousOwner, address indexed newOwner)
func (_StabullCurve *StabullCurveFilterer) WatchOwnershipTransfered(opts *bind.WatchOpts, sink chan<- *StabullCurveOwnershipTransfered, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _StabullCurve.contract.WatchLogs(opts, "OwnershipTransfered", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StabullCurveOwnershipTransfered)
				if err := _StabullCurve.contract.UnpackLog(event, "OwnershipTransfered", log); err != nil {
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

// ParseOwnershipTransfered is a log parse operation binding the contract event 0x0d18b5fd22306e373229b9439188228edca81207d1667f604daf6cef8aa3ee67.
//
// Solidity: event OwnershipTransfered(address indexed previousOwner, address indexed newOwner)
func (_StabullCurve *StabullCurveFilterer) ParseOwnershipTransfered(log types.Log) (*StabullCurveOwnershipTransfered, error) {
	event := new(StabullCurveOwnershipTransfered)
	if err := _StabullCurve.contract.UnpackLog(event, "OwnershipTransfered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StabullCurveParametersSetIterator is returned from FilterParametersSet and is used to iterate over the raw logs and unpacked data for ParametersSet events raised by the StabullCurve contract.
type StabullCurveParametersSetIterator struct {
	Event *StabullCurveParametersSet // Event containing the contract specifics and raw log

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
func (it *StabullCurveParametersSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StabullCurveParametersSet)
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
		it.Event = new(StabullCurveParametersSet)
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
func (it *StabullCurveParametersSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StabullCurveParametersSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StabullCurveParametersSet represents a ParametersSet event raised by the StabullCurve contract.
type StabullCurveParametersSet struct {
	Alpha   *big.Int
	Beta    *big.Int
	Delta   *big.Int
	Epsilon *big.Int
	Lambda  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterParametersSet is a free log retrieval operation binding the contract event 0xb399767364127d5a414f09f214fa5606358052b764894b1084ce5ef067c05a97.
//
// Solidity: event ParametersSet(uint256 alpha, uint256 beta, uint256 delta, uint256 epsilon, uint256 lambda)
func (_StabullCurve *StabullCurveFilterer) FilterParametersSet(opts *bind.FilterOpts) (*StabullCurveParametersSetIterator, error) {

	logs, sub, err := _StabullCurve.contract.FilterLogs(opts, "ParametersSet")
	if err != nil {
		return nil, err
	}
	return &StabullCurveParametersSetIterator{contract: _StabullCurve.contract, event: "ParametersSet", logs: logs, sub: sub}, nil
}

// WatchParametersSet is a free log subscription operation binding the contract event 0xb399767364127d5a414f09f214fa5606358052b764894b1084ce5ef067c05a97.
//
// Solidity: event ParametersSet(uint256 alpha, uint256 beta, uint256 delta, uint256 epsilon, uint256 lambda)
func (_StabullCurve *StabullCurveFilterer) WatchParametersSet(opts *bind.WatchOpts, sink chan<- *StabullCurveParametersSet) (event.Subscription, error) {

	logs, sub, err := _StabullCurve.contract.WatchLogs(opts, "ParametersSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StabullCurveParametersSet)
				if err := _StabullCurve.contract.UnpackLog(event, "ParametersSet", log); err != nil {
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

// ParseParametersSet is a log parse operation binding the contract event 0xb399767364127d5a414f09f214fa5606358052b764894b1084ce5ef067c05a97.
//
// Solidity: event ParametersSet(uint256 alpha, uint256 beta, uint256 delta, uint256 epsilon, uint256 lambda)
func (_StabullCurve *StabullCurveFilterer) ParseParametersSet(log types.Log) (*StabullCurveParametersSet, error) {
	event := new(StabullCurveParametersSet)
	if err := _StabullCurve.contract.UnpackLog(event, "ParametersSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StabullCurvePartitionRedeemedIterator is returned from FilterPartitionRedeemed and is used to iterate over the raw logs and unpacked data for PartitionRedeemed events raised by the StabullCurve contract.
type StabullCurvePartitionRedeemedIterator struct {
	Event *StabullCurvePartitionRedeemed // Event containing the contract specifics and raw log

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
func (it *StabullCurvePartitionRedeemedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StabullCurvePartitionRedeemed)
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
		it.Event = new(StabullCurvePartitionRedeemed)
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
func (it *StabullCurvePartitionRedeemedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StabullCurvePartitionRedeemedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StabullCurvePartitionRedeemed represents a PartitionRedeemed event raised by the StabullCurve contract.
type StabullCurvePartitionRedeemed struct {
	Token    common.Address
	Redeemer common.Address
	Value    *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterPartitionRedeemed is a free log retrieval operation binding the contract event 0x1489f6a87c252c0e2f0a337fa81b4b0cde740ea01af227d64242c606e6066082.
//
// Solidity: event PartitionRedeemed(address indexed token, address indexed redeemer, uint256 value)
func (_StabullCurve *StabullCurveFilterer) FilterPartitionRedeemed(opts *bind.FilterOpts, token []common.Address, redeemer []common.Address) (*StabullCurvePartitionRedeemedIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var redeemerRule []interface{}
	for _, redeemerItem := range redeemer {
		redeemerRule = append(redeemerRule, redeemerItem)
	}

	logs, sub, err := _StabullCurve.contract.FilterLogs(opts, "PartitionRedeemed", tokenRule, redeemerRule)
	if err != nil {
		return nil, err
	}
	return &StabullCurvePartitionRedeemedIterator{contract: _StabullCurve.contract, event: "PartitionRedeemed", logs: logs, sub: sub}, nil
}

// WatchPartitionRedeemed is a free log subscription operation binding the contract event 0x1489f6a87c252c0e2f0a337fa81b4b0cde740ea01af227d64242c606e6066082.
//
// Solidity: event PartitionRedeemed(address indexed token, address indexed redeemer, uint256 value)
func (_StabullCurve *StabullCurveFilterer) WatchPartitionRedeemed(opts *bind.WatchOpts, sink chan<- *StabullCurvePartitionRedeemed, token []common.Address, redeemer []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var redeemerRule []interface{}
	for _, redeemerItem := range redeemer {
		redeemerRule = append(redeemerRule, redeemerItem)
	}

	logs, sub, err := _StabullCurve.contract.WatchLogs(opts, "PartitionRedeemed", tokenRule, redeemerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StabullCurvePartitionRedeemed)
				if err := _StabullCurve.contract.UnpackLog(event, "PartitionRedeemed", log); err != nil {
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

// ParsePartitionRedeemed is a log parse operation binding the contract event 0x1489f6a87c252c0e2f0a337fa81b4b0cde740ea01af227d64242c606e6066082.
//
// Solidity: event PartitionRedeemed(address indexed token, address indexed redeemer, uint256 value)
func (_StabullCurve *StabullCurveFilterer) ParsePartitionRedeemed(log types.Log) (*StabullCurvePartitionRedeemed, error) {
	event := new(StabullCurvePartitionRedeemed)
	if err := _StabullCurve.contract.UnpackLog(event, "PartitionRedeemed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StabullCurveTradeIterator is returned from FilterTrade and is used to iterate over the raw logs and unpacked data for Trade events raised by the StabullCurve contract.
type StabullCurveTradeIterator struct {
	Event *StabullCurveTrade // Event containing the contract specifics and raw log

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
func (it *StabullCurveTradeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StabullCurveTrade)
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
		it.Event = new(StabullCurveTrade)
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
func (it *StabullCurveTradeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StabullCurveTradeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StabullCurveTrade represents a Trade event raised by the StabullCurve contract.
type StabullCurveTrade struct {
	Trader         common.Address
	Origin         common.Address
	Target         common.Address
	OriginAmount   *big.Int
	TargetAmount   *big.Int
	RawProtocolFee *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterTrade is a free log retrieval operation binding the contract event 0x887adc1b38cfb756ed025ea6acd9382fbd376ede6c34bc6fa738284b09275468.
//
// Solidity: event Trade(address indexed trader, address indexed origin, address indexed target, uint256 originAmount, uint256 targetAmount, int128 rawProtocolFee)
func (_StabullCurve *StabullCurveFilterer) FilterTrade(opts *bind.FilterOpts, trader []common.Address, origin []common.Address, target []common.Address) (*StabullCurveTradeIterator, error) {

	var traderRule []interface{}
	for _, traderItem := range trader {
		traderRule = append(traderRule, traderItem)
	}
	var originRule []interface{}
	for _, originItem := range origin {
		originRule = append(originRule, originItem)
	}
	var targetRule []interface{}
	for _, targetItem := range target {
		targetRule = append(targetRule, targetItem)
	}

	logs, sub, err := _StabullCurve.contract.FilterLogs(opts, "Trade", traderRule, originRule, targetRule)
	if err != nil {
		return nil, err
	}
	return &StabullCurveTradeIterator{contract: _StabullCurve.contract, event: "Trade", logs: logs, sub: sub}, nil
}

// WatchTrade is a free log subscription operation binding the contract event 0x887adc1b38cfb756ed025ea6acd9382fbd376ede6c34bc6fa738284b09275468.
//
// Solidity: event Trade(address indexed trader, address indexed origin, address indexed target, uint256 originAmount, uint256 targetAmount, int128 rawProtocolFee)
func (_StabullCurve *StabullCurveFilterer) WatchTrade(opts *bind.WatchOpts, sink chan<- *StabullCurveTrade, trader []common.Address, origin []common.Address, target []common.Address) (event.Subscription, error) {

	var traderRule []interface{}
	for _, traderItem := range trader {
		traderRule = append(traderRule, traderItem)
	}
	var originRule []interface{}
	for _, originItem := range origin {
		originRule = append(originRule, originItem)
	}
	var targetRule []interface{}
	for _, targetItem := range target {
		targetRule = append(targetRule, targetItem)
	}

	logs, sub, err := _StabullCurve.contract.WatchLogs(opts, "Trade", traderRule, originRule, targetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StabullCurveTrade)
				if err := _StabullCurve.contract.UnpackLog(event, "Trade", log); err != nil {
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

// ParseTrade is a log parse operation binding the contract event 0x887adc1b38cfb756ed025ea6acd9382fbd376ede6c34bc6fa738284b09275468.
//
// Solidity: event Trade(address indexed trader, address indexed origin, address indexed target, uint256 originAmount, uint256 targetAmount, int128 rawProtocolFee)
func (_StabullCurve *StabullCurveFilterer) ParseTrade(log types.Log) (*StabullCurveTrade, error) {
	event := new(StabullCurveTrade)
	if err := _StabullCurve.contract.UnpackLog(event, "Trade", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StabullCurveTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the StabullCurve contract.
type StabullCurveTransferIterator struct {
	Event *StabullCurveTransfer // Event containing the contract specifics and raw log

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
func (it *StabullCurveTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StabullCurveTransfer)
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
		it.Event = new(StabullCurveTransfer)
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
func (it *StabullCurveTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StabullCurveTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StabullCurveTransfer represents a Transfer event raised by the StabullCurve contract.
type StabullCurveTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_StabullCurve *StabullCurveFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*StabullCurveTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _StabullCurve.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &StabullCurveTransferIterator{contract: _StabullCurve.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_StabullCurve *StabullCurveFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *StabullCurveTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _StabullCurve.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StabullCurveTransfer)
				if err := _StabullCurve.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_StabullCurve *StabullCurveFilterer) ParseTransfer(log types.Log) (*StabullCurveTransfer, error) {
	event := new(StabullCurveTransfer)
	if err := _StabullCurve.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
