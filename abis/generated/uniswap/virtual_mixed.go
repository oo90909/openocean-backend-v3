// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package uniswap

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

// BondingData is an auto generated low-level Go binding around an user-defined struct.
type BondingData struct {
	Token       common.Address
	Name        string
	Name0       string
	Ticker      string
	Supply      *big.Int
	Price       *big.Int
	MarketCap   *big.Int
	Liquidity   *big.Int
	Volume      *big.Int
	Volume24H   *big.Int
	PrevPrice   *big.Int
	LastUpdated *big.Int
}

// VirtualMixedMetaData contains all meta data concerning the VirtualMixed contract.
var VirtualMixedMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"buyTax\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"sellTax\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"}],\"name\":\"sell\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"}],\"name\":\"buy\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"tokenInfo\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"creator\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"pair\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"agentToken\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"ticker\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"supply\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"price\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"marketCap\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"volume\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"volume24H\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"prevPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lastUpdated\",\"type\":\"uint256\"}],\"internalType\":\"structBonding.Data\",\"name\":\"data\",\"type\":\"tuple\"},{\"internalType\":\"string\",\"name\":\"description\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"image\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"twitter\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"telegram\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"youtube\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"website\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"trading\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"tradingOnVirtualMixed\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reserve0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reserve1\",\"type\":\"uint256\"}],\"name\":\"Mint\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"agentToken\",\"type\":\"address\"}],\"name\":\"Graduated\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMin\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"buy\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMin\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"sell\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// VirtualMixedABI is the input ABI used to generate the binding from.
// Deprecated: Use VirtualMixedMetaData.ABI instead.
var VirtualMixedABI = VirtualMixedMetaData.ABI

// VirtualMixed is an auto generated Go binding around an Ethereum contract.
type VirtualMixed struct {
	VirtualMixedCaller     // Read-only binding to the contract
	VirtualMixedTransactor // Write-only binding to the contract
	VirtualMixedFilterer   // Log filterer for contract events
}

// VirtualMixedCaller is an auto generated read-only Go binding around an Ethereum contract.
type VirtualMixedCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtualMixedTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VirtualMixedTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtualMixedFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VirtualMixedFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtualMixedSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VirtualMixedSession struct {
	Contract     *VirtualMixed     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VirtualMixedCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VirtualMixedCallerSession struct {
	Contract *VirtualMixedCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// VirtualMixedTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VirtualMixedTransactorSession struct {
	Contract     *VirtualMixedTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// VirtualMixedRaw is an auto generated low-level Go binding around an Ethereum contract.
type VirtualMixedRaw struct {
	Contract *VirtualMixed // Generic contract binding to access the raw methods on
}

// VirtualMixedCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VirtualMixedCallerRaw struct {
	Contract *VirtualMixedCaller // Generic read-only contract binding to access the raw methods on
}

// VirtualMixedTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VirtualMixedTransactorRaw struct {
	Contract *VirtualMixedTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVirtualMixed creates a new instance of VirtualMixed, bound to a specific deployed contract.
func NewVirtualMixed(address common.Address, backend bind.ContractBackend) (*VirtualMixed, error) {
	contract, err := bindVirtualMixed(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VirtualMixed{VirtualMixedCaller: VirtualMixedCaller{contract: contract}, VirtualMixedTransactor: VirtualMixedTransactor{contract: contract}, VirtualMixedFilterer: VirtualMixedFilterer{contract: contract}}, nil
}

// NewVirtualMixedCaller creates a new read-only instance of VirtualMixed, bound to a specific deployed contract.
func NewVirtualMixedCaller(address common.Address, caller bind.ContractCaller) (*VirtualMixedCaller, error) {
	contract, err := bindVirtualMixed(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VirtualMixedCaller{contract: contract}, nil
}

// NewVirtualMixedTransactor creates a new write-only instance of VirtualMixed, bound to a specific deployed contract.
func NewVirtualMixedTransactor(address common.Address, transactor bind.ContractTransactor) (*VirtualMixedTransactor, error) {
	contract, err := bindVirtualMixed(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VirtualMixedTransactor{contract: contract}, nil
}

// NewVirtualMixedFilterer creates a new log filterer instance of VirtualMixed, bound to a specific deployed contract.
func NewVirtualMixedFilterer(address common.Address, filterer bind.ContractFilterer) (*VirtualMixedFilterer, error) {
	contract, err := bindVirtualMixed(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VirtualMixedFilterer{contract: contract}, nil
}

// bindVirtualMixed binds a generic wrapper to an already deployed contract.
func bindVirtualMixed(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VirtualMixedMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VirtualMixed *VirtualMixedRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VirtualMixed.Contract.VirtualMixedCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VirtualMixed *VirtualMixedRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtualMixed.Contract.VirtualMixedTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VirtualMixed *VirtualMixedRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VirtualMixed.Contract.VirtualMixedTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VirtualMixed *VirtualMixedCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VirtualMixed.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VirtualMixed *VirtualMixedTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtualMixed.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VirtualMixed *VirtualMixedTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VirtualMixed.Contract.contract.Transact(opts, method, params...)
}

// BuyTax is a free data retrieval call binding the contract method 0x4f7041a5.
//
// Solidity: function buyTax() view returns(uint256)
func (_VirtualMixed *VirtualMixedCaller) BuyTax(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtualMixed.contract.Call(opts, &out, "buyTax")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BuyTax is a free data retrieval call binding the contract method 0x4f7041a5.
//
// Solidity: function buyTax() view returns(uint256)
func (_VirtualMixed *VirtualMixedSession) BuyTax() (*big.Int, error) {
	return _VirtualMixed.Contract.BuyTax(&_VirtualMixed.CallOpts)
}

// BuyTax is a free data retrieval call binding the contract method 0x4f7041a5.
//
// Solidity: function buyTax() view returns(uint256)
func (_VirtualMixed *VirtualMixedCallerSession) BuyTax() (*big.Int, error) {
	return _VirtualMixed.Contract.BuyTax(&_VirtualMixed.CallOpts)
}

// SellTax is a free data retrieval call binding the contract method 0xcc1776d3.
//
// Solidity: function sellTax() view returns(uint256)
func (_VirtualMixed *VirtualMixedCaller) SellTax(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtualMixed.contract.Call(opts, &out, "sellTax")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SellTax is a free data retrieval call binding the contract method 0xcc1776d3.
//
// Solidity: function sellTax() view returns(uint256)
func (_VirtualMixed *VirtualMixedSession) SellTax() (*big.Int, error) {
	return _VirtualMixed.Contract.SellTax(&_VirtualMixed.CallOpts)
}

// SellTax is a free data retrieval call binding the contract method 0xcc1776d3.
//
// Solidity: function sellTax() view returns(uint256)
func (_VirtualMixed *VirtualMixedCallerSession) SellTax() (*big.Int, error) {
	return _VirtualMixed.Contract.SellTax(&_VirtualMixed.CallOpts)
}

// TokenInfo is a free data retrieval call binding the contract method 0xf5dab711.
//
// Solidity: function tokenInfo(address ) view returns(address creator, address token, address pair, address agentToken, (address,string,string,string,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256) data, string description, string image, string twitter, string telegram, string youtube, string website, bool trading, bool tradingOnUniswap)
func (_VirtualMixed *VirtualMixedCaller) TokenInfo(opts *bind.CallOpts, arg0 common.Address) (struct {
	Creator          common.Address
	Token            common.Address
	Pair             common.Address
	AgentToken       common.Address
	Data             BondingData
	Description      string
	Image            string
	Twitter          string
	Telegram         string
	Youtube          string
	Website          string
	Trading          bool
	TradingOnUniswap bool
}, error) {
	var out []interface{}
	err := _VirtualMixed.contract.Call(opts, &out, "tokenInfo", arg0)

	outstruct := new(struct {
		Creator          common.Address
		Token            common.Address
		Pair             common.Address
		AgentToken       common.Address
		Data             BondingData
		Description      string
		Image            string
		Twitter          string
		Telegram         string
		Youtube          string
		Website          string
		Trading          bool
		TradingOnUniswap bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Creator = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Token = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	outstruct.Pair = *abi.ConvertType(out[2], new(common.Address)).(*common.Address)
	outstruct.AgentToken = *abi.ConvertType(out[3], new(common.Address)).(*common.Address)
	outstruct.Data = *abi.ConvertType(out[4], new(BondingData)).(*BondingData)
	outstruct.Description = *abi.ConvertType(out[5], new(string)).(*string)
	outstruct.Image = *abi.ConvertType(out[6], new(string)).(*string)
	outstruct.Twitter = *abi.ConvertType(out[7], new(string)).(*string)
	outstruct.Telegram = *abi.ConvertType(out[8], new(string)).(*string)
	outstruct.Youtube = *abi.ConvertType(out[9], new(string)).(*string)
	outstruct.Website = *abi.ConvertType(out[10], new(string)).(*string)
	outstruct.Trading = *abi.ConvertType(out[11], new(bool)).(*bool)
	outstruct.TradingOnUniswap = *abi.ConvertType(out[12], new(bool)).(*bool)

	return *outstruct, err

}

// TokenInfo is a free data retrieval call binding the contract method 0xf5dab711.
//
// Solidity: function tokenInfo(address ) view returns(address creator, address token, address pair, address agentToken, (address,string,string,string,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256) data, string description, string image, string twitter, string telegram, string youtube, string website, bool trading, bool tradingOnUniswap)
func (_VirtualMixed *VirtualMixedSession) TokenInfo(arg0 common.Address) (struct {
	Creator          common.Address
	Token            common.Address
	Pair             common.Address
	AgentToken       common.Address
	Data             BondingData
	Description      string
	Image            string
	Twitter          string
	Telegram         string
	Youtube          string
	Website          string
	Trading          bool
	TradingOnUniswap bool
}, error) {
	return _VirtualMixed.Contract.TokenInfo(&_VirtualMixed.CallOpts, arg0)
}

// TokenInfo is a free data retrieval call binding the contract method 0xf5dab711.
//
// Solidity: function tokenInfo(address ) view returns(address creator, address token, address pair, address agentToken, (address,string,string,string,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256) data, string description, string image, string twitter, string telegram, string youtube, string website, bool trading, bool tradingOnUniswap)
func (_VirtualMixed *VirtualMixedCallerSession) TokenInfo(arg0 common.Address) (struct {
	Creator          common.Address
	Token            common.Address
	Pair             common.Address
	AgentToken       common.Address
	Data             BondingData
	Description      string
	Image            string
	Twitter          string
	Telegram         string
	Youtube          string
	Website          string
	Trading          bool
	TradingOnUniswap bool
}, error) {
	return _VirtualMixed.Contract.TokenInfo(&_VirtualMixed.CallOpts, arg0)
}

// Buy is a paid mutator transaction binding the contract method 0x7deb6025.
//
// Solidity: function buy(uint256 amountIn, address tokenAddress) payable returns(bool)
func (_VirtualMixed *VirtualMixedTransactor) Buy(opts *bind.TransactOpts, amountIn *big.Int, tokenAddress common.Address) (*types.Transaction, error) {
	return _VirtualMixed.contract.Transact(opts, "buy", amountIn, tokenAddress)
}

// Buy is a paid mutator transaction binding the contract method 0x7deb6025.
//
// Solidity: function buy(uint256 amountIn, address tokenAddress) payable returns(bool)
func (_VirtualMixed *VirtualMixedSession) Buy(amountIn *big.Int, tokenAddress common.Address) (*types.Transaction, error) {
	return _VirtualMixed.Contract.Buy(&_VirtualMixed.TransactOpts, amountIn, tokenAddress)
}

// Buy is a paid mutator transaction binding the contract method 0x7deb6025.
//
// Solidity: function buy(uint256 amountIn, address tokenAddress) payable returns(bool)
func (_VirtualMixed *VirtualMixedTransactorSession) Buy(amountIn *big.Int, tokenAddress common.Address) (*types.Transaction, error) {
	return _VirtualMixed.Contract.Buy(&_VirtualMixed.TransactOpts, amountIn, tokenAddress)
}

// Buy0 is a paid mutator transaction binding the contract method 0x706910ff.
//
// Solidity: function buy(uint256 amountIn, address tokenAddress, uint256 amountOutMin, uint256 deadline) payable returns(bool)
func (_VirtualMixed *VirtualMixedTransactor) Buy0(opts *bind.TransactOpts, amountIn *big.Int, tokenAddress common.Address, amountOutMin *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _VirtualMixed.contract.Transact(opts, "buy0", amountIn, tokenAddress, amountOutMin, deadline)
}

// Buy0 is a paid mutator transaction binding the contract method 0x706910ff.
//
// Solidity: function buy(uint256 amountIn, address tokenAddress, uint256 amountOutMin, uint256 deadline) payable returns(bool)
func (_VirtualMixed *VirtualMixedSession) Buy0(amountIn *big.Int, tokenAddress common.Address, amountOutMin *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _VirtualMixed.Contract.Buy0(&_VirtualMixed.TransactOpts, amountIn, tokenAddress, amountOutMin, deadline)
}

// Buy0 is a paid mutator transaction binding the contract method 0x706910ff.
//
// Solidity: function buy(uint256 amountIn, address tokenAddress, uint256 amountOutMin, uint256 deadline) payable returns(bool)
func (_VirtualMixed *VirtualMixedTransactorSession) Buy0(amountIn *big.Int, tokenAddress common.Address, amountOutMin *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _VirtualMixed.Contract.Buy0(&_VirtualMixed.TransactOpts, amountIn, tokenAddress, amountOutMin, deadline)
}

// Sell is a paid mutator transaction binding the contract method 0x4189a68e.
//
// Solidity: function sell(uint256 amountIn, address tokenAddress) returns(bool)
func (_VirtualMixed *VirtualMixedTransactor) Sell(opts *bind.TransactOpts, amountIn *big.Int, tokenAddress common.Address) (*types.Transaction, error) {
	return _VirtualMixed.contract.Transact(opts, "sell", amountIn, tokenAddress)
}

// Sell is a paid mutator transaction binding the contract method 0x4189a68e.
//
// Solidity: function sell(uint256 amountIn, address tokenAddress) returns(bool)
func (_VirtualMixed *VirtualMixedSession) Sell(amountIn *big.Int, tokenAddress common.Address) (*types.Transaction, error) {
	return _VirtualMixed.Contract.Sell(&_VirtualMixed.TransactOpts, amountIn, tokenAddress)
}

// Sell is a paid mutator transaction binding the contract method 0x4189a68e.
//
// Solidity: function sell(uint256 amountIn, address tokenAddress) returns(bool)
func (_VirtualMixed *VirtualMixedTransactorSession) Sell(amountIn *big.Int, tokenAddress common.Address) (*types.Transaction, error) {
	return _VirtualMixed.Contract.Sell(&_VirtualMixed.TransactOpts, amountIn, tokenAddress)
}

// Sell0 is a paid mutator transaction binding the contract method 0xb233e056.
//
// Solidity: function sell(uint256 amountIn, address tokenAddress, uint256 amountOutMin, uint256 deadline) returns(bool)
func (_VirtualMixed *VirtualMixedTransactor) Sell0(opts *bind.TransactOpts, amountIn *big.Int, tokenAddress common.Address, amountOutMin *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _VirtualMixed.contract.Transact(opts, "sell0", amountIn, tokenAddress, amountOutMin, deadline)
}

// Sell0 is a paid mutator transaction binding the contract method 0xb233e056.
//
// Solidity: function sell(uint256 amountIn, address tokenAddress, uint256 amountOutMin, uint256 deadline) returns(bool)
func (_VirtualMixed *VirtualMixedSession) Sell0(amountIn *big.Int, tokenAddress common.Address, amountOutMin *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _VirtualMixed.Contract.Sell0(&_VirtualMixed.TransactOpts, amountIn, tokenAddress, amountOutMin, deadline)
}

// Sell0 is a paid mutator transaction binding the contract method 0xb233e056.
//
// Solidity: function sell(uint256 amountIn, address tokenAddress, uint256 amountOutMin, uint256 deadline) returns(bool)
func (_VirtualMixed *VirtualMixedTransactorSession) Sell0(amountIn *big.Int, tokenAddress common.Address, amountOutMin *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _VirtualMixed.Contract.Sell0(&_VirtualMixed.TransactOpts, amountIn, tokenAddress, amountOutMin, deadline)
}

// VirtualMixedGraduatedIterator is returned from FilterGraduated and is used to iterate over the raw logs and unpacked data for Graduated events raised by the VirtualMixed contract.
type VirtualMixedGraduatedIterator struct {
	Event *VirtualMixedGraduated // Event containing the contract specifics and raw log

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
func (it *VirtualMixedGraduatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualMixedGraduated)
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
		it.Event = new(VirtualMixedGraduated)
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
func (it *VirtualMixedGraduatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualMixedGraduatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualMixedGraduated represents a Graduated event raised by the VirtualMixed contract.
type VirtualMixedGraduated struct {
	Token      common.Address
	AgentToken common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterGraduated is a free log retrieval operation binding the contract event 0x381d54fa425631e6266af114239150fae1d5db67bb65b4fa9ecc65013107e07e.
//
// Solidity: event Graduated(address indexed token, address agentToken)
func (_VirtualMixed *VirtualMixedFilterer) FilterGraduated(opts *bind.FilterOpts, token []common.Address) (*VirtualMixedGraduatedIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _VirtualMixed.contract.FilterLogs(opts, "Graduated", tokenRule)
	if err != nil {
		return nil, err
	}
	return &VirtualMixedGraduatedIterator{contract: _VirtualMixed.contract, event: "Graduated", logs: logs, sub: sub}, nil
}

// WatchGraduated is a free log subscription operation binding the contract event 0x381d54fa425631e6266af114239150fae1d5db67bb65b4fa9ecc65013107e07e.
//
// Solidity: event Graduated(address indexed token, address agentToken)
func (_VirtualMixed *VirtualMixedFilterer) WatchGraduated(opts *bind.WatchOpts, sink chan<- *VirtualMixedGraduated, token []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _VirtualMixed.contract.WatchLogs(opts, "Graduated", tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualMixedGraduated)
				if err := _VirtualMixed.contract.UnpackLog(event, "Graduated", log); err != nil {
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

// ParseGraduated is a log parse operation binding the contract event 0x381d54fa425631e6266af114239150fae1d5db67bb65b4fa9ecc65013107e07e.
//
// Solidity: event Graduated(address indexed token, address agentToken)
func (_VirtualMixed *VirtualMixedFilterer) ParseGraduated(log types.Log) (*VirtualMixedGraduated, error) {
	event := new(VirtualMixedGraduated)
	if err := _VirtualMixed.contract.UnpackLog(event, "Graduated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualMixedMintIterator is returned from FilterMint and is used to iterate over the raw logs and unpacked data for Mint events raised by the VirtualMixed contract.
type VirtualMixedMintIterator struct {
	Event *VirtualMixedMint // Event containing the contract specifics and raw log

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
func (it *VirtualMixedMintIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualMixedMint)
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
		it.Event = new(VirtualMixedMint)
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
func (it *VirtualMixedMintIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualMixedMintIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualMixedMint represents a Mint event raised by the VirtualMixed contract.
type VirtualMixedMint struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterMint is a free log retrieval operation binding the contract event 0xcc9c58b575eabd3f6a1ee653e91fcea3ff546867ffc3782a3bbca1f9b6dbb8df.
//
// Solidity: event Mint(uint256 reserve0, uint256 reserve1)
func (_VirtualMixed *VirtualMixedFilterer) FilterMint(opts *bind.FilterOpts) (*VirtualMixedMintIterator, error) {

	logs, sub, err := _VirtualMixed.contract.FilterLogs(opts, "Mint")
	if err != nil {
		return nil, err
	}
	return &VirtualMixedMintIterator{contract: _VirtualMixed.contract, event: "Mint", logs: logs, sub: sub}, nil
}

// WatchMint is a free log subscription operation binding the contract event 0xcc9c58b575eabd3f6a1ee653e91fcea3ff546867ffc3782a3bbca1f9b6dbb8df.
//
// Solidity: event Mint(uint256 reserve0, uint256 reserve1)
func (_VirtualMixed *VirtualMixedFilterer) WatchMint(opts *bind.WatchOpts, sink chan<- *VirtualMixedMint) (event.Subscription, error) {

	logs, sub, err := _VirtualMixed.contract.WatchLogs(opts, "Mint")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualMixedMint)
				if err := _VirtualMixed.contract.UnpackLog(event, "Mint", log); err != nil {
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

// ParseMint is a log parse operation binding the contract event 0xcc9c58b575eabd3f6a1ee653e91fcea3ff546867ffc3782a3bbca1f9b6dbb8df.
//
// Solidity: event Mint(uint256 reserve0, uint256 reserve1)
func (_VirtualMixed *VirtualMixedFilterer) ParseMint(log types.Log) (*VirtualMixedMint, error) {
	event := new(VirtualMixedMint)
	if err := _VirtualMixed.contract.UnpackLog(event, "Mint", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
