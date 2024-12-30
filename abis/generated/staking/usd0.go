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

// Usd0MetaData contains all meta data concerning the Usd0 contract.
var Usd0MetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"}],\"name\":\"AddressEmptyCode\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"AddressInsufficientBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AmountIsZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AmountMustBeGreaterThanZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AmountTooBig\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ApprovalFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Blacklisted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BondFinished\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BondNotFinished\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BondNotStarted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ECDSAInvalidSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"length\",\"type\":\"uint256\"}],\"name\":\"ECDSAInvalidSignatureLength\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"ECDSAInvalidSignatureS\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"allowance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientAllowance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientBalance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"approver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidApprover\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidReceiver\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSpender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"ERC2612ExpiredSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"ERC2612InvalidSigner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EnforcedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ExpectedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FailedInnerCall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FloorPriceNotSet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FloorPriceTooHigh\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientUsd0ppBalance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"currentNonce\",\"type\":\"uint256\"}],\"name\":\"InvalidAccountNonce\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidInitialization\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidInput\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidInputArraysLength\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MathOverflowedMulDiv\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotAuthorized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotInitializing\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotPermittedToEarlyUnlock\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NullAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OutOfBounds\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OutsideEarlyUnlockTimeframe\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PARNotRequired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PARNotSuccessful\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PARUSD0InputExceedsBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardReentrantCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"SafeERC20FailedOperation\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"}],\"name\":\"BondEarlyUnlockDisabled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"BondUnwrapped\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"BondUnwrappedDuringEarlyUnlock\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"EIP712DomainChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"addressesToAllocateTo\",\"type\":\"address[]\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"earlyUnlockBalances\",\"type\":\"uint256[]\"}],\"name\":\"EarlyUnlockBalancesSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"earlyUnlockStart\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"earlyUnlockEnd\",\"type\":\"uint256\"}],\"name\":\"EarlyUnlockPeriodSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"}],\"name\":\"EmergencyWithdraw\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newFloorPrice\",\"type\":\"uint256\"}],\"name\":\"FloorPriceUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"PARMechanismActivated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"usd0ppAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"usd0Amount\",\"type\":\"uint256\"}],\"name\":\"Usd0ppUnlockedFloorPrice\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"Usd0PPStorageV0Location\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"addressesToAllocateTo\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"balancesToAllocate\",\"type\":\"uint256[]\"}],\"name\":\"allocateEarlyUnlockBalance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"eip712Domain\",\"outputs\":[{\"internalType\":\"bytes1\",\"name\":\"fields\",\"type\":\"bytes1\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"version\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"verifyingContract\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"extensions\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"safeAccount\",\"type\":\"address\"}],\"name\":\"emergencyWithdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"addressToCheck\",\"type\":\"address\"}],\"name\":\"getAllocationEarlyUnlock\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"}],\"name\":\"getBondEarlyUnlockDisabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getEndTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFloorPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getStartTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTemporaryUnlockEndTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTemporaryUnlockStartTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"initializeV1\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountUsd0\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountUsd0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"mintWithPermit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"}],\"name\":\"setBondEarlyUnlockDisabled\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"bondEarlyUnlockStart\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"bondEarlyUnlockEnd\",\"type\":\"uint256\"}],\"name\":\"setupEarlyUnlockPeriod\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountToUnwrap\",\"type\":\"uint256\"}],\"name\":\"temporaryOneToOneExitUnwrap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalBondTimes\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"parUsd0Amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minimumPARMechanismGainedAmount\",\"type\":\"uint256\"}],\"name\":\"triggerPARMechanismCurvepool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"usd0ppAmount\",\"type\":\"uint256\"}],\"name\":\"unlockUsd0ppFloorPrice\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unwrap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"unwrapPegMaintainer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newFloorPrice\",\"type\":\"uint256\"}],\"name\":\"updateFloorPrice\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// Usd0ABI is the input ABI used to generate the binding from.
// Deprecated: Use Usd0MetaData.ABI instead.
var Usd0ABI = Usd0MetaData.ABI

// Usd0 is an auto generated Go binding around an Ethereum contract.
type Usd0 struct {
	Usd0Caller     // Read-only binding to the contract
	Usd0Transactor // Write-only binding to the contract
	Usd0Filterer   // Log filterer for contract events
}

// Usd0Caller is an auto generated read-only Go binding around an Ethereum contract.
type Usd0Caller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// Usd0Transactor is an auto generated write-only Go binding around an Ethereum contract.
type Usd0Transactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// Usd0Filterer is an auto generated log filtering Go binding around an Ethereum contract events.
type Usd0Filterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// Usd0Session is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type Usd0Session struct {
	Contract     *Usd0             // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// Usd0CallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type Usd0CallerSession struct {
	Contract *Usd0Caller   // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// Usd0TransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type Usd0TransactorSession struct {
	Contract     *Usd0Transactor   // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// Usd0Raw is an auto generated low-level Go binding around an Ethereum contract.
type Usd0Raw struct {
	Contract *Usd0 // Generic contract binding to access the raw methods on
}

// Usd0CallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type Usd0CallerRaw struct {
	Contract *Usd0Caller // Generic read-only contract binding to access the raw methods on
}

// Usd0TransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type Usd0TransactorRaw struct {
	Contract *Usd0Transactor // Generic write-only contract binding to access the raw methods on
}

// NewUsd0 creates a new instance of Usd0, bound to a specific deployed contract.
func NewUsd0(address common.Address, backend bind.ContractBackend) (*Usd0, error) {
	contract, err := bindUsd0(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Usd0{Usd0Caller: Usd0Caller{contract: contract}, Usd0Transactor: Usd0Transactor{contract: contract}, Usd0Filterer: Usd0Filterer{contract: contract}}, nil
}

// NewUsd0Caller creates a new read-only instance of Usd0, bound to a specific deployed contract.
func NewUsd0Caller(address common.Address, caller bind.ContractCaller) (*Usd0Caller, error) {
	contract, err := bindUsd0(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &Usd0Caller{contract: contract}, nil
}

// NewUsd0Transactor creates a new write-only instance of Usd0, bound to a specific deployed contract.
func NewUsd0Transactor(address common.Address, transactor bind.ContractTransactor) (*Usd0Transactor, error) {
	contract, err := bindUsd0(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &Usd0Transactor{contract: contract}, nil
}

// NewUsd0Filterer creates a new log filterer instance of Usd0, bound to a specific deployed contract.
func NewUsd0Filterer(address common.Address, filterer bind.ContractFilterer) (*Usd0Filterer, error) {
	contract, err := bindUsd0(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &Usd0Filterer{contract: contract}, nil
}

// bindUsd0 binds a generic wrapper to an already deployed contract.
func bindUsd0(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := Usd0MetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Usd0 *Usd0Raw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Usd0.Contract.Usd0Caller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Usd0 *Usd0Raw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Usd0.Contract.Usd0Transactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Usd0 *Usd0Raw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Usd0.Contract.Usd0Transactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Usd0 *Usd0CallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Usd0.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Usd0 *Usd0TransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Usd0.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Usd0 *Usd0TransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Usd0.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_Usd0 *Usd0Caller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Usd0.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_Usd0 *Usd0Session) DOMAINSEPARATOR() ([32]byte, error) {
	return _Usd0.Contract.DOMAINSEPARATOR(&_Usd0.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_Usd0 *Usd0CallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _Usd0.Contract.DOMAINSEPARATOR(&_Usd0.CallOpts)
}

// Usd0PPStorageV0Location is a free data retrieval call binding the contract method 0xac8c3cd5.
//
// Solidity: function Usd0PPStorageV0Location() view returns(bytes32)
func (_Usd0 *Usd0Caller) Usd0PPStorageV0Location(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Usd0.contract.Call(opts, &out, "Usd0PPStorageV0Location")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// Usd0PPStorageV0Location is a free data retrieval call binding the contract method 0xac8c3cd5.
//
// Solidity: function Usd0PPStorageV0Location() view returns(bytes32)
func (_Usd0 *Usd0Session) Usd0PPStorageV0Location() ([32]byte, error) {
	return _Usd0.Contract.Usd0PPStorageV0Location(&_Usd0.CallOpts)
}

// Usd0PPStorageV0Location is a free data retrieval call binding the contract method 0xac8c3cd5.
//
// Solidity: function Usd0PPStorageV0Location() view returns(bytes32)
func (_Usd0 *Usd0CallerSession) Usd0PPStorageV0Location() ([32]byte, error) {
	return _Usd0.Contract.Usd0PPStorageV0Location(&_Usd0.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_Usd0 *Usd0Caller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Usd0.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_Usd0 *Usd0Session) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _Usd0.Contract.Allowance(&_Usd0.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_Usd0 *Usd0CallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _Usd0.Contract.Allowance(&_Usd0.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_Usd0 *Usd0Caller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Usd0.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_Usd0 *Usd0Session) BalanceOf(account common.Address) (*big.Int, error) {
	return _Usd0.Contract.BalanceOf(&_Usd0.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_Usd0 *Usd0CallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _Usd0.Contract.BalanceOf(&_Usd0.CallOpts, account)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_Usd0 *Usd0Caller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _Usd0.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_Usd0 *Usd0Session) Decimals() (uint8, error) {
	return _Usd0.Contract.Decimals(&_Usd0.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_Usd0 *Usd0CallerSession) Decimals() (uint8, error) {
	return _Usd0.Contract.Decimals(&_Usd0.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_Usd0 *Usd0Caller) Eip712Domain(opts *bind.CallOpts) (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	var out []interface{}
	err := _Usd0.contract.Call(opts, &out, "eip712Domain")

	outstruct := new(struct {
		Fields            [1]byte
		Name              string
		Version           string
		ChainId           *big.Int
		VerifyingContract common.Address
		Salt              [32]byte
		Extensions        []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Fields = *abi.ConvertType(out[0], new([1]byte)).(*[1]byte)
	outstruct.Name = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.Version = *abi.ConvertType(out[2], new(string)).(*string)
	outstruct.ChainId = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.VerifyingContract = *abi.ConvertType(out[4], new(common.Address)).(*common.Address)
	outstruct.Salt = *abi.ConvertType(out[5], new([32]byte)).(*[32]byte)
	outstruct.Extensions = *abi.ConvertType(out[6], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_Usd0 *Usd0Session) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _Usd0.Contract.Eip712Domain(&_Usd0.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_Usd0 *Usd0CallerSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _Usd0.Contract.Eip712Domain(&_Usd0.CallOpts)
}

// GetAllocationEarlyUnlock is a free data retrieval call binding the contract method 0x07c26f13.
//
// Solidity: function getAllocationEarlyUnlock(address addressToCheck) view returns(uint256)
func (_Usd0 *Usd0Caller) GetAllocationEarlyUnlock(opts *bind.CallOpts, addressToCheck common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Usd0.contract.Call(opts, &out, "getAllocationEarlyUnlock", addressToCheck)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAllocationEarlyUnlock is a free data retrieval call binding the contract method 0x07c26f13.
//
// Solidity: function getAllocationEarlyUnlock(address addressToCheck) view returns(uint256)
func (_Usd0 *Usd0Session) GetAllocationEarlyUnlock(addressToCheck common.Address) (*big.Int, error) {
	return _Usd0.Contract.GetAllocationEarlyUnlock(&_Usd0.CallOpts, addressToCheck)
}

// GetAllocationEarlyUnlock is a free data retrieval call binding the contract method 0x07c26f13.
//
// Solidity: function getAllocationEarlyUnlock(address addressToCheck) view returns(uint256)
func (_Usd0 *Usd0CallerSession) GetAllocationEarlyUnlock(addressToCheck common.Address) (*big.Int, error) {
	return _Usd0.Contract.GetAllocationEarlyUnlock(&_Usd0.CallOpts, addressToCheck)
}

// GetBondEarlyUnlockDisabled is a free data retrieval call binding the contract method 0xf4a5e859.
//
// Solidity: function getBondEarlyUnlockDisabled(address user) view returns(bool)
func (_Usd0 *Usd0Caller) GetBondEarlyUnlockDisabled(opts *bind.CallOpts, user common.Address) (bool, error) {
	var out []interface{}
	err := _Usd0.contract.Call(opts, &out, "getBondEarlyUnlockDisabled", user)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// GetBondEarlyUnlockDisabled is a free data retrieval call binding the contract method 0xf4a5e859.
//
// Solidity: function getBondEarlyUnlockDisabled(address user) view returns(bool)
func (_Usd0 *Usd0Session) GetBondEarlyUnlockDisabled(user common.Address) (bool, error) {
	return _Usd0.Contract.GetBondEarlyUnlockDisabled(&_Usd0.CallOpts, user)
}

// GetBondEarlyUnlockDisabled is a free data retrieval call binding the contract method 0xf4a5e859.
//
// Solidity: function getBondEarlyUnlockDisabled(address user) view returns(bool)
func (_Usd0 *Usd0CallerSession) GetBondEarlyUnlockDisabled(user common.Address) (bool, error) {
	return _Usd0.Contract.GetBondEarlyUnlockDisabled(&_Usd0.CallOpts, user)
}

// GetEndTime is a free data retrieval call binding the contract method 0x439f5ac2.
//
// Solidity: function getEndTime() view returns(uint256)
func (_Usd0 *Usd0Caller) GetEndTime(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Usd0.contract.Call(opts, &out, "getEndTime")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetEndTime is a free data retrieval call binding the contract method 0x439f5ac2.
//
// Solidity: function getEndTime() view returns(uint256)
func (_Usd0 *Usd0Session) GetEndTime() (*big.Int, error) {
	return _Usd0.Contract.GetEndTime(&_Usd0.CallOpts)
}

// GetEndTime is a free data retrieval call binding the contract method 0x439f5ac2.
//
// Solidity: function getEndTime() view returns(uint256)
func (_Usd0 *Usd0CallerSession) GetEndTime() (*big.Int, error) {
	return _Usd0.Contract.GetEndTime(&_Usd0.CallOpts)
}

// GetFloorPrice is a free data retrieval call binding the contract method 0x2a33d6b2.
//
// Solidity: function getFloorPrice() view returns(uint256)
func (_Usd0 *Usd0Caller) GetFloorPrice(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Usd0.contract.Call(opts, &out, "getFloorPrice")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetFloorPrice is a free data retrieval call binding the contract method 0x2a33d6b2.
//
// Solidity: function getFloorPrice() view returns(uint256)
func (_Usd0 *Usd0Session) GetFloorPrice() (*big.Int, error) {
	return _Usd0.Contract.GetFloorPrice(&_Usd0.CallOpts)
}

// GetFloorPrice is a free data retrieval call binding the contract method 0x2a33d6b2.
//
// Solidity: function getFloorPrice() view returns(uint256)
func (_Usd0 *Usd0CallerSession) GetFloorPrice() (*big.Int, error) {
	return _Usd0.Contract.GetFloorPrice(&_Usd0.CallOpts)
}

// GetStartTime is a free data retrieval call binding the contract method 0xc828371e.
//
// Solidity: function getStartTime() view returns(uint256)
func (_Usd0 *Usd0Caller) GetStartTime(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Usd0.contract.Call(opts, &out, "getStartTime")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetStartTime is a free data retrieval call binding the contract method 0xc828371e.
//
// Solidity: function getStartTime() view returns(uint256)
func (_Usd0 *Usd0Session) GetStartTime() (*big.Int, error) {
	return _Usd0.Contract.GetStartTime(&_Usd0.CallOpts)
}

// GetStartTime is a free data retrieval call binding the contract method 0xc828371e.
//
// Solidity: function getStartTime() view returns(uint256)
func (_Usd0 *Usd0CallerSession) GetStartTime() (*big.Int, error) {
	return _Usd0.Contract.GetStartTime(&_Usd0.CallOpts)
}

// GetTemporaryUnlockEndTime is a free data retrieval call binding the contract method 0x10478feb.
//
// Solidity: function getTemporaryUnlockEndTime() view returns(uint256)
func (_Usd0 *Usd0Caller) GetTemporaryUnlockEndTime(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Usd0.contract.Call(opts, &out, "getTemporaryUnlockEndTime")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTemporaryUnlockEndTime is a free data retrieval call binding the contract method 0x10478feb.
//
// Solidity: function getTemporaryUnlockEndTime() view returns(uint256)
func (_Usd0 *Usd0Session) GetTemporaryUnlockEndTime() (*big.Int, error) {
	return _Usd0.Contract.GetTemporaryUnlockEndTime(&_Usd0.CallOpts)
}

// GetTemporaryUnlockEndTime is a free data retrieval call binding the contract method 0x10478feb.
//
// Solidity: function getTemporaryUnlockEndTime() view returns(uint256)
func (_Usd0 *Usd0CallerSession) GetTemporaryUnlockEndTime() (*big.Int, error) {
	return _Usd0.Contract.GetTemporaryUnlockEndTime(&_Usd0.CallOpts)
}

// GetTemporaryUnlockStartTime is a free data retrieval call binding the contract method 0x2b9c8ffd.
//
// Solidity: function getTemporaryUnlockStartTime() view returns(uint256)
func (_Usd0 *Usd0Caller) GetTemporaryUnlockStartTime(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Usd0.contract.Call(opts, &out, "getTemporaryUnlockStartTime")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTemporaryUnlockStartTime is a free data retrieval call binding the contract method 0x2b9c8ffd.
//
// Solidity: function getTemporaryUnlockStartTime() view returns(uint256)
func (_Usd0 *Usd0Session) GetTemporaryUnlockStartTime() (*big.Int, error) {
	return _Usd0.Contract.GetTemporaryUnlockStartTime(&_Usd0.CallOpts)
}

// GetTemporaryUnlockStartTime is a free data retrieval call binding the contract method 0x2b9c8ffd.
//
// Solidity: function getTemporaryUnlockStartTime() view returns(uint256)
func (_Usd0 *Usd0CallerSession) GetTemporaryUnlockStartTime() (*big.Int, error) {
	return _Usd0.Contract.GetTemporaryUnlockStartTime(&_Usd0.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Usd0 *Usd0Caller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Usd0.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Usd0 *Usd0Session) Name() (string, error) {
	return _Usd0.Contract.Name(&_Usd0.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Usd0 *Usd0CallerSession) Name() (string, error) {
	return _Usd0.Contract.Name(&_Usd0.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_Usd0 *Usd0Caller) Nonces(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Usd0.contract.Call(opts, &out, "nonces", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_Usd0 *Usd0Session) Nonces(owner common.Address) (*big.Int, error) {
	return _Usd0.Contract.Nonces(&_Usd0.CallOpts, owner)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_Usd0 *Usd0CallerSession) Nonces(owner common.Address) (*big.Int, error) {
	return _Usd0.Contract.Nonces(&_Usd0.CallOpts, owner)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Usd0 *Usd0Caller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Usd0.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Usd0 *Usd0Session) Paused() (bool, error) {
	return _Usd0.Contract.Paused(&_Usd0.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Usd0 *Usd0CallerSession) Paused() (bool, error) {
	return _Usd0.Contract.Paused(&_Usd0.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Usd0 *Usd0Caller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Usd0.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Usd0 *Usd0Session) Symbol() (string, error) {
	return _Usd0.Contract.Symbol(&_Usd0.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Usd0 *Usd0CallerSession) Symbol() (string, error) {
	return _Usd0.Contract.Symbol(&_Usd0.CallOpts)
}

// TotalBondTimes is a free data retrieval call binding the contract method 0x8220d85a.
//
// Solidity: function totalBondTimes() pure returns(uint256)
func (_Usd0 *Usd0Caller) TotalBondTimes(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Usd0.contract.Call(opts, &out, "totalBondTimes")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalBondTimes is a free data retrieval call binding the contract method 0x8220d85a.
//
// Solidity: function totalBondTimes() pure returns(uint256)
func (_Usd0 *Usd0Session) TotalBondTimes() (*big.Int, error) {
	return _Usd0.Contract.TotalBondTimes(&_Usd0.CallOpts)
}

// TotalBondTimes is a free data retrieval call binding the contract method 0x8220d85a.
//
// Solidity: function totalBondTimes() pure returns(uint256)
func (_Usd0 *Usd0CallerSession) TotalBondTimes() (*big.Int, error) {
	return _Usd0.Contract.TotalBondTimes(&_Usd0.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_Usd0 *Usd0Caller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Usd0.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_Usd0 *Usd0Session) TotalSupply() (*big.Int, error) {
	return _Usd0.Contract.TotalSupply(&_Usd0.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_Usd0 *Usd0CallerSession) TotalSupply() (*big.Int, error) {
	return _Usd0.Contract.TotalSupply(&_Usd0.CallOpts)
}

// AllocateEarlyUnlockBalance is a paid mutator transaction binding the contract method 0xcf6152e8.
//
// Solidity: function allocateEarlyUnlockBalance(address[] addressesToAllocateTo, uint256[] balancesToAllocate) returns()
func (_Usd0 *Usd0Transactor) AllocateEarlyUnlockBalance(opts *bind.TransactOpts, addressesToAllocateTo []common.Address, balancesToAllocate []*big.Int) (*types.Transaction, error) {
	return _Usd0.contract.Transact(opts, "allocateEarlyUnlockBalance", addressesToAllocateTo, balancesToAllocate)
}

// AllocateEarlyUnlockBalance is a paid mutator transaction binding the contract method 0xcf6152e8.
//
// Solidity: function allocateEarlyUnlockBalance(address[] addressesToAllocateTo, uint256[] balancesToAllocate) returns()
func (_Usd0 *Usd0Session) AllocateEarlyUnlockBalance(addressesToAllocateTo []common.Address, balancesToAllocate []*big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.AllocateEarlyUnlockBalance(&_Usd0.TransactOpts, addressesToAllocateTo, balancesToAllocate)
}

// AllocateEarlyUnlockBalance is a paid mutator transaction binding the contract method 0xcf6152e8.
//
// Solidity: function allocateEarlyUnlockBalance(address[] addressesToAllocateTo, uint256[] balancesToAllocate) returns()
func (_Usd0 *Usd0TransactorSession) AllocateEarlyUnlockBalance(addressesToAllocateTo []common.Address, balancesToAllocate []*big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.AllocateEarlyUnlockBalance(&_Usd0.TransactOpts, addressesToAllocateTo, balancesToAllocate)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_Usd0 *Usd0Transactor) Approve(opts *bind.TransactOpts, spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _Usd0.contract.Transact(opts, "approve", spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_Usd0 *Usd0Session) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.Approve(&_Usd0.TransactOpts, spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_Usd0 *Usd0TransactorSession) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.Approve(&_Usd0.TransactOpts, spender, value)
}

// EmergencyWithdraw is a paid mutator transaction binding the contract method 0x6ff1c9bc.
//
// Solidity: function emergencyWithdraw(address safeAccount) returns()
func (_Usd0 *Usd0Transactor) EmergencyWithdraw(opts *bind.TransactOpts, safeAccount common.Address) (*types.Transaction, error) {
	return _Usd0.contract.Transact(opts, "emergencyWithdraw", safeAccount)
}

// EmergencyWithdraw is a paid mutator transaction binding the contract method 0x6ff1c9bc.
//
// Solidity: function emergencyWithdraw(address safeAccount) returns()
func (_Usd0 *Usd0Session) EmergencyWithdraw(safeAccount common.Address) (*types.Transaction, error) {
	return _Usd0.Contract.EmergencyWithdraw(&_Usd0.TransactOpts, safeAccount)
}

// EmergencyWithdraw is a paid mutator transaction binding the contract method 0x6ff1c9bc.
//
// Solidity: function emergencyWithdraw(address safeAccount) returns()
func (_Usd0 *Usd0TransactorSession) EmergencyWithdraw(safeAccount common.Address) (*types.Transaction, error) {
	return _Usd0.Contract.EmergencyWithdraw(&_Usd0.TransactOpts, safeAccount)
}

// InitializeV1 is a paid mutator transaction binding the contract method 0x925f91fb.
//
// Solidity: function initializeV1() returns()
func (_Usd0 *Usd0Transactor) InitializeV1(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Usd0.contract.Transact(opts, "initializeV1")
}

// InitializeV1 is a paid mutator transaction binding the contract method 0x925f91fb.
//
// Solidity: function initializeV1() returns()
func (_Usd0 *Usd0Session) InitializeV1() (*types.Transaction, error) {
	return _Usd0.Contract.InitializeV1(&_Usd0.TransactOpts)
}

// InitializeV1 is a paid mutator transaction binding the contract method 0x925f91fb.
//
// Solidity: function initializeV1() returns()
func (_Usd0 *Usd0TransactorSession) InitializeV1() (*types.Transaction, error) {
	return _Usd0.Contract.InitializeV1(&_Usd0.TransactOpts)
}

// Mint is a paid mutator transaction binding the contract method 0xa0712d68.
//
// Solidity: function mint(uint256 amountUsd0) returns()
func (_Usd0 *Usd0Transactor) Mint(opts *bind.TransactOpts, amountUsd0 *big.Int) (*types.Transaction, error) {
	return _Usd0.contract.Transact(opts, "mint", amountUsd0)
}

// Mint is a paid mutator transaction binding the contract method 0xa0712d68.
//
// Solidity: function mint(uint256 amountUsd0) returns()
func (_Usd0 *Usd0Session) Mint(amountUsd0 *big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.Mint(&_Usd0.TransactOpts, amountUsd0)
}

// Mint is a paid mutator transaction binding the contract method 0xa0712d68.
//
// Solidity: function mint(uint256 amountUsd0) returns()
func (_Usd0 *Usd0TransactorSession) Mint(amountUsd0 *big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.Mint(&_Usd0.TransactOpts, amountUsd0)
}

// MintWithPermit is a paid mutator transaction binding the contract method 0xd0248fb4.
//
// Solidity: function mintWithPermit(uint256 amountUsd0, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_Usd0 *Usd0Transactor) MintWithPermit(opts *bind.TransactOpts, amountUsd0 *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _Usd0.contract.Transact(opts, "mintWithPermit", amountUsd0, deadline, v, r, s)
}

// MintWithPermit is a paid mutator transaction binding the contract method 0xd0248fb4.
//
// Solidity: function mintWithPermit(uint256 amountUsd0, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_Usd0 *Usd0Session) MintWithPermit(amountUsd0 *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _Usd0.Contract.MintWithPermit(&_Usd0.TransactOpts, amountUsd0, deadline, v, r, s)
}

// MintWithPermit is a paid mutator transaction binding the contract method 0xd0248fb4.
//
// Solidity: function mintWithPermit(uint256 amountUsd0, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_Usd0 *Usd0TransactorSession) MintWithPermit(amountUsd0 *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _Usd0.Contract.MintWithPermit(&_Usd0.TransactOpts, amountUsd0, deadline, v, r, s)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Usd0 *Usd0Transactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Usd0.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Usd0 *Usd0Session) Pause() (*types.Transaction, error) {
	return _Usd0.Contract.Pause(&_Usd0.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Usd0 *Usd0TransactorSession) Pause() (*types.Transaction, error) {
	return _Usd0.Contract.Pause(&_Usd0.TransactOpts)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_Usd0 *Usd0Transactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _Usd0.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_Usd0 *Usd0Session) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _Usd0.Contract.Permit(&_Usd0.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_Usd0 *Usd0TransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _Usd0.Contract.Permit(&_Usd0.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// SetBondEarlyUnlockDisabled is a paid mutator transaction binding the contract method 0x391c6370.
//
// Solidity: function setBondEarlyUnlockDisabled(address user) returns()
func (_Usd0 *Usd0Transactor) SetBondEarlyUnlockDisabled(opts *bind.TransactOpts, user common.Address) (*types.Transaction, error) {
	return _Usd0.contract.Transact(opts, "setBondEarlyUnlockDisabled", user)
}

// SetBondEarlyUnlockDisabled is a paid mutator transaction binding the contract method 0x391c6370.
//
// Solidity: function setBondEarlyUnlockDisabled(address user) returns()
func (_Usd0 *Usd0Session) SetBondEarlyUnlockDisabled(user common.Address) (*types.Transaction, error) {
	return _Usd0.Contract.SetBondEarlyUnlockDisabled(&_Usd0.TransactOpts, user)
}

// SetBondEarlyUnlockDisabled is a paid mutator transaction binding the contract method 0x391c6370.
//
// Solidity: function setBondEarlyUnlockDisabled(address user) returns()
func (_Usd0 *Usd0TransactorSession) SetBondEarlyUnlockDisabled(user common.Address) (*types.Transaction, error) {
	return _Usd0.Contract.SetBondEarlyUnlockDisabled(&_Usd0.TransactOpts, user)
}

// SetupEarlyUnlockPeriod is a paid mutator transaction binding the contract method 0xe76d16e2.
//
// Solidity: function setupEarlyUnlockPeriod(uint256 bondEarlyUnlockStart, uint256 bondEarlyUnlockEnd) returns()
func (_Usd0 *Usd0Transactor) SetupEarlyUnlockPeriod(opts *bind.TransactOpts, bondEarlyUnlockStart *big.Int, bondEarlyUnlockEnd *big.Int) (*types.Transaction, error) {
	return _Usd0.contract.Transact(opts, "setupEarlyUnlockPeriod", bondEarlyUnlockStart, bondEarlyUnlockEnd)
}

// SetupEarlyUnlockPeriod is a paid mutator transaction binding the contract method 0xe76d16e2.
//
// Solidity: function setupEarlyUnlockPeriod(uint256 bondEarlyUnlockStart, uint256 bondEarlyUnlockEnd) returns()
func (_Usd0 *Usd0Session) SetupEarlyUnlockPeriod(bondEarlyUnlockStart *big.Int, bondEarlyUnlockEnd *big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.SetupEarlyUnlockPeriod(&_Usd0.TransactOpts, bondEarlyUnlockStart, bondEarlyUnlockEnd)
}

// SetupEarlyUnlockPeriod is a paid mutator transaction binding the contract method 0xe76d16e2.
//
// Solidity: function setupEarlyUnlockPeriod(uint256 bondEarlyUnlockStart, uint256 bondEarlyUnlockEnd) returns()
func (_Usd0 *Usd0TransactorSession) SetupEarlyUnlockPeriod(bondEarlyUnlockStart *big.Int, bondEarlyUnlockEnd *big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.SetupEarlyUnlockPeriod(&_Usd0.TransactOpts, bondEarlyUnlockStart, bondEarlyUnlockEnd)
}

// TemporaryOneToOneExitUnwrap is a paid mutator transaction binding the contract method 0x299713e1.
//
// Solidity: function temporaryOneToOneExitUnwrap(uint256 amountToUnwrap) returns()
func (_Usd0 *Usd0Transactor) TemporaryOneToOneExitUnwrap(opts *bind.TransactOpts, amountToUnwrap *big.Int) (*types.Transaction, error) {
	return _Usd0.contract.Transact(opts, "temporaryOneToOneExitUnwrap", amountToUnwrap)
}

// TemporaryOneToOneExitUnwrap is a paid mutator transaction binding the contract method 0x299713e1.
//
// Solidity: function temporaryOneToOneExitUnwrap(uint256 amountToUnwrap) returns()
func (_Usd0 *Usd0Session) TemporaryOneToOneExitUnwrap(amountToUnwrap *big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.TemporaryOneToOneExitUnwrap(&_Usd0.TransactOpts, amountToUnwrap)
}

// TemporaryOneToOneExitUnwrap is a paid mutator transaction binding the contract method 0x299713e1.
//
// Solidity: function temporaryOneToOneExitUnwrap(uint256 amountToUnwrap) returns()
func (_Usd0 *Usd0TransactorSession) TemporaryOneToOneExitUnwrap(amountToUnwrap *big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.TemporaryOneToOneExitUnwrap(&_Usd0.TransactOpts, amountToUnwrap)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_Usd0 *Usd0Transactor) Transfer(opts *bind.TransactOpts, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _Usd0.contract.Transact(opts, "transfer", to, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_Usd0 *Usd0Session) Transfer(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.Transfer(&_Usd0.TransactOpts, to, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_Usd0 *Usd0TransactorSession) Transfer(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.Transfer(&_Usd0.TransactOpts, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_Usd0 *Usd0Transactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _Usd0.contract.Transact(opts, "transferFrom", from, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_Usd0 *Usd0Session) TransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.TransferFrom(&_Usd0.TransactOpts, from, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_Usd0 *Usd0TransactorSession) TransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.TransferFrom(&_Usd0.TransactOpts, from, to, value)
}

// TriggerPARMechanismCurvepool is a paid mutator transaction binding the contract method 0x3e54957d.
//
// Solidity: function triggerPARMechanismCurvepool(uint256 parUsd0Amount, uint256 minimumPARMechanismGainedAmount) returns()
func (_Usd0 *Usd0Transactor) TriggerPARMechanismCurvepool(opts *bind.TransactOpts, parUsd0Amount *big.Int, minimumPARMechanismGainedAmount *big.Int) (*types.Transaction, error) {
	return _Usd0.contract.Transact(opts, "triggerPARMechanismCurvepool", parUsd0Amount, minimumPARMechanismGainedAmount)
}

// TriggerPARMechanismCurvepool is a paid mutator transaction binding the contract method 0x3e54957d.
//
// Solidity: function triggerPARMechanismCurvepool(uint256 parUsd0Amount, uint256 minimumPARMechanismGainedAmount) returns()
func (_Usd0 *Usd0Session) TriggerPARMechanismCurvepool(parUsd0Amount *big.Int, minimumPARMechanismGainedAmount *big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.TriggerPARMechanismCurvepool(&_Usd0.TransactOpts, parUsd0Amount, minimumPARMechanismGainedAmount)
}

// TriggerPARMechanismCurvepool is a paid mutator transaction binding the contract method 0x3e54957d.
//
// Solidity: function triggerPARMechanismCurvepool(uint256 parUsd0Amount, uint256 minimumPARMechanismGainedAmount) returns()
func (_Usd0 *Usd0TransactorSession) TriggerPARMechanismCurvepool(parUsd0Amount *big.Int, minimumPARMechanismGainedAmount *big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.TriggerPARMechanismCurvepool(&_Usd0.TransactOpts, parUsd0Amount, minimumPARMechanismGainedAmount)
}

// UnlockUsd0ppFloorPrice is a paid mutator transaction binding the contract method 0xd3e1ece2.
//
// Solidity: function unlockUsd0ppFloorPrice(uint256 usd0ppAmount) returns()
func (_Usd0 *Usd0Transactor) UnlockUsd0ppFloorPrice(opts *bind.TransactOpts, usd0ppAmount *big.Int) (*types.Transaction, error) {
	return _Usd0.contract.Transact(opts, "unlockUsd0ppFloorPrice", usd0ppAmount)
}

// UnlockUsd0ppFloorPrice is a paid mutator transaction binding the contract method 0xd3e1ece2.
//
// Solidity: function unlockUsd0ppFloorPrice(uint256 usd0ppAmount) returns()
func (_Usd0 *Usd0Session) UnlockUsd0ppFloorPrice(usd0ppAmount *big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.UnlockUsd0ppFloorPrice(&_Usd0.TransactOpts, usd0ppAmount)
}

// UnlockUsd0ppFloorPrice is a paid mutator transaction binding the contract method 0xd3e1ece2.
//
// Solidity: function unlockUsd0ppFloorPrice(uint256 usd0ppAmount) returns()
func (_Usd0 *Usd0TransactorSession) UnlockUsd0ppFloorPrice(usd0ppAmount *big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.UnlockUsd0ppFloorPrice(&_Usd0.TransactOpts, usd0ppAmount)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Usd0 *Usd0Transactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Usd0.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Usd0 *Usd0Session) Unpause() (*types.Transaction, error) {
	return _Usd0.Contract.Unpause(&_Usd0.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Usd0 *Usd0TransactorSession) Unpause() (*types.Transaction, error) {
	return _Usd0.Contract.Unpause(&_Usd0.TransactOpts)
}

// Unwrap is a paid mutator transaction binding the contract method 0xfd02ffb7.
//
// Solidity: function unwrap() returns()
func (_Usd0 *Usd0Transactor) Unwrap(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Usd0.contract.Transact(opts, "unwrap")
}

// Unwrap is a paid mutator transaction binding the contract method 0xfd02ffb7.
//
// Solidity: function unwrap() returns()
func (_Usd0 *Usd0Session) Unwrap() (*types.Transaction, error) {
	return _Usd0.Contract.Unwrap(&_Usd0.TransactOpts)
}

// Unwrap is a paid mutator transaction binding the contract method 0xfd02ffb7.
//
// Solidity: function unwrap() returns()
func (_Usd0 *Usd0TransactorSession) Unwrap() (*types.Transaction, error) {
	return _Usd0.Contract.Unwrap(&_Usd0.TransactOpts)
}

// UnwrapPegMaintainer is a paid mutator transaction binding the contract method 0x0c8ff741.
//
// Solidity: function unwrapPegMaintainer(uint256 amount) returns()
func (_Usd0 *Usd0Transactor) UnwrapPegMaintainer(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _Usd0.contract.Transact(opts, "unwrapPegMaintainer", amount)
}

// UnwrapPegMaintainer is a paid mutator transaction binding the contract method 0x0c8ff741.
//
// Solidity: function unwrapPegMaintainer(uint256 amount) returns()
func (_Usd0 *Usd0Session) UnwrapPegMaintainer(amount *big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.UnwrapPegMaintainer(&_Usd0.TransactOpts, amount)
}

// UnwrapPegMaintainer is a paid mutator transaction binding the contract method 0x0c8ff741.
//
// Solidity: function unwrapPegMaintainer(uint256 amount) returns()
func (_Usd0 *Usd0TransactorSession) UnwrapPegMaintainer(amount *big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.UnwrapPegMaintainer(&_Usd0.TransactOpts, amount)
}

// UpdateFloorPrice is a paid mutator transaction binding the contract method 0x6eb7f72e.
//
// Solidity: function updateFloorPrice(uint256 newFloorPrice) returns()
func (_Usd0 *Usd0Transactor) UpdateFloorPrice(opts *bind.TransactOpts, newFloorPrice *big.Int) (*types.Transaction, error) {
	return _Usd0.contract.Transact(opts, "updateFloorPrice", newFloorPrice)
}

// UpdateFloorPrice is a paid mutator transaction binding the contract method 0x6eb7f72e.
//
// Solidity: function updateFloorPrice(uint256 newFloorPrice) returns()
func (_Usd0 *Usd0Session) UpdateFloorPrice(newFloorPrice *big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.UpdateFloorPrice(&_Usd0.TransactOpts, newFloorPrice)
}

// UpdateFloorPrice is a paid mutator transaction binding the contract method 0x6eb7f72e.
//
// Solidity: function updateFloorPrice(uint256 newFloorPrice) returns()
func (_Usd0 *Usd0TransactorSession) UpdateFloorPrice(newFloorPrice *big.Int) (*types.Transaction, error) {
	return _Usd0.Contract.UpdateFloorPrice(&_Usd0.TransactOpts, newFloorPrice)
}

// Usd0ApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the Usd0 contract.
type Usd0ApprovalIterator struct {
	Event *Usd0Approval // Event containing the contract specifics and raw log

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
func (it *Usd0ApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Usd0Approval)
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
		it.Event = new(Usd0Approval)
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
func (it *Usd0ApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Usd0ApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Usd0Approval represents a Approval event raised by the Usd0 contract.
type Usd0Approval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_Usd0 *Usd0Filterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*Usd0ApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _Usd0.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &Usd0ApprovalIterator{contract: _Usd0.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_Usd0 *Usd0Filterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *Usd0Approval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _Usd0.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Usd0Approval)
				if err := _Usd0.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_Usd0 *Usd0Filterer) ParseApproval(log types.Log) (*Usd0Approval, error) {
	event := new(Usd0Approval)
	if err := _Usd0.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// Usd0BondEarlyUnlockDisabledIterator is returned from FilterBondEarlyUnlockDisabled and is used to iterate over the raw logs and unpacked data for BondEarlyUnlockDisabled events raised by the Usd0 contract.
type Usd0BondEarlyUnlockDisabledIterator struct {
	Event *Usd0BondEarlyUnlockDisabled // Event containing the contract specifics and raw log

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
func (it *Usd0BondEarlyUnlockDisabledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Usd0BondEarlyUnlockDisabled)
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
		it.Event = new(Usd0BondEarlyUnlockDisabled)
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
func (it *Usd0BondEarlyUnlockDisabledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Usd0BondEarlyUnlockDisabledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Usd0BondEarlyUnlockDisabled represents a BondEarlyUnlockDisabled event raised by the Usd0 contract.
type Usd0BondEarlyUnlockDisabled struct {
	User common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterBondEarlyUnlockDisabled is a free log retrieval operation binding the contract event 0x077f5797de651002b92f2d65c2d40abcb7ad0fe030e03a57fba32ad8a8e8dd30.
//
// Solidity: event BondEarlyUnlockDisabled(address indexed user)
func (_Usd0 *Usd0Filterer) FilterBondEarlyUnlockDisabled(opts *bind.FilterOpts, user []common.Address) (*Usd0BondEarlyUnlockDisabledIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Usd0.contract.FilterLogs(opts, "BondEarlyUnlockDisabled", userRule)
	if err != nil {
		return nil, err
	}
	return &Usd0BondEarlyUnlockDisabledIterator{contract: _Usd0.contract, event: "BondEarlyUnlockDisabled", logs: logs, sub: sub}, nil
}

// WatchBondEarlyUnlockDisabled is a free log subscription operation binding the contract event 0x077f5797de651002b92f2d65c2d40abcb7ad0fe030e03a57fba32ad8a8e8dd30.
//
// Solidity: event BondEarlyUnlockDisabled(address indexed user)
func (_Usd0 *Usd0Filterer) WatchBondEarlyUnlockDisabled(opts *bind.WatchOpts, sink chan<- *Usd0BondEarlyUnlockDisabled, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Usd0.contract.WatchLogs(opts, "BondEarlyUnlockDisabled", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Usd0BondEarlyUnlockDisabled)
				if err := _Usd0.contract.UnpackLog(event, "BondEarlyUnlockDisabled", log); err != nil {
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

// ParseBondEarlyUnlockDisabled is a log parse operation binding the contract event 0x077f5797de651002b92f2d65c2d40abcb7ad0fe030e03a57fba32ad8a8e8dd30.
//
// Solidity: event BondEarlyUnlockDisabled(address indexed user)
func (_Usd0 *Usd0Filterer) ParseBondEarlyUnlockDisabled(log types.Log) (*Usd0BondEarlyUnlockDisabled, error) {
	event := new(Usd0BondEarlyUnlockDisabled)
	if err := _Usd0.contract.UnpackLog(event, "BondEarlyUnlockDisabled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// Usd0BondUnwrappedIterator is returned from FilterBondUnwrapped and is used to iterate over the raw logs and unpacked data for BondUnwrapped events raised by the Usd0 contract.
type Usd0BondUnwrappedIterator struct {
	Event *Usd0BondUnwrapped // Event containing the contract specifics and raw log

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
func (it *Usd0BondUnwrappedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Usd0BondUnwrapped)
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
		it.Event = new(Usd0BondUnwrapped)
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
func (it *Usd0BondUnwrappedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Usd0BondUnwrappedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Usd0BondUnwrapped represents a BondUnwrapped event raised by the Usd0 contract.
type Usd0BondUnwrapped struct {
	User   common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterBondUnwrapped is a free log retrieval operation binding the contract event 0x483f448a09ee336a602fd2f2af6ad12bdf4aac53b0c7697353938f82930c3f7b.
//
// Solidity: event BondUnwrapped(address indexed user, uint256 amount)
func (_Usd0 *Usd0Filterer) FilterBondUnwrapped(opts *bind.FilterOpts, user []common.Address) (*Usd0BondUnwrappedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Usd0.contract.FilterLogs(opts, "BondUnwrapped", userRule)
	if err != nil {
		return nil, err
	}
	return &Usd0BondUnwrappedIterator{contract: _Usd0.contract, event: "BondUnwrapped", logs: logs, sub: sub}, nil
}

// WatchBondUnwrapped is a free log subscription operation binding the contract event 0x483f448a09ee336a602fd2f2af6ad12bdf4aac53b0c7697353938f82930c3f7b.
//
// Solidity: event BondUnwrapped(address indexed user, uint256 amount)
func (_Usd0 *Usd0Filterer) WatchBondUnwrapped(opts *bind.WatchOpts, sink chan<- *Usd0BondUnwrapped, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Usd0.contract.WatchLogs(opts, "BondUnwrapped", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Usd0BondUnwrapped)
				if err := _Usd0.contract.UnpackLog(event, "BondUnwrapped", log); err != nil {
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

// ParseBondUnwrapped is a log parse operation binding the contract event 0x483f448a09ee336a602fd2f2af6ad12bdf4aac53b0c7697353938f82930c3f7b.
//
// Solidity: event BondUnwrapped(address indexed user, uint256 amount)
func (_Usd0 *Usd0Filterer) ParseBondUnwrapped(log types.Log) (*Usd0BondUnwrapped, error) {
	event := new(Usd0BondUnwrapped)
	if err := _Usd0.contract.UnpackLog(event, "BondUnwrapped", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// Usd0BondUnwrappedDuringEarlyUnlockIterator is returned from FilterBondUnwrappedDuringEarlyUnlock and is used to iterate over the raw logs and unpacked data for BondUnwrappedDuringEarlyUnlock events raised by the Usd0 contract.
type Usd0BondUnwrappedDuringEarlyUnlockIterator struct {
	Event *Usd0BondUnwrappedDuringEarlyUnlock // Event containing the contract specifics and raw log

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
func (it *Usd0BondUnwrappedDuringEarlyUnlockIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Usd0BondUnwrappedDuringEarlyUnlock)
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
		it.Event = new(Usd0BondUnwrappedDuringEarlyUnlock)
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
func (it *Usd0BondUnwrappedDuringEarlyUnlockIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Usd0BondUnwrappedDuringEarlyUnlockIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Usd0BondUnwrappedDuringEarlyUnlock represents a BondUnwrappedDuringEarlyUnlock event raised by the Usd0 contract.
type Usd0BondUnwrappedDuringEarlyUnlock struct {
	User   common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterBondUnwrappedDuringEarlyUnlock is a free log retrieval operation binding the contract event 0x5f1ec473e2bc6ba68dd7e544ffa84b88c9be274603ac98d3bd43eb77365071f5.
//
// Solidity: event BondUnwrappedDuringEarlyUnlock(address indexed user, uint256 amount)
func (_Usd0 *Usd0Filterer) FilterBondUnwrappedDuringEarlyUnlock(opts *bind.FilterOpts, user []common.Address) (*Usd0BondUnwrappedDuringEarlyUnlockIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Usd0.contract.FilterLogs(opts, "BondUnwrappedDuringEarlyUnlock", userRule)
	if err != nil {
		return nil, err
	}
	return &Usd0BondUnwrappedDuringEarlyUnlockIterator{contract: _Usd0.contract, event: "BondUnwrappedDuringEarlyUnlock", logs: logs, sub: sub}, nil
}

// WatchBondUnwrappedDuringEarlyUnlock is a free log subscription operation binding the contract event 0x5f1ec473e2bc6ba68dd7e544ffa84b88c9be274603ac98d3bd43eb77365071f5.
//
// Solidity: event BondUnwrappedDuringEarlyUnlock(address indexed user, uint256 amount)
func (_Usd0 *Usd0Filterer) WatchBondUnwrappedDuringEarlyUnlock(opts *bind.WatchOpts, sink chan<- *Usd0BondUnwrappedDuringEarlyUnlock, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Usd0.contract.WatchLogs(opts, "BondUnwrappedDuringEarlyUnlock", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Usd0BondUnwrappedDuringEarlyUnlock)
				if err := _Usd0.contract.UnpackLog(event, "BondUnwrappedDuringEarlyUnlock", log); err != nil {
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

// ParseBondUnwrappedDuringEarlyUnlock is a log parse operation binding the contract event 0x5f1ec473e2bc6ba68dd7e544ffa84b88c9be274603ac98d3bd43eb77365071f5.
//
// Solidity: event BondUnwrappedDuringEarlyUnlock(address indexed user, uint256 amount)
func (_Usd0 *Usd0Filterer) ParseBondUnwrappedDuringEarlyUnlock(log types.Log) (*Usd0BondUnwrappedDuringEarlyUnlock, error) {
	event := new(Usd0BondUnwrappedDuringEarlyUnlock)
	if err := _Usd0.contract.UnpackLog(event, "BondUnwrappedDuringEarlyUnlock", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// Usd0EIP712DomainChangedIterator is returned from FilterEIP712DomainChanged and is used to iterate over the raw logs and unpacked data for EIP712DomainChanged events raised by the Usd0 contract.
type Usd0EIP712DomainChangedIterator struct {
	Event *Usd0EIP712DomainChanged // Event containing the contract specifics and raw log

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
func (it *Usd0EIP712DomainChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Usd0EIP712DomainChanged)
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
		it.Event = new(Usd0EIP712DomainChanged)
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
func (it *Usd0EIP712DomainChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Usd0EIP712DomainChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Usd0EIP712DomainChanged represents a EIP712DomainChanged event raised by the Usd0 contract.
type Usd0EIP712DomainChanged struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterEIP712DomainChanged is a free log retrieval operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_Usd0 *Usd0Filterer) FilterEIP712DomainChanged(opts *bind.FilterOpts) (*Usd0EIP712DomainChangedIterator, error) {

	logs, sub, err := _Usd0.contract.FilterLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return &Usd0EIP712DomainChangedIterator{contract: _Usd0.contract, event: "EIP712DomainChanged", logs: logs, sub: sub}, nil
}

// WatchEIP712DomainChanged is a free log subscription operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_Usd0 *Usd0Filterer) WatchEIP712DomainChanged(opts *bind.WatchOpts, sink chan<- *Usd0EIP712DomainChanged) (event.Subscription, error) {

	logs, sub, err := _Usd0.contract.WatchLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Usd0EIP712DomainChanged)
				if err := _Usd0.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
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

// ParseEIP712DomainChanged is a log parse operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_Usd0 *Usd0Filterer) ParseEIP712DomainChanged(log types.Log) (*Usd0EIP712DomainChanged, error) {
	event := new(Usd0EIP712DomainChanged)
	if err := _Usd0.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// Usd0EarlyUnlockBalancesSetIterator is returned from FilterEarlyUnlockBalancesSet and is used to iterate over the raw logs and unpacked data for EarlyUnlockBalancesSet events raised by the Usd0 contract.
type Usd0EarlyUnlockBalancesSetIterator struct {
	Event *Usd0EarlyUnlockBalancesSet // Event containing the contract specifics and raw log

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
func (it *Usd0EarlyUnlockBalancesSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Usd0EarlyUnlockBalancesSet)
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
		it.Event = new(Usd0EarlyUnlockBalancesSet)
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
func (it *Usd0EarlyUnlockBalancesSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Usd0EarlyUnlockBalancesSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Usd0EarlyUnlockBalancesSet represents a EarlyUnlockBalancesSet event raised by the Usd0 contract.
type Usd0EarlyUnlockBalancesSet struct {
	AddressesToAllocateTo []common.Address
	EarlyUnlockBalances   []*big.Int
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterEarlyUnlockBalancesSet is a free log retrieval operation binding the contract event 0x51de12622c08a4294a71f8f8100791794a7afdea6cc6b1dd1d2f3fd43e997a51.
//
// Solidity: event EarlyUnlockBalancesSet(address[] addressesToAllocateTo, uint256[] earlyUnlockBalances)
func (_Usd0 *Usd0Filterer) FilterEarlyUnlockBalancesSet(opts *bind.FilterOpts) (*Usd0EarlyUnlockBalancesSetIterator, error) {

	logs, sub, err := _Usd0.contract.FilterLogs(opts, "EarlyUnlockBalancesSet")
	if err != nil {
		return nil, err
	}
	return &Usd0EarlyUnlockBalancesSetIterator{contract: _Usd0.contract, event: "EarlyUnlockBalancesSet", logs: logs, sub: sub}, nil
}

// WatchEarlyUnlockBalancesSet is a free log subscription operation binding the contract event 0x51de12622c08a4294a71f8f8100791794a7afdea6cc6b1dd1d2f3fd43e997a51.
//
// Solidity: event EarlyUnlockBalancesSet(address[] addressesToAllocateTo, uint256[] earlyUnlockBalances)
func (_Usd0 *Usd0Filterer) WatchEarlyUnlockBalancesSet(opts *bind.WatchOpts, sink chan<- *Usd0EarlyUnlockBalancesSet) (event.Subscription, error) {

	logs, sub, err := _Usd0.contract.WatchLogs(opts, "EarlyUnlockBalancesSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Usd0EarlyUnlockBalancesSet)
				if err := _Usd0.contract.UnpackLog(event, "EarlyUnlockBalancesSet", log); err != nil {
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

// ParseEarlyUnlockBalancesSet is a log parse operation binding the contract event 0x51de12622c08a4294a71f8f8100791794a7afdea6cc6b1dd1d2f3fd43e997a51.
//
// Solidity: event EarlyUnlockBalancesSet(address[] addressesToAllocateTo, uint256[] earlyUnlockBalances)
func (_Usd0 *Usd0Filterer) ParseEarlyUnlockBalancesSet(log types.Log) (*Usd0EarlyUnlockBalancesSet, error) {
	event := new(Usd0EarlyUnlockBalancesSet)
	if err := _Usd0.contract.UnpackLog(event, "EarlyUnlockBalancesSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// Usd0EarlyUnlockPeriodSetIterator is returned from FilterEarlyUnlockPeriodSet and is used to iterate over the raw logs and unpacked data for EarlyUnlockPeriodSet events raised by the Usd0 contract.
type Usd0EarlyUnlockPeriodSetIterator struct {
	Event *Usd0EarlyUnlockPeriodSet // Event containing the contract specifics and raw log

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
func (it *Usd0EarlyUnlockPeriodSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Usd0EarlyUnlockPeriodSet)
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
		it.Event = new(Usd0EarlyUnlockPeriodSet)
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
func (it *Usd0EarlyUnlockPeriodSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Usd0EarlyUnlockPeriodSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Usd0EarlyUnlockPeriodSet represents a EarlyUnlockPeriodSet event raised by the Usd0 contract.
type Usd0EarlyUnlockPeriodSet struct {
	EarlyUnlockStart *big.Int
	EarlyUnlockEnd   *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterEarlyUnlockPeriodSet is a free log retrieval operation binding the contract event 0xd171007453e0dbb0f9e06aab49e4aaa3c0c434f8f8f70ed05f8c52d388ed9c7b.
//
// Solidity: event EarlyUnlockPeriodSet(uint256 earlyUnlockStart, uint256 earlyUnlockEnd)
func (_Usd0 *Usd0Filterer) FilterEarlyUnlockPeriodSet(opts *bind.FilterOpts) (*Usd0EarlyUnlockPeriodSetIterator, error) {

	logs, sub, err := _Usd0.contract.FilterLogs(opts, "EarlyUnlockPeriodSet")
	if err != nil {
		return nil, err
	}
	return &Usd0EarlyUnlockPeriodSetIterator{contract: _Usd0.contract, event: "EarlyUnlockPeriodSet", logs: logs, sub: sub}, nil
}

// WatchEarlyUnlockPeriodSet is a free log subscription operation binding the contract event 0xd171007453e0dbb0f9e06aab49e4aaa3c0c434f8f8f70ed05f8c52d388ed9c7b.
//
// Solidity: event EarlyUnlockPeriodSet(uint256 earlyUnlockStart, uint256 earlyUnlockEnd)
func (_Usd0 *Usd0Filterer) WatchEarlyUnlockPeriodSet(opts *bind.WatchOpts, sink chan<- *Usd0EarlyUnlockPeriodSet) (event.Subscription, error) {

	logs, sub, err := _Usd0.contract.WatchLogs(opts, "EarlyUnlockPeriodSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Usd0EarlyUnlockPeriodSet)
				if err := _Usd0.contract.UnpackLog(event, "EarlyUnlockPeriodSet", log); err != nil {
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

// ParseEarlyUnlockPeriodSet is a log parse operation binding the contract event 0xd171007453e0dbb0f9e06aab49e4aaa3c0c434f8f8f70ed05f8c52d388ed9c7b.
//
// Solidity: event EarlyUnlockPeriodSet(uint256 earlyUnlockStart, uint256 earlyUnlockEnd)
func (_Usd0 *Usd0Filterer) ParseEarlyUnlockPeriodSet(log types.Log) (*Usd0EarlyUnlockPeriodSet, error) {
	event := new(Usd0EarlyUnlockPeriodSet)
	if err := _Usd0.contract.UnpackLog(event, "EarlyUnlockPeriodSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// Usd0EmergencyWithdrawIterator is returned from FilterEmergencyWithdraw and is used to iterate over the raw logs and unpacked data for EmergencyWithdraw events raised by the Usd0 contract.
type Usd0EmergencyWithdrawIterator struct {
	Event *Usd0EmergencyWithdraw // Event containing the contract specifics and raw log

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
func (it *Usd0EmergencyWithdrawIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Usd0EmergencyWithdraw)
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
		it.Event = new(Usd0EmergencyWithdraw)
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
func (it *Usd0EmergencyWithdrawIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Usd0EmergencyWithdrawIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Usd0EmergencyWithdraw represents a EmergencyWithdraw event raised by the Usd0 contract.
type Usd0EmergencyWithdraw struct {
	Account common.Address
	Balance *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterEmergencyWithdraw is a free log retrieval operation binding the contract event 0x5fafa99d0643513820be26656b45130b01e1c03062e1266bf36f88cbd3bd9695.
//
// Solidity: event EmergencyWithdraw(address indexed account, uint256 balance)
func (_Usd0 *Usd0Filterer) FilterEmergencyWithdraw(opts *bind.FilterOpts, account []common.Address) (*Usd0EmergencyWithdrawIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _Usd0.contract.FilterLogs(opts, "EmergencyWithdraw", accountRule)
	if err != nil {
		return nil, err
	}
	return &Usd0EmergencyWithdrawIterator{contract: _Usd0.contract, event: "EmergencyWithdraw", logs: logs, sub: sub}, nil
}

// WatchEmergencyWithdraw is a free log subscription operation binding the contract event 0x5fafa99d0643513820be26656b45130b01e1c03062e1266bf36f88cbd3bd9695.
//
// Solidity: event EmergencyWithdraw(address indexed account, uint256 balance)
func (_Usd0 *Usd0Filterer) WatchEmergencyWithdraw(opts *bind.WatchOpts, sink chan<- *Usd0EmergencyWithdraw, account []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _Usd0.contract.WatchLogs(opts, "EmergencyWithdraw", accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Usd0EmergencyWithdraw)
				if err := _Usd0.contract.UnpackLog(event, "EmergencyWithdraw", log); err != nil {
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

// ParseEmergencyWithdraw is a log parse operation binding the contract event 0x5fafa99d0643513820be26656b45130b01e1c03062e1266bf36f88cbd3bd9695.
//
// Solidity: event EmergencyWithdraw(address indexed account, uint256 balance)
func (_Usd0 *Usd0Filterer) ParseEmergencyWithdraw(log types.Log) (*Usd0EmergencyWithdraw, error) {
	event := new(Usd0EmergencyWithdraw)
	if err := _Usd0.contract.UnpackLog(event, "EmergencyWithdraw", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// Usd0FloorPriceUpdatedIterator is returned from FilterFloorPriceUpdated and is used to iterate over the raw logs and unpacked data for FloorPriceUpdated events raised by the Usd0 contract.
type Usd0FloorPriceUpdatedIterator struct {
	Event *Usd0FloorPriceUpdated // Event containing the contract specifics and raw log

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
func (it *Usd0FloorPriceUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Usd0FloorPriceUpdated)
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
		it.Event = new(Usd0FloorPriceUpdated)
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
func (it *Usd0FloorPriceUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Usd0FloorPriceUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Usd0FloorPriceUpdated represents a FloorPriceUpdated event raised by the Usd0 contract.
type Usd0FloorPriceUpdated struct {
	NewFloorPrice *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterFloorPriceUpdated is a free log retrieval operation binding the contract event 0x41c5e8c55061532e874271e77c72be737c2b190be0b0da85c4b6248689eac53a.
//
// Solidity: event FloorPriceUpdated(uint256 newFloorPrice)
func (_Usd0 *Usd0Filterer) FilterFloorPriceUpdated(opts *bind.FilterOpts) (*Usd0FloorPriceUpdatedIterator, error) {

	logs, sub, err := _Usd0.contract.FilterLogs(opts, "FloorPriceUpdated")
	if err != nil {
		return nil, err
	}
	return &Usd0FloorPriceUpdatedIterator{contract: _Usd0.contract, event: "FloorPriceUpdated", logs: logs, sub: sub}, nil
}

// WatchFloorPriceUpdated is a free log subscription operation binding the contract event 0x41c5e8c55061532e874271e77c72be737c2b190be0b0da85c4b6248689eac53a.
//
// Solidity: event FloorPriceUpdated(uint256 newFloorPrice)
func (_Usd0 *Usd0Filterer) WatchFloorPriceUpdated(opts *bind.WatchOpts, sink chan<- *Usd0FloorPriceUpdated) (event.Subscription, error) {

	logs, sub, err := _Usd0.contract.WatchLogs(opts, "FloorPriceUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Usd0FloorPriceUpdated)
				if err := _Usd0.contract.UnpackLog(event, "FloorPriceUpdated", log); err != nil {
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

// ParseFloorPriceUpdated is a log parse operation binding the contract event 0x41c5e8c55061532e874271e77c72be737c2b190be0b0da85c4b6248689eac53a.
//
// Solidity: event FloorPriceUpdated(uint256 newFloorPrice)
func (_Usd0 *Usd0Filterer) ParseFloorPriceUpdated(log types.Log) (*Usd0FloorPriceUpdated, error) {
	event := new(Usd0FloorPriceUpdated)
	if err := _Usd0.contract.UnpackLog(event, "FloorPriceUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// Usd0InitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the Usd0 contract.
type Usd0InitializedIterator struct {
	Event *Usd0Initialized // Event containing the contract specifics and raw log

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
func (it *Usd0InitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Usd0Initialized)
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
		it.Event = new(Usd0Initialized)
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
func (it *Usd0InitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Usd0InitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Usd0Initialized represents a Initialized event raised by the Usd0 contract.
type Usd0Initialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_Usd0 *Usd0Filterer) FilterInitialized(opts *bind.FilterOpts) (*Usd0InitializedIterator, error) {

	logs, sub, err := _Usd0.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &Usd0InitializedIterator{contract: _Usd0.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_Usd0 *Usd0Filterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *Usd0Initialized) (event.Subscription, error) {

	logs, sub, err := _Usd0.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Usd0Initialized)
				if err := _Usd0.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_Usd0 *Usd0Filterer) ParseInitialized(log types.Log) (*Usd0Initialized, error) {
	event := new(Usd0Initialized)
	if err := _Usd0.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// Usd0PARMechanismActivatedIterator is returned from FilterPARMechanismActivated and is used to iterate over the raw logs and unpacked data for PARMechanismActivated events raised by the Usd0 contract.
type Usd0PARMechanismActivatedIterator struct {
	Event *Usd0PARMechanismActivated // Event containing the contract specifics and raw log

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
func (it *Usd0PARMechanismActivatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Usd0PARMechanismActivated)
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
		it.Event = new(Usd0PARMechanismActivated)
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
func (it *Usd0PARMechanismActivatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Usd0PARMechanismActivatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Usd0PARMechanismActivated represents a PARMechanismActivated event raised by the Usd0 contract.
type Usd0PARMechanismActivated struct {
	User   common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPARMechanismActivated is a free log retrieval operation binding the contract event 0xb125f006d2cd34524a1bde580fa62b518fc885078e39aa1a2255ef7861f94b4f.
//
// Solidity: event PARMechanismActivated(address indexed user, uint256 amount)
func (_Usd0 *Usd0Filterer) FilterPARMechanismActivated(opts *bind.FilterOpts, user []common.Address) (*Usd0PARMechanismActivatedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Usd0.contract.FilterLogs(opts, "PARMechanismActivated", userRule)
	if err != nil {
		return nil, err
	}
	return &Usd0PARMechanismActivatedIterator{contract: _Usd0.contract, event: "PARMechanismActivated", logs: logs, sub: sub}, nil
}

// WatchPARMechanismActivated is a free log subscription operation binding the contract event 0xb125f006d2cd34524a1bde580fa62b518fc885078e39aa1a2255ef7861f94b4f.
//
// Solidity: event PARMechanismActivated(address indexed user, uint256 amount)
func (_Usd0 *Usd0Filterer) WatchPARMechanismActivated(opts *bind.WatchOpts, sink chan<- *Usd0PARMechanismActivated, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Usd0.contract.WatchLogs(opts, "PARMechanismActivated", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Usd0PARMechanismActivated)
				if err := _Usd0.contract.UnpackLog(event, "PARMechanismActivated", log); err != nil {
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

// ParsePARMechanismActivated is a log parse operation binding the contract event 0xb125f006d2cd34524a1bde580fa62b518fc885078e39aa1a2255ef7861f94b4f.
//
// Solidity: event PARMechanismActivated(address indexed user, uint256 amount)
func (_Usd0 *Usd0Filterer) ParsePARMechanismActivated(log types.Log) (*Usd0PARMechanismActivated, error) {
	event := new(Usd0PARMechanismActivated)
	if err := _Usd0.contract.UnpackLog(event, "PARMechanismActivated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// Usd0PausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the Usd0 contract.
type Usd0PausedIterator struct {
	Event *Usd0Paused // Event containing the contract specifics and raw log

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
func (it *Usd0PausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Usd0Paused)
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
		it.Event = new(Usd0Paused)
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
func (it *Usd0PausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Usd0PausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Usd0Paused represents a Paused event raised by the Usd0 contract.
type Usd0Paused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Usd0 *Usd0Filterer) FilterPaused(opts *bind.FilterOpts) (*Usd0PausedIterator, error) {

	logs, sub, err := _Usd0.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &Usd0PausedIterator{contract: _Usd0.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Usd0 *Usd0Filterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *Usd0Paused) (event.Subscription, error) {

	logs, sub, err := _Usd0.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Usd0Paused)
				if err := _Usd0.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_Usd0 *Usd0Filterer) ParsePaused(log types.Log) (*Usd0Paused, error) {
	event := new(Usd0Paused)
	if err := _Usd0.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// Usd0TransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the Usd0 contract.
type Usd0TransferIterator struct {
	Event *Usd0Transfer // Event containing the contract specifics and raw log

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
func (it *Usd0TransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Usd0Transfer)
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
		it.Event = new(Usd0Transfer)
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
func (it *Usd0TransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Usd0TransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Usd0Transfer represents a Transfer event raised by the Usd0 contract.
type Usd0Transfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_Usd0 *Usd0Filterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*Usd0TransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _Usd0.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &Usd0TransferIterator{contract: _Usd0.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_Usd0 *Usd0Filterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *Usd0Transfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _Usd0.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Usd0Transfer)
				if err := _Usd0.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_Usd0 *Usd0Filterer) ParseTransfer(log types.Log) (*Usd0Transfer, error) {
	event := new(Usd0Transfer)
	if err := _Usd0.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// Usd0UnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the Usd0 contract.
type Usd0UnpausedIterator struct {
	Event *Usd0Unpaused // Event containing the contract specifics and raw log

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
func (it *Usd0UnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Usd0Unpaused)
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
		it.Event = new(Usd0Unpaused)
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
func (it *Usd0UnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Usd0UnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Usd0Unpaused represents a Unpaused event raised by the Usd0 contract.
type Usd0Unpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Usd0 *Usd0Filterer) FilterUnpaused(opts *bind.FilterOpts) (*Usd0UnpausedIterator, error) {

	logs, sub, err := _Usd0.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &Usd0UnpausedIterator{contract: _Usd0.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Usd0 *Usd0Filterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *Usd0Unpaused) (event.Subscription, error) {

	logs, sub, err := _Usd0.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Usd0Unpaused)
				if err := _Usd0.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_Usd0 *Usd0Filterer) ParseUnpaused(log types.Log) (*Usd0Unpaused, error) {
	event := new(Usd0Unpaused)
	if err := _Usd0.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// Usd0Usd0ppUnlockedFloorPriceIterator is returned from FilterUsd0ppUnlockedFloorPrice and is used to iterate over the raw logs and unpacked data for Usd0ppUnlockedFloorPrice events raised by the Usd0 contract.
type Usd0Usd0ppUnlockedFloorPriceIterator struct {
	Event *Usd0Usd0ppUnlockedFloorPrice // Event containing the contract specifics and raw log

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
func (it *Usd0Usd0ppUnlockedFloorPriceIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Usd0Usd0ppUnlockedFloorPrice)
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
		it.Event = new(Usd0Usd0ppUnlockedFloorPrice)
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
func (it *Usd0Usd0ppUnlockedFloorPriceIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Usd0Usd0ppUnlockedFloorPriceIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Usd0Usd0ppUnlockedFloorPrice represents a Usd0ppUnlockedFloorPrice event raised by the Usd0 contract.
type Usd0Usd0ppUnlockedFloorPrice struct {
	User         common.Address
	Usd0ppAmount *big.Int
	Usd0Amount   *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterUsd0ppUnlockedFloorPrice is a free log retrieval operation binding the contract event 0xc7322042dc401aed40b7bf243f8dadccefb0f8d07e596d6fa2f7b652e7247d68.
//
// Solidity: event Usd0ppUnlockedFloorPrice(address indexed user, uint256 usd0ppAmount, uint256 usd0Amount)
func (_Usd0 *Usd0Filterer) FilterUsd0ppUnlockedFloorPrice(opts *bind.FilterOpts, user []common.Address) (*Usd0Usd0ppUnlockedFloorPriceIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Usd0.contract.FilterLogs(opts, "Usd0ppUnlockedFloorPrice", userRule)
	if err != nil {
		return nil, err
	}
	return &Usd0Usd0ppUnlockedFloorPriceIterator{contract: _Usd0.contract, event: "Usd0ppUnlockedFloorPrice", logs: logs, sub: sub}, nil
}

// WatchUsd0ppUnlockedFloorPrice is a free log subscription operation binding the contract event 0xc7322042dc401aed40b7bf243f8dadccefb0f8d07e596d6fa2f7b652e7247d68.
//
// Solidity: event Usd0ppUnlockedFloorPrice(address indexed user, uint256 usd0ppAmount, uint256 usd0Amount)
func (_Usd0 *Usd0Filterer) WatchUsd0ppUnlockedFloorPrice(opts *bind.WatchOpts, sink chan<- *Usd0Usd0ppUnlockedFloorPrice, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Usd0.contract.WatchLogs(opts, "Usd0ppUnlockedFloorPrice", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Usd0Usd0ppUnlockedFloorPrice)
				if err := _Usd0.contract.UnpackLog(event, "Usd0ppUnlockedFloorPrice", log); err != nil {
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

// ParseUsd0ppUnlockedFloorPrice is a log parse operation binding the contract event 0xc7322042dc401aed40b7bf243f8dadccefb0f8d07e596d6fa2f7b652e7247d68.
//
// Solidity: event Usd0ppUnlockedFloorPrice(address indexed user, uint256 usd0ppAmount, uint256 usd0Amount)
func (_Usd0 *Usd0Filterer) ParseUsd0ppUnlockedFloorPrice(log types.Log) (*Usd0Usd0ppUnlockedFloorPrice, error) {
	event := new(Usd0Usd0ppUnlockedFloorPrice)
	if err := _Usd0.contract.UnpackLog(event, "Usd0ppUnlockedFloorPrice", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
