// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package staking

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

// EnforcedOptionParam is an auto generated low-level Go binding around an user-defined struct.
type EnforcedOptionParam struct {
	Eid     uint32
	MsgType uint16
	Options []byte
}

// L2BaseSyncPoolUpgradeableToken is an auto generated low-level Go binding around an user-defined struct.
type L2BaseSyncPoolUpgradeableToken struct {
	UnsyncedAmountIn  *big.Int
	UnsyncedAmountOut *big.Int
	MinSyncAmount     *big.Int
	L1Address         common.Address
}

// MessagingFee is an auto generated low-level Go binding around an user-defined struct.
type MessagingFee struct {
	NativeFee  *big.Int
	LzTokenFee *big.Int
}

// EtherfiL2ExchangePoolMetaData contains all meta data concerning the EtherfiL2ExchangePool contract.
var EtherfiL2ExchangePoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"endpoint\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"}],\"name\":\"AddressEmptyCode\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"AddressInsufficientBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FailedInnerCall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidDelegate\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidEndpointCall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidInitialization\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"options\",\"type\":\"bytes\"}],\"name\":\"InvalidOptions\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"L2BaseSyncPool__InsufficientAmountOut\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"L2BaseSyncPool__InsufficientAmountToSync\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"L2BaseSyncPool__InvalidAmountIn\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"L2BaseSyncPool__UnauthorizedToken\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"L2BaseSyncPool__ZeroAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"L2ScrollStackSyncPoolETH__OnlyETH\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LzTokenUnavailable\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"eid\",\"type\":\"uint32\"}],\"name\":\"NoPeer\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"msgValue\",\"type\":\"uint256\"}],\"name\":\"NotEnoughNative\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotInitializing\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"eid\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"sender\",\"type\":\"bytes32\"}],\"name\":\"OnlyPeer\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardReentrantCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"SafeERC20FailedOperation\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"name\":\"Deposit\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"referral\",\"type\":\"address\"}],\"name\":\"DepositWithReferral\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"dstEid\",\"type\":\"uint32\"}],\"name\":\"DstEidSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"eid\",\"type\":\"uint32\"},{\"internalType\":\"uint16\",\"name\":\"msgType\",\"type\":\"uint16\"},{\"internalType\":\"bytes\",\"name\":\"options\",\"type\":\"bytes\"}],\"indexed\":false,\"internalType\":\"structEnforcedOptionParam[]\",\"name\":\"_enforcedOptions\",\"type\":\"tuple[]\"}],\"name\":\"EnforcedOptionSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"l1TokenIn\",\"type\":\"address\"}],\"name\":\"L1TokenInSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"l2ExchangeRateProvider\",\"type\":\"address\"}],\"name\":\"L2ExchangeRateProviderSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"messenger\",\"type\":\"address\"}],\"name\":\"MessengerSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"minSyncAmount\",\"type\":\"uint256\"}],\"name\":\"MinSyncAmountSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"eid\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"peer\",\"type\":\"bytes32\"}],\"name\":\"PeerSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"rateLimiter\",\"type\":\"address\"}],\"name\":\"RateLimiterSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"ReceiverSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"dstEid\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"name\":\"Sync\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"}],\"name\":\"TokenOutSet\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_eid\",\"type\":\"uint32\"},{\"internalType\":\"uint16\",\"name\":\"_msgType\",\"type\":\"uint16\"},{\"internalType\":\"bytes\",\"name\":\"_extraOptions\",\"type\":\"bytes\"}],\"name\":\"combineOptions\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmountOut\",\"type\":\"uint256\"}],\"name\":\"deposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"referral\",\"type\":\"address\"}],\"name\":\"deposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"endpoint\",\"outputs\":[{\"internalType\":\"contractILayerZeroEndpointV2\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_eid\",\"type\":\"uint32\"},{\"internalType\":\"uint16\",\"name\":\"_msgType\",\"type\":\"uint16\"}],\"name\":\"enforcedOptions\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getDstEid\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getL2ExchangeRateProvider\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMessenger\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRateLimiter\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getReceiver\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"}],\"name\":\"getTokenData\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"unsyncedAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"unsyncedAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minSyncAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"l1Address\",\"type\":\"address\"}],\"internalType\":\"structL2BaseSyncPoolUpgradeable.Token\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTokenOut\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"l2ExchangeRateProvider\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"rateLimiter\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"dstEid\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"messenger\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"delegate\",\"type\":\"address\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"oAppVersion\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"senderVersion\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"receiverVersion\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_eid\",\"type\":\"uint32\"}],\"name\":\"peers\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"extraOptions\",\"type\":\"bytes\"},{\"internalType\":\"bool\",\"name\":\"payInLzToken\",\"type\":\"bool\"}],\"name\":\"quoteSync\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"nativeFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lzTokenFee\",\"type\":\"uint256\"}],\"internalType\":\"structMessagingFee\",\"name\":\"msgFee\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_delegate\",\"type\":\"address\"}],\"name\":\"setDelegate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"dstEid\",\"type\":\"uint32\"}],\"name\":\"setDstEid\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"eid\",\"type\":\"uint32\"},{\"internalType\":\"uint16\",\"name\":\"msgType\",\"type\":\"uint16\"},{\"internalType\":\"bytes\",\"name\":\"options\",\"type\":\"bytes\"}],\"internalType\":\"structEnforcedOptionParam[]\",\"name\":\"_enforcedOptions\",\"type\":\"tuple[]\"}],\"name\":\"setEnforcedOptions\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"l2TokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"l1TokenIn\",\"type\":\"address\"}],\"name\":\"setL1TokenIn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"l2ExchangeRateProvider\",\"type\":\"address\"}],\"name\":\"setL2ExchangeRateProvider\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"messenger\",\"type\":\"address\"}],\"name\":\"setMessenger\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"minSyncAmount\",\"type\":\"uint256\"}],\"name\":\"setMinSyncAmount\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_eid\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"_peer\",\"type\":\"bytes32\"}],\"name\":\"setPeer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"rateLimiter\",\"type\":\"address\"}],\"name\":\"setRateLimiter\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"setReceiver\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"}],\"name\":\"setTokenOut\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"extraOptions\",\"type\":\"bytes\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"nativeFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lzTokenFee\",\"type\":\"uint256\"}],\"internalType\":\"structMessagingFee\",\"name\":\"fee\",\"type\":\"tuple\"}],\"name\":\"sync\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"unsyncedAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"unsyncedAmountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// EtherfiL2ExchangePoolABI is the input ABI used to generate the binding from.
// Deprecated: Use EtherfiL2ExchangePoolMetaData.ABI instead.
var EtherfiL2ExchangePoolABI = EtherfiL2ExchangePoolMetaData.ABI

// EtherfiL2ExchangePool is an auto generated Go binding around an Ethereum contract.
type EtherfiL2ExchangePool struct {
	EtherfiL2ExchangePoolCaller     // Read-only binding to the contract
	EtherfiL2ExchangePoolTransactor // Write-only binding to the contract
	EtherfiL2ExchangePoolFilterer   // Log filterer for contract events
}

// EtherfiL2ExchangePoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type EtherfiL2ExchangePoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EtherfiL2ExchangePoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type EtherfiL2ExchangePoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EtherfiL2ExchangePoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type EtherfiL2ExchangePoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EtherfiL2ExchangePoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type EtherfiL2ExchangePoolSession struct {
	Contract     *EtherfiL2ExchangePool // Generic contract binding to set the session for
	CallOpts     bind.CallOpts          // Call options to use throughout this session
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// EtherfiL2ExchangePoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type EtherfiL2ExchangePoolCallerSession struct {
	Contract *EtherfiL2ExchangePoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                // Call options to use throughout this session
}

// EtherfiL2ExchangePoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type EtherfiL2ExchangePoolTransactorSession struct {
	Contract     *EtherfiL2ExchangePoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                // Transaction auth options to use throughout this session
}

// EtherfiL2ExchangePoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type EtherfiL2ExchangePoolRaw struct {
	Contract *EtherfiL2ExchangePool // Generic contract binding to access the raw methods on
}

// EtherfiL2ExchangePoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type EtherfiL2ExchangePoolCallerRaw struct {
	Contract *EtherfiL2ExchangePoolCaller // Generic read-only contract binding to access the raw methods on
}

// EtherfiL2ExchangePoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type EtherfiL2ExchangePoolTransactorRaw struct {
	Contract *EtherfiL2ExchangePoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewEtherfiL2ExchangePool creates a new instance of EtherfiL2ExchangePool, bound to a specific deployed contract.
func NewEtherfiL2ExchangePool(address common.Address, backend bind.ContractBackend) (*EtherfiL2ExchangePool, error) {
	contract, err := bindEtherfiL2ExchangePool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangePool{EtherfiL2ExchangePoolCaller: EtherfiL2ExchangePoolCaller{contract: contract}, EtherfiL2ExchangePoolTransactor: EtherfiL2ExchangePoolTransactor{contract: contract}, EtherfiL2ExchangePoolFilterer: EtherfiL2ExchangePoolFilterer{contract: contract}}, nil
}

// NewEtherfiL2ExchangePoolCaller creates a new read-only instance of EtherfiL2ExchangePool, bound to a specific deployed contract.
func NewEtherfiL2ExchangePoolCaller(address common.Address, caller bind.ContractCaller) (*EtherfiL2ExchangePoolCaller, error) {
	contract, err := bindEtherfiL2ExchangePool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangePoolCaller{contract: contract}, nil
}

// NewEtherfiL2ExchangePoolTransactor creates a new write-only instance of EtherfiL2ExchangePool, bound to a specific deployed contract.
func NewEtherfiL2ExchangePoolTransactor(address common.Address, transactor bind.ContractTransactor) (*EtherfiL2ExchangePoolTransactor, error) {
	contract, err := bindEtherfiL2ExchangePool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangePoolTransactor{contract: contract}, nil
}

// NewEtherfiL2ExchangePoolFilterer creates a new log filterer instance of EtherfiL2ExchangePool, bound to a specific deployed contract.
func NewEtherfiL2ExchangePoolFilterer(address common.Address, filterer bind.ContractFilterer) (*EtherfiL2ExchangePoolFilterer, error) {
	contract, err := bindEtherfiL2ExchangePool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangePoolFilterer{contract: contract}, nil
}

// bindEtherfiL2ExchangePool binds a generic wrapper to an already deployed contract.
func bindEtherfiL2ExchangePool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := EtherfiL2ExchangePoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _EtherfiL2ExchangePool.Contract.EtherfiL2ExchangePoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.EtherfiL2ExchangePoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.EtherfiL2ExchangePoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _EtherfiL2ExchangePool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.contract.Transact(opts, method, params...)
}

// CombineOptions is a free data retrieval call binding the contract method 0xbc70b354.
//
// Solidity: function combineOptions(uint32 _eid, uint16 _msgType, bytes _extraOptions) view returns(bytes)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCaller) CombineOptions(opts *bind.CallOpts, _eid uint32, _msgType uint16, _extraOptions []byte) ([]byte, error) {
	var out []interface{}
	err := _EtherfiL2ExchangePool.contract.Call(opts, &out, "combineOptions", _eid, _msgType, _extraOptions)

	if err != nil {
		return *new([]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)

	return out0, err

}

// CombineOptions is a free data retrieval call binding the contract method 0xbc70b354.
//
// Solidity: function combineOptions(uint32 _eid, uint16 _msgType, bytes _extraOptions) view returns(bytes)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) CombineOptions(_eid uint32, _msgType uint16, _extraOptions []byte) ([]byte, error) {
	return _EtherfiL2ExchangePool.Contract.CombineOptions(&_EtherfiL2ExchangePool.CallOpts, _eid, _msgType, _extraOptions)
}

// CombineOptions is a free data retrieval call binding the contract method 0xbc70b354.
//
// Solidity: function combineOptions(uint32 _eid, uint16 _msgType, bytes _extraOptions) view returns(bytes)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCallerSession) CombineOptions(_eid uint32, _msgType uint16, _extraOptions []byte) ([]byte, error) {
	return _EtherfiL2ExchangePool.Contract.CombineOptions(&_EtherfiL2ExchangePool.CallOpts, _eid, _msgType, _extraOptions)
}

// Endpoint is a free data retrieval call binding the contract method 0x5e280f11.
//
// Solidity: function endpoint() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCaller) Endpoint(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EtherfiL2ExchangePool.contract.Call(opts, &out, "endpoint")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Endpoint is a free data retrieval call binding the contract method 0x5e280f11.
//
// Solidity: function endpoint() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) Endpoint() (common.Address, error) {
	return _EtherfiL2ExchangePool.Contract.Endpoint(&_EtherfiL2ExchangePool.CallOpts)
}

// Endpoint is a free data retrieval call binding the contract method 0x5e280f11.
//
// Solidity: function endpoint() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCallerSession) Endpoint() (common.Address, error) {
	return _EtherfiL2ExchangePool.Contract.Endpoint(&_EtherfiL2ExchangePool.CallOpts)
}

// EnforcedOptions is a free data retrieval call binding the contract method 0x5535d461.
//
// Solidity: function enforcedOptions(uint32 _eid, uint16 _msgType) view returns(bytes)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCaller) EnforcedOptions(opts *bind.CallOpts, _eid uint32, _msgType uint16) ([]byte, error) {
	var out []interface{}
	err := _EtherfiL2ExchangePool.contract.Call(opts, &out, "enforcedOptions", _eid, _msgType)

	if err != nil {
		return *new([]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)

	return out0, err

}

// EnforcedOptions is a free data retrieval call binding the contract method 0x5535d461.
//
// Solidity: function enforcedOptions(uint32 _eid, uint16 _msgType) view returns(bytes)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) EnforcedOptions(_eid uint32, _msgType uint16) ([]byte, error) {
	return _EtherfiL2ExchangePool.Contract.EnforcedOptions(&_EtherfiL2ExchangePool.CallOpts, _eid, _msgType)
}

// EnforcedOptions is a free data retrieval call binding the contract method 0x5535d461.
//
// Solidity: function enforcedOptions(uint32 _eid, uint16 _msgType) view returns(bytes)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCallerSession) EnforcedOptions(_eid uint32, _msgType uint16) ([]byte, error) {
	return _EtherfiL2ExchangePool.Contract.EnforcedOptions(&_EtherfiL2ExchangePool.CallOpts, _eid, _msgType)
}

// GetDstEid is a free data retrieval call binding the contract method 0x59f27530.
//
// Solidity: function getDstEid() view returns(uint32)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCaller) GetDstEid(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _EtherfiL2ExchangePool.contract.Call(opts, &out, "getDstEid")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// GetDstEid is a free data retrieval call binding the contract method 0x59f27530.
//
// Solidity: function getDstEid() view returns(uint32)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) GetDstEid() (uint32, error) {
	return _EtherfiL2ExchangePool.Contract.GetDstEid(&_EtherfiL2ExchangePool.CallOpts)
}

// GetDstEid is a free data retrieval call binding the contract method 0x59f27530.
//
// Solidity: function getDstEid() view returns(uint32)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCallerSession) GetDstEid() (uint32, error) {
	return _EtherfiL2ExchangePool.Contract.GetDstEid(&_EtherfiL2ExchangePool.CallOpts)
}

// GetL2ExchangeRateProvider is a free data retrieval call binding the contract method 0xb3b40845.
//
// Solidity: function getL2ExchangeRateProvider() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCaller) GetL2ExchangeRateProvider(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EtherfiL2ExchangePool.contract.Call(opts, &out, "getL2ExchangeRateProvider")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetL2ExchangeRateProvider is a free data retrieval call binding the contract method 0xb3b40845.
//
// Solidity: function getL2ExchangeRateProvider() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) GetL2ExchangeRateProvider() (common.Address, error) {
	return _EtherfiL2ExchangePool.Contract.GetL2ExchangeRateProvider(&_EtherfiL2ExchangePool.CallOpts)
}

// GetL2ExchangeRateProvider is a free data retrieval call binding the contract method 0xb3b40845.
//
// Solidity: function getL2ExchangeRateProvider() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCallerSession) GetL2ExchangeRateProvider() (common.Address, error) {
	return _EtherfiL2ExchangePool.Contract.GetL2ExchangeRateProvider(&_EtherfiL2ExchangePool.CallOpts)
}

// GetMessenger is a free data retrieval call binding the contract method 0x779c9ad8.
//
// Solidity: function getMessenger() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCaller) GetMessenger(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EtherfiL2ExchangePool.contract.Call(opts, &out, "getMessenger")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetMessenger is a free data retrieval call binding the contract method 0x779c9ad8.
//
// Solidity: function getMessenger() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) GetMessenger() (common.Address, error) {
	return _EtherfiL2ExchangePool.Contract.GetMessenger(&_EtherfiL2ExchangePool.CallOpts)
}

// GetMessenger is a free data retrieval call binding the contract method 0x779c9ad8.
//
// Solidity: function getMessenger() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCallerSession) GetMessenger() (common.Address, error) {
	return _EtherfiL2ExchangePool.Contract.GetMessenger(&_EtherfiL2ExchangePool.CallOpts)
}

// GetRateLimiter is a free data retrieval call binding the contract method 0xa3809768.
//
// Solidity: function getRateLimiter() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCaller) GetRateLimiter(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EtherfiL2ExchangePool.contract.Call(opts, &out, "getRateLimiter")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetRateLimiter is a free data retrieval call binding the contract method 0xa3809768.
//
// Solidity: function getRateLimiter() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) GetRateLimiter() (common.Address, error) {
	return _EtherfiL2ExchangePool.Contract.GetRateLimiter(&_EtherfiL2ExchangePool.CallOpts)
}

// GetRateLimiter is a free data retrieval call binding the contract method 0xa3809768.
//
// Solidity: function getRateLimiter() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCallerSession) GetRateLimiter() (common.Address, error) {
	return _EtherfiL2ExchangePool.Contract.GetRateLimiter(&_EtherfiL2ExchangePool.CallOpts)
}

// GetReceiver is a free data retrieval call binding the contract method 0x98aca922.
//
// Solidity: function getReceiver() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCaller) GetReceiver(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EtherfiL2ExchangePool.contract.Call(opts, &out, "getReceiver")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetReceiver is a free data retrieval call binding the contract method 0x98aca922.
//
// Solidity: function getReceiver() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) GetReceiver() (common.Address, error) {
	return _EtherfiL2ExchangePool.Contract.GetReceiver(&_EtherfiL2ExchangePool.CallOpts)
}

// GetReceiver is a free data retrieval call binding the contract method 0x98aca922.
//
// Solidity: function getReceiver() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCallerSession) GetReceiver() (common.Address, error) {
	return _EtherfiL2ExchangePool.Contract.GetReceiver(&_EtherfiL2ExchangePool.CallOpts)
}

// GetTokenData is a free data retrieval call binding the contract method 0x13ff7e9f.
//
// Solidity: function getTokenData(address tokenIn) view returns((uint256,uint256,uint256,address))
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCaller) GetTokenData(opts *bind.CallOpts, tokenIn common.Address) (L2BaseSyncPoolUpgradeableToken, error) {
	var out []interface{}
	err := _EtherfiL2ExchangePool.contract.Call(opts, &out, "getTokenData", tokenIn)

	if err != nil {
		return *new(L2BaseSyncPoolUpgradeableToken), err
	}

	out0 := *abi.ConvertType(out[0], new(L2BaseSyncPoolUpgradeableToken)).(*L2BaseSyncPoolUpgradeableToken)

	return out0, err

}

// GetTokenData is a free data retrieval call binding the contract method 0x13ff7e9f.
//
// Solidity: function getTokenData(address tokenIn) view returns((uint256,uint256,uint256,address))
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) GetTokenData(tokenIn common.Address) (L2BaseSyncPoolUpgradeableToken, error) {
	return _EtherfiL2ExchangePool.Contract.GetTokenData(&_EtherfiL2ExchangePool.CallOpts, tokenIn)
}

// GetTokenData is a free data retrieval call binding the contract method 0x13ff7e9f.
//
// Solidity: function getTokenData(address tokenIn) view returns((uint256,uint256,uint256,address))
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCallerSession) GetTokenData(tokenIn common.Address) (L2BaseSyncPoolUpgradeableToken, error) {
	return _EtherfiL2ExchangePool.Contract.GetTokenData(&_EtherfiL2ExchangePool.CallOpts, tokenIn)
}

// GetTokenOut is a free data retrieval call binding the contract method 0x4423c7ab.
//
// Solidity: function getTokenOut() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCaller) GetTokenOut(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EtherfiL2ExchangePool.contract.Call(opts, &out, "getTokenOut")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetTokenOut is a free data retrieval call binding the contract method 0x4423c7ab.
//
// Solidity: function getTokenOut() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) GetTokenOut() (common.Address, error) {
	return _EtherfiL2ExchangePool.Contract.GetTokenOut(&_EtherfiL2ExchangePool.CallOpts)
}

// GetTokenOut is a free data retrieval call binding the contract method 0x4423c7ab.
//
// Solidity: function getTokenOut() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCallerSession) GetTokenOut() (common.Address, error) {
	return _EtherfiL2ExchangePool.Contract.GetTokenOut(&_EtherfiL2ExchangePool.CallOpts)
}

// OAppVersion is a free data retrieval call binding the contract method 0x17442b70.
//
// Solidity: function oAppVersion() view returns(uint64 senderVersion, uint64 receiverVersion)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCaller) OAppVersion(opts *bind.CallOpts) (struct {
	SenderVersion   uint64
	ReceiverVersion uint64
}, error) {
	var out []interface{}
	err := _EtherfiL2ExchangePool.contract.Call(opts, &out, "oAppVersion")

	outstruct := new(struct {
		SenderVersion   uint64
		ReceiverVersion uint64
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.SenderVersion = *abi.ConvertType(out[0], new(uint64)).(*uint64)
	outstruct.ReceiverVersion = *abi.ConvertType(out[1], new(uint64)).(*uint64)

	return *outstruct, err

}

// OAppVersion is a free data retrieval call binding the contract method 0x17442b70.
//
// Solidity: function oAppVersion() view returns(uint64 senderVersion, uint64 receiverVersion)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) OAppVersion() (struct {
	SenderVersion   uint64
	ReceiverVersion uint64
}, error) {
	return _EtherfiL2ExchangePool.Contract.OAppVersion(&_EtherfiL2ExchangePool.CallOpts)
}

// OAppVersion is a free data retrieval call binding the contract method 0x17442b70.
//
// Solidity: function oAppVersion() view returns(uint64 senderVersion, uint64 receiverVersion)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCallerSession) OAppVersion() (struct {
	SenderVersion   uint64
	ReceiverVersion uint64
}, error) {
	return _EtherfiL2ExchangePool.Contract.OAppVersion(&_EtherfiL2ExchangePool.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EtherfiL2ExchangePool.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) Owner() (common.Address, error) {
	return _EtherfiL2ExchangePool.Contract.Owner(&_EtherfiL2ExchangePool.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCallerSession) Owner() (common.Address, error) {
	return _EtherfiL2ExchangePool.Contract.Owner(&_EtherfiL2ExchangePool.CallOpts)
}

// Peers is a free data retrieval call binding the contract method 0xbb0b6a53.
//
// Solidity: function peers(uint32 _eid) view returns(bytes32)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCaller) Peers(opts *bind.CallOpts, _eid uint32) ([32]byte, error) {
	var out []interface{}
	err := _EtherfiL2ExchangePool.contract.Call(opts, &out, "peers", _eid)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// Peers is a free data retrieval call binding the contract method 0xbb0b6a53.
//
// Solidity: function peers(uint32 _eid) view returns(bytes32)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) Peers(_eid uint32) ([32]byte, error) {
	return _EtherfiL2ExchangePool.Contract.Peers(&_EtherfiL2ExchangePool.CallOpts, _eid)
}

// Peers is a free data retrieval call binding the contract method 0xbb0b6a53.
//
// Solidity: function peers(uint32 _eid) view returns(bytes32)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCallerSession) Peers(_eid uint32) ([32]byte, error) {
	return _EtherfiL2ExchangePool.Contract.Peers(&_EtherfiL2ExchangePool.CallOpts, _eid)
}

// QuoteSync is a free data retrieval call binding the contract method 0x7d12aef8.
//
// Solidity: function quoteSync(address tokenIn, bytes extraOptions, bool payInLzToken) view returns((uint256,uint256) msgFee)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCaller) QuoteSync(opts *bind.CallOpts, tokenIn common.Address, extraOptions []byte, payInLzToken bool) (MessagingFee, error) {
	var out []interface{}
	err := _EtherfiL2ExchangePool.contract.Call(opts, &out, "quoteSync", tokenIn, extraOptions, payInLzToken)

	if err != nil {
		return *new(MessagingFee), err
	}

	out0 := *abi.ConvertType(out[0], new(MessagingFee)).(*MessagingFee)

	return out0, err

}

// QuoteSync is a free data retrieval call binding the contract method 0x7d12aef8.
//
// Solidity: function quoteSync(address tokenIn, bytes extraOptions, bool payInLzToken) view returns((uint256,uint256) msgFee)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) QuoteSync(tokenIn common.Address, extraOptions []byte, payInLzToken bool) (MessagingFee, error) {
	return _EtherfiL2ExchangePool.Contract.QuoteSync(&_EtherfiL2ExchangePool.CallOpts, tokenIn, extraOptions, payInLzToken)
}

// QuoteSync is a free data retrieval call binding the contract method 0x7d12aef8.
//
// Solidity: function quoteSync(address tokenIn, bytes extraOptions, bool payInLzToken) view returns((uint256,uint256) msgFee)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolCallerSession) QuoteSync(tokenIn common.Address, extraOptions []byte, payInLzToken bool) (MessagingFee, error) {
	return _EtherfiL2ExchangePool.Contract.QuoteSync(&_EtherfiL2ExchangePool.CallOpts, tokenIn, extraOptions, payInLzToken)
}

// Deposit is a paid mutator transaction binding the contract method 0x0efe6a8b.
//
// Solidity: function deposit(address tokenIn, uint256 amountIn, uint256 minAmountOut) payable returns(uint256 amountOut)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactor) Deposit(opts *bind.TransactOpts, tokenIn common.Address, amountIn *big.Int, minAmountOut *big.Int) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.contract.Transact(opts, "deposit", tokenIn, amountIn, minAmountOut)
}

// Deposit is a paid mutator transaction binding the contract method 0x0efe6a8b.
//
// Solidity: function deposit(address tokenIn, uint256 amountIn, uint256 minAmountOut) payable returns(uint256 amountOut)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) Deposit(tokenIn common.Address, amountIn *big.Int, minAmountOut *big.Int) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.Deposit(&_EtherfiL2ExchangePool.TransactOpts, tokenIn, amountIn, minAmountOut)
}

// Deposit is a paid mutator transaction binding the contract method 0x0efe6a8b.
//
// Solidity: function deposit(address tokenIn, uint256 amountIn, uint256 minAmountOut) payable returns(uint256 amountOut)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactorSession) Deposit(tokenIn common.Address, amountIn *big.Int, minAmountOut *big.Int) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.Deposit(&_EtherfiL2ExchangePool.TransactOpts, tokenIn, amountIn, minAmountOut)
}

// Deposit0 is a paid mutator transaction binding the contract method 0x8b6099db.
//
// Solidity: function deposit(address tokenIn, uint256 amountIn, uint256 minAmountOut, address referral) payable returns(uint256 amountOut)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactor) Deposit0(opts *bind.TransactOpts, tokenIn common.Address, amountIn *big.Int, minAmountOut *big.Int, referral common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.contract.Transact(opts, "deposit0", tokenIn, amountIn, minAmountOut, referral)
}

// Deposit0 is a paid mutator transaction binding the contract method 0x8b6099db.
//
// Solidity: function deposit(address tokenIn, uint256 amountIn, uint256 minAmountOut, address referral) payable returns(uint256 amountOut)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) Deposit0(tokenIn common.Address, amountIn *big.Int, minAmountOut *big.Int, referral common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.Deposit0(&_EtherfiL2ExchangePool.TransactOpts, tokenIn, amountIn, minAmountOut, referral)
}

// Deposit0 is a paid mutator transaction binding the contract method 0x8b6099db.
//
// Solidity: function deposit(address tokenIn, uint256 amountIn, uint256 minAmountOut, address referral) payable returns(uint256 amountOut)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactorSession) Deposit0(tokenIn common.Address, amountIn *big.Int, minAmountOut *big.Int, referral common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.Deposit0(&_EtherfiL2ExchangePool.TransactOpts, tokenIn, amountIn, minAmountOut, referral)
}

// Initialize is a paid mutator transaction binding the contract method 0xb566c0da.
//
// Solidity: function initialize(address l2ExchangeRateProvider, address rateLimiter, address tokenOut, uint32 dstEid, address messenger, address receiver, address delegate) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactor) Initialize(opts *bind.TransactOpts, l2ExchangeRateProvider common.Address, rateLimiter common.Address, tokenOut common.Address, dstEid uint32, messenger common.Address, receiver common.Address, delegate common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.contract.Transact(opts, "initialize", l2ExchangeRateProvider, rateLimiter, tokenOut, dstEid, messenger, receiver, delegate)
}

// Initialize is a paid mutator transaction binding the contract method 0xb566c0da.
//
// Solidity: function initialize(address l2ExchangeRateProvider, address rateLimiter, address tokenOut, uint32 dstEid, address messenger, address receiver, address delegate) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) Initialize(l2ExchangeRateProvider common.Address, rateLimiter common.Address, tokenOut common.Address, dstEid uint32, messenger common.Address, receiver common.Address, delegate common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.Initialize(&_EtherfiL2ExchangePool.TransactOpts, l2ExchangeRateProvider, rateLimiter, tokenOut, dstEid, messenger, receiver, delegate)
}

// Initialize is a paid mutator transaction binding the contract method 0xb566c0da.
//
// Solidity: function initialize(address l2ExchangeRateProvider, address rateLimiter, address tokenOut, uint32 dstEid, address messenger, address receiver, address delegate) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactorSession) Initialize(l2ExchangeRateProvider common.Address, rateLimiter common.Address, tokenOut common.Address, dstEid uint32, messenger common.Address, receiver common.Address, delegate common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.Initialize(&_EtherfiL2ExchangePool.TransactOpts, l2ExchangeRateProvider, rateLimiter, tokenOut, dstEid, messenger, receiver, delegate)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) RenounceOwnership() (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.RenounceOwnership(&_EtherfiL2ExchangePool.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.RenounceOwnership(&_EtherfiL2ExchangePool.TransactOpts)
}

// SetDelegate is a paid mutator transaction binding the contract method 0xca5eb5e1.
//
// Solidity: function setDelegate(address _delegate) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactor) SetDelegate(opts *bind.TransactOpts, _delegate common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.contract.Transact(opts, "setDelegate", _delegate)
}

// SetDelegate is a paid mutator transaction binding the contract method 0xca5eb5e1.
//
// Solidity: function setDelegate(address _delegate) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) SetDelegate(_delegate common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetDelegate(&_EtherfiL2ExchangePool.TransactOpts, _delegate)
}

// SetDelegate is a paid mutator transaction binding the contract method 0xca5eb5e1.
//
// Solidity: function setDelegate(address _delegate) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactorSession) SetDelegate(_delegate common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetDelegate(&_EtherfiL2ExchangePool.TransactOpts, _delegate)
}

// SetDstEid is a paid mutator transaction binding the contract method 0x0d14c92e.
//
// Solidity: function setDstEid(uint32 dstEid) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactor) SetDstEid(opts *bind.TransactOpts, dstEid uint32) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.contract.Transact(opts, "setDstEid", dstEid)
}

// SetDstEid is a paid mutator transaction binding the contract method 0x0d14c92e.
//
// Solidity: function setDstEid(uint32 dstEid) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) SetDstEid(dstEid uint32) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetDstEid(&_EtherfiL2ExchangePool.TransactOpts, dstEid)
}

// SetDstEid is a paid mutator transaction binding the contract method 0x0d14c92e.
//
// Solidity: function setDstEid(uint32 dstEid) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactorSession) SetDstEid(dstEid uint32) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetDstEid(&_EtherfiL2ExchangePool.TransactOpts, dstEid)
}

// SetEnforcedOptions is a paid mutator transaction binding the contract method 0xb98bd070.
//
// Solidity: function setEnforcedOptions((uint32,uint16,bytes)[] _enforcedOptions) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactor) SetEnforcedOptions(opts *bind.TransactOpts, _enforcedOptions []EnforcedOptionParam) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.contract.Transact(opts, "setEnforcedOptions", _enforcedOptions)
}

// SetEnforcedOptions is a paid mutator transaction binding the contract method 0xb98bd070.
//
// Solidity: function setEnforcedOptions((uint32,uint16,bytes)[] _enforcedOptions) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) SetEnforcedOptions(_enforcedOptions []EnforcedOptionParam) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetEnforcedOptions(&_EtherfiL2ExchangePool.TransactOpts, _enforcedOptions)
}

// SetEnforcedOptions is a paid mutator transaction binding the contract method 0xb98bd070.
//
// Solidity: function setEnforcedOptions((uint32,uint16,bytes)[] _enforcedOptions) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactorSession) SetEnforcedOptions(_enforcedOptions []EnforcedOptionParam) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetEnforcedOptions(&_EtherfiL2ExchangePool.TransactOpts, _enforcedOptions)
}

// SetL1TokenIn is a paid mutator transaction binding the contract method 0xd038c4a9.
//
// Solidity: function setL1TokenIn(address l2TokenIn, address l1TokenIn) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactor) SetL1TokenIn(opts *bind.TransactOpts, l2TokenIn common.Address, l1TokenIn common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.contract.Transact(opts, "setL1TokenIn", l2TokenIn, l1TokenIn)
}

// SetL1TokenIn is a paid mutator transaction binding the contract method 0xd038c4a9.
//
// Solidity: function setL1TokenIn(address l2TokenIn, address l1TokenIn) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) SetL1TokenIn(l2TokenIn common.Address, l1TokenIn common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetL1TokenIn(&_EtherfiL2ExchangePool.TransactOpts, l2TokenIn, l1TokenIn)
}

// SetL1TokenIn is a paid mutator transaction binding the contract method 0xd038c4a9.
//
// Solidity: function setL1TokenIn(address l2TokenIn, address l1TokenIn) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactorSession) SetL1TokenIn(l2TokenIn common.Address, l1TokenIn common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetL1TokenIn(&_EtherfiL2ExchangePool.TransactOpts, l2TokenIn, l1TokenIn)
}

// SetL2ExchangeRateProvider is a paid mutator transaction binding the contract method 0x293e2fb5.
//
// Solidity: function setL2ExchangeRateProvider(address l2ExchangeRateProvider) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactor) SetL2ExchangeRateProvider(opts *bind.TransactOpts, l2ExchangeRateProvider common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.contract.Transact(opts, "setL2ExchangeRateProvider", l2ExchangeRateProvider)
}

// SetL2ExchangeRateProvider is a paid mutator transaction binding the contract method 0x293e2fb5.
//
// Solidity: function setL2ExchangeRateProvider(address l2ExchangeRateProvider) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) SetL2ExchangeRateProvider(l2ExchangeRateProvider common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetL2ExchangeRateProvider(&_EtherfiL2ExchangePool.TransactOpts, l2ExchangeRateProvider)
}

// SetL2ExchangeRateProvider is a paid mutator transaction binding the contract method 0x293e2fb5.
//
// Solidity: function setL2ExchangeRateProvider(address l2ExchangeRateProvider) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactorSession) SetL2ExchangeRateProvider(l2ExchangeRateProvider common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetL2ExchangeRateProvider(&_EtherfiL2ExchangePool.TransactOpts, l2ExchangeRateProvider)
}

// SetMessenger is a paid mutator transaction binding the contract method 0x66285967.
//
// Solidity: function setMessenger(address messenger) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactor) SetMessenger(opts *bind.TransactOpts, messenger common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.contract.Transact(opts, "setMessenger", messenger)
}

// SetMessenger is a paid mutator transaction binding the contract method 0x66285967.
//
// Solidity: function setMessenger(address messenger) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) SetMessenger(messenger common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetMessenger(&_EtherfiL2ExchangePool.TransactOpts, messenger)
}

// SetMessenger is a paid mutator transaction binding the contract method 0x66285967.
//
// Solidity: function setMessenger(address messenger) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactorSession) SetMessenger(messenger common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetMessenger(&_EtherfiL2ExchangePool.TransactOpts, messenger)
}

// SetMinSyncAmount is a paid mutator transaction binding the contract method 0x9388bd52.
//
// Solidity: function setMinSyncAmount(address tokenIn, uint256 minSyncAmount) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactor) SetMinSyncAmount(opts *bind.TransactOpts, tokenIn common.Address, minSyncAmount *big.Int) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.contract.Transact(opts, "setMinSyncAmount", tokenIn, minSyncAmount)
}

// SetMinSyncAmount is a paid mutator transaction binding the contract method 0x9388bd52.
//
// Solidity: function setMinSyncAmount(address tokenIn, uint256 minSyncAmount) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) SetMinSyncAmount(tokenIn common.Address, minSyncAmount *big.Int) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetMinSyncAmount(&_EtherfiL2ExchangePool.TransactOpts, tokenIn, minSyncAmount)
}

// SetMinSyncAmount is a paid mutator transaction binding the contract method 0x9388bd52.
//
// Solidity: function setMinSyncAmount(address tokenIn, uint256 minSyncAmount) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactorSession) SetMinSyncAmount(tokenIn common.Address, minSyncAmount *big.Int) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetMinSyncAmount(&_EtherfiL2ExchangePool.TransactOpts, tokenIn, minSyncAmount)
}

// SetPeer is a paid mutator transaction binding the contract method 0x3400288b.
//
// Solidity: function setPeer(uint32 _eid, bytes32 _peer) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactor) SetPeer(opts *bind.TransactOpts, _eid uint32, _peer [32]byte) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.contract.Transact(opts, "setPeer", _eid, _peer)
}

// SetPeer is a paid mutator transaction binding the contract method 0x3400288b.
//
// Solidity: function setPeer(uint32 _eid, bytes32 _peer) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) SetPeer(_eid uint32, _peer [32]byte) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetPeer(&_EtherfiL2ExchangePool.TransactOpts, _eid, _peer)
}

// SetPeer is a paid mutator transaction binding the contract method 0x3400288b.
//
// Solidity: function setPeer(uint32 _eid, bytes32 _peer) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactorSession) SetPeer(_eid uint32, _peer [32]byte) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetPeer(&_EtherfiL2ExchangePool.TransactOpts, _eid, _peer)
}

// SetRateLimiter is a paid mutator transaction binding the contract method 0xf018d7c0.
//
// Solidity: function setRateLimiter(address rateLimiter) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactor) SetRateLimiter(opts *bind.TransactOpts, rateLimiter common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.contract.Transact(opts, "setRateLimiter", rateLimiter)
}

// SetRateLimiter is a paid mutator transaction binding the contract method 0xf018d7c0.
//
// Solidity: function setRateLimiter(address rateLimiter) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) SetRateLimiter(rateLimiter common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetRateLimiter(&_EtherfiL2ExchangePool.TransactOpts, rateLimiter)
}

// SetRateLimiter is a paid mutator transaction binding the contract method 0xf018d7c0.
//
// Solidity: function setRateLimiter(address rateLimiter) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactorSession) SetRateLimiter(rateLimiter common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetRateLimiter(&_EtherfiL2ExchangePool.TransactOpts, rateLimiter)
}

// SetReceiver is a paid mutator transaction binding the contract method 0x718da7ee.
//
// Solidity: function setReceiver(address receiver) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactor) SetReceiver(opts *bind.TransactOpts, receiver common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.contract.Transact(opts, "setReceiver", receiver)
}

// SetReceiver is a paid mutator transaction binding the contract method 0x718da7ee.
//
// Solidity: function setReceiver(address receiver) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) SetReceiver(receiver common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetReceiver(&_EtherfiL2ExchangePool.TransactOpts, receiver)
}

// SetReceiver is a paid mutator transaction binding the contract method 0x718da7ee.
//
// Solidity: function setReceiver(address receiver) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactorSession) SetReceiver(receiver common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetReceiver(&_EtherfiL2ExchangePool.TransactOpts, receiver)
}

// SetTokenOut is a paid mutator transaction binding the contract method 0xc158910d.
//
// Solidity: function setTokenOut(address tokenOut) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactor) SetTokenOut(opts *bind.TransactOpts, tokenOut common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.contract.Transact(opts, "setTokenOut", tokenOut)
}

// SetTokenOut is a paid mutator transaction binding the contract method 0xc158910d.
//
// Solidity: function setTokenOut(address tokenOut) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) SetTokenOut(tokenOut common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetTokenOut(&_EtherfiL2ExchangePool.TransactOpts, tokenOut)
}

// SetTokenOut is a paid mutator transaction binding the contract method 0xc158910d.
//
// Solidity: function setTokenOut(address tokenOut) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactorSession) SetTokenOut(tokenOut common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.SetTokenOut(&_EtherfiL2ExchangePool.TransactOpts, tokenOut)
}

// Sync is a paid mutator transaction binding the contract method 0x03e74675.
//
// Solidity: function sync(address tokenIn, bytes extraOptions, (uint256,uint256) fee) payable returns(uint256 unsyncedAmountIn, uint256 unsyncedAmountOut)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactor) Sync(opts *bind.TransactOpts, tokenIn common.Address, extraOptions []byte, fee MessagingFee) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.contract.Transact(opts, "sync", tokenIn, extraOptions, fee)
}

// Sync is a paid mutator transaction binding the contract method 0x03e74675.
//
// Solidity: function sync(address tokenIn, bytes extraOptions, (uint256,uint256) fee) payable returns(uint256 unsyncedAmountIn, uint256 unsyncedAmountOut)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) Sync(tokenIn common.Address, extraOptions []byte, fee MessagingFee) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.Sync(&_EtherfiL2ExchangePool.TransactOpts, tokenIn, extraOptions, fee)
}

// Sync is a paid mutator transaction binding the contract method 0x03e74675.
//
// Solidity: function sync(address tokenIn, bytes extraOptions, (uint256,uint256) fee) payable returns(uint256 unsyncedAmountIn, uint256 unsyncedAmountOut)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactorSession) Sync(tokenIn common.Address, extraOptions []byte, fee MessagingFee) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.Sync(&_EtherfiL2ExchangePool.TransactOpts, tokenIn, extraOptions, fee)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.TransferOwnership(&_EtherfiL2ExchangePool.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangePool.Contract.TransferOwnership(&_EtherfiL2ExchangePool.TransactOpts, newOwner)
}

// EtherfiL2ExchangePoolDepositIterator is returned from FilterDeposit and is used to iterate over the raw logs and unpacked data for Deposit events raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolDepositIterator struct {
	Event *EtherfiL2ExchangePoolDeposit // Event containing the contract specifics and raw log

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
func (it *EtherfiL2ExchangePoolDepositIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EtherfiL2ExchangePoolDeposit)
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
		it.Event = new(EtherfiL2ExchangePoolDeposit)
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
func (it *EtherfiL2ExchangePoolDepositIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EtherfiL2ExchangePoolDepositIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EtherfiL2ExchangePoolDeposit represents a Deposit event raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolDeposit struct {
	TokenIn   common.Address
	AmountIn  *big.Int
	AmountOut *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterDeposit is a free log retrieval operation binding the contract event 0x90890809c654f11d6e72a28fa60149770a0d11ec6c92319d6ceb2bb0a4ea1a15.
//
// Solidity: event Deposit(address indexed tokenIn, uint256 amountIn, uint256 amountOut)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) FilterDeposit(opts *bind.FilterOpts, tokenIn []common.Address) (*EtherfiL2ExchangePoolDepositIterator, error) {

	var tokenInRule []interface{}
	for _, tokenInItem := range tokenIn {
		tokenInRule = append(tokenInRule, tokenInItem)
	}

	logs, sub, err := _EtherfiL2ExchangePool.contract.FilterLogs(opts, "Deposit", tokenInRule)
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangePoolDepositIterator{contract: _EtherfiL2ExchangePool.contract, event: "Deposit", logs: logs, sub: sub}, nil
}

// WatchDeposit is a free log subscription operation binding the contract event 0x90890809c654f11d6e72a28fa60149770a0d11ec6c92319d6ceb2bb0a4ea1a15.
//
// Solidity: event Deposit(address indexed tokenIn, uint256 amountIn, uint256 amountOut)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) WatchDeposit(opts *bind.WatchOpts, sink chan<- *EtherfiL2ExchangePoolDeposit, tokenIn []common.Address) (event.Subscription, error) {

	var tokenInRule []interface{}
	for _, tokenInItem := range tokenIn {
		tokenInRule = append(tokenInRule, tokenInItem)
	}

	logs, sub, err := _EtherfiL2ExchangePool.contract.WatchLogs(opts, "Deposit", tokenInRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EtherfiL2ExchangePoolDeposit)
				if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "Deposit", log); err != nil {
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

// ParseDeposit is a log parse operation binding the contract event 0x90890809c654f11d6e72a28fa60149770a0d11ec6c92319d6ceb2bb0a4ea1a15.
//
// Solidity: event Deposit(address indexed tokenIn, uint256 amountIn, uint256 amountOut)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) ParseDeposit(log types.Log) (*EtherfiL2ExchangePoolDeposit, error) {
	event := new(EtherfiL2ExchangePoolDeposit)
	if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "Deposit", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EtherfiL2ExchangePoolDepositWithReferralIterator is returned from FilterDepositWithReferral and is used to iterate over the raw logs and unpacked data for DepositWithReferral events raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolDepositWithReferralIterator struct {
	Event *EtherfiL2ExchangePoolDepositWithReferral // Event containing the contract specifics and raw log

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
func (it *EtherfiL2ExchangePoolDepositWithReferralIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EtherfiL2ExchangePoolDepositWithReferral)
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
		it.Event = new(EtherfiL2ExchangePoolDepositWithReferral)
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
func (it *EtherfiL2ExchangePoolDepositWithReferralIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EtherfiL2ExchangePoolDepositWithReferralIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EtherfiL2ExchangePoolDepositWithReferral represents a DepositWithReferral event raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolDepositWithReferral struct {
	Sender   common.Address
	Amount   *big.Int
	Referral common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterDepositWithReferral is a free log retrieval operation binding the contract event 0x66bfea63a3d589c5d7bbe344440ccf4b219832ab3266091fbf2d8875fbf065b8.
//
// Solidity: event DepositWithReferral(address indexed sender, uint256 amount, address referral)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) FilterDepositWithReferral(opts *bind.FilterOpts, sender []common.Address) (*EtherfiL2ExchangePoolDepositWithReferralIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _EtherfiL2ExchangePool.contract.FilterLogs(opts, "DepositWithReferral", senderRule)
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangePoolDepositWithReferralIterator{contract: _EtherfiL2ExchangePool.contract, event: "DepositWithReferral", logs: logs, sub: sub}, nil
}

// WatchDepositWithReferral is a free log subscription operation binding the contract event 0x66bfea63a3d589c5d7bbe344440ccf4b219832ab3266091fbf2d8875fbf065b8.
//
// Solidity: event DepositWithReferral(address indexed sender, uint256 amount, address referral)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) WatchDepositWithReferral(opts *bind.WatchOpts, sink chan<- *EtherfiL2ExchangePoolDepositWithReferral, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _EtherfiL2ExchangePool.contract.WatchLogs(opts, "DepositWithReferral", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EtherfiL2ExchangePoolDepositWithReferral)
				if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "DepositWithReferral", log); err != nil {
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

// ParseDepositWithReferral is a log parse operation binding the contract event 0x66bfea63a3d589c5d7bbe344440ccf4b219832ab3266091fbf2d8875fbf065b8.
//
// Solidity: event DepositWithReferral(address indexed sender, uint256 amount, address referral)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) ParseDepositWithReferral(log types.Log) (*EtherfiL2ExchangePoolDepositWithReferral, error) {
	event := new(EtherfiL2ExchangePoolDepositWithReferral)
	if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "DepositWithReferral", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EtherfiL2ExchangePoolDstEidSetIterator is returned from FilterDstEidSet and is used to iterate over the raw logs and unpacked data for DstEidSet events raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolDstEidSetIterator struct {
	Event *EtherfiL2ExchangePoolDstEidSet // Event containing the contract specifics and raw log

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
func (it *EtherfiL2ExchangePoolDstEidSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EtherfiL2ExchangePoolDstEidSet)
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
		it.Event = new(EtherfiL2ExchangePoolDstEidSet)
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
func (it *EtherfiL2ExchangePoolDstEidSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EtherfiL2ExchangePoolDstEidSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EtherfiL2ExchangePoolDstEidSet represents a DstEidSet event raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolDstEidSet struct {
	DstEid uint32
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterDstEidSet is a free log retrieval operation binding the contract event 0xe6d4148fa8480ba4cb586ab5df8951ddaeddaab62b2a0dc1ad370bc198cb4ce4.
//
// Solidity: event DstEidSet(uint32 dstEid)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) FilterDstEidSet(opts *bind.FilterOpts) (*EtherfiL2ExchangePoolDstEidSetIterator, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.FilterLogs(opts, "DstEidSet")
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangePoolDstEidSetIterator{contract: _EtherfiL2ExchangePool.contract, event: "DstEidSet", logs: logs, sub: sub}, nil
}

// WatchDstEidSet is a free log subscription operation binding the contract event 0xe6d4148fa8480ba4cb586ab5df8951ddaeddaab62b2a0dc1ad370bc198cb4ce4.
//
// Solidity: event DstEidSet(uint32 dstEid)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) WatchDstEidSet(opts *bind.WatchOpts, sink chan<- *EtherfiL2ExchangePoolDstEidSet) (event.Subscription, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.WatchLogs(opts, "DstEidSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EtherfiL2ExchangePoolDstEidSet)
				if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "DstEidSet", log); err != nil {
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

// ParseDstEidSet is a log parse operation binding the contract event 0xe6d4148fa8480ba4cb586ab5df8951ddaeddaab62b2a0dc1ad370bc198cb4ce4.
//
// Solidity: event DstEidSet(uint32 dstEid)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) ParseDstEidSet(log types.Log) (*EtherfiL2ExchangePoolDstEidSet, error) {
	event := new(EtherfiL2ExchangePoolDstEidSet)
	if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "DstEidSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EtherfiL2ExchangePoolEnforcedOptionSetIterator is returned from FilterEnforcedOptionSet and is used to iterate over the raw logs and unpacked data for EnforcedOptionSet events raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolEnforcedOptionSetIterator struct {
	Event *EtherfiL2ExchangePoolEnforcedOptionSet // Event containing the contract specifics and raw log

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
func (it *EtherfiL2ExchangePoolEnforcedOptionSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EtherfiL2ExchangePoolEnforcedOptionSet)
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
		it.Event = new(EtherfiL2ExchangePoolEnforcedOptionSet)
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
func (it *EtherfiL2ExchangePoolEnforcedOptionSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EtherfiL2ExchangePoolEnforcedOptionSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EtherfiL2ExchangePoolEnforcedOptionSet represents a EnforcedOptionSet event raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolEnforcedOptionSet struct {
	EnforcedOptions []EnforcedOptionParam
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterEnforcedOptionSet is a free log retrieval operation binding the contract event 0xbe4864a8e820971c0247f5992e2da559595f7bf076a21cb5928d443d2a13b674.
//
// Solidity: event EnforcedOptionSet((uint32,uint16,bytes)[] _enforcedOptions)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) FilterEnforcedOptionSet(opts *bind.FilterOpts) (*EtherfiL2ExchangePoolEnforcedOptionSetIterator, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.FilterLogs(opts, "EnforcedOptionSet")
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangePoolEnforcedOptionSetIterator{contract: _EtherfiL2ExchangePool.contract, event: "EnforcedOptionSet", logs: logs, sub: sub}, nil
}

// WatchEnforcedOptionSet is a free log subscription operation binding the contract event 0xbe4864a8e820971c0247f5992e2da559595f7bf076a21cb5928d443d2a13b674.
//
// Solidity: event EnforcedOptionSet((uint32,uint16,bytes)[] _enforcedOptions)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) WatchEnforcedOptionSet(opts *bind.WatchOpts, sink chan<- *EtherfiL2ExchangePoolEnforcedOptionSet) (event.Subscription, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.WatchLogs(opts, "EnforcedOptionSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EtherfiL2ExchangePoolEnforcedOptionSet)
				if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "EnforcedOptionSet", log); err != nil {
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

// ParseEnforcedOptionSet is a log parse operation binding the contract event 0xbe4864a8e820971c0247f5992e2da559595f7bf076a21cb5928d443d2a13b674.
//
// Solidity: event EnforcedOptionSet((uint32,uint16,bytes)[] _enforcedOptions)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) ParseEnforcedOptionSet(log types.Log) (*EtherfiL2ExchangePoolEnforcedOptionSet, error) {
	event := new(EtherfiL2ExchangePoolEnforcedOptionSet)
	if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "EnforcedOptionSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EtherfiL2ExchangePoolInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolInitializedIterator struct {
	Event *EtherfiL2ExchangePoolInitialized // Event containing the contract specifics and raw log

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
func (it *EtherfiL2ExchangePoolInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EtherfiL2ExchangePoolInitialized)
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
		it.Event = new(EtherfiL2ExchangePoolInitialized)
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
func (it *EtherfiL2ExchangePoolInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EtherfiL2ExchangePoolInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EtherfiL2ExchangePoolInitialized represents a Initialized event raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) FilterInitialized(opts *bind.FilterOpts) (*EtherfiL2ExchangePoolInitializedIterator, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangePoolInitializedIterator{contract: _EtherfiL2ExchangePool.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *EtherfiL2ExchangePoolInitialized) (event.Subscription, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EtherfiL2ExchangePoolInitialized)
				if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "Initialized", log); err != nil {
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

// ParseInitialized is a log parse operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) ParseInitialized(log types.Log) (*EtherfiL2ExchangePoolInitialized, error) {
	event := new(EtherfiL2ExchangePoolInitialized)
	if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EtherfiL2ExchangePoolL1TokenInSetIterator is returned from FilterL1TokenInSet and is used to iterate over the raw logs and unpacked data for L1TokenInSet events raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolL1TokenInSetIterator struct {
	Event *EtherfiL2ExchangePoolL1TokenInSet // Event containing the contract specifics and raw log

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
func (it *EtherfiL2ExchangePoolL1TokenInSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EtherfiL2ExchangePoolL1TokenInSet)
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
		it.Event = new(EtherfiL2ExchangePoolL1TokenInSet)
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
func (it *EtherfiL2ExchangePoolL1TokenInSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EtherfiL2ExchangePoolL1TokenInSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EtherfiL2ExchangePoolL1TokenInSet represents a L1TokenInSet event raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolL1TokenInSet struct {
	TokenIn   common.Address
	L1TokenIn common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterL1TokenInSet is a free log retrieval operation binding the contract event 0xef31c3aa06f1248be5c6b6e1e2d20eadd1a9b8ba067380b4a303ef49f9a489ac.
//
// Solidity: event L1TokenInSet(address tokenIn, address l1TokenIn)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) FilterL1TokenInSet(opts *bind.FilterOpts) (*EtherfiL2ExchangePoolL1TokenInSetIterator, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.FilterLogs(opts, "L1TokenInSet")
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangePoolL1TokenInSetIterator{contract: _EtherfiL2ExchangePool.contract, event: "L1TokenInSet", logs: logs, sub: sub}, nil
}

// WatchL1TokenInSet is a free log subscription operation binding the contract event 0xef31c3aa06f1248be5c6b6e1e2d20eadd1a9b8ba067380b4a303ef49f9a489ac.
//
// Solidity: event L1TokenInSet(address tokenIn, address l1TokenIn)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) WatchL1TokenInSet(opts *bind.WatchOpts, sink chan<- *EtherfiL2ExchangePoolL1TokenInSet) (event.Subscription, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.WatchLogs(opts, "L1TokenInSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EtherfiL2ExchangePoolL1TokenInSet)
				if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "L1TokenInSet", log); err != nil {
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

// ParseL1TokenInSet is a log parse operation binding the contract event 0xef31c3aa06f1248be5c6b6e1e2d20eadd1a9b8ba067380b4a303ef49f9a489ac.
//
// Solidity: event L1TokenInSet(address tokenIn, address l1TokenIn)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) ParseL1TokenInSet(log types.Log) (*EtherfiL2ExchangePoolL1TokenInSet, error) {
	event := new(EtherfiL2ExchangePoolL1TokenInSet)
	if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "L1TokenInSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EtherfiL2ExchangePoolL2ExchangeRateProviderSetIterator is returned from FilterL2ExchangeRateProviderSet and is used to iterate over the raw logs and unpacked data for L2ExchangeRateProviderSet events raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolL2ExchangeRateProviderSetIterator struct {
	Event *EtherfiL2ExchangePoolL2ExchangeRateProviderSet // Event containing the contract specifics and raw log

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
func (it *EtherfiL2ExchangePoolL2ExchangeRateProviderSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EtherfiL2ExchangePoolL2ExchangeRateProviderSet)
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
		it.Event = new(EtherfiL2ExchangePoolL2ExchangeRateProviderSet)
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
func (it *EtherfiL2ExchangePoolL2ExchangeRateProviderSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EtherfiL2ExchangePoolL2ExchangeRateProviderSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EtherfiL2ExchangePoolL2ExchangeRateProviderSet represents a L2ExchangeRateProviderSet event raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolL2ExchangeRateProviderSet struct {
	L2ExchangeRateProvider common.Address
	Raw                    types.Log // Blockchain specific contextual infos
}

// FilterL2ExchangeRateProviderSet is a free log retrieval operation binding the contract event 0x4a0f73c7c1971268d36d35f4aa566bc6bf4d11a95048a36db084492132ab6f74.
//
// Solidity: event L2ExchangeRateProviderSet(address l2ExchangeRateProvider)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) FilterL2ExchangeRateProviderSet(opts *bind.FilterOpts) (*EtherfiL2ExchangePoolL2ExchangeRateProviderSetIterator, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.FilterLogs(opts, "L2ExchangeRateProviderSet")
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangePoolL2ExchangeRateProviderSetIterator{contract: _EtherfiL2ExchangePool.contract, event: "L2ExchangeRateProviderSet", logs: logs, sub: sub}, nil
}

// WatchL2ExchangeRateProviderSet is a free log subscription operation binding the contract event 0x4a0f73c7c1971268d36d35f4aa566bc6bf4d11a95048a36db084492132ab6f74.
//
// Solidity: event L2ExchangeRateProviderSet(address l2ExchangeRateProvider)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) WatchL2ExchangeRateProviderSet(opts *bind.WatchOpts, sink chan<- *EtherfiL2ExchangePoolL2ExchangeRateProviderSet) (event.Subscription, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.WatchLogs(opts, "L2ExchangeRateProviderSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EtherfiL2ExchangePoolL2ExchangeRateProviderSet)
				if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "L2ExchangeRateProviderSet", log); err != nil {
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

// ParseL2ExchangeRateProviderSet is a log parse operation binding the contract event 0x4a0f73c7c1971268d36d35f4aa566bc6bf4d11a95048a36db084492132ab6f74.
//
// Solidity: event L2ExchangeRateProviderSet(address l2ExchangeRateProvider)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) ParseL2ExchangeRateProviderSet(log types.Log) (*EtherfiL2ExchangePoolL2ExchangeRateProviderSet, error) {
	event := new(EtherfiL2ExchangePoolL2ExchangeRateProviderSet)
	if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "L2ExchangeRateProviderSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EtherfiL2ExchangePoolMessengerSetIterator is returned from FilterMessengerSet and is used to iterate over the raw logs and unpacked data for MessengerSet events raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolMessengerSetIterator struct {
	Event *EtherfiL2ExchangePoolMessengerSet // Event containing the contract specifics and raw log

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
func (it *EtherfiL2ExchangePoolMessengerSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EtherfiL2ExchangePoolMessengerSet)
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
		it.Event = new(EtherfiL2ExchangePoolMessengerSet)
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
func (it *EtherfiL2ExchangePoolMessengerSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EtherfiL2ExchangePoolMessengerSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EtherfiL2ExchangePoolMessengerSet represents a MessengerSet event raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolMessengerSet struct {
	Messenger common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterMessengerSet is a free log retrieval operation binding the contract event 0xaf53bfd91676a5f7c3d8a2bcd6a9df83b50bde13a00670e3db6a6cefa04823bc.
//
// Solidity: event MessengerSet(address messenger)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) FilterMessengerSet(opts *bind.FilterOpts) (*EtherfiL2ExchangePoolMessengerSetIterator, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.FilterLogs(opts, "MessengerSet")
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangePoolMessengerSetIterator{contract: _EtherfiL2ExchangePool.contract, event: "MessengerSet", logs: logs, sub: sub}, nil
}

// WatchMessengerSet is a free log subscription operation binding the contract event 0xaf53bfd91676a5f7c3d8a2bcd6a9df83b50bde13a00670e3db6a6cefa04823bc.
//
// Solidity: event MessengerSet(address messenger)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) WatchMessengerSet(opts *bind.WatchOpts, sink chan<- *EtherfiL2ExchangePoolMessengerSet) (event.Subscription, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.WatchLogs(opts, "MessengerSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EtherfiL2ExchangePoolMessengerSet)
				if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "MessengerSet", log); err != nil {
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

// ParseMessengerSet is a log parse operation binding the contract event 0xaf53bfd91676a5f7c3d8a2bcd6a9df83b50bde13a00670e3db6a6cefa04823bc.
//
// Solidity: event MessengerSet(address messenger)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) ParseMessengerSet(log types.Log) (*EtherfiL2ExchangePoolMessengerSet, error) {
	event := new(EtherfiL2ExchangePoolMessengerSet)
	if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "MessengerSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EtherfiL2ExchangePoolMinSyncAmountSetIterator is returned from FilterMinSyncAmountSet and is used to iterate over the raw logs and unpacked data for MinSyncAmountSet events raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolMinSyncAmountSetIterator struct {
	Event *EtherfiL2ExchangePoolMinSyncAmountSet // Event containing the contract specifics and raw log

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
func (it *EtherfiL2ExchangePoolMinSyncAmountSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EtherfiL2ExchangePoolMinSyncAmountSet)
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
		it.Event = new(EtherfiL2ExchangePoolMinSyncAmountSet)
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
func (it *EtherfiL2ExchangePoolMinSyncAmountSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EtherfiL2ExchangePoolMinSyncAmountSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EtherfiL2ExchangePoolMinSyncAmountSet represents a MinSyncAmountSet event raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolMinSyncAmountSet struct {
	TokenIn       common.Address
	MinSyncAmount *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterMinSyncAmountSet is a free log retrieval operation binding the contract event 0x94ba8d5f7922370aad18b707619f668a8fd07cbdf364eeaa6a048e737c9f2a82.
//
// Solidity: event MinSyncAmountSet(address tokenIn, uint256 minSyncAmount)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) FilterMinSyncAmountSet(opts *bind.FilterOpts) (*EtherfiL2ExchangePoolMinSyncAmountSetIterator, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.FilterLogs(opts, "MinSyncAmountSet")
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangePoolMinSyncAmountSetIterator{contract: _EtherfiL2ExchangePool.contract, event: "MinSyncAmountSet", logs: logs, sub: sub}, nil
}

// WatchMinSyncAmountSet is a free log subscription operation binding the contract event 0x94ba8d5f7922370aad18b707619f668a8fd07cbdf364eeaa6a048e737c9f2a82.
//
// Solidity: event MinSyncAmountSet(address tokenIn, uint256 minSyncAmount)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) WatchMinSyncAmountSet(opts *bind.WatchOpts, sink chan<- *EtherfiL2ExchangePoolMinSyncAmountSet) (event.Subscription, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.WatchLogs(opts, "MinSyncAmountSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EtherfiL2ExchangePoolMinSyncAmountSet)
				if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "MinSyncAmountSet", log); err != nil {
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

// ParseMinSyncAmountSet is a log parse operation binding the contract event 0x94ba8d5f7922370aad18b707619f668a8fd07cbdf364eeaa6a048e737c9f2a82.
//
// Solidity: event MinSyncAmountSet(address tokenIn, uint256 minSyncAmount)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) ParseMinSyncAmountSet(log types.Log) (*EtherfiL2ExchangePoolMinSyncAmountSet, error) {
	event := new(EtherfiL2ExchangePoolMinSyncAmountSet)
	if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "MinSyncAmountSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EtherfiL2ExchangePoolOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolOwnershipTransferredIterator struct {
	Event *EtherfiL2ExchangePoolOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *EtherfiL2ExchangePoolOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EtherfiL2ExchangePoolOwnershipTransferred)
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
		it.Event = new(EtherfiL2ExchangePoolOwnershipTransferred)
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
func (it *EtherfiL2ExchangePoolOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EtherfiL2ExchangePoolOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EtherfiL2ExchangePoolOwnershipTransferred represents a OwnershipTransferred event raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*EtherfiL2ExchangePoolOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _EtherfiL2ExchangePool.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangePoolOwnershipTransferredIterator{contract: _EtherfiL2ExchangePool.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *EtherfiL2ExchangePoolOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _EtherfiL2ExchangePool.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EtherfiL2ExchangePoolOwnershipTransferred)
				if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) ParseOwnershipTransferred(log types.Log) (*EtherfiL2ExchangePoolOwnershipTransferred, error) {
	event := new(EtherfiL2ExchangePoolOwnershipTransferred)
	if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EtherfiL2ExchangePoolPeerSetIterator is returned from FilterPeerSet and is used to iterate over the raw logs and unpacked data for PeerSet events raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolPeerSetIterator struct {
	Event *EtherfiL2ExchangePoolPeerSet // Event containing the contract specifics and raw log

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
func (it *EtherfiL2ExchangePoolPeerSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EtherfiL2ExchangePoolPeerSet)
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
		it.Event = new(EtherfiL2ExchangePoolPeerSet)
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
func (it *EtherfiL2ExchangePoolPeerSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EtherfiL2ExchangePoolPeerSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EtherfiL2ExchangePoolPeerSet represents a PeerSet event raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolPeerSet struct {
	Eid  uint32
	Peer [32]byte
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterPeerSet is a free log retrieval operation binding the contract event 0x238399d427b947898edb290f5ff0f9109849b1c3ba196a42e35f00c50a54b98b.
//
// Solidity: event PeerSet(uint32 eid, bytes32 peer)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) FilterPeerSet(opts *bind.FilterOpts) (*EtherfiL2ExchangePoolPeerSetIterator, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.FilterLogs(opts, "PeerSet")
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangePoolPeerSetIterator{contract: _EtherfiL2ExchangePool.contract, event: "PeerSet", logs: logs, sub: sub}, nil
}

// WatchPeerSet is a free log subscription operation binding the contract event 0x238399d427b947898edb290f5ff0f9109849b1c3ba196a42e35f00c50a54b98b.
//
// Solidity: event PeerSet(uint32 eid, bytes32 peer)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) WatchPeerSet(opts *bind.WatchOpts, sink chan<- *EtherfiL2ExchangePoolPeerSet) (event.Subscription, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.WatchLogs(opts, "PeerSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EtherfiL2ExchangePoolPeerSet)
				if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "PeerSet", log); err != nil {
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

// ParsePeerSet is a log parse operation binding the contract event 0x238399d427b947898edb290f5ff0f9109849b1c3ba196a42e35f00c50a54b98b.
//
// Solidity: event PeerSet(uint32 eid, bytes32 peer)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) ParsePeerSet(log types.Log) (*EtherfiL2ExchangePoolPeerSet, error) {
	event := new(EtherfiL2ExchangePoolPeerSet)
	if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "PeerSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EtherfiL2ExchangePoolRateLimiterSetIterator is returned from FilterRateLimiterSet and is used to iterate over the raw logs and unpacked data for RateLimiterSet events raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolRateLimiterSetIterator struct {
	Event *EtherfiL2ExchangePoolRateLimiterSet // Event containing the contract specifics and raw log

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
func (it *EtherfiL2ExchangePoolRateLimiterSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EtherfiL2ExchangePoolRateLimiterSet)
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
		it.Event = new(EtherfiL2ExchangePoolRateLimiterSet)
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
func (it *EtherfiL2ExchangePoolRateLimiterSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EtherfiL2ExchangePoolRateLimiterSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EtherfiL2ExchangePoolRateLimiterSet represents a RateLimiterSet event raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolRateLimiterSet struct {
	RateLimiter common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterRateLimiterSet is a free log retrieval operation binding the contract event 0x3881bcae1b79d28312da310a8d211e93a9d6ea5a30e04f43bca54b0768e5b3e7.
//
// Solidity: event RateLimiterSet(address rateLimiter)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) FilterRateLimiterSet(opts *bind.FilterOpts) (*EtherfiL2ExchangePoolRateLimiterSetIterator, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.FilterLogs(opts, "RateLimiterSet")
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangePoolRateLimiterSetIterator{contract: _EtherfiL2ExchangePool.contract, event: "RateLimiterSet", logs: logs, sub: sub}, nil
}

// WatchRateLimiterSet is a free log subscription operation binding the contract event 0x3881bcae1b79d28312da310a8d211e93a9d6ea5a30e04f43bca54b0768e5b3e7.
//
// Solidity: event RateLimiterSet(address rateLimiter)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) WatchRateLimiterSet(opts *bind.WatchOpts, sink chan<- *EtherfiL2ExchangePoolRateLimiterSet) (event.Subscription, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.WatchLogs(opts, "RateLimiterSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EtherfiL2ExchangePoolRateLimiterSet)
				if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "RateLimiterSet", log); err != nil {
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

// ParseRateLimiterSet is a log parse operation binding the contract event 0x3881bcae1b79d28312da310a8d211e93a9d6ea5a30e04f43bca54b0768e5b3e7.
//
// Solidity: event RateLimiterSet(address rateLimiter)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) ParseRateLimiterSet(log types.Log) (*EtherfiL2ExchangePoolRateLimiterSet, error) {
	event := new(EtherfiL2ExchangePoolRateLimiterSet)
	if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "RateLimiterSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EtherfiL2ExchangePoolReceiverSetIterator is returned from FilterReceiverSet and is used to iterate over the raw logs and unpacked data for ReceiverSet events raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolReceiverSetIterator struct {
	Event *EtherfiL2ExchangePoolReceiverSet // Event containing the contract specifics and raw log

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
func (it *EtherfiL2ExchangePoolReceiverSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EtherfiL2ExchangePoolReceiverSet)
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
		it.Event = new(EtherfiL2ExchangePoolReceiverSet)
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
func (it *EtherfiL2ExchangePoolReceiverSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EtherfiL2ExchangePoolReceiverSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EtherfiL2ExchangePoolReceiverSet represents a ReceiverSet event raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolReceiverSet struct {
	Receiver common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterReceiverSet is a free log retrieval operation binding the contract event 0xb68fd1a788a85f8f18de7976d851969ff9ff2216de81169c17a6f4ac94c23def.
//
// Solidity: event ReceiverSet(address receiver)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) FilterReceiverSet(opts *bind.FilterOpts) (*EtherfiL2ExchangePoolReceiverSetIterator, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.FilterLogs(opts, "ReceiverSet")
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangePoolReceiverSetIterator{contract: _EtherfiL2ExchangePool.contract, event: "ReceiverSet", logs: logs, sub: sub}, nil
}

// WatchReceiverSet is a free log subscription operation binding the contract event 0xb68fd1a788a85f8f18de7976d851969ff9ff2216de81169c17a6f4ac94c23def.
//
// Solidity: event ReceiverSet(address receiver)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) WatchReceiverSet(opts *bind.WatchOpts, sink chan<- *EtherfiL2ExchangePoolReceiverSet) (event.Subscription, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.WatchLogs(opts, "ReceiverSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EtherfiL2ExchangePoolReceiverSet)
				if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "ReceiverSet", log); err != nil {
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

// ParseReceiverSet is a log parse operation binding the contract event 0xb68fd1a788a85f8f18de7976d851969ff9ff2216de81169c17a6f4ac94c23def.
//
// Solidity: event ReceiverSet(address receiver)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) ParseReceiverSet(log types.Log) (*EtherfiL2ExchangePoolReceiverSet, error) {
	event := new(EtherfiL2ExchangePoolReceiverSet)
	if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "ReceiverSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EtherfiL2ExchangePoolSyncIterator is returned from FilterSync and is used to iterate over the raw logs and unpacked data for Sync events raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolSyncIterator struct {
	Event *EtherfiL2ExchangePoolSync // Event containing the contract specifics and raw log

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
func (it *EtherfiL2ExchangePoolSyncIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EtherfiL2ExchangePoolSync)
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
		it.Event = new(EtherfiL2ExchangePoolSync)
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
func (it *EtherfiL2ExchangePoolSyncIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EtherfiL2ExchangePoolSyncIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EtherfiL2ExchangePoolSync represents a Sync event raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolSync struct {
	DstEid    uint32
	TokenIn   common.Address
	AmountIn  *big.Int
	AmountOut *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterSync is a free log retrieval operation binding the contract event 0xdb49c955bbc09ebed0b7337419bcbc9ce581910150a5b1f91159e653a0a4978e.
//
// Solidity: event Sync(uint32 dstEid, address indexed tokenIn, uint256 amountIn, uint256 amountOut)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) FilterSync(opts *bind.FilterOpts, tokenIn []common.Address) (*EtherfiL2ExchangePoolSyncIterator, error) {

	var tokenInRule []interface{}
	for _, tokenInItem := range tokenIn {
		tokenInRule = append(tokenInRule, tokenInItem)
	}

	logs, sub, err := _EtherfiL2ExchangePool.contract.FilterLogs(opts, "Sync", tokenInRule)
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangePoolSyncIterator{contract: _EtherfiL2ExchangePool.contract, event: "Sync", logs: logs, sub: sub}, nil
}

// WatchSync is a free log subscription operation binding the contract event 0xdb49c955bbc09ebed0b7337419bcbc9ce581910150a5b1f91159e653a0a4978e.
//
// Solidity: event Sync(uint32 dstEid, address indexed tokenIn, uint256 amountIn, uint256 amountOut)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) WatchSync(opts *bind.WatchOpts, sink chan<- *EtherfiL2ExchangePoolSync, tokenIn []common.Address) (event.Subscription, error) {

	var tokenInRule []interface{}
	for _, tokenInItem := range tokenIn {
		tokenInRule = append(tokenInRule, tokenInItem)
	}

	logs, sub, err := _EtherfiL2ExchangePool.contract.WatchLogs(opts, "Sync", tokenInRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EtherfiL2ExchangePoolSync)
				if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "Sync", log); err != nil {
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

// ParseSync is a log parse operation binding the contract event 0xdb49c955bbc09ebed0b7337419bcbc9ce581910150a5b1f91159e653a0a4978e.
//
// Solidity: event Sync(uint32 dstEid, address indexed tokenIn, uint256 amountIn, uint256 amountOut)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) ParseSync(log types.Log) (*EtherfiL2ExchangePoolSync, error) {
	event := new(EtherfiL2ExchangePoolSync)
	if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "Sync", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EtherfiL2ExchangePoolTokenOutSetIterator is returned from FilterTokenOutSet and is used to iterate over the raw logs and unpacked data for TokenOutSet events raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolTokenOutSetIterator struct {
	Event *EtherfiL2ExchangePoolTokenOutSet // Event containing the contract specifics and raw log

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
func (it *EtherfiL2ExchangePoolTokenOutSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EtherfiL2ExchangePoolTokenOutSet)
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
		it.Event = new(EtherfiL2ExchangePoolTokenOutSet)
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
func (it *EtherfiL2ExchangePoolTokenOutSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EtherfiL2ExchangePoolTokenOutSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EtherfiL2ExchangePoolTokenOutSet represents a TokenOutSet event raised by the EtherfiL2ExchangePool contract.
type EtherfiL2ExchangePoolTokenOutSet struct {
	TokenOut common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterTokenOutSet is a free log retrieval operation binding the contract event 0x911ee1e2b03817cdb041d13f742d20850bfa79a83a1748a1b13bfc492ad5ba60.
//
// Solidity: event TokenOutSet(address tokenOut)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) FilterTokenOutSet(opts *bind.FilterOpts) (*EtherfiL2ExchangePoolTokenOutSetIterator, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.FilterLogs(opts, "TokenOutSet")
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangePoolTokenOutSetIterator{contract: _EtherfiL2ExchangePool.contract, event: "TokenOutSet", logs: logs, sub: sub}, nil
}

// WatchTokenOutSet is a free log subscription operation binding the contract event 0x911ee1e2b03817cdb041d13f742d20850bfa79a83a1748a1b13bfc492ad5ba60.
//
// Solidity: event TokenOutSet(address tokenOut)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) WatchTokenOutSet(opts *bind.WatchOpts, sink chan<- *EtherfiL2ExchangePoolTokenOutSet) (event.Subscription, error) {

	logs, sub, err := _EtherfiL2ExchangePool.contract.WatchLogs(opts, "TokenOutSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EtherfiL2ExchangePoolTokenOutSet)
				if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "TokenOutSet", log); err != nil {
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

// ParseTokenOutSet is a log parse operation binding the contract event 0x911ee1e2b03817cdb041d13f742d20850bfa79a83a1748a1b13bfc492ad5ba60.
//
// Solidity: event TokenOutSet(address tokenOut)
func (_EtherfiL2ExchangePool *EtherfiL2ExchangePoolFilterer) ParseTokenOutSet(log types.Log) (*EtherfiL2ExchangePoolTokenOutSet, error) {
	event := new(EtherfiL2ExchangePoolTokenOutSet)
	if err := _EtherfiL2ExchangePool.contract.UnpackLog(event, "TokenOutSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
