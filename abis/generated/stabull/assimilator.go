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

// StabullAssimilatorMetaData contains all meta data concerning the StabullAssimilator contract.
var StabullAssimilatorMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIOracle\",\"name\":\"_oracle\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_tokenDecimals\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_oracleDecimals\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"getRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int128\",\"name\":\"_amount\",\"type\":\"int128\"}],\"name\":\"intakeNumeraire\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount_\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_baseWeight\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_minBaseAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_maxBaseAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_quoteWeight\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_minQuoteAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_maxQuoteAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_addr\",\"type\":\"address\"},{\"internalType\":\"int128\",\"name\":\"_amount\",\"type\":\"int128\"}],\"name\":\"intakeNumeraireLPRatio\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount_\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"intakeRaw\",\"outputs\":[{\"internalType\":\"int128\",\"name\":\"amount_\",\"type\":\"int128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"intakeRawAndGetBalance\",\"outputs\":[{\"internalType\":\"int128\",\"name\":\"amount_\",\"type\":\"int128\"},{\"internalType\":\"int128\",\"name\":\"balance_\",\"type\":\"int128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"oracle\",\"outputs\":[{\"internalType\":\"contractIOracle\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"oracleDecimals\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_dst\",\"type\":\"address\"},{\"internalType\":\"int128\",\"name\":\"_amount\",\"type\":\"int128\"}],\"name\":\"outputNumeraire\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount_\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_dst\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"outputRaw\",\"outputs\":[{\"internalType\":\"int128\",\"name\":\"amount_\",\"type\":\"int128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_dst\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"outputRawAndGetBalance\",\"outputs\":[{\"internalType\":\"int128\",\"name\":\"amount_\",\"type\":\"int128\"},{\"internalType\":\"int128\",\"name\":\"balance_\",\"type\":\"int128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenDecimals\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int128\",\"name\":\"_amount\",\"type\":\"int128\"},{\"internalType\":\"address\",\"name\":\"_treasury\",\"type\":\"address\"}],\"name\":\"transferFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"usdc\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"viewNumeraireAmount\",\"outputs\":[{\"internalType\":\"int128\",\"name\":\"amount_\",\"type\":\"int128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_addr\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"viewNumeraireAmountAndBalance\",\"outputs\":[{\"internalType\":\"int128\",\"name\":\"amount_\",\"type\":\"int128\"},{\"internalType\":\"int128\",\"name\":\"balance_\",\"type\":\"int128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_addr\",\"type\":\"address\"}],\"name\":\"viewNumeraireBalance\",\"outputs\":[{\"internalType\":\"int128\",\"name\":\"balance_\",\"type\":\"int128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_baseWeight\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_quoteWeight\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_addr\",\"type\":\"address\"}],\"name\":\"viewNumeraireBalanceLPRatio\",\"outputs\":[{\"internalType\":\"int128\",\"name\":\"balance_\",\"type\":\"int128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int128\",\"name\":\"_amount\",\"type\":\"int128\"}],\"name\":\"viewRawAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount_\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_baseWeight\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_quoteWeight\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_addr\",\"type\":\"address\"},{\"internalType\":\"int128\",\"name\":\"_amount\",\"type\":\"int128\"}],\"name\":\"viewRawAmountLPRatio\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount_\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// StabullAssimilatorABI is the input ABI used to generate the binding from.
// Deprecated: Use StabullAssimilatorMetaData.ABI instead.
var StabullAssimilatorABI = StabullAssimilatorMetaData.ABI

// StabullAssimilator is an auto generated Go binding around an Ethereum contract.
type StabullAssimilator struct {
	StabullAssimilatorCaller     // Read-only binding to the contract
	StabullAssimilatorTransactor // Write-only binding to the contract
	StabullAssimilatorFilterer   // Log filterer for contract events
}

// StabullAssimilatorCaller is an auto generated read-only Go binding around an Ethereum contract.
type StabullAssimilatorCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StabullAssimilatorTransactor is an auto generated write-only Go binding around an Ethereum contract.
type StabullAssimilatorTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StabullAssimilatorFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type StabullAssimilatorFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StabullAssimilatorSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type StabullAssimilatorSession struct {
	Contract     *StabullAssimilator // Generic contract binding to set the session for
	CallOpts     bind.CallOpts       // Call options to use throughout this session
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// StabullAssimilatorCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type StabullAssimilatorCallerSession struct {
	Contract *StabullAssimilatorCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts             // Call options to use throughout this session
}

// StabullAssimilatorTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type StabullAssimilatorTransactorSession struct {
	Contract     *StabullAssimilatorTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts             // Transaction auth options to use throughout this session
}

// StabullAssimilatorRaw is an auto generated low-level Go binding around an Ethereum contract.
type StabullAssimilatorRaw struct {
	Contract *StabullAssimilator // Generic contract binding to access the raw methods on
}

// StabullAssimilatorCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type StabullAssimilatorCallerRaw struct {
	Contract *StabullAssimilatorCaller // Generic read-only contract binding to access the raw methods on
}

// StabullAssimilatorTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type StabullAssimilatorTransactorRaw struct {
	Contract *StabullAssimilatorTransactor // Generic write-only contract binding to access the raw methods on
}

// NewStabullAssimilator creates a new instance of StabullAssimilator, bound to a specific deployed contract.
func NewStabullAssimilator(address common.Address, backend bind.ContractBackend) (*StabullAssimilator, error) {
	contract, err := bindStabullAssimilator(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &StabullAssimilator{StabullAssimilatorCaller: StabullAssimilatorCaller{contract: contract}, StabullAssimilatorTransactor: StabullAssimilatorTransactor{contract: contract}, StabullAssimilatorFilterer: StabullAssimilatorFilterer{contract: contract}}, nil
}

// NewStabullAssimilatorCaller creates a new read-only instance of StabullAssimilator, bound to a specific deployed contract.
func NewStabullAssimilatorCaller(address common.Address, caller bind.ContractCaller) (*StabullAssimilatorCaller, error) {
	contract, err := bindStabullAssimilator(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &StabullAssimilatorCaller{contract: contract}, nil
}

// NewStabullAssimilatorTransactor creates a new write-only instance of StabullAssimilator, bound to a specific deployed contract.
func NewStabullAssimilatorTransactor(address common.Address, transactor bind.ContractTransactor) (*StabullAssimilatorTransactor, error) {
	contract, err := bindStabullAssimilator(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &StabullAssimilatorTransactor{contract: contract}, nil
}

// NewStabullAssimilatorFilterer creates a new log filterer instance of StabullAssimilator, bound to a specific deployed contract.
func NewStabullAssimilatorFilterer(address common.Address, filterer bind.ContractFilterer) (*StabullAssimilatorFilterer, error) {
	contract, err := bindStabullAssimilator(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &StabullAssimilatorFilterer{contract: contract}, nil
}

// bindStabullAssimilator binds a generic wrapper to an already deployed contract.
func bindStabullAssimilator(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := StabullAssimilatorMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_StabullAssimilator *StabullAssimilatorRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _StabullAssimilator.Contract.StabullAssimilatorCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_StabullAssimilator *StabullAssimilatorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StabullAssimilator.Contract.StabullAssimilatorTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_StabullAssimilator *StabullAssimilatorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _StabullAssimilator.Contract.StabullAssimilatorTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_StabullAssimilator *StabullAssimilatorCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _StabullAssimilator.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_StabullAssimilator *StabullAssimilatorTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StabullAssimilator.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_StabullAssimilator *StabullAssimilatorTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _StabullAssimilator.Contract.contract.Transact(opts, method, params...)
}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_StabullAssimilator *StabullAssimilatorCaller) GetRate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _StabullAssimilator.contract.Call(opts, &out, "getRate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_StabullAssimilator *StabullAssimilatorSession) GetRate() (*big.Int, error) {
	return _StabullAssimilator.Contract.GetRate(&_StabullAssimilator.CallOpts)
}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_StabullAssimilator *StabullAssimilatorCallerSession) GetRate() (*big.Int, error) {
	return _StabullAssimilator.Contract.GetRate(&_StabullAssimilator.CallOpts)
}

// Oracle is a free data retrieval call binding the contract method 0x7dc0d1d0.
//
// Solidity: function oracle() view returns(address)
func (_StabullAssimilator *StabullAssimilatorCaller) Oracle(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _StabullAssimilator.contract.Call(opts, &out, "oracle")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Oracle is a free data retrieval call binding the contract method 0x7dc0d1d0.
//
// Solidity: function oracle() view returns(address)
func (_StabullAssimilator *StabullAssimilatorSession) Oracle() (common.Address, error) {
	return _StabullAssimilator.Contract.Oracle(&_StabullAssimilator.CallOpts)
}

// Oracle is a free data retrieval call binding the contract method 0x7dc0d1d0.
//
// Solidity: function oracle() view returns(address)
func (_StabullAssimilator *StabullAssimilatorCallerSession) Oracle() (common.Address, error) {
	return _StabullAssimilator.Contract.Oracle(&_StabullAssimilator.CallOpts)
}

// OracleDecimals is a free data retrieval call binding the contract method 0xe68b52e7.
//
// Solidity: function oracleDecimals() view returns(uint256)
func (_StabullAssimilator *StabullAssimilatorCaller) OracleDecimals(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _StabullAssimilator.contract.Call(opts, &out, "oracleDecimals")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// OracleDecimals is a free data retrieval call binding the contract method 0xe68b52e7.
//
// Solidity: function oracleDecimals() view returns(uint256)
func (_StabullAssimilator *StabullAssimilatorSession) OracleDecimals() (*big.Int, error) {
	return _StabullAssimilator.Contract.OracleDecimals(&_StabullAssimilator.CallOpts)
}

// OracleDecimals is a free data retrieval call binding the contract method 0xe68b52e7.
//
// Solidity: function oracleDecimals() view returns(uint256)
func (_StabullAssimilator *StabullAssimilatorCallerSession) OracleDecimals() (*big.Int, error) {
	return _StabullAssimilator.Contract.OracleDecimals(&_StabullAssimilator.CallOpts)
}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_StabullAssimilator *StabullAssimilatorCaller) Token(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _StabullAssimilator.contract.Call(opts, &out, "token")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_StabullAssimilator *StabullAssimilatorSession) Token() (common.Address, error) {
	return _StabullAssimilator.Contract.Token(&_StabullAssimilator.CallOpts)
}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_StabullAssimilator *StabullAssimilatorCallerSession) Token() (common.Address, error) {
	return _StabullAssimilator.Contract.Token(&_StabullAssimilator.CallOpts)
}

// TokenDecimals is a free data retrieval call binding the contract method 0x3b97e856.
//
// Solidity: function tokenDecimals() view returns(uint256)
func (_StabullAssimilator *StabullAssimilatorCaller) TokenDecimals(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _StabullAssimilator.contract.Call(opts, &out, "tokenDecimals")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TokenDecimals is a free data retrieval call binding the contract method 0x3b97e856.
//
// Solidity: function tokenDecimals() view returns(uint256)
func (_StabullAssimilator *StabullAssimilatorSession) TokenDecimals() (*big.Int, error) {
	return _StabullAssimilator.Contract.TokenDecimals(&_StabullAssimilator.CallOpts)
}

// TokenDecimals is a free data retrieval call binding the contract method 0x3b97e856.
//
// Solidity: function tokenDecimals() view returns(uint256)
func (_StabullAssimilator *StabullAssimilatorCallerSession) TokenDecimals() (*big.Int, error) {
	return _StabullAssimilator.Contract.TokenDecimals(&_StabullAssimilator.CallOpts)
}

// Usdc is a free data retrieval call binding the contract method 0x3e413bee.
//
// Solidity: function usdc() view returns(address)
func (_StabullAssimilator *StabullAssimilatorCaller) Usdc(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _StabullAssimilator.contract.Call(opts, &out, "usdc")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Usdc is a free data retrieval call binding the contract method 0x3e413bee.
//
// Solidity: function usdc() view returns(address)
func (_StabullAssimilator *StabullAssimilatorSession) Usdc() (common.Address, error) {
	return _StabullAssimilator.Contract.Usdc(&_StabullAssimilator.CallOpts)
}

// Usdc is a free data retrieval call binding the contract method 0x3e413bee.
//
// Solidity: function usdc() view returns(address)
func (_StabullAssimilator *StabullAssimilatorCallerSession) Usdc() (common.Address, error) {
	return _StabullAssimilator.Contract.Usdc(&_StabullAssimilator.CallOpts)
}

// ViewNumeraireAmount is a free data retrieval call binding the contract method 0xf5e6c0ca.
//
// Solidity: function viewNumeraireAmount(uint256 _amount) view returns(int128 amount_)
func (_StabullAssimilator *StabullAssimilatorCaller) ViewNumeraireAmount(opts *bind.CallOpts, _amount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _StabullAssimilator.contract.Call(opts, &out, "viewNumeraireAmount", _amount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ViewNumeraireAmount is a free data retrieval call binding the contract method 0xf5e6c0ca.
//
// Solidity: function viewNumeraireAmount(uint256 _amount) view returns(int128 amount_)
func (_StabullAssimilator *StabullAssimilatorSession) ViewNumeraireAmount(_amount *big.Int) (*big.Int, error) {
	return _StabullAssimilator.Contract.ViewNumeraireAmount(&_StabullAssimilator.CallOpts, _amount)
}

// ViewNumeraireAmount is a free data retrieval call binding the contract method 0xf5e6c0ca.
//
// Solidity: function viewNumeraireAmount(uint256 _amount) view returns(int128 amount_)
func (_StabullAssimilator *StabullAssimilatorCallerSession) ViewNumeraireAmount(_amount *big.Int) (*big.Int, error) {
	return _StabullAssimilator.Contract.ViewNumeraireAmount(&_StabullAssimilator.CallOpts, _amount)
}

// ViewNumeraireAmountAndBalance is a free data retrieval call binding the contract method 0x1e9b2cba.
//
// Solidity: function viewNumeraireAmountAndBalance(address _addr, uint256 _amount) view returns(int128 amount_, int128 balance_)
func (_StabullAssimilator *StabullAssimilatorCaller) ViewNumeraireAmountAndBalance(opts *bind.CallOpts, _addr common.Address, _amount *big.Int) (struct {
	Amount  *big.Int
	Balance *big.Int
}, error) {
	var out []interface{}
	err := _StabullAssimilator.contract.Call(opts, &out, "viewNumeraireAmountAndBalance", _addr, _amount)

	outstruct := new(struct {
		Amount  *big.Int
		Balance *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Amount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Balance = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// ViewNumeraireAmountAndBalance is a free data retrieval call binding the contract method 0x1e9b2cba.
//
// Solidity: function viewNumeraireAmountAndBalance(address _addr, uint256 _amount) view returns(int128 amount_, int128 balance_)
func (_StabullAssimilator *StabullAssimilatorSession) ViewNumeraireAmountAndBalance(_addr common.Address, _amount *big.Int) (struct {
	Amount  *big.Int
	Balance *big.Int
}, error) {
	return _StabullAssimilator.Contract.ViewNumeraireAmountAndBalance(&_StabullAssimilator.CallOpts, _addr, _amount)
}

// ViewNumeraireAmountAndBalance is a free data retrieval call binding the contract method 0x1e9b2cba.
//
// Solidity: function viewNumeraireAmountAndBalance(address _addr, uint256 _amount) view returns(int128 amount_, int128 balance_)
func (_StabullAssimilator *StabullAssimilatorCallerSession) ViewNumeraireAmountAndBalance(_addr common.Address, _amount *big.Int) (struct {
	Amount  *big.Int
	Balance *big.Int
}, error) {
	return _StabullAssimilator.Contract.ViewNumeraireAmountAndBalance(&_StabullAssimilator.CallOpts, _addr, _amount)
}

// ViewNumeraireBalance is a free data retrieval call binding the contract method 0xac969a73.
//
// Solidity: function viewNumeraireBalance(address _addr) view returns(int128 balance_)
func (_StabullAssimilator *StabullAssimilatorCaller) ViewNumeraireBalance(opts *bind.CallOpts, _addr common.Address) (*big.Int, error) {
	var out []interface{}
	err := _StabullAssimilator.contract.Call(opts, &out, "viewNumeraireBalance", _addr)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ViewNumeraireBalance is a free data retrieval call binding the contract method 0xac969a73.
//
// Solidity: function viewNumeraireBalance(address _addr) view returns(int128 balance_)
func (_StabullAssimilator *StabullAssimilatorSession) ViewNumeraireBalance(_addr common.Address) (*big.Int, error) {
	return _StabullAssimilator.Contract.ViewNumeraireBalance(&_StabullAssimilator.CallOpts, _addr)
}

// ViewNumeraireBalance is a free data retrieval call binding the contract method 0xac969a73.
//
// Solidity: function viewNumeraireBalance(address _addr) view returns(int128 balance_)
func (_StabullAssimilator *StabullAssimilatorCallerSession) ViewNumeraireBalance(_addr common.Address) (*big.Int, error) {
	return _StabullAssimilator.Contract.ViewNumeraireBalance(&_StabullAssimilator.CallOpts, _addr)
}

// ViewNumeraireBalanceLPRatio is a free data retrieval call binding the contract method 0x05cf7bb4.
//
// Solidity: function viewNumeraireBalanceLPRatio(uint256 _baseWeight, uint256 _quoteWeight, address _addr) view returns(int128 balance_)
func (_StabullAssimilator *StabullAssimilatorCaller) ViewNumeraireBalanceLPRatio(opts *bind.CallOpts, _baseWeight *big.Int, _quoteWeight *big.Int, _addr common.Address) (*big.Int, error) {
	var out []interface{}
	err := _StabullAssimilator.contract.Call(opts, &out, "viewNumeraireBalanceLPRatio", _baseWeight, _quoteWeight, _addr)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ViewNumeraireBalanceLPRatio is a free data retrieval call binding the contract method 0x05cf7bb4.
//
// Solidity: function viewNumeraireBalanceLPRatio(uint256 _baseWeight, uint256 _quoteWeight, address _addr) view returns(int128 balance_)
func (_StabullAssimilator *StabullAssimilatorSession) ViewNumeraireBalanceLPRatio(_baseWeight *big.Int, _quoteWeight *big.Int, _addr common.Address) (*big.Int, error) {
	return _StabullAssimilator.Contract.ViewNumeraireBalanceLPRatio(&_StabullAssimilator.CallOpts, _baseWeight, _quoteWeight, _addr)
}

// ViewNumeraireBalanceLPRatio is a free data retrieval call binding the contract method 0x05cf7bb4.
//
// Solidity: function viewNumeraireBalanceLPRatio(uint256 _baseWeight, uint256 _quoteWeight, address _addr) view returns(int128 balance_)
func (_StabullAssimilator *StabullAssimilatorCallerSession) ViewNumeraireBalanceLPRatio(_baseWeight *big.Int, _quoteWeight *big.Int, _addr common.Address) (*big.Int, error) {
	return _StabullAssimilator.Contract.ViewNumeraireBalanceLPRatio(&_StabullAssimilator.CallOpts, _baseWeight, _quoteWeight, _addr)
}

// ViewRawAmount is a free data retrieval call binding the contract method 0x6b677a8f.
//
// Solidity: function viewRawAmount(int128 _amount) view returns(uint256 amount_)
func (_StabullAssimilator *StabullAssimilatorCaller) ViewRawAmount(opts *bind.CallOpts, _amount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _StabullAssimilator.contract.Call(opts, &out, "viewRawAmount", _amount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ViewRawAmount is a free data retrieval call binding the contract method 0x6b677a8f.
//
// Solidity: function viewRawAmount(int128 _amount) view returns(uint256 amount_)
func (_StabullAssimilator *StabullAssimilatorSession) ViewRawAmount(_amount *big.Int) (*big.Int, error) {
	return _StabullAssimilator.Contract.ViewRawAmount(&_StabullAssimilator.CallOpts, _amount)
}

// ViewRawAmount is a free data retrieval call binding the contract method 0x6b677a8f.
//
// Solidity: function viewRawAmount(int128 _amount) view returns(uint256 amount_)
func (_StabullAssimilator *StabullAssimilatorCallerSession) ViewRawAmount(_amount *big.Int) (*big.Int, error) {
	return _StabullAssimilator.Contract.ViewRawAmount(&_StabullAssimilator.CallOpts, _amount)
}

// ViewRawAmountLPRatio is a free data retrieval call binding the contract method 0x011847a0.
//
// Solidity: function viewRawAmountLPRatio(uint256 _baseWeight, uint256 _quoteWeight, address _addr, int128 _amount) view returns(uint256 amount_)
func (_StabullAssimilator *StabullAssimilatorCaller) ViewRawAmountLPRatio(opts *bind.CallOpts, _baseWeight *big.Int, _quoteWeight *big.Int, _addr common.Address, _amount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _StabullAssimilator.contract.Call(opts, &out, "viewRawAmountLPRatio", _baseWeight, _quoteWeight, _addr, _amount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ViewRawAmountLPRatio is a free data retrieval call binding the contract method 0x011847a0.
//
// Solidity: function viewRawAmountLPRatio(uint256 _baseWeight, uint256 _quoteWeight, address _addr, int128 _amount) view returns(uint256 amount_)
func (_StabullAssimilator *StabullAssimilatorSession) ViewRawAmountLPRatio(_baseWeight *big.Int, _quoteWeight *big.Int, _addr common.Address, _amount *big.Int) (*big.Int, error) {
	return _StabullAssimilator.Contract.ViewRawAmountLPRatio(&_StabullAssimilator.CallOpts, _baseWeight, _quoteWeight, _addr, _amount)
}

// ViewRawAmountLPRatio is a free data retrieval call binding the contract method 0x011847a0.
//
// Solidity: function viewRawAmountLPRatio(uint256 _baseWeight, uint256 _quoteWeight, address _addr, int128 _amount) view returns(uint256 amount_)
func (_StabullAssimilator *StabullAssimilatorCallerSession) ViewRawAmountLPRatio(_baseWeight *big.Int, _quoteWeight *big.Int, _addr common.Address, _amount *big.Int) (*big.Int, error) {
	return _StabullAssimilator.Contract.ViewRawAmountLPRatio(&_StabullAssimilator.CallOpts, _baseWeight, _quoteWeight, _addr, _amount)
}

// IntakeNumeraire is a paid mutator transaction binding the contract method 0x0271c3c8.
//
// Solidity: function intakeNumeraire(int128 _amount) returns(uint256 amount_)
func (_StabullAssimilator *StabullAssimilatorTransactor) IntakeNumeraire(opts *bind.TransactOpts, _amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.contract.Transact(opts, "intakeNumeraire", _amount)
}

// IntakeNumeraire is a paid mutator transaction binding the contract method 0x0271c3c8.
//
// Solidity: function intakeNumeraire(int128 _amount) returns(uint256 amount_)
func (_StabullAssimilator *StabullAssimilatorSession) IntakeNumeraire(_amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.Contract.IntakeNumeraire(&_StabullAssimilator.TransactOpts, _amount)
}

// IntakeNumeraire is a paid mutator transaction binding the contract method 0x0271c3c8.
//
// Solidity: function intakeNumeraire(int128 _amount) returns(uint256 amount_)
func (_StabullAssimilator *StabullAssimilatorTransactorSession) IntakeNumeraire(_amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.Contract.IntakeNumeraire(&_StabullAssimilator.TransactOpts, _amount)
}

// IntakeNumeraireLPRatio is a paid mutator transaction binding the contract method 0x52bf9245.
//
// Solidity: function intakeNumeraireLPRatio(uint256 _baseWeight, uint256 _minBaseAmount, uint256 _maxBaseAmount, uint256 _quoteWeight, uint256 _minQuoteAmount, uint256 _maxQuoteAmount, address _addr, int128 _amount) returns(uint256 amount_)
func (_StabullAssimilator *StabullAssimilatorTransactor) IntakeNumeraireLPRatio(opts *bind.TransactOpts, _baseWeight *big.Int, _minBaseAmount *big.Int, _maxBaseAmount *big.Int, _quoteWeight *big.Int, _minQuoteAmount *big.Int, _maxQuoteAmount *big.Int, _addr common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.contract.Transact(opts, "intakeNumeraireLPRatio", _baseWeight, _minBaseAmount, _maxBaseAmount, _quoteWeight, _minQuoteAmount, _maxQuoteAmount, _addr, _amount)
}

// IntakeNumeraireLPRatio is a paid mutator transaction binding the contract method 0x52bf9245.
//
// Solidity: function intakeNumeraireLPRatio(uint256 _baseWeight, uint256 _minBaseAmount, uint256 _maxBaseAmount, uint256 _quoteWeight, uint256 _minQuoteAmount, uint256 _maxQuoteAmount, address _addr, int128 _amount) returns(uint256 amount_)
func (_StabullAssimilator *StabullAssimilatorSession) IntakeNumeraireLPRatio(_baseWeight *big.Int, _minBaseAmount *big.Int, _maxBaseAmount *big.Int, _quoteWeight *big.Int, _minQuoteAmount *big.Int, _maxQuoteAmount *big.Int, _addr common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.Contract.IntakeNumeraireLPRatio(&_StabullAssimilator.TransactOpts, _baseWeight, _minBaseAmount, _maxBaseAmount, _quoteWeight, _minQuoteAmount, _maxQuoteAmount, _addr, _amount)
}

// IntakeNumeraireLPRatio is a paid mutator transaction binding the contract method 0x52bf9245.
//
// Solidity: function intakeNumeraireLPRatio(uint256 _baseWeight, uint256 _minBaseAmount, uint256 _maxBaseAmount, uint256 _quoteWeight, uint256 _minQuoteAmount, uint256 _maxQuoteAmount, address _addr, int128 _amount) returns(uint256 amount_)
func (_StabullAssimilator *StabullAssimilatorTransactorSession) IntakeNumeraireLPRatio(_baseWeight *big.Int, _minBaseAmount *big.Int, _maxBaseAmount *big.Int, _quoteWeight *big.Int, _minQuoteAmount *big.Int, _maxQuoteAmount *big.Int, _addr common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.Contract.IntakeNumeraireLPRatio(&_StabullAssimilator.TransactOpts, _baseWeight, _minBaseAmount, _maxBaseAmount, _quoteWeight, _minQuoteAmount, _maxQuoteAmount, _addr, _amount)
}

// IntakeRaw is a paid mutator transaction binding the contract method 0xfa00102a.
//
// Solidity: function intakeRaw(uint256 _amount) returns(int128 amount_)
func (_StabullAssimilator *StabullAssimilatorTransactor) IntakeRaw(opts *bind.TransactOpts, _amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.contract.Transact(opts, "intakeRaw", _amount)
}

// IntakeRaw is a paid mutator transaction binding the contract method 0xfa00102a.
//
// Solidity: function intakeRaw(uint256 _amount) returns(int128 amount_)
func (_StabullAssimilator *StabullAssimilatorSession) IntakeRaw(_amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.Contract.IntakeRaw(&_StabullAssimilator.TransactOpts, _amount)
}

// IntakeRaw is a paid mutator transaction binding the contract method 0xfa00102a.
//
// Solidity: function intakeRaw(uint256 _amount) returns(int128 amount_)
func (_StabullAssimilator *StabullAssimilatorTransactorSession) IntakeRaw(_amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.Contract.IntakeRaw(&_StabullAssimilator.TransactOpts, _amount)
}

// IntakeRawAndGetBalance is a paid mutator transaction binding the contract method 0x7f328ecc.
//
// Solidity: function intakeRawAndGetBalance(uint256 _amount) returns(int128 amount_, int128 balance_)
func (_StabullAssimilator *StabullAssimilatorTransactor) IntakeRawAndGetBalance(opts *bind.TransactOpts, _amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.contract.Transact(opts, "intakeRawAndGetBalance", _amount)
}

// IntakeRawAndGetBalance is a paid mutator transaction binding the contract method 0x7f328ecc.
//
// Solidity: function intakeRawAndGetBalance(uint256 _amount) returns(int128 amount_, int128 balance_)
func (_StabullAssimilator *StabullAssimilatorSession) IntakeRawAndGetBalance(_amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.Contract.IntakeRawAndGetBalance(&_StabullAssimilator.TransactOpts, _amount)
}

// IntakeRawAndGetBalance is a paid mutator transaction binding the contract method 0x7f328ecc.
//
// Solidity: function intakeRawAndGetBalance(uint256 _amount) returns(int128 amount_, int128 balance_)
func (_StabullAssimilator *StabullAssimilatorTransactorSession) IntakeRawAndGetBalance(_amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.Contract.IntakeRawAndGetBalance(&_StabullAssimilator.TransactOpts, _amount)
}

// OutputNumeraire is a paid mutator transaction binding the contract method 0x6fc39052.
//
// Solidity: function outputNumeraire(address _dst, int128 _amount) returns(uint256 amount_)
func (_StabullAssimilator *StabullAssimilatorTransactor) OutputNumeraire(opts *bind.TransactOpts, _dst common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.contract.Transact(opts, "outputNumeraire", _dst, _amount)
}

// OutputNumeraire is a paid mutator transaction binding the contract method 0x6fc39052.
//
// Solidity: function outputNumeraire(address _dst, int128 _amount) returns(uint256 amount_)
func (_StabullAssimilator *StabullAssimilatorSession) OutputNumeraire(_dst common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.Contract.OutputNumeraire(&_StabullAssimilator.TransactOpts, _dst, _amount)
}

// OutputNumeraire is a paid mutator transaction binding the contract method 0x6fc39052.
//
// Solidity: function outputNumeraire(address _dst, int128 _amount) returns(uint256 amount_)
func (_StabullAssimilator *StabullAssimilatorTransactorSession) OutputNumeraire(_dst common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.Contract.OutputNumeraire(&_StabullAssimilator.TransactOpts, _dst, _amount)
}

// OutputRaw is a paid mutator transaction binding the contract method 0xf09a3fc3.
//
// Solidity: function outputRaw(address _dst, uint256 _amount) returns(int128 amount_)
func (_StabullAssimilator *StabullAssimilatorTransactor) OutputRaw(opts *bind.TransactOpts, _dst common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.contract.Transact(opts, "outputRaw", _dst, _amount)
}

// OutputRaw is a paid mutator transaction binding the contract method 0xf09a3fc3.
//
// Solidity: function outputRaw(address _dst, uint256 _amount) returns(int128 amount_)
func (_StabullAssimilator *StabullAssimilatorSession) OutputRaw(_dst common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.Contract.OutputRaw(&_StabullAssimilator.TransactOpts, _dst, _amount)
}

// OutputRaw is a paid mutator transaction binding the contract method 0xf09a3fc3.
//
// Solidity: function outputRaw(address _dst, uint256 _amount) returns(int128 amount_)
func (_StabullAssimilator *StabullAssimilatorTransactorSession) OutputRaw(_dst common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.Contract.OutputRaw(&_StabullAssimilator.TransactOpts, _dst, _amount)
}

// OutputRawAndGetBalance is a paid mutator transaction binding the contract method 0x523bf257.
//
// Solidity: function outputRawAndGetBalance(address _dst, uint256 _amount) returns(int128 amount_, int128 balance_)
func (_StabullAssimilator *StabullAssimilatorTransactor) OutputRawAndGetBalance(opts *bind.TransactOpts, _dst common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.contract.Transact(opts, "outputRawAndGetBalance", _dst, _amount)
}

// OutputRawAndGetBalance is a paid mutator transaction binding the contract method 0x523bf257.
//
// Solidity: function outputRawAndGetBalance(address _dst, uint256 _amount) returns(int128 amount_, int128 balance_)
func (_StabullAssimilator *StabullAssimilatorSession) OutputRawAndGetBalance(_dst common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.Contract.OutputRawAndGetBalance(&_StabullAssimilator.TransactOpts, _dst, _amount)
}

// OutputRawAndGetBalance is a paid mutator transaction binding the contract method 0x523bf257.
//
// Solidity: function outputRawAndGetBalance(address _dst, uint256 _amount) returns(int128 amount_, int128 balance_)
func (_StabullAssimilator *StabullAssimilatorTransactorSession) OutputRawAndGetBalance(_dst common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _StabullAssimilator.Contract.OutputRawAndGetBalance(&_StabullAssimilator.TransactOpts, _dst, _amount)
}

// TransferFee is a paid mutator transaction binding the contract method 0x459d5a06.
//
// Solidity: function transferFee(int128 _amount, address _treasury) returns()
func (_StabullAssimilator *StabullAssimilatorTransactor) TransferFee(opts *bind.TransactOpts, _amount *big.Int, _treasury common.Address) (*types.Transaction, error) {
	return _StabullAssimilator.contract.Transact(opts, "transferFee", _amount, _treasury)
}

// TransferFee is a paid mutator transaction binding the contract method 0x459d5a06.
//
// Solidity: function transferFee(int128 _amount, address _treasury) returns()
func (_StabullAssimilator *StabullAssimilatorSession) TransferFee(_amount *big.Int, _treasury common.Address) (*types.Transaction, error) {
	return _StabullAssimilator.Contract.TransferFee(&_StabullAssimilator.TransactOpts, _amount, _treasury)
}

// TransferFee is a paid mutator transaction binding the contract method 0x459d5a06.
//
// Solidity: function transferFee(int128 _amount, address _treasury) returns()
func (_StabullAssimilator *StabullAssimilatorTransactorSession) TransferFee(_amount *big.Int, _treasury common.Address) (*types.Transaction, error) {
	return _StabullAssimilator.Contract.TransferFee(&_StabullAssimilator.TransactOpts, _amount, _treasury)
}
