// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package croc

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

// CrocSwapDexMetaData contains all meta data concerning the CrocSwapDex contract.
var CrocSwapDexMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"pool\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"isBid\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"pivotTime\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"feeMileage\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint160\",\"name\":\"commitEntropy\",\"type\":\"uint160\"}],\"name\":\"CrocKnockoutCross\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"acceptCrocDex\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"callpath\",\"type\":\"uint16\"},{\"internalType\":\"bytes\",\"name\":\"cmd\",\"type\":\"bytes\"},{\"internalType\":\"bool\",\"name\":\"sudo\",\"type\":\"bool\"}],\"name\":\"protocolCmd\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"slot\",\"type\":\"uint256\"}],\"name\":\"readSlot\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"data\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"base\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"quote\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"poolIdx\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"isBuy\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"inBaseQty\",\"type\":\"bool\"},{\"internalType\":\"uint128\",\"name\":\"qty\",\"type\":\"uint128\"},{\"internalType\":\"uint16\",\"name\":\"tip\",\"type\":\"uint16\"},{\"internalType\":\"uint128\",\"name\":\"limitPrice\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"minOut\",\"type\":\"uint128\"},{\"internalType\":\"uint8\",\"name\":\"reserveFlags\",\"type\":\"uint8\"}],\"name\":\"swap\",\"outputs\":[{\"internalType\":\"int128\",\"name\":\"baseQuote\",\"type\":\"int128\"},{\"internalType\":\"int128\",\"name\":\"quoteFlow\",\"type\":\"int128\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"callpath\",\"type\":\"uint16\"},{\"internalType\":\"bytes\",\"name\":\"cmd\",\"type\":\"bytes\"}],\"name\":\"userCmd\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"callpath\",\"type\":\"uint16\"},{\"internalType\":\"bytes\",\"name\":\"cmd\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"conds\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"relayerTip\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"}],\"name\":\"userCmdRelayer\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"output\",\"type\":\"bytes\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"callpath\",\"type\":\"uint16\"},{\"internalType\":\"bytes\",\"name\":\"cmd\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"client\",\"type\":\"address\"}],\"name\":\"userCmdRouter\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"payable\",\"type\":\"function\"}]",
}

// CrocSwapDexABI is the input ABI used to generate the binding from.
// Deprecated: Use CrocSwapDexMetaData.ABI instead.
var CrocSwapDexABI = CrocSwapDexMetaData.ABI

// CrocSwapDex is an auto generated Go binding around an Ethereum contract.
type CrocSwapDex struct {
	CrocSwapDexCaller     // Read-only binding to the contract
	CrocSwapDexTransactor // Write-only binding to the contract
	CrocSwapDexFilterer   // Log filterer for contract events
}

// CrocSwapDexCaller is an auto generated read-only Go binding around an Ethereum contract.
type CrocSwapDexCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CrocSwapDexTransactor is an auto generated write-only Go binding around an Ethereum contract.
type CrocSwapDexTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CrocSwapDexFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type CrocSwapDexFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CrocSwapDexSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type CrocSwapDexSession struct {
	Contract     *CrocSwapDex      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// CrocSwapDexCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type CrocSwapDexCallerSession struct {
	Contract *CrocSwapDexCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// CrocSwapDexTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type CrocSwapDexTransactorSession struct {
	Contract     *CrocSwapDexTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// CrocSwapDexRaw is an auto generated low-level Go binding around an Ethereum contract.
type CrocSwapDexRaw struct {
	Contract *CrocSwapDex // Generic contract binding to access the raw methods on
}

// CrocSwapDexCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type CrocSwapDexCallerRaw struct {
	Contract *CrocSwapDexCaller // Generic read-only contract binding to access the raw methods on
}

// CrocSwapDexTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type CrocSwapDexTransactorRaw struct {
	Contract *CrocSwapDexTransactor // Generic write-only contract binding to access the raw methods on
}

// NewCrocSwapDex creates a new instance of CrocSwapDex, bound to a specific deployed contract.
func NewCrocSwapDex(address common.Address, backend bind.ContractBackend) (*CrocSwapDex, error) {
	contract, err := bindCrocSwapDex(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &CrocSwapDex{CrocSwapDexCaller: CrocSwapDexCaller{contract: contract}, CrocSwapDexTransactor: CrocSwapDexTransactor{contract: contract}, CrocSwapDexFilterer: CrocSwapDexFilterer{contract: contract}}, nil
}

// NewCrocSwapDexCaller creates a new read-only instance of CrocSwapDex, bound to a specific deployed contract.
func NewCrocSwapDexCaller(address common.Address, caller bind.ContractCaller) (*CrocSwapDexCaller, error) {
	contract, err := bindCrocSwapDex(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &CrocSwapDexCaller{contract: contract}, nil
}

// NewCrocSwapDexTransactor creates a new write-only instance of CrocSwapDex, bound to a specific deployed contract.
func NewCrocSwapDexTransactor(address common.Address, transactor bind.ContractTransactor) (*CrocSwapDexTransactor, error) {
	contract, err := bindCrocSwapDex(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &CrocSwapDexTransactor{contract: contract}, nil
}

// NewCrocSwapDexFilterer creates a new log filterer instance of CrocSwapDex, bound to a specific deployed contract.
func NewCrocSwapDexFilterer(address common.Address, filterer bind.ContractFilterer) (*CrocSwapDexFilterer, error) {
	contract, err := bindCrocSwapDex(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &CrocSwapDexFilterer{contract: contract}, nil
}

// bindCrocSwapDex binds a generic wrapper to an already deployed contract.
func bindCrocSwapDex(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := CrocSwapDexMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CrocSwapDex *CrocSwapDexRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CrocSwapDex.Contract.CrocSwapDexCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CrocSwapDex *CrocSwapDexRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CrocSwapDex.Contract.CrocSwapDexTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CrocSwapDex *CrocSwapDexRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CrocSwapDex.Contract.CrocSwapDexTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CrocSwapDex *CrocSwapDexCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CrocSwapDex.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CrocSwapDex *CrocSwapDexTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CrocSwapDex.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CrocSwapDex *CrocSwapDexTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CrocSwapDex.Contract.contract.Transact(opts, method, params...)
}

// AcceptCrocDex is a free data retrieval call binding the contract method 0x7c519625.
//
// Solidity: function acceptCrocDex() pure returns(bool)
func (_CrocSwapDex *CrocSwapDexCaller) AcceptCrocDex(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _CrocSwapDex.contract.Call(opts, &out, "acceptCrocDex")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// AcceptCrocDex is a free data retrieval call binding the contract method 0x7c519625.
//
// Solidity: function acceptCrocDex() pure returns(bool)
func (_CrocSwapDex *CrocSwapDexSession) AcceptCrocDex() (bool, error) {
	return _CrocSwapDex.Contract.AcceptCrocDex(&_CrocSwapDex.CallOpts)
}

// AcceptCrocDex is a free data retrieval call binding the contract method 0x7c519625.
//
// Solidity: function acceptCrocDex() pure returns(bool)
func (_CrocSwapDex *CrocSwapDexCallerSession) AcceptCrocDex() (bool, error) {
	return _CrocSwapDex.Contract.AcceptCrocDex(&_CrocSwapDex.CallOpts)
}

// ReadSlot is a free data retrieval call binding the contract method 0x02ce8af3.
//
// Solidity: function readSlot(uint256 slot) view returns(uint256 data)
func (_CrocSwapDex *CrocSwapDexCaller) ReadSlot(opts *bind.CallOpts, slot *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _CrocSwapDex.contract.Call(opts, &out, "readSlot", slot)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ReadSlot is a free data retrieval call binding the contract method 0x02ce8af3.
//
// Solidity: function readSlot(uint256 slot) view returns(uint256 data)
func (_CrocSwapDex *CrocSwapDexSession) ReadSlot(slot *big.Int) (*big.Int, error) {
	return _CrocSwapDex.Contract.ReadSlot(&_CrocSwapDex.CallOpts, slot)
}

// ReadSlot is a free data retrieval call binding the contract method 0x02ce8af3.
//
// Solidity: function readSlot(uint256 slot) view returns(uint256 data)
func (_CrocSwapDex *CrocSwapDexCallerSession) ReadSlot(slot *big.Int) (*big.Int, error) {
	return _CrocSwapDex.Contract.ReadSlot(&_CrocSwapDex.CallOpts, slot)
}

// ProtocolCmd is a paid mutator transaction binding the contract method 0x13fd34f4.
//
// Solidity: function protocolCmd(uint16 callpath, bytes cmd, bool sudo) payable returns()
func (_CrocSwapDex *CrocSwapDexTransactor) ProtocolCmd(opts *bind.TransactOpts, callpath uint16, cmd []byte, sudo bool) (*types.Transaction, error) {
	return _CrocSwapDex.contract.Transact(opts, "protocolCmd", callpath, cmd, sudo)
}

// ProtocolCmd is a paid mutator transaction binding the contract method 0x13fd34f4.
//
// Solidity: function protocolCmd(uint16 callpath, bytes cmd, bool sudo) payable returns()
func (_CrocSwapDex *CrocSwapDexSession) ProtocolCmd(callpath uint16, cmd []byte, sudo bool) (*types.Transaction, error) {
	return _CrocSwapDex.Contract.ProtocolCmd(&_CrocSwapDex.TransactOpts, callpath, cmd, sudo)
}

// ProtocolCmd is a paid mutator transaction binding the contract method 0x13fd34f4.
//
// Solidity: function protocolCmd(uint16 callpath, bytes cmd, bool sudo) payable returns()
func (_CrocSwapDex *CrocSwapDexTransactorSession) ProtocolCmd(callpath uint16, cmd []byte, sudo bool) (*types.Transaction, error) {
	return _CrocSwapDex.Contract.ProtocolCmd(&_CrocSwapDex.TransactOpts, callpath, cmd, sudo)
}

// Swap is a paid mutator transaction binding the contract method 0x3d719cd9.
//
// Solidity: function swap(address base, address quote, uint256 poolIdx, bool isBuy, bool inBaseQty, uint128 qty, uint16 tip, uint128 limitPrice, uint128 minOut, uint8 reserveFlags) payable returns(int128 baseQuote, int128 quoteFlow)
func (_CrocSwapDex *CrocSwapDexTransactor) Swap(opts *bind.TransactOpts, base common.Address, quote common.Address, poolIdx *big.Int, isBuy bool, inBaseQty bool, qty *big.Int, tip uint16, limitPrice *big.Int, minOut *big.Int, reserveFlags uint8) (*types.Transaction, error) {
	return _CrocSwapDex.contract.Transact(opts, "swap", base, quote, poolIdx, isBuy, inBaseQty, qty, tip, limitPrice, minOut, reserveFlags)
}

// Swap is a paid mutator transaction binding the contract method 0x3d719cd9.
//
// Solidity: function swap(address base, address quote, uint256 poolIdx, bool isBuy, bool inBaseQty, uint128 qty, uint16 tip, uint128 limitPrice, uint128 minOut, uint8 reserveFlags) payable returns(int128 baseQuote, int128 quoteFlow)
func (_CrocSwapDex *CrocSwapDexSession) Swap(base common.Address, quote common.Address, poolIdx *big.Int, isBuy bool, inBaseQty bool, qty *big.Int, tip uint16, limitPrice *big.Int, minOut *big.Int, reserveFlags uint8) (*types.Transaction, error) {
	return _CrocSwapDex.Contract.Swap(&_CrocSwapDex.TransactOpts, base, quote, poolIdx, isBuy, inBaseQty, qty, tip, limitPrice, minOut, reserveFlags)
}

// Swap is a paid mutator transaction binding the contract method 0x3d719cd9.
//
// Solidity: function swap(address base, address quote, uint256 poolIdx, bool isBuy, bool inBaseQty, uint128 qty, uint16 tip, uint128 limitPrice, uint128 minOut, uint8 reserveFlags) payable returns(int128 baseQuote, int128 quoteFlow)
func (_CrocSwapDex *CrocSwapDexTransactorSession) Swap(base common.Address, quote common.Address, poolIdx *big.Int, isBuy bool, inBaseQty bool, qty *big.Int, tip uint16, limitPrice *big.Int, minOut *big.Int, reserveFlags uint8) (*types.Transaction, error) {
	return _CrocSwapDex.Contract.Swap(&_CrocSwapDex.TransactOpts, base, quote, poolIdx, isBuy, inBaseQty, qty, tip, limitPrice, minOut, reserveFlags)
}

// UserCmd is a paid mutator transaction binding the contract method 0xa15112f9.
//
// Solidity: function userCmd(uint16 callpath, bytes cmd) payable returns(bytes)
func (_CrocSwapDex *CrocSwapDexTransactor) UserCmd(opts *bind.TransactOpts, callpath uint16, cmd []byte) (*types.Transaction, error) {
	return _CrocSwapDex.contract.Transact(opts, "userCmd", callpath, cmd)
}

// UserCmd is a paid mutator transaction binding the contract method 0xa15112f9.
//
// Solidity: function userCmd(uint16 callpath, bytes cmd) payable returns(bytes)
func (_CrocSwapDex *CrocSwapDexSession) UserCmd(callpath uint16, cmd []byte) (*types.Transaction, error) {
	return _CrocSwapDex.Contract.UserCmd(&_CrocSwapDex.TransactOpts, callpath, cmd)
}

// UserCmd is a paid mutator transaction binding the contract method 0xa15112f9.
//
// Solidity: function userCmd(uint16 callpath, bytes cmd) payable returns(bytes)
func (_CrocSwapDex *CrocSwapDexTransactorSession) UserCmd(callpath uint16, cmd []byte) (*types.Transaction, error) {
	return _CrocSwapDex.Contract.UserCmd(&_CrocSwapDex.TransactOpts, callpath, cmd)
}

// UserCmdRelayer is a paid mutator transaction binding the contract method 0x08719070.
//
// Solidity: function userCmdRelayer(uint16 callpath, bytes cmd, bytes conds, bytes relayerTip, bytes signature) payable returns(bytes output)
func (_CrocSwapDex *CrocSwapDexTransactor) UserCmdRelayer(opts *bind.TransactOpts, callpath uint16, cmd []byte, conds []byte, relayerTip []byte, signature []byte) (*types.Transaction, error) {
	return _CrocSwapDex.contract.Transact(opts, "userCmdRelayer", callpath, cmd, conds, relayerTip, signature)
}

// UserCmdRelayer is a paid mutator transaction binding the contract method 0x08719070.
//
// Solidity: function userCmdRelayer(uint16 callpath, bytes cmd, bytes conds, bytes relayerTip, bytes signature) payable returns(bytes output)
func (_CrocSwapDex *CrocSwapDexSession) UserCmdRelayer(callpath uint16, cmd []byte, conds []byte, relayerTip []byte, signature []byte) (*types.Transaction, error) {
	return _CrocSwapDex.Contract.UserCmdRelayer(&_CrocSwapDex.TransactOpts, callpath, cmd, conds, relayerTip, signature)
}

// UserCmdRelayer is a paid mutator transaction binding the contract method 0x08719070.
//
// Solidity: function userCmdRelayer(uint16 callpath, bytes cmd, bytes conds, bytes relayerTip, bytes signature) payable returns(bytes output)
func (_CrocSwapDex *CrocSwapDexTransactorSession) UserCmdRelayer(callpath uint16, cmd []byte, conds []byte, relayerTip []byte, signature []byte) (*types.Transaction, error) {
	return _CrocSwapDex.Contract.UserCmdRelayer(&_CrocSwapDex.TransactOpts, callpath, cmd, conds, relayerTip, signature)
}

// UserCmdRouter is a paid mutator transaction binding the contract method 0x90b33ce5.
//
// Solidity: function userCmdRouter(uint16 callpath, bytes cmd, address client) payable returns(bytes)
func (_CrocSwapDex *CrocSwapDexTransactor) UserCmdRouter(opts *bind.TransactOpts, callpath uint16, cmd []byte, client common.Address) (*types.Transaction, error) {
	return _CrocSwapDex.contract.Transact(opts, "userCmdRouter", callpath, cmd, client)
}

// UserCmdRouter is a paid mutator transaction binding the contract method 0x90b33ce5.
//
// Solidity: function userCmdRouter(uint16 callpath, bytes cmd, address client) payable returns(bytes)
func (_CrocSwapDex *CrocSwapDexSession) UserCmdRouter(callpath uint16, cmd []byte, client common.Address) (*types.Transaction, error) {
	return _CrocSwapDex.Contract.UserCmdRouter(&_CrocSwapDex.TransactOpts, callpath, cmd, client)
}

// UserCmdRouter is a paid mutator transaction binding the contract method 0x90b33ce5.
//
// Solidity: function userCmdRouter(uint16 callpath, bytes cmd, address client) payable returns(bytes)
func (_CrocSwapDex *CrocSwapDexTransactorSession) UserCmdRouter(callpath uint16, cmd []byte, client common.Address) (*types.Transaction, error) {
	return _CrocSwapDex.Contract.UserCmdRouter(&_CrocSwapDex.TransactOpts, callpath, cmd, client)
}

// CrocSwapDexCrocKnockoutCrossIterator is returned from FilterCrocKnockoutCross and is used to iterate over the raw logs and unpacked data for CrocKnockoutCross events raised by the CrocSwapDex contract.
type CrocSwapDexCrocKnockoutCrossIterator struct {
	Event *CrocSwapDexCrocKnockoutCross // Event containing the contract specifics and raw log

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
func (it *CrocSwapDexCrocKnockoutCrossIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CrocSwapDexCrocKnockoutCross)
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
		it.Event = new(CrocSwapDexCrocKnockoutCross)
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
func (it *CrocSwapDexCrocKnockoutCrossIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CrocSwapDexCrocKnockoutCrossIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CrocSwapDexCrocKnockoutCross represents a CrocKnockoutCross event raised by the CrocSwapDex contract.
type CrocSwapDexCrocKnockoutCross struct {
	Pool          [32]byte
	Tick          *big.Int
	IsBid         bool
	PivotTime     uint32
	FeeMileage    uint64
	CommitEntropy *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterCrocKnockoutCross is a free log retrieval operation binding the contract event 0x78d4bacd92cc15fe8ee27d50b9be043e663f43f413418e9b478c034765931ec8.
//
// Solidity: event CrocKnockoutCross(bytes32 indexed pool, int24 indexed tick, bool isBid, uint32 pivotTime, uint64 feeMileage, uint160 commitEntropy)
func (_CrocSwapDex *CrocSwapDexFilterer) FilterCrocKnockoutCross(opts *bind.FilterOpts, pool [][32]byte, tick []*big.Int) (*CrocSwapDexCrocKnockoutCrossIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var tickRule []interface{}
	for _, tickItem := range tick {
		tickRule = append(tickRule, tickItem)
	}

	logs, sub, err := _CrocSwapDex.contract.FilterLogs(opts, "CrocKnockoutCross", poolRule, tickRule)
	if err != nil {
		return nil, err
	}
	return &CrocSwapDexCrocKnockoutCrossIterator{contract: _CrocSwapDex.contract, event: "CrocKnockoutCross", logs: logs, sub: sub}, nil
}

// WatchCrocKnockoutCross is a free log subscription operation binding the contract event 0x78d4bacd92cc15fe8ee27d50b9be043e663f43f413418e9b478c034765931ec8.
//
// Solidity: event CrocKnockoutCross(bytes32 indexed pool, int24 indexed tick, bool isBid, uint32 pivotTime, uint64 feeMileage, uint160 commitEntropy)
func (_CrocSwapDex *CrocSwapDexFilterer) WatchCrocKnockoutCross(opts *bind.WatchOpts, sink chan<- *CrocSwapDexCrocKnockoutCross, pool [][32]byte, tick []*big.Int) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var tickRule []interface{}
	for _, tickItem := range tick {
		tickRule = append(tickRule, tickItem)
	}

	logs, sub, err := _CrocSwapDex.contract.WatchLogs(opts, "CrocKnockoutCross", poolRule, tickRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CrocSwapDexCrocKnockoutCross)
				if err := _CrocSwapDex.contract.UnpackLog(event, "CrocKnockoutCross", log); err != nil {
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

// ParseCrocKnockoutCross is a log parse operation binding the contract event 0x78d4bacd92cc15fe8ee27d50b9be043e663f43f413418e9b478c034765931ec8.
//
// Solidity: event CrocKnockoutCross(bytes32 indexed pool, int24 indexed tick, bool isBid, uint32 pivotTime, uint64 feeMileage, uint160 commitEntropy)
func (_CrocSwapDex *CrocSwapDexFilterer) ParseCrocKnockoutCross(log types.Log) (*CrocSwapDexCrocKnockoutCross, error) {
	event := new(CrocSwapDexCrocKnockoutCross)
	if err := _CrocSwapDex.contract.UnpackLog(event, "CrocKnockoutCross", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
