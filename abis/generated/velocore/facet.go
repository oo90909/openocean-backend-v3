// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package velocore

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

// VelocoreOperation is an auto generated low-level Go binding around an user-defined struct.
type VelocoreOperation struct {
	PoolId            [32]byte
	TokenInformations [][32]byte
	Data              []byte
}

// VelocoreFacetMetaData contains all meta data concerning the VelocoreFacet contract.
var VelocoreFacetMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIVC\",\"name\":\"vc_\",\"type\":\"address\"},{\"internalType\":\"Token\",\"name\":\"ballot_\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIGauge\",\"name\":\"gauge\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIBribe\",\"name\":\"bribe\",\"type\":\"address\"}],\"name\":\"BribeAttached\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIGauge\",\"name\":\"gauge\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIBribe\",\"name\":\"bribe\",\"type\":\"address\"}],\"name\":\"BribeKilled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIConverter\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"Token[]\",\"name\":\"tokenRef\",\"type\":\"bytes32[]\"},{\"indexed\":false,\"internalType\":\"int128[]\",\"name\":\"delta\",\"type\":\"int128[]\"}],\"name\":\"Convert\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes4\",\"name\":\"sig\",\"type\":\"bytes4\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"implementaion\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"viewer\",\"type\":\"bool\"}],\"name\":\"FunctionChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIGauge\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"Token[]\",\"name\":\"tokenRef\",\"type\":\"bytes32[]\"},{\"indexed\":false,\"internalType\":\"int128[]\",\"name\":\"delta\",\"type\":\"int128[]\"}],\"name\":\"Gauge\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIGauge\",\"name\":\"gauge\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"killed\",\"type\":\"bool\"}],\"name\":\"GaugeKilled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractISwap\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"Token[]\",\"name\":\"tokenRef\",\"type\":\"bytes32[]\"},{\"indexed\":false,\"internalType\":\"int128[]\",\"name\":\"delta\",\"type\":\"int128[]\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"Token[]\",\"name\":\"tokenRef\",\"type\":\"bytes32[]\"},{\"indexed\":false,\"internalType\":\"int128[]\",\"name\":\"delta\",\"type\":\"int128[]\"}],\"name\":\"UserBalance\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIGauge\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"voteDelta\",\"type\":\"int256\"}],\"name\":\"Vote\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"contractIGauge\",\"name\":\"gauge\",\"type\":\"address\"},{\"internalType\":\"contractIBribe\",\"name\":\"bribe\",\"type\":\"address\"}],\"name\":\"attachBribe\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"emissionToken\",\"outputs\":[{\"internalType\":\"Token\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Token[]\",\"name\":\"tokenRef\",\"type\":\"bytes32[]\"},{\"internalType\":\"int128[]\",\"name\":\"deposit\",\"type\":\"int128[]\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32[]\",\"name\":\"tokenInformations\",\"type\":\"bytes32[]\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"internalType\":\"structVelocoreOperation[]\",\"name\":\"ops\",\"type\":\"tuple[]\"}],\"name\":\"execute\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"bribeIndex\",\"type\":\"uint256\"},{\"internalType\":\"Token[]\",\"name\":\"tokenRef\",\"type\":\"bytes32[]\"},{\"internalType\":\"int128[]\",\"name\":\"cumDelta\",\"type\":\"int128[]\"},{\"internalType\":\"contractIGauge\",\"name\":\"gauge\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"elapsed\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"}],\"name\":\"extort\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"initializeFacet\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIGauge\",\"name\":\"gauge\",\"type\":\"address\"},{\"internalType\":\"contractIBribe\",\"name\":\"bribe\",\"type\":\"address\"}],\"name\":\"killBribe\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIGauge\",\"name\":\"gauge\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"kill\",\"type\":\"bool\"}],\"name\":\"killGauge\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"tok\",\"type\":\"bytes32\"},{\"internalType\":\"uint128\",\"name\":\"gaugeAmount\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"poolAmount\",\"type\":\"uint128\"}],\"name\":\"notifyInitialSupply\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"internalType\":\"Token[]\",\"name\":\"tokenRef\",\"type\":\"bytes32[]\"},{\"internalType\":\"int128[]\",\"name\":\"deposit\",\"type\":\"int128[]\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32[]\",\"name\":\"tokenInformations\",\"type\":\"bytes32[]\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"internalType\":\"structVelocoreOperation[]\",\"name\":\"ops\",\"type\":\"tuple[]\"}],\"name\":\"query\",\"outputs\":[{\"internalType\":\"int128[]\",\"name\":\"\",\"type\":\"int128[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// VelocoreFacetABI is the input ABI used to generate the binding from.
// Deprecated: Use VelocoreFacetMetaData.ABI instead.
var VelocoreFacetABI = VelocoreFacetMetaData.ABI

// VelocoreFacet is an auto generated Go binding around an Ethereum contract.
type VelocoreFacet struct {
	VelocoreFacetCaller     // Read-only binding to the contract
	VelocoreFacetTransactor // Write-only binding to the contract
	VelocoreFacetFilterer   // Log filterer for contract events
}

// VelocoreFacetCaller is an auto generated read-only Go binding around an Ethereum contract.
type VelocoreFacetCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VelocoreFacetTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VelocoreFacetTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VelocoreFacetFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VelocoreFacetFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VelocoreFacetSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VelocoreFacetSession struct {
	Contract     *VelocoreFacet    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VelocoreFacetCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VelocoreFacetCallerSession struct {
	Contract *VelocoreFacetCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// VelocoreFacetTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VelocoreFacetTransactorSession struct {
	Contract     *VelocoreFacetTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// VelocoreFacetRaw is an auto generated low-level Go binding around an Ethereum contract.
type VelocoreFacetRaw struct {
	Contract *VelocoreFacet // Generic contract binding to access the raw methods on
}

// VelocoreFacetCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VelocoreFacetCallerRaw struct {
	Contract *VelocoreFacetCaller // Generic read-only contract binding to access the raw methods on
}

// VelocoreFacetTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VelocoreFacetTransactorRaw struct {
	Contract *VelocoreFacetTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVelocoreFacet creates a new instance of VelocoreFacet, bound to a specific deployed contract.
func NewVelocoreFacet(address common.Address, backend bind.ContractBackend) (*VelocoreFacet, error) {
	contract, err := bindVelocoreFacet(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VelocoreFacet{VelocoreFacetCaller: VelocoreFacetCaller{contract: contract}, VelocoreFacetTransactor: VelocoreFacetTransactor{contract: contract}, VelocoreFacetFilterer: VelocoreFacetFilterer{contract: contract}}, nil
}

// NewVelocoreFacetCaller creates a new read-only instance of VelocoreFacet, bound to a specific deployed contract.
func NewVelocoreFacetCaller(address common.Address, caller bind.ContractCaller) (*VelocoreFacetCaller, error) {
	contract, err := bindVelocoreFacet(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VelocoreFacetCaller{contract: contract}, nil
}

// NewVelocoreFacetTransactor creates a new write-only instance of VelocoreFacet, bound to a specific deployed contract.
func NewVelocoreFacetTransactor(address common.Address, transactor bind.ContractTransactor) (*VelocoreFacetTransactor, error) {
	contract, err := bindVelocoreFacet(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VelocoreFacetTransactor{contract: contract}, nil
}

// NewVelocoreFacetFilterer creates a new log filterer instance of VelocoreFacet, bound to a specific deployed contract.
func NewVelocoreFacetFilterer(address common.Address, filterer bind.ContractFilterer) (*VelocoreFacetFilterer, error) {
	contract, err := bindVelocoreFacet(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VelocoreFacetFilterer{contract: contract}, nil
}

// bindVelocoreFacet binds a generic wrapper to an already deployed contract.
func bindVelocoreFacet(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VelocoreFacetMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VelocoreFacet *VelocoreFacetRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VelocoreFacet.Contract.VelocoreFacetCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VelocoreFacet *VelocoreFacetRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VelocoreFacet.Contract.VelocoreFacetTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VelocoreFacet *VelocoreFacetRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VelocoreFacet.Contract.VelocoreFacetTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VelocoreFacet *VelocoreFacetCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VelocoreFacet.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VelocoreFacet *VelocoreFacetTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VelocoreFacet.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VelocoreFacet *VelocoreFacetTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VelocoreFacet.Contract.contract.Transact(opts, method, params...)
}

// EmissionToken is a free data retrieval call binding the contract method 0xe2099438.
//
// Solidity: function emissionToken() view returns(bytes32)
func (_VelocoreFacet *VelocoreFacetCaller) EmissionToken(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _VelocoreFacet.contract.Call(opts, &out, "emissionToken")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// EmissionToken is a free data retrieval call binding the contract method 0xe2099438.
//
// Solidity: function emissionToken() view returns(bytes32)
func (_VelocoreFacet *VelocoreFacetSession) EmissionToken() ([32]byte, error) {
	return _VelocoreFacet.Contract.EmissionToken(&_VelocoreFacet.CallOpts)
}

// EmissionToken is a free data retrieval call binding the contract method 0xe2099438.
//
// Solidity: function emissionToken() view returns(bytes32)
func (_VelocoreFacet *VelocoreFacetCallerSession) EmissionToken() ([32]byte, error) {
	return _VelocoreFacet.Contract.EmissionToken(&_VelocoreFacet.CallOpts)
}

// AttachBribe is a paid mutator transaction binding the contract method 0xd0f99b14.
//
// Solidity: function attachBribe(address gauge, address bribe) returns()
func (_VelocoreFacet *VelocoreFacetTransactor) AttachBribe(opts *bind.TransactOpts, gauge common.Address, bribe common.Address) (*types.Transaction, error) {
	return _VelocoreFacet.contract.Transact(opts, "attachBribe", gauge, bribe)
}

// AttachBribe is a paid mutator transaction binding the contract method 0xd0f99b14.
//
// Solidity: function attachBribe(address gauge, address bribe) returns()
func (_VelocoreFacet *VelocoreFacetSession) AttachBribe(gauge common.Address, bribe common.Address) (*types.Transaction, error) {
	return _VelocoreFacet.Contract.AttachBribe(&_VelocoreFacet.TransactOpts, gauge, bribe)
}

// AttachBribe is a paid mutator transaction binding the contract method 0xd0f99b14.
//
// Solidity: function attachBribe(address gauge, address bribe) returns()
func (_VelocoreFacet *VelocoreFacetTransactorSession) AttachBribe(gauge common.Address, bribe common.Address) (*types.Transaction, error) {
	return _VelocoreFacet.Contract.AttachBribe(&_VelocoreFacet.TransactOpts, gauge, bribe)
}

// Execute is a paid mutator transaction binding the contract method 0xd3115a8a.
//
// Solidity: function execute(bytes32[] tokenRef, int128[] deposit, (bytes32,bytes32[],bytes)[] ops) payable returns()
func (_VelocoreFacet *VelocoreFacetTransactor) Execute(opts *bind.TransactOpts, tokenRef [][32]byte, deposit []*big.Int, ops []VelocoreOperation) (*types.Transaction, error) {
	return _VelocoreFacet.contract.Transact(opts, "execute", tokenRef, deposit, ops)
}

// Execute is a paid mutator transaction binding the contract method 0xd3115a8a.
//
// Solidity: function execute(bytes32[] tokenRef, int128[] deposit, (bytes32,bytes32[],bytes)[] ops) payable returns()
func (_VelocoreFacet *VelocoreFacetSession) Execute(tokenRef [][32]byte, deposit []*big.Int, ops []VelocoreOperation) (*types.Transaction, error) {
	return _VelocoreFacet.Contract.Execute(&_VelocoreFacet.TransactOpts, tokenRef, deposit, ops)
}

// Execute is a paid mutator transaction binding the contract method 0xd3115a8a.
//
// Solidity: function execute(bytes32[] tokenRef, int128[] deposit, (bytes32,bytes32[],bytes)[] ops) payable returns()
func (_VelocoreFacet *VelocoreFacetTransactorSession) Execute(tokenRef [][32]byte, deposit []*big.Int, ops []VelocoreOperation) (*types.Transaction, error) {
	return _VelocoreFacet.Contract.Execute(&_VelocoreFacet.TransactOpts, tokenRef, deposit, ops)
}

// Extort is a paid mutator transaction binding the contract method 0x669a9d9d.
//
// Solidity: function extort(uint256 bribeIndex, bytes32[] tokenRef, int128[] cumDelta, address gauge, uint256 elapsed, address user) returns()
func (_VelocoreFacet *VelocoreFacetTransactor) Extort(opts *bind.TransactOpts, bribeIndex *big.Int, tokenRef [][32]byte, cumDelta []*big.Int, gauge common.Address, elapsed *big.Int, user common.Address) (*types.Transaction, error) {
	return _VelocoreFacet.contract.Transact(opts, "extort", bribeIndex, tokenRef, cumDelta, gauge, elapsed, user)
}

// Extort is a paid mutator transaction binding the contract method 0x669a9d9d.
//
// Solidity: function extort(uint256 bribeIndex, bytes32[] tokenRef, int128[] cumDelta, address gauge, uint256 elapsed, address user) returns()
func (_VelocoreFacet *VelocoreFacetSession) Extort(bribeIndex *big.Int, tokenRef [][32]byte, cumDelta []*big.Int, gauge common.Address, elapsed *big.Int, user common.Address) (*types.Transaction, error) {
	return _VelocoreFacet.Contract.Extort(&_VelocoreFacet.TransactOpts, bribeIndex, tokenRef, cumDelta, gauge, elapsed, user)
}

// Extort is a paid mutator transaction binding the contract method 0x669a9d9d.
//
// Solidity: function extort(uint256 bribeIndex, bytes32[] tokenRef, int128[] cumDelta, address gauge, uint256 elapsed, address user) returns()
func (_VelocoreFacet *VelocoreFacetTransactorSession) Extort(bribeIndex *big.Int, tokenRef [][32]byte, cumDelta []*big.Int, gauge common.Address, elapsed *big.Int, user common.Address) (*types.Transaction, error) {
	return _VelocoreFacet.Contract.Extort(&_VelocoreFacet.TransactOpts, bribeIndex, tokenRef, cumDelta, gauge, elapsed, user)
}

// InitializeFacet is a paid mutator transaction binding the contract method 0xfe888665.
//
// Solidity: function initializeFacet() returns()
func (_VelocoreFacet *VelocoreFacetTransactor) InitializeFacet(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VelocoreFacet.contract.Transact(opts, "initializeFacet")
}

// InitializeFacet is a paid mutator transaction binding the contract method 0xfe888665.
//
// Solidity: function initializeFacet() returns()
func (_VelocoreFacet *VelocoreFacetSession) InitializeFacet() (*types.Transaction, error) {
	return _VelocoreFacet.Contract.InitializeFacet(&_VelocoreFacet.TransactOpts)
}

// InitializeFacet is a paid mutator transaction binding the contract method 0xfe888665.
//
// Solidity: function initializeFacet() returns()
func (_VelocoreFacet *VelocoreFacetTransactorSession) InitializeFacet() (*types.Transaction, error) {
	return _VelocoreFacet.Contract.InitializeFacet(&_VelocoreFacet.TransactOpts)
}

// KillBribe is a paid mutator transaction binding the contract method 0x265af2f5.
//
// Solidity: function killBribe(address gauge, address bribe) returns()
func (_VelocoreFacet *VelocoreFacetTransactor) KillBribe(opts *bind.TransactOpts, gauge common.Address, bribe common.Address) (*types.Transaction, error) {
	return _VelocoreFacet.contract.Transact(opts, "killBribe", gauge, bribe)
}

// KillBribe is a paid mutator transaction binding the contract method 0x265af2f5.
//
// Solidity: function killBribe(address gauge, address bribe) returns()
func (_VelocoreFacet *VelocoreFacetSession) KillBribe(gauge common.Address, bribe common.Address) (*types.Transaction, error) {
	return _VelocoreFacet.Contract.KillBribe(&_VelocoreFacet.TransactOpts, gauge, bribe)
}

// KillBribe is a paid mutator transaction binding the contract method 0x265af2f5.
//
// Solidity: function killBribe(address gauge, address bribe) returns()
func (_VelocoreFacet *VelocoreFacetTransactorSession) KillBribe(gauge common.Address, bribe common.Address) (*types.Transaction, error) {
	return _VelocoreFacet.Contract.KillBribe(&_VelocoreFacet.TransactOpts, gauge, bribe)
}

// KillGauge is a paid mutator transaction binding the contract method 0xf431201c.
//
// Solidity: function killGauge(address gauge, bool kill) returns()
func (_VelocoreFacet *VelocoreFacetTransactor) KillGauge(opts *bind.TransactOpts, gauge common.Address, kill bool) (*types.Transaction, error) {
	return _VelocoreFacet.contract.Transact(opts, "killGauge", gauge, kill)
}

// KillGauge is a paid mutator transaction binding the contract method 0xf431201c.
//
// Solidity: function killGauge(address gauge, bool kill) returns()
func (_VelocoreFacet *VelocoreFacetSession) KillGauge(gauge common.Address, kill bool) (*types.Transaction, error) {
	return _VelocoreFacet.Contract.KillGauge(&_VelocoreFacet.TransactOpts, gauge, kill)
}

// KillGauge is a paid mutator transaction binding the contract method 0xf431201c.
//
// Solidity: function killGauge(address gauge, bool kill) returns()
func (_VelocoreFacet *VelocoreFacetTransactorSession) KillGauge(gauge common.Address, kill bool) (*types.Transaction, error) {
	return _VelocoreFacet.Contract.KillGauge(&_VelocoreFacet.TransactOpts, gauge, kill)
}

// NotifyInitialSupply is a paid mutator transaction binding the contract method 0xd2441f03.
//
// Solidity: function notifyInitialSupply(bytes32 tok, uint128 gaugeAmount, uint128 poolAmount) returns()
func (_VelocoreFacet *VelocoreFacetTransactor) NotifyInitialSupply(opts *bind.TransactOpts, tok [32]byte, gaugeAmount *big.Int, poolAmount *big.Int) (*types.Transaction, error) {
	return _VelocoreFacet.contract.Transact(opts, "notifyInitialSupply", tok, gaugeAmount, poolAmount)
}

// NotifyInitialSupply is a paid mutator transaction binding the contract method 0xd2441f03.
//
// Solidity: function notifyInitialSupply(bytes32 tok, uint128 gaugeAmount, uint128 poolAmount) returns()
func (_VelocoreFacet *VelocoreFacetSession) NotifyInitialSupply(tok [32]byte, gaugeAmount *big.Int, poolAmount *big.Int) (*types.Transaction, error) {
	return _VelocoreFacet.Contract.NotifyInitialSupply(&_VelocoreFacet.TransactOpts, tok, gaugeAmount, poolAmount)
}

// NotifyInitialSupply is a paid mutator transaction binding the contract method 0xd2441f03.
//
// Solidity: function notifyInitialSupply(bytes32 tok, uint128 gaugeAmount, uint128 poolAmount) returns()
func (_VelocoreFacet *VelocoreFacetTransactorSession) NotifyInitialSupply(tok [32]byte, gaugeAmount *big.Int, poolAmount *big.Int) (*types.Transaction, error) {
	return _VelocoreFacet.Contract.NotifyInitialSupply(&_VelocoreFacet.TransactOpts, tok, gaugeAmount, poolAmount)
}

// Query is a paid mutator transaction binding the contract method 0x7a97f8cf.
//
// Solidity: function query(address user, bytes32[] tokenRef, int128[] deposit, (bytes32,bytes32[],bytes)[] ops) returns(int128[])
func (_VelocoreFacet *VelocoreFacetTransactor) Query(opts *bind.TransactOpts, user common.Address, tokenRef [][32]byte, deposit []*big.Int, ops []VelocoreOperation) (*types.Transaction, error) {
	return _VelocoreFacet.contract.Transact(opts, "query", user, tokenRef, deposit, ops)
}

// Query is a paid mutator transaction binding the contract method 0x7a97f8cf.
//
// Solidity: function query(address user, bytes32[] tokenRef, int128[] deposit, (bytes32,bytes32[],bytes)[] ops) returns(int128[])
func (_VelocoreFacet *VelocoreFacetSession) Query(user common.Address, tokenRef [][32]byte, deposit []*big.Int, ops []VelocoreOperation) (*types.Transaction, error) {
	return _VelocoreFacet.Contract.Query(&_VelocoreFacet.TransactOpts, user, tokenRef, deposit, ops)
}

// Query is a paid mutator transaction binding the contract method 0x7a97f8cf.
//
// Solidity: function query(address user, bytes32[] tokenRef, int128[] deposit, (bytes32,bytes32[],bytes)[] ops) returns(int128[])
func (_VelocoreFacet *VelocoreFacetTransactorSession) Query(user common.Address, tokenRef [][32]byte, deposit []*big.Int, ops []VelocoreOperation) (*types.Transaction, error) {
	return _VelocoreFacet.Contract.Query(&_VelocoreFacet.TransactOpts, user, tokenRef, deposit, ops)
}

// VelocoreFacetBribeAttachedIterator is returned from FilterBribeAttached and is used to iterate over the raw logs and unpacked data for BribeAttached events raised by the VelocoreFacet contract.
type VelocoreFacetBribeAttachedIterator struct {
	Event *VelocoreFacetBribeAttached // Event containing the contract specifics and raw log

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
func (it *VelocoreFacetBribeAttachedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VelocoreFacetBribeAttached)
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
		it.Event = new(VelocoreFacetBribeAttached)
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
func (it *VelocoreFacetBribeAttachedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VelocoreFacetBribeAttachedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VelocoreFacetBribeAttached represents a BribeAttached event raised by the VelocoreFacet contract.
type VelocoreFacetBribeAttached struct {
	Gauge common.Address
	Bribe common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterBribeAttached is a free log retrieval operation binding the contract event 0x799181c12a10f73afd19422c612b77a23ba418402c4380dff753f8930400caca.
//
// Solidity: event BribeAttached(address indexed gauge, address indexed bribe)
func (_VelocoreFacet *VelocoreFacetFilterer) FilterBribeAttached(opts *bind.FilterOpts, gauge []common.Address, bribe []common.Address) (*VelocoreFacetBribeAttachedIterator, error) {

	var gaugeRule []interface{}
	for _, gaugeItem := range gauge {
		gaugeRule = append(gaugeRule, gaugeItem)
	}
	var bribeRule []interface{}
	for _, bribeItem := range bribe {
		bribeRule = append(bribeRule, bribeItem)
	}

	logs, sub, err := _VelocoreFacet.contract.FilterLogs(opts, "BribeAttached", gaugeRule, bribeRule)
	if err != nil {
		return nil, err
	}
	return &VelocoreFacetBribeAttachedIterator{contract: _VelocoreFacet.contract, event: "BribeAttached", logs: logs, sub: sub}, nil
}

// WatchBribeAttached is a free log subscription operation binding the contract event 0x799181c12a10f73afd19422c612b77a23ba418402c4380dff753f8930400caca.
//
// Solidity: event BribeAttached(address indexed gauge, address indexed bribe)
func (_VelocoreFacet *VelocoreFacetFilterer) WatchBribeAttached(opts *bind.WatchOpts, sink chan<- *VelocoreFacetBribeAttached, gauge []common.Address, bribe []common.Address) (event.Subscription, error) {

	var gaugeRule []interface{}
	for _, gaugeItem := range gauge {
		gaugeRule = append(gaugeRule, gaugeItem)
	}
	var bribeRule []interface{}
	for _, bribeItem := range bribe {
		bribeRule = append(bribeRule, bribeItem)
	}

	logs, sub, err := _VelocoreFacet.contract.WatchLogs(opts, "BribeAttached", gaugeRule, bribeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VelocoreFacetBribeAttached)
				if err := _VelocoreFacet.contract.UnpackLog(event, "BribeAttached", log); err != nil {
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

// ParseBribeAttached is a log parse operation binding the contract event 0x799181c12a10f73afd19422c612b77a23ba418402c4380dff753f8930400caca.
//
// Solidity: event BribeAttached(address indexed gauge, address indexed bribe)
func (_VelocoreFacet *VelocoreFacetFilterer) ParseBribeAttached(log types.Log) (*VelocoreFacetBribeAttached, error) {
	event := new(VelocoreFacetBribeAttached)
	if err := _VelocoreFacet.contract.UnpackLog(event, "BribeAttached", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VelocoreFacetBribeKilledIterator is returned from FilterBribeKilled and is used to iterate over the raw logs and unpacked data for BribeKilled events raised by the VelocoreFacet contract.
type VelocoreFacetBribeKilledIterator struct {
	Event *VelocoreFacetBribeKilled // Event containing the contract specifics and raw log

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
func (it *VelocoreFacetBribeKilledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VelocoreFacetBribeKilled)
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
		it.Event = new(VelocoreFacetBribeKilled)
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
func (it *VelocoreFacetBribeKilledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VelocoreFacetBribeKilledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VelocoreFacetBribeKilled represents a BribeKilled event raised by the VelocoreFacet contract.
type VelocoreFacetBribeKilled struct {
	Gauge common.Address
	Bribe common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterBribeKilled is a free log retrieval operation binding the contract event 0x03784a7beb1369f211398b62a731e1b477801ae0b289464cecad6f6fc55bcd79.
//
// Solidity: event BribeKilled(address indexed gauge, address indexed bribe)
func (_VelocoreFacet *VelocoreFacetFilterer) FilterBribeKilled(opts *bind.FilterOpts, gauge []common.Address, bribe []common.Address) (*VelocoreFacetBribeKilledIterator, error) {

	var gaugeRule []interface{}
	for _, gaugeItem := range gauge {
		gaugeRule = append(gaugeRule, gaugeItem)
	}
	var bribeRule []interface{}
	for _, bribeItem := range bribe {
		bribeRule = append(bribeRule, bribeItem)
	}

	logs, sub, err := _VelocoreFacet.contract.FilterLogs(opts, "BribeKilled", gaugeRule, bribeRule)
	if err != nil {
		return nil, err
	}
	return &VelocoreFacetBribeKilledIterator{contract: _VelocoreFacet.contract, event: "BribeKilled", logs: logs, sub: sub}, nil
}

// WatchBribeKilled is a free log subscription operation binding the contract event 0x03784a7beb1369f211398b62a731e1b477801ae0b289464cecad6f6fc55bcd79.
//
// Solidity: event BribeKilled(address indexed gauge, address indexed bribe)
func (_VelocoreFacet *VelocoreFacetFilterer) WatchBribeKilled(opts *bind.WatchOpts, sink chan<- *VelocoreFacetBribeKilled, gauge []common.Address, bribe []common.Address) (event.Subscription, error) {

	var gaugeRule []interface{}
	for _, gaugeItem := range gauge {
		gaugeRule = append(gaugeRule, gaugeItem)
	}
	var bribeRule []interface{}
	for _, bribeItem := range bribe {
		bribeRule = append(bribeRule, bribeItem)
	}

	logs, sub, err := _VelocoreFacet.contract.WatchLogs(opts, "BribeKilled", gaugeRule, bribeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VelocoreFacetBribeKilled)
				if err := _VelocoreFacet.contract.UnpackLog(event, "BribeKilled", log); err != nil {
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

// ParseBribeKilled is a log parse operation binding the contract event 0x03784a7beb1369f211398b62a731e1b477801ae0b289464cecad6f6fc55bcd79.
//
// Solidity: event BribeKilled(address indexed gauge, address indexed bribe)
func (_VelocoreFacet *VelocoreFacetFilterer) ParseBribeKilled(log types.Log) (*VelocoreFacetBribeKilled, error) {
	event := new(VelocoreFacetBribeKilled)
	if err := _VelocoreFacet.contract.UnpackLog(event, "BribeKilled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VelocoreFacetConvertIterator is returned from FilterConvert and is used to iterate over the raw logs and unpacked data for Convert events raised by the VelocoreFacet contract.
type VelocoreFacetConvertIterator struct {
	Event *VelocoreFacetConvert // Event containing the contract specifics and raw log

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
func (it *VelocoreFacetConvertIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VelocoreFacetConvert)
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
		it.Event = new(VelocoreFacetConvert)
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
func (it *VelocoreFacetConvertIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VelocoreFacetConvertIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VelocoreFacetConvert represents a Convert event raised by the VelocoreFacet contract.
type VelocoreFacetConvert struct {
	Pool     common.Address
	User     common.Address
	TokenRef [][32]byte
	Delta    []*big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterConvert is a free log retrieval operation binding the contract event 0x613a0b8d7d8bf2705187bfe8332a743e6bbffa1e4f8bafec7b6f0ed8fca59201.
//
// Solidity: event Convert(address indexed pool, address indexed user, bytes32[] tokenRef, int128[] delta)
func (_VelocoreFacet *VelocoreFacetFilterer) FilterConvert(opts *bind.FilterOpts, pool []common.Address, user []common.Address) (*VelocoreFacetConvertIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _VelocoreFacet.contract.FilterLogs(opts, "Convert", poolRule, userRule)
	if err != nil {
		return nil, err
	}
	return &VelocoreFacetConvertIterator{contract: _VelocoreFacet.contract, event: "Convert", logs: logs, sub: sub}, nil
}

// WatchConvert is a free log subscription operation binding the contract event 0x613a0b8d7d8bf2705187bfe8332a743e6bbffa1e4f8bafec7b6f0ed8fca59201.
//
// Solidity: event Convert(address indexed pool, address indexed user, bytes32[] tokenRef, int128[] delta)
func (_VelocoreFacet *VelocoreFacetFilterer) WatchConvert(opts *bind.WatchOpts, sink chan<- *VelocoreFacetConvert, pool []common.Address, user []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _VelocoreFacet.contract.WatchLogs(opts, "Convert", poolRule, userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VelocoreFacetConvert)
				if err := _VelocoreFacet.contract.UnpackLog(event, "Convert", log); err != nil {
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

// ParseConvert is a log parse operation binding the contract event 0x613a0b8d7d8bf2705187bfe8332a743e6bbffa1e4f8bafec7b6f0ed8fca59201.
//
// Solidity: event Convert(address indexed pool, address indexed user, bytes32[] tokenRef, int128[] delta)
func (_VelocoreFacet *VelocoreFacetFilterer) ParseConvert(log types.Log) (*VelocoreFacetConvert, error) {
	event := new(VelocoreFacetConvert)
	if err := _VelocoreFacet.contract.UnpackLog(event, "Convert", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VelocoreFacetFunctionChangedIterator is returned from FilterFunctionChanged and is used to iterate over the raw logs and unpacked data for FunctionChanged events raised by the VelocoreFacet contract.
type VelocoreFacetFunctionChangedIterator struct {
	Event *VelocoreFacetFunctionChanged // Event containing the contract specifics and raw log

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
func (it *VelocoreFacetFunctionChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VelocoreFacetFunctionChanged)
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
		it.Event = new(VelocoreFacetFunctionChanged)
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
func (it *VelocoreFacetFunctionChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VelocoreFacetFunctionChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VelocoreFacetFunctionChanged represents a FunctionChanged event raised by the VelocoreFacet contract.
type VelocoreFacetFunctionChanged struct {
	Sig           [4]byte
	Implementaion common.Address
	Viewer        bool
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterFunctionChanged is a free log retrieval operation binding the contract event 0x8c304d9576b2f365c425b18efe8f0e89da7256814ffb93698a58bdecf10dbe27.
//
// Solidity: event FunctionChanged(bytes4 indexed sig, address indexed implementaion, bool viewer)
func (_VelocoreFacet *VelocoreFacetFilterer) FilterFunctionChanged(opts *bind.FilterOpts, sig [][4]byte, implementaion []common.Address) (*VelocoreFacetFunctionChangedIterator, error) {

	var sigRule []interface{}
	for _, sigItem := range sig {
		sigRule = append(sigRule, sigItem)
	}
	var implementaionRule []interface{}
	for _, implementaionItem := range implementaion {
		implementaionRule = append(implementaionRule, implementaionItem)
	}

	logs, sub, err := _VelocoreFacet.contract.FilterLogs(opts, "FunctionChanged", sigRule, implementaionRule)
	if err != nil {
		return nil, err
	}
	return &VelocoreFacetFunctionChangedIterator{contract: _VelocoreFacet.contract, event: "FunctionChanged", logs: logs, sub: sub}, nil
}

// WatchFunctionChanged is a free log subscription operation binding the contract event 0x8c304d9576b2f365c425b18efe8f0e89da7256814ffb93698a58bdecf10dbe27.
//
// Solidity: event FunctionChanged(bytes4 indexed sig, address indexed implementaion, bool viewer)
func (_VelocoreFacet *VelocoreFacetFilterer) WatchFunctionChanged(opts *bind.WatchOpts, sink chan<- *VelocoreFacetFunctionChanged, sig [][4]byte, implementaion []common.Address) (event.Subscription, error) {

	var sigRule []interface{}
	for _, sigItem := range sig {
		sigRule = append(sigRule, sigItem)
	}
	var implementaionRule []interface{}
	for _, implementaionItem := range implementaion {
		implementaionRule = append(implementaionRule, implementaionItem)
	}

	logs, sub, err := _VelocoreFacet.contract.WatchLogs(opts, "FunctionChanged", sigRule, implementaionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VelocoreFacetFunctionChanged)
				if err := _VelocoreFacet.contract.UnpackLog(event, "FunctionChanged", log); err != nil {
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

// ParseFunctionChanged is a log parse operation binding the contract event 0x8c304d9576b2f365c425b18efe8f0e89da7256814ffb93698a58bdecf10dbe27.
//
// Solidity: event FunctionChanged(bytes4 indexed sig, address indexed implementaion, bool viewer)
func (_VelocoreFacet *VelocoreFacetFilterer) ParseFunctionChanged(log types.Log) (*VelocoreFacetFunctionChanged, error) {
	event := new(VelocoreFacetFunctionChanged)
	if err := _VelocoreFacet.contract.UnpackLog(event, "FunctionChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VelocoreFacetGaugeIterator is returned from FilterGauge and is used to iterate over the raw logs and unpacked data for Gauge events raised by the VelocoreFacet contract.
type VelocoreFacetGaugeIterator struct {
	Event *VelocoreFacetGauge // Event containing the contract specifics and raw log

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
func (it *VelocoreFacetGaugeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VelocoreFacetGauge)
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
		it.Event = new(VelocoreFacetGauge)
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
func (it *VelocoreFacetGaugeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VelocoreFacetGaugeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VelocoreFacetGauge represents a Gauge event raised by the VelocoreFacet contract.
type VelocoreFacetGauge struct {
	Pool     common.Address
	User     common.Address
	TokenRef [][32]byte
	Delta    []*big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterGauge is a free log retrieval operation binding the contract event 0xded5415ee05ea676deae44e3fdba7daa1ec0c86fed40cc0d0fa9908a98baa168.
//
// Solidity: event Gauge(address indexed pool, address indexed user, bytes32[] tokenRef, int128[] delta)
func (_VelocoreFacet *VelocoreFacetFilterer) FilterGauge(opts *bind.FilterOpts, pool []common.Address, user []common.Address) (*VelocoreFacetGaugeIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _VelocoreFacet.contract.FilterLogs(opts, "Gauge", poolRule, userRule)
	if err != nil {
		return nil, err
	}
	return &VelocoreFacetGaugeIterator{contract: _VelocoreFacet.contract, event: "Gauge", logs: logs, sub: sub}, nil
}

// WatchGauge is a free log subscription operation binding the contract event 0xded5415ee05ea676deae44e3fdba7daa1ec0c86fed40cc0d0fa9908a98baa168.
//
// Solidity: event Gauge(address indexed pool, address indexed user, bytes32[] tokenRef, int128[] delta)
func (_VelocoreFacet *VelocoreFacetFilterer) WatchGauge(opts *bind.WatchOpts, sink chan<- *VelocoreFacetGauge, pool []common.Address, user []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _VelocoreFacet.contract.WatchLogs(opts, "Gauge", poolRule, userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VelocoreFacetGauge)
				if err := _VelocoreFacet.contract.UnpackLog(event, "Gauge", log); err != nil {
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

// ParseGauge is a log parse operation binding the contract event 0xded5415ee05ea676deae44e3fdba7daa1ec0c86fed40cc0d0fa9908a98baa168.
//
// Solidity: event Gauge(address indexed pool, address indexed user, bytes32[] tokenRef, int128[] delta)
func (_VelocoreFacet *VelocoreFacetFilterer) ParseGauge(log types.Log) (*VelocoreFacetGauge, error) {
	event := new(VelocoreFacetGauge)
	if err := _VelocoreFacet.contract.UnpackLog(event, "Gauge", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VelocoreFacetGaugeKilledIterator is returned from FilterGaugeKilled and is used to iterate over the raw logs and unpacked data for GaugeKilled events raised by the VelocoreFacet contract.
type VelocoreFacetGaugeKilledIterator struct {
	Event *VelocoreFacetGaugeKilled // Event containing the contract specifics and raw log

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
func (it *VelocoreFacetGaugeKilledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VelocoreFacetGaugeKilled)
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
		it.Event = new(VelocoreFacetGaugeKilled)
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
func (it *VelocoreFacetGaugeKilledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VelocoreFacetGaugeKilledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VelocoreFacetGaugeKilled represents a GaugeKilled event raised by the VelocoreFacet contract.
type VelocoreFacetGaugeKilled struct {
	Gauge  common.Address
	Killed bool
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterGaugeKilled is a free log retrieval operation binding the contract event 0xb6802f48486098645432166ba43e98cb234b8c27c3d86db6591723e6601c99f8.
//
// Solidity: event GaugeKilled(address indexed gauge, bool killed)
func (_VelocoreFacet *VelocoreFacetFilterer) FilterGaugeKilled(opts *bind.FilterOpts, gauge []common.Address) (*VelocoreFacetGaugeKilledIterator, error) {

	var gaugeRule []interface{}
	for _, gaugeItem := range gauge {
		gaugeRule = append(gaugeRule, gaugeItem)
	}

	logs, sub, err := _VelocoreFacet.contract.FilterLogs(opts, "GaugeKilled", gaugeRule)
	if err != nil {
		return nil, err
	}
	return &VelocoreFacetGaugeKilledIterator{contract: _VelocoreFacet.contract, event: "GaugeKilled", logs: logs, sub: sub}, nil
}

// WatchGaugeKilled is a free log subscription operation binding the contract event 0xb6802f48486098645432166ba43e98cb234b8c27c3d86db6591723e6601c99f8.
//
// Solidity: event GaugeKilled(address indexed gauge, bool killed)
func (_VelocoreFacet *VelocoreFacetFilterer) WatchGaugeKilled(opts *bind.WatchOpts, sink chan<- *VelocoreFacetGaugeKilled, gauge []common.Address) (event.Subscription, error) {

	var gaugeRule []interface{}
	for _, gaugeItem := range gauge {
		gaugeRule = append(gaugeRule, gaugeItem)
	}

	logs, sub, err := _VelocoreFacet.contract.WatchLogs(opts, "GaugeKilled", gaugeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VelocoreFacetGaugeKilled)
				if err := _VelocoreFacet.contract.UnpackLog(event, "GaugeKilled", log); err != nil {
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

// ParseGaugeKilled is a log parse operation binding the contract event 0xb6802f48486098645432166ba43e98cb234b8c27c3d86db6591723e6601c99f8.
//
// Solidity: event GaugeKilled(address indexed gauge, bool killed)
func (_VelocoreFacet *VelocoreFacetFilterer) ParseGaugeKilled(log types.Log) (*VelocoreFacetGaugeKilled, error) {
	event := new(VelocoreFacetGaugeKilled)
	if err := _VelocoreFacet.contract.UnpackLog(event, "GaugeKilled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VelocoreFacetSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the VelocoreFacet contract.
type VelocoreFacetSwapIterator struct {
	Event *VelocoreFacetSwap // Event containing the contract specifics and raw log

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
func (it *VelocoreFacetSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VelocoreFacetSwap)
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
		it.Event = new(VelocoreFacetSwap)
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
func (it *VelocoreFacetSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VelocoreFacetSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VelocoreFacetSwap represents a Swap event raised by the VelocoreFacet contract.
type VelocoreFacetSwap struct {
	Pool     common.Address
	User     common.Address
	TokenRef [][32]byte
	Delta    []*big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0xbaec78ca3218aba6fc32d82b79acdd1a47663d7b8da46e0c00947206d08f2071.
//
// Solidity: event Swap(address indexed pool, address indexed user, bytes32[] tokenRef, int128[] delta)
func (_VelocoreFacet *VelocoreFacetFilterer) FilterSwap(opts *bind.FilterOpts, pool []common.Address, user []common.Address) (*VelocoreFacetSwapIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _VelocoreFacet.contract.FilterLogs(opts, "Swap", poolRule, userRule)
	if err != nil {
		return nil, err
	}
	return &VelocoreFacetSwapIterator{contract: _VelocoreFacet.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0xbaec78ca3218aba6fc32d82b79acdd1a47663d7b8da46e0c00947206d08f2071.
//
// Solidity: event Swap(address indexed pool, address indexed user, bytes32[] tokenRef, int128[] delta)
func (_VelocoreFacet *VelocoreFacetFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *VelocoreFacetSwap, pool []common.Address, user []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _VelocoreFacet.contract.WatchLogs(opts, "Swap", poolRule, userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VelocoreFacetSwap)
				if err := _VelocoreFacet.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0xbaec78ca3218aba6fc32d82b79acdd1a47663d7b8da46e0c00947206d08f2071.
//
// Solidity: event Swap(address indexed pool, address indexed user, bytes32[] tokenRef, int128[] delta)
func (_VelocoreFacet *VelocoreFacetFilterer) ParseSwap(log types.Log) (*VelocoreFacetSwap, error) {
	event := new(VelocoreFacetSwap)
	if err := _VelocoreFacet.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VelocoreFacetUserBalanceIterator is returned from FilterUserBalance and is used to iterate over the raw logs and unpacked data for UserBalance events raised by the VelocoreFacet contract.
type VelocoreFacetUserBalanceIterator struct {
	Event *VelocoreFacetUserBalance // Event containing the contract specifics and raw log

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
func (it *VelocoreFacetUserBalanceIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VelocoreFacetUserBalance)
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
		it.Event = new(VelocoreFacetUserBalance)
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
func (it *VelocoreFacetUserBalanceIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VelocoreFacetUserBalanceIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VelocoreFacetUserBalance represents a UserBalance event raised by the VelocoreFacet contract.
type VelocoreFacetUserBalance struct {
	To       common.Address
	From     common.Address
	TokenRef [][32]byte
	Delta    []*big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterUserBalance is a free log retrieval operation binding the contract event 0x953ae389afac40aac3257d935e810a67594cd53c82841043b9cb722af8189a5c.
//
// Solidity: event UserBalance(address indexed to, address indexed from, bytes32[] tokenRef, int128[] delta)
func (_VelocoreFacet *VelocoreFacetFilterer) FilterUserBalance(opts *bind.FilterOpts, to []common.Address, from []common.Address) (*VelocoreFacetUserBalanceIterator, error) {

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}

	logs, sub, err := _VelocoreFacet.contract.FilterLogs(opts, "UserBalance", toRule, fromRule)
	if err != nil {
		return nil, err
	}
	return &VelocoreFacetUserBalanceIterator{contract: _VelocoreFacet.contract, event: "UserBalance", logs: logs, sub: sub}, nil
}

// WatchUserBalance is a free log subscription operation binding the contract event 0x953ae389afac40aac3257d935e810a67594cd53c82841043b9cb722af8189a5c.
//
// Solidity: event UserBalance(address indexed to, address indexed from, bytes32[] tokenRef, int128[] delta)
func (_VelocoreFacet *VelocoreFacetFilterer) WatchUserBalance(opts *bind.WatchOpts, sink chan<- *VelocoreFacetUserBalance, to []common.Address, from []common.Address) (event.Subscription, error) {

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}

	logs, sub, err := _VelocoreFacet.contract.WatchLogs(opts, "UserBalance", toRule, fromRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VelocoreFacetUserBalance)
				if err := _VelocoreFacet.contract.UnpackLog(event, "UserBalance", log); err != nil {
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

// ParseUserBalance is a log parse operation binding the contract event 0x953ae389afac40aac3257d935e810a67594cd53c82841043b9cb722af8189a5c.
//
// Solidity: event UserBalance(address indexed to, address indexed from, bytes32[] tokenRef, int128[] delta)
func (_VelocoreFacet *VelocoreFacetFilterer) ParseUserBalance(log types.Log) (*VelocoreFacetUserBalance, error) {
	event := new(VelocoreFacetUserBalance)
	if err := _VelocoreFacet.contract.UnpackLog(event, "UserBalance", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VelocoreFacetVoteIterator is returned from FilterVote and is used to iterate over the raw logs and unpacked data for Vote events raised by the VelocoreFacet contract.
type VelocoreFacetVoteIterator struct {
	Event *VelocoreFacetVote // Event containing the contract specifics and raw log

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
func (it *VelocoreFacetVoteIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VelocoreFacetVote)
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
		it.Event = new(VelocoreFacetVote)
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
func (it *VelocoreFacetVoteIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VelocoreFacetVoteIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VelocoreFacetVote represents a Vote event raised by the VelocoreFacet contract.
type VelocoreFacetVote struct {
	Pool      common.Address
	User      common.Address
	VoteDelta *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterVote is a free log retrieval operation binding the contract event 0x79a02325cb94513a3505278348f98ec59be59bfe1bd80376ae39c5917247463f.
//
// Solidity: event Vote(address indexed pool, address indexed user, int256 voteDelta)
func (_VelocoreFacet *VelocoreFacetFilterer) FilterVote(opts *bind.FilterOpts, pool []common.Address, user []common.Address) (*VelocoreFacetVoteIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _VelocoreFacet.contract.FilterLogs(opts, "Vote", poolRule, userRule)
	if err != nil {
		return nil, err
	}
	return &VelocoreFacetVoteIterator{contract: _VelocoreFacet.contract, event: "Vote", logs: logs, sub: sub}, nil
}

// WatchVote is a free log subscription operation binding the contract event 0x79a02325cb94513a3505278348f98ec59be59bfe1bd80376ae39c5917247463f.
//
// Solidity: event Vote(address indexed pool, address indexed user, int256 voteDelta)
func (_VelocoreFacet *VelocoreFacetFilterer) WatchVote(opts *bind.WatchOpts, sink chan<- *VelocoreFacetVote, pool []common.Address, user []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _VelocoreFacet.contract.WatchLogs(opts, "Vote", poolRule, userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VelocoreFacetVote)
				if err := _VelocoreFacet.contract.UnpackLog(event, "Vote", log); err != nil {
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

// ParseVote is a log parse operation binding the contract event 0x79a02325cb94513a3505278348f98ec59be59bfe1bd80376ae39c5917247463f.
//
// Solidity: event Vote(address indexed pool, address indexed user, int256 voteDelta)
func (_VelocoreFacet *VelocoreFacetFilterer) ParseVote(log types.Log) (*VelocoreFacetVote, error) {
	event := new(VelocoreFacetVote)
	if err := _VelocoreFacet.contract.UnpackLog(event, "Vote", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
