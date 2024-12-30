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

// UsdoMetaData contains all meta data concerning the Usdo contract.
var UsdoMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"}],\"name\":\"AddressEmptyCode\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"AddressInsufficientBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AmountIsZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AmountMustBeGreaterThanZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AmountTooBig\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ApprovalFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Blacklisted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BondFinished\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BondNotFinished\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BondNotStarted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ECDSAInvalidSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"length\",\"type\":\"uint256\"}],\"name\":\"ECDSAInvalidSignatureLength\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"ECDSAInvalidSignatureS\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"allowance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientAllowance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientBalance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"approver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidApprover\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidReceiver\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSpender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"ERC2612ExpiredSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"ERC2612InvalidSigner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EnforcedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ExpectedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FailedInnerCall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FloorPriceNotSet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FloorPriceTooHigh\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientUsd0ppBalance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"currentNonce\",\"type\":\"uint256\"}],\"name\":\"InvalidAccountNonce\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidInitialization\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidInput\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidInputArraysLength\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MathOverflowedMulDiv\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotAuthorized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotInitializing\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotPermittedToEarlyUnlock\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NullAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OutOfBounds\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OutsideEarlyUnlockTimeframe\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PARNotRequired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PARNotSuccessful\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PARUSD0InputExceedsBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardReentrantCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"SafeERC20FailedOperation\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"}],\"name\":\"BondEarlyUnlockDisabled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"BondUnwrapped\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"BondUnwrappedDuringEarlyUnlock\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"EIP712DomainChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"addressesToAllocateTo\",\"type\":\"address[]\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"earlyUnlockBalances\",\"type\":\"uint256[]\"}],\"name\":\"EarlyUnlockBalancesSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"earlyUnlockStart\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"earlyUnlockEnd\",\"type\":\"uint256\"}],\"name\":\"EarlyUnlockPeriodSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"}],\"name\":\"EmergencyWithdraw\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newFloorPrice\",\"type\":\"uint256\"}],\"name\":\"FloorPriceUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"PARMechanismActivated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"usd0ppAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"usd0Amount\",\"type\":\"uint256\"}],\"name\":\"Usd0ppUnlockedFloorPrice\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"Usd0PPStorageV0Location\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"addressesToAllocateTo\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"balancesToAllocate\",\"type\":\"uint256[]\"}],\"name\":\"allocateEarlyUnlockBalance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"eip712Domain\",\"outputs\":[{\"internalType\":\"bytes1\",\"name\":\"fields\",\"type\":\"bytes1\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"version\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"verifyingContract\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"extensions\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"safeAccount\",\"type\":\"address\"}],\"name\":\"emergencyWithdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"addressToCheck\",\"type\":\"address\"}],\"name\":\"getAllocationEarlyUnlock\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"}],\"name\":\"getBondEarlyUnlockDisabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getEndTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFloorPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getStartTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTemporaryUnlockEndTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTemporaryUnlockStartTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"initializeV1\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountUsd0\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountUsd0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"mintWithPermit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"}],\"name\":\"setBondEarlyUnlockDisabled\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"bondEarlyUnlockStart\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"bondEarlyUnlockEnd\",\"type\":\"uint256\"}],\"name\":\"setupEarlyUnlockPeriod\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountToUnwrap\",\"type\":\"uint256\"}],\"name\":\"temporaryOneToOneExitUnwrap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalBondTimes\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"parUsd0Amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minimumPARMechanismGainedAmount\",\"type\":\"uint256\"}],\"name\":\"triggerPARMechanismCurvepool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"usd0ppAmount\",\"type\":\"uint256\"}],\"name\":\"unlockUsd0ppFloorPrice\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unwrap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"unwrapPegMaintainer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newFloorPrice\",\"type\":\"uint256\"}],\"name\":\"updateFloorPrice\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// UsdoABI is the input ABI used to generate the binding from.
// Deprecated: Use UsdoMetaData.ABI instead.
var UsdoABI = UsdoMetaData.ABI

// Usdo is an auto generated Go binding around an Ethereum contract.
type Usdo struct {
	UsdoCaller     // Read-only binding to the contract
	UsdoTransactor // Write-only binding to the contract
	UsdoFilterer   // Log filterer for contract events
}

// UsdoCaller is an auto generated read-only Go binding around an Ethereum contract.
type UsdoCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// UsdoTransactor is an auto generated write-only Go binding around an Ethereum contract.
type UsdoTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// UsdoFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type UsdoFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// UsdoSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type UsdoSession struct {
	Contract     *Usdo             // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// UsdoCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type UsdoCallerSession struct {
	Contract *UsdoCaller   // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// UsdoTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type UsdoTransactorSession struct {
	Contract     *UsdoTransactor   // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// UsdoRaw is an auto generated low-level Go binding around an Ethereum contract.
type UsdoRaw struct {
	Contract *Usdo // Generic contract binding to access the raw methods on
}

// UsdoCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type UsdoCallerRaw struct {
	Contract *UsdoCaller // Generic read-only contract binding to access the raw methods on
}

// UsdoTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type UsdoTransactorRaw struct {
	Contract *UsdoTransactor // Generic write-only contract binding to access the raw methods on
}

// NewUsdo creates a new instance of Usdo, bound to a specific deployed contract.
func NewUsdo(address common.Address, backend bind.ContractBackend) (*Usdo, error) {
	contract, err := bindUsdo(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Usdo{UsdoCaller: UsdoCaller{contract: contract}, UsdoTransactor: UsdoTransactor{contract: contract}, UsdoFilterer: UsdoFilterer{contract: contract}}, nil
}

// NewUsdoCaller creates a new read-only instance of Usdo, bound to a specific deployed contract.
func NewUsdoCaller(address common.Address, caller bind.ContractCaller) (*UsdoCaller, error) {
	contract, err := bindUsdo(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &UsdoCaller{contract: contract}, nil
}

// NewUsdoTransactor creates a new write-only instance of Usdo, bound to a specific deployed contract.
func NewUsdoTransactor(address common.Address, transactor bind.ContractTransactor) (*UsdoTransactor, error) {
	contract, err := bindUsdo(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &UsdoTransactor{contract: contract}, nil
}

// NewUsdoFilterer creates a new log filterer instance of Usdo, bound to a specific deployed contract.
func NewUsdoFilterer(address common.Address, filterer bind.ContractFilterer) (*UsdoFilterer, error) {
	contract, err := bindUsdo(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &UsdoFilterer{contract: contract}, nil
}

// bindUsdo binds a generic wrapper to an already deployed contract.
func bindUsdo(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := UsdoMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Usdo *UsdoRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Usdo.Contract.UsdoCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Usdo *UsdoRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Usdo.Contract.UsdoTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Usdo *UsdoRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Usdo.Contract.UsdoTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Usdo *UsdoCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Usdo.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Usdo *UsdoTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Usdo.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Usdo *UsdoTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Usdo.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_Usdo *UsdoCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Usdo.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_Usdo *UsdoSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _Usdo.Contract.DOMAINSEPARATOR(&_Usdo.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_Usdo *UsdoCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _Usdo.Contract.DOMAINSEPARATOR(&_Usdo.CallOpts)
}

// Usd0PPStorageV0Location is a free data retrieval call binding the contract method 0xac8c3cd5.
//
// Solidity: function Usd0PPStorageV0Location() view returns(bytes32)
func (_Usdo *UsdoCaller) Usd0PPStorageV0Location(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Usdo.contract.Call(opts, &out, "Usd0PPStorageV0Location")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// Usd0PPStorageV0Location is a free data retrieval call binding the contract method 0xac8c3cd5.
//
// Solidity: function Usd0PPStorageV0Location() view returns(bytes32)
func (_Usdo *UsdoSession) Usd0PPStorageV0Location() ([32]byte, error) {
	return _Usdo.Contract.Usd0PPStorageV0Location(&_Usdo.CallOpts)
}

// Usd0PPStorageV0Location is a free data retrieval call binding the contract method 0xac8c3cd5.
//
// Solidity: function Usd0PPStorageV0Location() view returns(bytes32)
func (_Usdo *UsdoCallerSession) Usd0PPStorageV0Location() ([32]byte, error) {
	return _Usdo.Contract.Usd0PPStorageV0Location(&_Usdo.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_Usdo *UsdoCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Usdo.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_Usdo *UsdoSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _Usdo.Contract.Allowance(&_Usdo.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_Usdo *UsdoCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _Usdo.Contract.Allowance(&_Usdo.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_Usdo *UsdoCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Usdo.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_Usdo *UsdoSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _Usdo.Contract.BalanceOf(&_Usdo.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_Usdo *UsdoCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _Usdo.Contract.BalanceOf(&_Usdo.CallOpts, account)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_Usdo *UsdoCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _Usdo.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_Usdo *UsdoSession) Decimals() (uint8, error) {
	return _Usdo.Contract.Decimals(&_Usdo.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_Usdo *UsdoCallerSession) Decimals() (uint8, error) {
	return _Usdo.Contract.Decimals(&_Usdo.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_Usdo *UsdoCaller) Eip712Domain(opts *bind.CallOpts) (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	var out []interface{}
	err := _Usdo.contract.Call(opts, &out, "eip712Domain")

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
func (_Usdo *UsdoSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _Usdo.Contract.Eip712Domain(&_Usdo.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_Usdo *UsdoCallerSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _Usdo.Contract.Eip712Domain(&_Usdo.CallOpts)
}

// GetAllocationEarlyUnlock is a free data retrieval call binding the contract method 0x07c26f13.
//
// Solidity: function getAllocationEarlyUnlock(address addressToCheck) view returns(uint256)
func (_Usdo *UsdoCaller) GetAllocationEarlyUnlock(opts *bind.CallOpts, addressToCheck common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Usdo.contract.Call(opts, &out, "getAllocationEarlyUnlock", addressToCheck)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAllocationEarlyUnlock is a free data retrieval call binding the contract method 0x07c26f13.
//
// Solidity: function getAllocationEarlyUnlock(address addressToCheck) view returns(uint256)
func (_Usdo *UsdoSession) GetAllocationEarlyUnlock(addressToCheck common.Address) (*big.Int, error) {
	return _Usdo.Contract.GetAllocationEarlyUnlock(&_Usdo.CallOpts, addressToCheck)
}

// GetAllocationEarlyUnlock is a free data retrieval call binding the contract method 0x07c26f13.
//
// Solidity: function getAllocationEarlyUnlock(address addressToCheck) view returns(uint256)
func (_Usdo *UsdoCallerSession) GetAllocationEarlyUnlock(addressToCheck common.Address) (*big.Int, error) {
	return _Usdo.Contract.GetAllocationEarlyUnlock(&_Usdo.CallOpts, addressToCheck)
}

// GetBondEarlyUnlockDisabled is a free data retrieval call binding the contract method 0xf4a5e859.
//
// Solidity: function getBondEarlyUnlockDisabled(address user) view returns(bool)
func (_Usdo *UsdoCaller) GetBondEarlyUnlockDisabled(opts *bind.CallOpts, user common.Address) (bool, error) {
	var out []interface{}
	err := _Usdo.contract.Call(opts, &out, "getBondEarlyUnlockDisabled", user)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// GetBondEarlyUnlockDisabled is a free data retrieval call binding the contract method 0xf4a5e859.
//
// Solidity: function getBondEarlyUnlockDisabled(address user) view returns(bool)
func (_Usdo *UsdoSession) GetBondEarlyUnlockDisabled(user common.Address) (bool, error) {
	return _Usdo.Contract.GetBondEarlyUnlockDisabled(&_Usdo.CallOpts, user)
}

// GetBondEarlyUnlockDisabled is a free data retrieval call binding the contract method 0xf4a5e859.
//
// Solidity: function getBondEarlyUnlockDisabled(address user) view returns(bool)
func (_Usdo *UsdoCallerSession) GetBondEarlyUnlockDisabled(user common.Address) (bool, error) {
	return _Usdo.Contract.GetBondEarlyUnlockDisabled(&_Usdo.CallOpts, user)
}

// GetEndTime is a free data retrieval call binding the contract method 0x439f5ac2.
//
// Solidity: function getEndTime() view returns(uint256)
func (_Usdo *UsdoCaller) GetEndTime(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Usdo.contract.Call(opts, &out, "getEndTime")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetEndTime is a free data retrieval call binding the contract method 0x439f5ac2.
//
// Solidity: function getEndTime() view returns(uint256)
func (_Usdo *UsdoSession) GetEndTime() (*big.Int, error) {
	return _Usdo.Contract.GetEndTime(&_Usdo.CallOpts)
}

// GetEndTime is a free data retrieval call binding the contract method 0x439f5ac2.
//
// Solidity: function getEndTime() view returns(uint256)
func (_Usdo *UsdoCallerSession) GetEndTime() (*big.Int, error) {
	return _Usdo.Contract.GetEndTime(&_Usdo.CallOpts)
}

// GetFloorPrice is a free data retrieval call binding the contract method 0x2a33d6b2.
//
// Solidity: function getFloorPrice() view returns(uint256)
func (_Usdo *UsdoCaller) GetFloorPrice(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Usdo.contract.Call(opts, &out, "getFloorPrice")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetFloorPrice is a free data retrieval call binding the contract method 0x2a33d6b2.
//
// Solidity: function getFloorPrice() view returns(uint256)
func (_Usdo *UsdoSession) GetFloorPrice() (*big.Int, error) {
	return _Usdo.Contract.GetFloorPrice(&_Usdo.CallOpts)
}

// GetFloorPrice is a free data retrieval call binding the contract method 0x2a33d6b2.
//
// Solidity: function getFloorPrice() view returns(uint256)
func (_Usdo *UsdoCallerSession) GetFloorPrice() (*big.Int, error) {
	return _Usdo.Contract.GetFloorPrice(&_Usdo.CallOpts)
}

// GetStartTime is a free data retrieval call binding the contract method 0xc828371e.
//
// Solidity: function getStartTime() view returns(uint256)
func (_Usdo *UsdoCaller) GetStartTime(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Usdo.contract.Call(opts, &out, "getStartTime")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetStartTime is a free data retrieval call binding the contract method 0xc828371e.
//
// Solidity: function getStartTime() view returns(uint256)
func (_Usdo *UsdoSession) GetStartTime() (*big.Int, error) {
	return _Usdo.Contract.GetStartTime(&_Usdo.CallOpts)
}

// GetStartTime is a free data retrieval call binding the contract method 0xc828371e.
//
// Solidity: function getStartTime() view returns(uint256)
func (_Usdo *UsdoCallerSession) GetStartTime() (*big.Int, error) {
	return _Usdo.Contract.GetStartTime(&_Usdo.CallOpts)
}

// GetTemporaryUnlockEndTime is a free data retrieval call binding the contract method 0x10478feb.
//
// Solidity: function getTemporaryUnlockEndTime() view returns(uint256)
func (_Usdo *UsdoCaller) GetTemporaryUnlockEndTime(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Usdo.contract.Call(opts, &out, "getTemporaryUnlockEndTime")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTemporaryUnlockEndTime is a free data retrieval call binding the contract method 0x10478feb.
//
// Solidity: function getTemporaryUnlockEndTime() view returns(uint256)
func (_Usdo *UsdoSession) GetTemporaryUnlockEndTime() (*big.Int, error) {
	return _Usdo.Contract.GetTemporaryUnlockEndTime(&_Usdo.CallOpts)
}

// GetTemporaryUnlockEndTime is a free data retrieval call binding the contract method 0x10478feb.
//
// Solidity: function getTemporaryUnlockEndTime() view returns(uint256)
func (_Usdo *UsdoCallerSession) GetTemporaryUnlockEndTime() (*big.Int, error) {
	return _Usdo.Contract.GetTemporaryUnlockEndTime(&_Usdo.CallOpts)
}

// GetTemporaryUnlockStartTime is a free data retrieval call binding the contract method 0x2b9c8ffd.
//
// Solidity: function getTemporaryUnlockStartTime() view returns(uint256)
func (_Usdo *UsdoCaller) GetTemporaryUnlockStartTime(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Usdo.contract.Call(opts, &out, "getTemporaryUnlockStartTime")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTemporaryUnlockStartTime is a free data retrieval call binding the contract method 0x2b9c8ffd.
//
// Solidity: function getTemporaryUnlockStartTime() view returns(uint256)
func (_Usdo *UsdoSession) GetTemporaryUnlockStartTime() (*big.Int, error) {
	return _Usdo.Contract.GetTemporaryUnlockStartTime(&_Usdo.CallOpts)
}

// GetTemporaryUnlockStartTime is a free data retrieval call binding the contract method 0x2b9c8ffd.
//
// Solidity: function getTemporaryUnlockStartTime() view returns(uint256)
func (_Usdo *UsdoCallerSession) GetTemporaryUnlockStartTime() (*big.Int, error) {
	return _Usdo.Contract.GetTemporaryUnlockStartTime(&_Usdo.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Usdo *UsdoCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Usdo.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Usdo *UsdoSession) Name() (string, error) {
	return _Usdo.Contract.Name(&_Usdo.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Usdo *UsdoCallerSession) Name() (string, error) {
	return _Usdo.Contract.Name(&_Usdo.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_Usdo *UsdoCaller) Nonces(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Usdo.contract.Call(opts, &out, "nonces", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_Usdo *UsdoSession) Nonces(owner common.Address) (*big.Int, error) {
	return _Usdo.Contract.Nonces(&_Usdo.CallOpts, owner)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_Usdo *UsdoCallerSession) Nonces(owner common.Address) (*big.Int, error) {
	return _Usdo.Contract.Nonces(&_Usdo.CallOpts, owner)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Usdo *UsdoCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Usdo.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Usdo *UsdoSession) Paused() (bool, error) {
	return _Usdo.Contract.Paused(&_Usdo.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Usdo *UsdoCallerSession) Paused() (bool, error) {
	return _Usdo.Contract.Paused(&_Usdo.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Usdo *UsdoCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Usdo.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Usdo *UsdoSession) Symbol() (string, error) {
	return _Usdo.Contract.Symbol(&_Usdo.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Usdo *UsdoCallerSession) Symbol() (string, error) {
	return _Usdo.Contract.Symbol(&_Usdo.CallOpts)
}

// TotalBondTimes is a free data retrieval call binding the contract method 0x8220d85a.
//
// Solidity: function totalBondTimes() pure returns(uint256)
func (_Usdo *UsdoCaller) TotalBondTimes(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Usdo.contract.Call(opts, &out, "totalBondTimes")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalBondTimes is a free data retrieval call binding the contract method 0x8220d85a.
//
// Solidity: function totalBondTimes() pure returns(uint256)
func (_Usdo *UsdoSession) TotalBondTimes() (*big.Int, error) {
	return _Usdo.Contract.TotalBondTimes(&_Usdo.CallOpts)
}

// TotalBondTimes is a free data retrieval call binding the contract method 0x8220d85a.
//
// Solidity: function totalBondTimes() pure returns(uint256)
func (_Usdo *UsdoCallerSession) TotalBondTimes() (*big.Int, error) {
	return _Usdo.Contract.TotalBondTimes(&_Usdo.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_Usdo *UsdoCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Usdo.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_Usdo *UsdoSession) TotalSupply() (*big.Int, error) {
	return _Usdo.Contract.TotalSupply(&_Usdo.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_Usdo *UsdoCallerSession) TotalSupply() (*big.Int, error) {
	return _Usdo.Contract.TotalSupply(&_Usdo.CallOpts)
}

// AllocateEarlyUnlockBalance is a paid mutator transaction binding the contract method 0xcf6152e8.
//
// Solidity: function allocateEarlyUnlockBalance(address[] addressesToAllocateTo, uint256[] balancesToAllocate) returns()
func (_Usdo *UsdoTransactor) AllocateEarlyUnlockBalance(opts *bind.TransactOpts, addressesToAllocateTo []common.Address, balancesToAllocate []*big.Int) (*types.Transaction, error) {
	return _Usdo.contract.Transact(opts, "allocateEarlyUnlockBalance", addressesToAllocateTo, balancesToAllocate)
}

// AllocateEarlyUnlockBalance is a paid mutator transaction binding the contract method 0xcf6152e8.
//
// Solidity: function allocateEarlyUnlockBalance(address[] addressesToAllocateTo, uint256[] balancesToAllocate) returns()
func (_Usdo *UsdoSession) AllocateEarlyUnlockBalance(addressesToAllocateTo []common.Address, balancesToAllocate []*big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.AllocateEarlyUnlockBalance(&_Usdo.TransactOpts, addressesToAllocateTo, balancesToAllocate)
}

// AllocateEarlyUnlockBalance is a paid mutator transaction binding the contract method 0xcf6152e8.
//
// Solidity: function allocateEarlyUnlockBalance(address[] addressesToAllocateTo, uint256[] balancesToAllocate) returns()
func (_Usdo *UsdoTransactorSession) AllocateEarlyUnlockBalance(addressesToAllocateTo []common.Address, balancesToAllocate []*big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.AllocateEarlyUnlockBalance(&_Usdo.TransactOpts, addressesToAllocateTo, balancesToAllocate)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_Usdo *UsdoTransactor) Approve(opts *bind.TransactOpts, spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _Usdo.contract.Transact(opts, "approve", spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_Usdo *UsdoSession) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.Approve(&_Usdo.TransactOpts, spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_Usdo *UsdoTransactorSession) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.Approve(&_Usdo.TransactOpts, spender, value)
}

// EmergencyWithdraw is a paid mutator transaction binding the contract method 0x6ff1c9bc.
//
// Solidity: function emergencyWithdraw(address safeAccount) returns()
func (_Usdo *UsdoTransactor) EmergencyWithdraw(opts *bind.TransactOpts, safeAccount common.Address) (*types.Transaction, error) {
	return _Usdo.contract.Transact(opts, "emergencyWithdraw", safeAccount)
}

// EmergencyWithdraw is a paid mutator transaction binding the contract method 0x6ff1c9bc.
//
// Solidity: function emergencyWithdraw(address safeAccount) returns()
func (_Usdo *UsdoSession) EmergencyWithdraw(safeAccount common.Address) (*types.Transaction, error) {
	return _Usdo.Contract.EmergencyWithdraw(&_Usdo.TransactOpts, safeAccount)
}

// EmergencyWithdraw is a paid mutator transaction binding the contract method 0x6ff1c9bc.
//
// Solidity: function emergencyWithdraw(address safeAccount) returns()
func (_Usdo *UsdoTransactorSession) EmergencyWithdraw(safeAccount common.Address) (*types.Transaction, error) {
	return _Usdo.Contract.EmergencyWithdraw(&_Usdo.TransactOpts, safeAccount)
}

// InitializeV1 is a paid mutator transaction binding the contract method 0x925f91fb.
//
// Solidity: function initializeV1() returns()
func (_Usdo *UsdoTransactor) InitializeV1(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Usdo.contract.Transact(opts, "initializeV1")
}

// InitializeV1 is a paid mutator transaction binding the contract method 0x925f91fb.
//
// Solidity: function initializeV1() returns()
func (_Usdo *UsdoSession) InitializeV1() (*types.Transaction, error) {
	return _Usdo.Contract.InitializeV1(&_Usdo.TransactOpts)
}

// InitializeV1 is a paid mutator transaction binding the contract method 0x925f91fb.
//
// Solidity: function initializeV1() returns()
func (_Usdo *UsdoTransactorSession) InitializeV1() (*types.Transaction, error) {
	return _Usdo.Contract.InitializeV1(&_Usdo.TransactOpts)
}

// Mint is a paid mutator transaction binding the contract method 0xa0712d68.
//
// Solidity: function mint(uint256 amountUsd0) returns()
func (_Usdo *UsdoTransactor) Mint(opts *bind.TransactOpts, amountUsd0 *big.Int) (*types.Transaction, error) {
	return _Usdo.contract.Transact(opts, "mint", amountUsd0)
}

// Mint is a paid mutator transaction binding the contract method 0xa0712d68.
//
// Solidity: function mint(uint256 amountUsd0) returns()
func (_Usdo *UsdoSession) Mint(amountUsd0 *big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.Mint(&_Usdo.TransactOpts, amountUsd0)
}

// Mint is a paid mutator transaction binding the contract method 0xa0712d68.
//
// Solidity: function mint(uint256 amountUsd0) returns()
func (_Usdo *UsdoTransactorSession) Mint(amountUsd0 *big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.Mint(&_Usdo.TransactOpts, amountUsd0)
}

// MintWithPermit is a paid mutator transaction binding the contract method 0xd0248fb4.
//
// Solidity: function mintWithPermit(uint256 amountUsd0, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_Usdo *UsdoTransactor) MintWithPermit(opts *bind.TransactOpts, amountUsd0 *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _Usdo.contract.Transact(opts, "mintWithPermit", amountUsd0, deadline, v, r, s)
}

// MintWithPermit is a paid mutator transaction binding the contract method 0xd0248fb4.
//
// Solidity: function mintWithPermit(uint256 amountUsd0, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_Usdo *UsdoSession) MintWithPermit(amountUsd0 *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _Usdo.Contract.MintWithPermit(&_Usdo.TransactOpts, amountUsd0, deadline, v, r, s)
}

// MintWithPermit is a paid mutator transaction binding the contract method 0xd0248fb4.
//
// Solidity: function mintWithPermit(uint256 amountUsd0, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_Usdo *UsdoTransactorSession) MintWithPermit(amountUsd0 *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _Usdo.Contract.MintWithPermit(&_Usdo.TransactOpts, amountUsd0, deadline, v, r, s)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Usdo *UsdoTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Usdo.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Usdo *UsdoSession) Pause() (*types.Transaction, error) {
	return _Usdo.Contract.Pause(&_Usdo.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Usdo *UsdoTransactorSession) Pause() (*types.Transaction, error) {
	return _Usdo.Contract.Pause(&_Usdo.TransactOpts)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_Usdo *UsdoTransactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _Usdo.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_Usdo *UsdoSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _Usdo.Contract.Permit(&_Usdo.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_Usdo *UsdoTransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _Usdo.Contract.Permit(&_Usdo.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// SetBondEarlyUnlockDisabled is a paid mutator transaction binding the contract method 0x391c6370.
//
// Solidity: function setBondEarlyUnlockDisabled(address user) returns()
func (_Usdo *UsdoTransactor) SetBondEarlyUnlockDisabled(opts *bind.TransactOpts, user common.Address) (*types.Transaction, error) {
	return _Usdo.contract.Transact(opts, "setBondEarlyUnlockDisabled", user)
}

// SetBondEarlyUnlockDisabled is a paid mutator transaction binding the contract method 0x391c6370.
//
// Solidity: function setBondEarlyUnlockDisabled(address user) returns()
func (_Usdo *UsdoSession) SetBondEarlyUnlockDisabled(user common.Address) (*types.Transaction, error) {
	return _Usdo.Contract.SetBondEarlyUnlockDisabled(&_Usdo.TransactOpts, user)
}

// SetBondEarlyUnlockDisabled is a paid mutator transaction binding the contract method 0x391c6370.
//
// Solidity: function setBondEarlyUnlockDisabled(address user) returns()
func (_Usdo *UsdoTransactorSession) SetBondEarlyUnlockDisabled(user common.Address) (*types.Transaction, error) {
	return _Usdo.Contract.SetBondEarlyUnlockDisabled(&_Usdo.TransactOpts, user)
}

// SetupEarlyUnlockPeriod is a paid mutator transaction binding the contract method 0xe76d16e2.
//
// Solidity: function setupEarlyUnlockPeriod(uint256 bondEarlyUnlockStart, uint256 bondEarlyUnlockEnd) returns()
func (_Usdo *UsdoTransactor) SetupEarlyUnlockPeriod(opts *bind.TransactOpts, bondEarlyUnlockStart *big.Int, bondEarlyUnlockEnd *big.Int) (*types.Transaction, error) {
	return _Usdo.contract.Transact(opts, "setupEarlyUnlockPeriod", bondEarlyUnlockStart, bondEarlyUnlockEnd)
}

// SetupEarlyUnlockPeriod is a paid mutator transaction binding the contract method 0xe76d16e2.
//
// Solidity: function setupEarlyUnlockPeriod(uint256 bondEarlyUnlockStart, uint256 bondEarlyUnlockEnd) returns()
func (_Usdo *UsdoSession) SetupEarlyUnlockPeriod(bondEarlyUnlockStart *big.Int, bondEarlyUnlockEnd *big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.SetupEarlyUnlockPeriod(&_Usdo.TransactOpts, bondEarlyUnlockStart, bondEarlyUnlockEnd)
}

// SetupEarlyUnlockPeriod is a paid mutator transaction binding the contract method 0xe76d16e2.
//
// Solidity: function setupEarlyUnlockPeriod(uint256 bondEarlyUnlockStart, uint256 bondEarlyUnlockEnd) returns()
func (_Usdo *UsdoTransactorSession) SetupEarlyUnlockPeriod(bondEarlyUnlockStart *big.Int, bondEarlyUnlockEnd *big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.SetupEarlyUnlockPeriod(&_Usdo.TransactOpts, bondEarlyUnlockStart, bondEarlyUnlockEnd)
}

// TemporaryOneToOneExitUnwrap is a paid mutator transaction binding the contract method 0x299713e1.
//
// Solidity: function temporaryOneToOneExitUnwrap(uint256 amountToUnwrap) returns()
func (_Usdo *UsdoTransactor) TemporaryOneToOneExitUnwrap(opts *bind.TransactOpts, amountToUnwrap *big.Int) (*types.Transaction, error) {
	return _Usdo.contract.Transact(opts, "temporaryOneToOneExitUnwrap", amountToUnwrap)
}

// TemporaryOneToOneExitUnwrap is a paid mutator transaction binding the contract method 0x299713e1.
//
// Solidity: function temporaryOneToOneExitUnwrap(uint256 amountToUnwrap) returns()
func (_Usdo *UsdoSession) TemporaryOneToOneExitUnwrap(amountToUnwrap *big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.TemporaryOneToOneExitUnwrap(&_Usdo.TransactOpts, amountToUnwrap)
}

// TemporaryOneToOneExitUnwrap is a paid mutator transaction binding the contract method 0x299713e1.
//
// Solidity: function temporaryOneToOneExitUnwrap(uint256 amountToUnwrap) returns()
func (_Usdo *UsdoTransactorSession) TemporaryOneToOneExitUnwrap(amountToUnwrap *big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.TemporaryOneToOneExitUnwrap(&_Usdo.TransactOpts, amountToUnwrap)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_Usdo *UsdoTransactor) Transfer(opts *bind.TransactOpts, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _Usdo.contract.Transact(opts, "transfer", to, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_Usdo *UsdoSession) Transfer(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.Transfer(&_Usdo.TransactOpts, to, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_Usdo *UsdoTransactorSession) Transfer(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.Transfer(&_Usdo.TransactOpts, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_Usdo *UsdoTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _Usdo.contract.Transact(opts, "transferFrom", from, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_Usdo *UsdoSession) TransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.TransferFrom(&_Usdo.TransactOpts, from, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_Usdo *UsdoTransactorSession) TransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.TransferFrom(&_Usdo.TransactOpts, from, to, value)
}

// TriggerPARMechanismCurvepool is a paid mutator transaction binding the contract method 0x3e54957d.
//
// Solidity: function triggerPARMechanismCurvepool(uint256 parUsd0Amount, uint256 minimumPARMechanismGainedAmount) returns()
func (_Usdo *UsdoTransactor) TriggerPARMechanismCurvepool(opts *bind.TransactOpts, parUsd0Amount *big.Int, minimumPARMechanismGainedAmount *big.Int) (*types.Transaction, error) {
	return _Usdo.contract.Transact(opts, "triggerPARMechanismCurvepool", parUsd0Amount, minimumPARMechanismGainedAmount)
}

// TriggerPARMechanismCurvepool is a paid mutator transaction binding the contract method 0x3e54957d.
//
// Solidity: function triggerPARMechanismCurvepool(uint256 parUsd0Amount, uint256 minimumPARMechanismGainedAmount) returns()
func (_Usdo *UsdoSession) TriggerPARMechanismCurvepool(parUsd0Amount *big.Int, minimumPARMechanismGainedAmount *big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.TriggerPARMechanismCurvepool(&_Usdo.TransactOpts, parUsd0Amount, minimumPARMechanismGainedAmount)
}

// TriggerPARMechanismCurvepool is a paid mutator transaction binding the contract method 0x3e54957d.
//
// Solidity: function triggerPARMechanismCurvepool(uint256 parUsd0Amount, uint256 minimumPARMechanismGainedAmount) returns()
func (_Usdo *UsdoTransactorSession) TriggerPARMechanismCurvepool(parUsd0Amount *big.Int, minimumPARMechanismGainedAmount *big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.TriggerPARMechanismCurvepool(&_Usdo.TransactOpts, parUsd0Amount, minimumPARMechanismGainedAmount)
}

// UnlockUsd0ppFloorPrice is a paid mutator transaction binding the contract method 0xd3e1ece2.
//
// Solidity: function unlockUsd0ppFloorPrice(uint256 usd0ppAmount) returns()
func (_Usdo *UsdoTransactor) UnlockUsd0ppFloorPrice(opts *bind.TransactOpts, usd0ppAmount *big.Int) (*types.Transaction, error) {
	return _Usdo.contract.Transact(opts, "unlockUsd0ppFloorPrice", usd0ppAmount)
}

// UnlockUsd0ppFloorPrice is a paid mutator transaction binding the contract method 0xd3e1ece2.
//
// Solidity: function unlockUsd0ppFloorPrice(uint256 usd0ppAmount) returns()
func (_Usdo *UsdoSession) UnlockUsd0ppFloorPrice(usd0ppAmount *big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.UnlockUsd0ppFloorPrice(&_Usdo.TransactOpts, usd0ppAmount)
}

// UnlockUsd0ppFloorPrice is a paid mutator transaction binding the contract method 0xd3e1ece2.
//
// Solidity: function unlockUsd0ppFloorPrice(uint256 usd0ppAmount) returns()
func (_Usdo *UsdoTransactorSession) UnlockUsd0ppFloorPrice(usd0ppAmount *big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.UnlockUsd0ppFloorPrice(&_Usdo.TransactOpts, usd0ppAmount)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Usdo *UsdoTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Usdo.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Usdo *UsdoSession) Unpause() (*types.Transaction, error) {
	return _Usdo.Contract.Unpause(&_Usdo.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Usdo *UsdoTransactorSession) Unpause() (*types.Transaction, error) {
	return _Usdo.Contract.Unpause(&_Usdo.TransactOpts)
}

// Unwrap is a paid mutator transaction binding the contract method 0xfd02ffb7.
//
// Solidity: function unwrap() returns()
func (_Usdo *UsdoTransactor) Unwrap(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Usdo.contract.Transact(opts, "unwrap")
}

// Unwrap is a paid mutator transaction binding the contract method 0xfd02ffb7.
//
// Solidity: function unwrap() returns()
func (_Usdo *UsdoSession) Unwrap() (*types.Transaction, error) {
	return _Usdo.Contract.Unwrap(&_Usdo.TransactOpts)
}

// Unwrap is a paid mutator transaction binding the contract method 0xfd02ffb7.
//
// Solidity: function unwrap() returns()
func (_Usdo *UsdoTransactorSession) Unwrap() (*types.Transaction, error) {
	return _Usdo.Contract.Unwrap(&_Usdo.TransactOpts)
}

// UnwrapPegMaintainer is a paid mutator transaction binding the contract method 0x0c8ff741.
//
// Solidity: function unwrapPegMaintainer(uint256 amount) returns()
func (_Usdo *UsdoTransactor) UnwrapPegMaintainer(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _Usdo.contract.Transact(opts, "unwrapPegMaintainer", amount)
}

// UnwrapPegMaintainer is a paid mutator transaction binding the contract method 0x0c8ff741.
//
// Solidity: function unwrapPegMaintainer(uint256 amount) returns()
func (_Usdo *UsdoSession) UnwrapPegMaintainer(amount *big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.UnwrapPegMaintainer(&_Usdo.TransactOpts, amount)
}

// UnwrapPegMaintainer is a paid mutator transaction binding the contract method 0x0c8ff741.
//
// Solidity: function unwrapPegMaintainer(uint256 amount) returns()
func (_Usdo *UsdoTransactorSession) UnwrapPegMaintainer(amount *big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.UnwrapPegMaintainer(&_Usdo.TransactOpts, amount)
}

// UpdateFloorPrice is a paid mutator transaction binding the contract method 0x6eb7f72e.
//
// Solidity: function updateFloorPrice(uint256 newFloorPrice) returns()
func (_Usdo *UsdoTransactor) UpdateFloorPrice(opts *bind.TransactOpts, newFloorPrice *big.Int) (*types.Transaction, error) {
	return _Usdo.contract.Transact(opts, "updateFloorPrice", newFloorPrice)
}

// UpdateFloorPrice is a paid mutator transaction binding the contract method 0x6eb7f72e.
//
// Solidity: function updateFloorPrice(uint256 newFloorPrice) returns()
func (_Usdo *UsdoSession) UpdateFloorPrice(newFloorPrice *big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.UpdateFloorPrice(&_Usdo.TransactOpts, newFloorPrice)
}

// UpdateFloorPrice is a paid mutator transaction binding the contract method 0x6eb7f72e.
//
// Solidity: function updateFloorPrice(uint256 newFloorPrice) returns()
func (_Usdo *UsdoTransactorSession) UpdateFloorPrice(newFloorPrice *big.Int) (*types.Transaction, error) {
	return _Usdo.Contract.UpdateFloorPrice(&_Usdo.TransactOpts, newFloorPrice)
}

// UsdoApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the Usdo contract.
type UsdoApprovalIterator struct {
	Event *UsdoApproval // Event containing the contract specifics and raw log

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
func (it *UsdoApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdoApproval)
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
		it.Event = new(UsdoApproval)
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
func (it *UsdoApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdoApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdoApproval represents a Approval event raised by the Usdo contract.
type UsdoApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_Usdo *UsdoFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*UsdoApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _Usdo.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &UsdoApprovalIterator{contract: _Usdo.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_Usdo *UsdoFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *UsdoApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _Usdo.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdoApproval)
				if err := _Usdo.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_Usdo *UsdoFilterer) ParseApproval(log types.Log) (*UsdoApproval, error) {
	event := new(UsdoApproval)
	if err := _Usdo.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdoBondEarlyUnlockDisabledIterator is returned from FilterBondEarlyUnlockDisabled and is used to iterate over the raw logs and unpacked data for BondEarlyUnlockDisabled events raised by the Usdo contract.
type UsdoBondEarlyUnlockDisabledIterator struct {
	Event *UsdoBondEarlyUnlockDisabled // Event containing the contract specifics and raw log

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
func (it *UsdoBondEarlyUnlockDisabledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdoBondEarlyUnlockDisabled)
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
		it.Event = new(UsdoBondEarlyUnlockDisabled)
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
func (it *UsdoBondEarlyUnlockDisabledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdoBondEarlyUnlockDisabledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdoBondEarlyUnlockDisabled represents a BondEarlyUnlockDisabled event raised by the Usdo contract.
type UsdoBondEarlyUnlockDisabled struct {
	User common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterBondEarlyUnlockDisabled is a free log retrieval operation binding the contract event 0x077f5797de651002b92f2d65c2d40abcb7ad0fe030e03a57fba32ad8a8e8dd30.
//
// Solidity: event BondEarlyUnlockDisabled(address indexed user)
func (_Usdo *UsdoFilterer) FilterBondEarlyUnlockDisabled(opts *bind.FilterOpts, user []common.Address) (*UsdoBondEarlyUnlockDisabledIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Usdo.contract.FilterLogs(opts, "BondEarlyUnlockDisabled", userRule)
	if err != nil {
		return nil, err
	}
	return &UsdoBondEarlyUnlockDisabledIterator{contract: _Usdo.contract, event: "BondEarlyUnlockDisabled", logs: logs, sub: sub}, nil
}

// WatchBondEarlyUnlockDisabled is a free log subscription operation binding the contract event 0x077f5797de651002b92f2d65c2d40abcb7ad0fe030e03a57fba32ad8a8e8dd30.
//
// Solidity: event BondEarlyUnlockDisabled(address indexed user)
func (_Usdo *UsdoFilterer) WatchBondEarlyUnlockDisabled(opts *bind.WatchOpts, sink chan<- *UsdoBondEarlyUnlockDisabled, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Usdo.contract.WatchLogs(opts, "BondEarlyUnlockDisabled", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdoBondEarlyUnlockDisabled)
				if err := _Usdo.contract.UnpackLog(event, "BondEarlyUnlockDisabled", log); err != nil {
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
func (_Usdo *UsdoFilterer) ParseBondEarlyUnlockDisabled(log types.Log) (*UsdoBondEarlyUnlockDisabled, error) {
	event := new(UsdoBondEarlyUnlockDisabled)
	if err := _Usdo.contract.UnpackLog(event, "BondEarlyUnlockDisabled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdoBondUnwrappedIterator is returned from FilterBondUnwrapped and is used to iterate over the raw logs and unpacked data for BondUnwrapped events raised by the Usdo contract.
type UsdoBondUnwrappedIterator struct {
	Event *UsdoBondUnwrapped // Event containing the contract specifics and raw log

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
func (it *UsdoBondUnwrappedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdoBondUnwrapped)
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
		it.Event = new(UsdoBondUnwrapped)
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
func (it *UsdoBondUnwrappedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdoBondUnwrappedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdoBondUnwrapped represents a BondUnwrapped event raised by the Usdo contract.
type UsdoBondUnwrapped struct {
	User   common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterBondUnwrapped is a free log retrieval operation binding the contract event 0x483f448a09ee336a602fd2f2af6ad12bdf4aac53b0c7697353938f82930c3f7b.
//
// Solidity: event BondUnwrapped(address indexed user, uint256 amount)
func (_Usdo *UsdoFilterer) FilterBondUnwrapped(opts *bind.FilterOpts, user []common.Address) (*UsdoBondUnwrappedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Usdo.contract.FilterLogs(opts, "BondUnwrapped", userRule)
	if err != nil {
		return nil, err
	}
	return &UsdoBondUnwrappedIterator{contract: _Usdo.contract, event: "BondUnwrapped", logs: logs, sub: sub}, nil
}

// WatchBondUnwrapped is a free log subscription operation binding the contract event 0x483f448a09ee336a602fd2f2af6ad12bdf4aac53b0c7697353938f82930c3f7b.
//
// Solidity: event BondUnwrapped(address indexed user, uint256 amount)
func (_Usdo *UsdoFilterer) WatchBondUnwrapped(opts *bind.WatchOpts, sink chan<- *UsdoBondUnwrapped, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Usdo.contract.WatchLogs(opts, "BondUnwrapped", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdoBondUnwrapped)
				if err := _Usdo.contract.UnpackLog(event, "BondUnwrapped", log); err != nil {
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
func (_Usdo *UsdoFilterer) ParseBondUnwrapped(log types.Log) (*UsdoBondUnwrapped, error) {
	event := new(UsdoBondUnwrapped)
	if err := _Usdo.contract.UnpackLog(event, "BondUnwrapped", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdoBondUnwrappedDuringEarlyUnlockIterator is returned from FilterBondUnwrappedDuringEarlyUnlock and is used to iterate over the raw logs and unpacked data for BondUnwrappedDuringEarlyUnlock events raised by the Usdo contract.
type UsdoBondUnwrappedDuringEarlyUnlockIterator struct {
	Event *UsdoBondUnwrappedDuringEarlyUnlock // Event containing the contract specifics and raw log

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
func (it *UsdoBondUnwrappedDuringEarlyUnlockIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdoBondUnwrappedDuringEarlyUnlock)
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
		it.Event = new(UsdoBondUnwrappedDuringEarlyUnlock)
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
func (it *UsdoBondUnwrappedDuringEarlyUnlockIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdoBondUnwrappedDuringEarlyUnlockIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdoBondUnwrappedDuringEarlyUnlock represents a BondUnwrappedDuringEarlyUnlock event raised by the Usdo contract.
type UsdoBondUnwrappedDuringEarlyUnlock struct {
	User   common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterBondUnwrappedDuringEarlyUnlock is a free log retrieval operation binding the contract event 0x5f1ec473e2bc6ba68dd7e544ffa84b88c9be274603ac98d3bd43eb77365071f5.
//
// Solidity: event BondUnwrappedDuringEarlyUnlock(address indexed user, uint256 amount)
func (_Usdo *UsdoFilterer) FilterBondUnwrappedDuringEarlyUnlock(opts *bind.FilterOpts, user []common.Address) (*UsdoBondUnwrappedDuringEarlyUnlockIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Usdo.contract.FilterLogs(opts, "BondUnwrappedDuringEarlyUnlock", userRule)
	if err != nil {
		return nil, err
	}
	return &UsdoBondUnwrappedDuringEarlyUnlockIterator{contract: _Usdo.contract, event: "BondUnwrappedDuringEarlyUnlock", logs: logs, sub: sub}, nil
}

// WatchBondUnwrappedDuringEarlyUnlock is a free log subscription operation binding the contract event 0x5f1ec473e2bc6ba68dd7e544ffa84b88c9be274603ac98d3bd43eb77365071f5.
//
// Solidity: event BondUnwrappedDuringEarlyUnlock(address indexed user, uint256 amount)
func (_Usdo *UsdoFilterer) WatchBondUnwrappedDuringEarlyUnlock(opts *bind.WatchOpts, sink chan<- *UsdoBondUnwrappedDuringEarlyUnlock, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Usdo.contract.WatchLogs(opts, "BondUnwrappedDuringEarlyUnlock", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdoBondUnwrappedDuringEarlyUnlock)
				if err := _Usdo.contract.UnpackLog(event, "BondUnwrappedDuringEarlyUnlock", log); err != nil {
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
func (_Usdo *UsdoFilterer) ParseBondUnwrappedDuringEarlyUnlock(log types.Log) (*UsdoBondUnwrappedDuringEarlyUnlock, error) {
	event := new(UsdoBondUnwrappedDuringEarlyUnlock)
	if err := _Usdo.contract.UnpackLog(event, "BondUnwrappedDuringEarlyUnlock", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdoEIP712DomainChangedIterator is returned from FilterEIP712DomainChanged and is used to iterate over the raw logs and unpacked data for EIP712DomainChanged events raised by the Usdo contract.
type UsdoEIP712DomainChangedIterator struct {
	Event *UsdoEIP712DomainChanged // Event containing the contract specifics and raw log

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
func (it *UsdoEIP712DomainChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdoEIP712DomainChanged)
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
		it.Event = new(UsdoEIP712DomainChanged)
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
func (it *UsdoEIP712DomainChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdoEIP712DomainChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdoEIP712DomainChanged represents a EIP712DomainChanged event raised by the Usdo contract.
type UsdoEIP712DomainChanged struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterEIP712DomainChanged is a free log retrieval operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_Usdo *UsdoFilterer) FilterEIP712DomainChanged(opts *bind.FilterOpts) (*UsdoEIP712DomainChangedIterator, error) {

	logs, sub, err := _Usdo.contract.FilterLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return &UsdoEIP712DomainChangedIterator{contract: _Usdo.contract, event: "EIP712DomainChanged", logs: logs, sub: sub}, nil
}

// WatchEIP712DomainChanged is a free log subscription operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_Usdo *UsdoFilterer) WatchEIP712DomainChanged(opts *bind.WatchOpts, sink chan<- *UsdoEIP712DomainChanged) (event.Subscription, error) {

	logs, sub, err := _Usdo.contract.WatchLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdoEIP712DomainChanged)
				if err := _Usdo.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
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
func (_Usdo *UsdoFilterer) ParseEIP712DomainChanged(log types.Log) (*UsdoEIP712DomainChanged, error) {
	event := new(UsdoEIP712DomainChanged)
	if err := _Usdo.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdoEarlyUnlockBalancesSetIterator is returned from FilterEarlyUnlockBalancesSet and is used to iterate over the raw logs and unpacked data for EarlyUnlockBalancesSet events raised by the Usdo contract.
type UsdoEarlyUnlockBalancesSetIterator struct {
	Event *UsdoEarlyUnlockBalancesSet // Event containing the contract specifics and raw log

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
func (it *UsdoEarlyUnlockBalancesSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdoEarlyUnlockBalancesSet)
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
		it.Event = new(UsdoEarlyUnlockBalancesSet)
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
func (it *UsdoEarlyUnlockBalancesSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdoEarlyUnlockBalancesSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdoEarlyUnlockBalancesSet represents a EarlyUnlockBalancesSet event raised by the Usdo contract.
type UsdoEarlyUnlockBalancesSet struct {
	AddressesToAllocateTo []common.Address
	EarlyUnlockBalances   []*big.Int
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterEarlyUnlockBalancesSet is a free log retrieval operation binding the contract event 0x51de12622c08a4294a71f8f8100791794a7afdea6cc6b1dd1d2f3fd43e997a51.
//
// Solidity: event EarlyUnlockBalancesSet(address[] addressesToAllocateTo, uint256[] earlyUnlockBalances)
func (_Usdo *UsdoFilterer) FilterEarlyUnlockBalancesSet(opts *bind.FilterOpts) (*UsdoEarlyUnlockBalancesSetIterator, error) {

	logs, sub, err := _Usdo.contract.FilterLogs(opts, "EarlyUnlockBalancesSet")
	if err != nil {
		return nil, err
	}
	return &UsdoEarlyUnlockBalancesSetIterator{contract: _Usdo.contract, event: "EarlyUnlockBalancesSet", logs: logs, sub: sub}, nil
}

// WatchEarlyUnlockBalancesSet is a free log subscription operation binding the contract event 0x51de12622c08a4294a71f8f8100791794a7afdea6cc6b1dd1d2f3fd43e997a51.
//
// Solidity: event EarlyUnlockBalancesSet(address[] addressesToAllocateTo, uint256[] earlyUnlockBalances)
func (_Usdo *UsdoFilterer) WatchEarlyUnlockBalancesSet(opts *bind.WatchOpts, sink chan<- *UsdoEarlyUnlockBalancesSet) (event.Subscription, error) {

	logs, sub, err := _Usdo.contract.WatchLogs(opts, "EarlyUnlockBalancesSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdoEarlyUnlockBalancesSet)
				if err := _Usdo.contract.UnpackLog(event, "EarlyUnlockBalancesSet", log); err != nil {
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
func (_Usdo *UsdoFilterer) ParseEarlyUnlockBalancesSet(log types.Log) (*UsdoEarlyUnlockBalancesSet, error) {
	event := new(UsdoEarlyUnlockBalancesSet)
	if err := _Usdo.contract.UnpackLog(event, "EarlyUnlockBalancesSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdoEarlyUnlockPeriodSetIterator is returned from FilterEarlyUnlockPeriodSet and is used to iterate over the raw logs and unpacked data for EarlyUnlockPeriodSet events raised by the Usdo contract.
type UsdoEarlyUnlockPeriodSetIterator struct {
	Event *UsdoEarlyUnlockPeriodSet // Event containing the contract specifics and raw log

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
func (it *UsdoEarlyUnlockPeriodSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdoEarlyUnlockPeriodSet)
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
		it.Event = new(UsdoEarlyUnlockPeriodSet)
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
func (it *UsdoEarlyUnlockPeriodSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdoEarlyUnlockPeriodSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdoEarlyUnlockPeriodSet represents a EarlyUnlockPeriodSet event raised by the Usdo contract.
type UsdoEarlyUnlockPeriodSet struct {
	EarlyUnlockStart *big.Int
	EarlyUnlockEnd   *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterEarlyUnlockPeriodSet is a free log retrieval operation binding the contract event 0xd171007453e0dbb0f9e06aab49e4aaa3c0c434f8f8f70ed05f8c52d388ed9c7b.
//
// Solidity: event EarlyUnlockPeriodSet(uint256 earlyUnlockStart, uint256 earlyUnlockEnd)
func (_Usdo *UsdoFilterer) FilterEarlyUnlockPeriodSet(opts *bind.FilterOpts) (*UsdoEarlyUnlockPeriodSetIterator, error) {

	logs, sub, err := _Usdo.contract.FilterLogs(opts, "EarlyUnlockPeriodSet")
	if err != nil {
		return nil, err
	}
	return &UsdoEarlyUnlockPeriodSetIterator{contract: _Usdo.contract, event: "EarlyUnlockPeriodSet", logs: logs, sub: sub}, nil
}

// WatchEarlyUnlockPeriodSet is a free log subscription operation binding the contract event 0xd171007453e0dbb0f9e06aab49e4aaa3c0c434f8f8f70ed05f8c52d388ed9c7b.
//
// Solidity: event EarlyUnlockPeriodSet(uint256 earlyUnlockStart, uint256 earlyUnlockEnd)
func (_Usdo *UsdoFilterer) WatchEarlyUnlockPeriodSet(opts *bind.WatchOpts, sink chan<- *UsdoEarlyUnlockPeriodSet) (event.Subscription, error) {

	logs, sub, err := _Usdo.contract.WatchLogs(opts, "EarlyUnlockPeriodSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdoEarlyUnlockPeriodSet)
				if err := _Usdo.contract.UnpackLog(event, "EarlyUnlockPeriodSet", log); err != nil {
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
func (_Usdo *UsdoFilterer) ParseEarlyUnlockPeriodSet(log types.Log) (*UsdoEarlyUnlockPeriodSet, error) {
	event := new(UsdoEarlyUnlockPeriodSet)
	if err := _Usdo.contract.UnpackLog(event, "EarlyUnlockPeriodSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdoEmergencyWithdrawIterator is returned from FilterEmergencyWithdraw and is used to iterate over the raw logs and unpacked data for EmergencyWithdraw events raised by the Usdo contract.
type UsdoEmergencyWithdrawIterator struct {
	Event *UsdoEmergencyWithdraw // Event containing the contract specifics and raw log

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
func (it *UsdoEmergencyWithdrawIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdoEmergencyWithdraw)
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
		it.Event = new(UsdoEmergencyWithdraw)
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
func (it *UsdoEmergencyWithdrawIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdoEmergencyWithdrawIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdoEmergencyWithdraw represents a EmergencyWithdraw event raised by the Usdo contract.
type UsdoEmergencyWithdraw struct {
	Account common.Address
	Balance *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterEmergencyWithdraw is a free log retrieval operation binding the contract event 0x5fafa99d0643513820be26656b45130b01e1c03062e1266bf36f88cbd3bd9695.
//
// Solidity: event EmergencyWithdraw(address indexed account, uint256 balance)
func (_Usdo *UsdoFilterer) FilterEmergencyWithdraw(opts *bind.FilterOpts, account []common.Address) (*UsdoEmergencyWithdrawIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _Usdo.contract.FilterLogs(opts, "EmergencyWithdraw", accountRule)
	if err != nil {
		return nil, err
	}
	return &UsdoEmergencyWithdrawIterator{contract: _Usdo.contract, event: "EmergencyWithdraw", logs: logs, sub: sub}, nil
}

// WatchEmergencyWithdraw is a free log subscription operation binding the contract event 0x5fafa99d0643513820be26656b45130b01e1c03062e1266bf36f88cbd3bd9695.
//
// Solidity: event EmergencyWithdraw(address indexed account, uint256 balance)
func (_Usdo *UsdoFilterer) WatchEmergencyWithdraw(opts *bind.WatchOpts, sink chan<- *UsdoEmergencyWithdraw, account []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _Usdo.contract.WatchLogs(opts, "EmergencyWithdraw", accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdoEmergencyWithdraw)
				if err := _Usdo.contract.UnpackLog(event, "EmergencyWithdraw", log); err != nil {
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
func (_Usdo *UsdoFilterer) ParseEmergencyWithdraw(log types.Log) (*UsdoEmergencyWithdraw, error) {
	event := new(UsdoEmergencyWithdraw)
	if err := _Usdo.contract.UnpackLog(event, "EmergencyWithdraw", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdoFloorPriceUpdatedIterator is returned from FilterFloorPriceUpdated and is used to iterate over the raw logs and unpacked data for FloorPriceUpdated events raised by the Usdo contract.
type UsdoFloorPriceUpdatedIterator struct {
	Event *UsdoFloorPriceUpdated // Event containing the contract specifics and raw log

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
func (it *UsdoFloorPriceUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdoFloorPriceUpdated)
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
		it.Event = new(UsdoFloorPriceUpdated)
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
func (it *UsdoFloorPriceUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdoFloorPriceUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdoFloorPriceUpdated represents a FloorPriceUpdated event raised by the Usdo contract.
type UsdoFloorPriceUpdated struct {
	NewFloorPrice *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterFloorPriceUpdated is a free log retrieval operation binding the contract event 0x41c5e8c55061532e874271e77c72be737c2b190be0b0da85c4b6248689eac53a.
//
// Solidity: event FloorPriceUpdated(uint256 newFloorPrice)
func (_Usdo *UsdoFilterer) FilterFloorPriceUpdated(opts *bind.FilterOpts) (*UsdoFloorPriceUpdatedIterator, error) {

	logs, sub, err := _Usdo.contract.FilterLogs(opts, "FloorPriceUpdated")
	if err != nil {
		return nil, err
	}
	return &UsdoFloorPriceUpdatedIterator{contract: _Usdo.contract, event: "FloorPriceUpdated", logs: logs, sub: sub}, nil
}

// WatchFloorPriceUpdated is a free log subscription operation binding the contract event 0x41c5e8c55061532e874271e77c72be737c2b190be0b0da85c4b6248689eac53a.
//
// Solidity: event FloorPriceUpdated(uint256 newFloorPrice)
func (_Usdo *UsdoFilterer) WatchFloorPriceUpdated(opts *bind.WatchOpts, sink chan<- *UsdoFloorPriceUpdated) (event.Subscription, error) {

	logs, sub, err := _Usdo.contract.WatchLogs(opts, "FloorPriceUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdoFloorPriceUpdated)
				if err := _Usdo.contract.UnpackLog(event, "FloorPriceUpdated", log); err != nil {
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
func (_Usdo *UsdoFilterer) ParseFloorPriceUpdated(log types.Log) (*UsdoFloorPriceUpdated, error) {
	event := new(UsdoFloorPriceUpdated)
	if err := _Usdo.contract.UnpackLog(event, "FloorPriceUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdoInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the Usdo contract.
type UsdoInitializedIterator struct {
	Event *UsdoInitialized // Event containing the contract specifics and raw log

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
func (it *UsdoInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdoInitialized)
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
		it.Event = new(UsdoInitialized)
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
func (it *UsdoInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdoInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdoInitialized represents a Initialized event raised by the Usdo contract.
type UsdoInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_Usdo *UsdoFilterer) FilterInitialized(opts *bind.FilterOpts) (*UsdoInitializedIterator, error) {

	logs, sub, err := _Usdo.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &UsdoInitializedIterator{contract: _Usdo.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_Usdo *UsdoFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *UsdoInitialized) (event.Subscription, error) {

	logs, sub, err := _Usdo.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdoInitialized)
				if err := _Usdo.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_Usdo *UsdoFilterer) ParseInitialized(log types.Log) (*UsdoInitialized, error) {
	event := new(UsdoInitialized)
	if err := _Usdo.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdoPARMechanismActivatedIterator is returned from FilterPARMechanismActivated and is used to iterate over the raw logs and unpacked data for PARMechanismActivated events raised by the Usdo contract.
type UsdoPARMechanismActivatedIterator struct {
	Event *UsdoPARMechanismActivated // Event containing the contract specifics and raw log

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
func (it *UsdoPARMechanismActivatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdoPARMechanismActivated)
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
		it.Event = new(UsdoPARMechanismActivated)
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
func (it *UsdoPARMechanismActivatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdoPARMechanismActivatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdoPARMechanismActivated represents a PARMechanismActivated event raised by the Usdo contract.
type UsdoPARMechanismActivated struct {
	User   common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPARMechanismActivated is a free log retrieval operation binding the contract event 0xb125f006d2cd34524a1bde580fa62b518fc885078e39aa1a2255ef7861f94b4f.
//
// Solidity: event PARMechanismActivated(address indexed user, uint256 amount)
func (_Usdo *UsdoFilterer) FilterPARMechanismActivated(opts *bind.FilterOpts, user []common.Address) (*UsdoPARMechanismActivatedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Usdo.contract.FilterLogs(opts, "PARMechanismActivated", userRule)
	if err != nil {
		return nil, err
	}
	return &UsdoPARMechanismActivatedIterator{contract: _Usdo.contract, event: "PARMechanismActivated", logs: logs, sub: sub}, nil
}

// WatchPARMechanismActivated is a free log subscription operation binding the contract event 0xb125f006d2cd34524a1bde580fa62b518fc885078e39aa1a2255ef7861f94b4f.
//
// Solidity: event PARMechanismActivated(address indexed user, uint256 amount)
func (_Usdo *UsdoFilterer) WatchPARMechanismActivated(opts *bind.WatchOpts, sink chan<- *UsdoPARMechanismActivated, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Usdo.contract.WatchLogs(opts, "PARMechanismActivated", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdoPARMechanismActivated)
				if err := _Usdo.contract.UnpackLog(event, "PARMechanismActivated", log); err != nil {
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
func (_Usdo *UsdoFilterer) ParsePARMechanismActivated(log types.Log) (*UsdoPARMechanismActivated, error) {
	event := new(UsdoPARMechanismActivated)
	if err := _Usdo.contract.UnpackLog(event, "PARMechanismActivated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdoPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the Usdo contract.
type UsdoPausedIterator struct {
	Event *UsdoPaused // Event containing the contract specifics and raw log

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
func (it *UsdoPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdoPaused)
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
		it.Event = new(UsdoPaused)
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
func (it *UsdoPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdoPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdoPaused represents a Paused event raised by the Usdo contract.
type UsdoPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Usdo *UsdoFilterer) FilterPaused(opts *bind.FilterOpts) (*UsdoPausedIterator, error) {

	logs, sub, err := _Usdo.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &UsdoPausedIterator{contract: _Usdo.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Usdo *UsdoFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *UsdoPaused) (event.Subscription, error) {

	logs, sub, err := _Usdo.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdoPaused)
				if err := _Usdo.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_Usdo *UsdoFilterer) ParsePaused(log types.Log) (*UsdoPaused, error) {
	event := new(UsdoPaused)
	if err := _Usdo.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdoTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the Usdo contract.
type UsdoTransferIterator struct {
	Event *UsdoTransfer // Event containing the contract specifics and raw log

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
func (it *UsdoTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdoTransfer)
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
		it.Event = new(UsdoTransfer)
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
func (it *UsdoTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdoTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdoTransfer represents a Transfer event raised by the Usdo contract.
type UsdoTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_Usdo *UsdoFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*UsdoTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _Usdo.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &UsdoTransferIterator{contract: _Usdo.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_Usdo *UsdoFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *UsdoTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _Usdo.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdoTransfer)
				if err := _Usdo.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_Usdo *UsdoFilterer) ParseTransfer(log types.Log) (*UsdoTransfer, error) {
	event := new(UsdoTransfer)
	if err := _Usdo.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdoUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the Usdo contract.
type UsdoUnpausedIterator struct {
	Event *UsdoUnpaused // Event containing the contract specifics and raw log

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
func (it *UsdoUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdoUnpaused)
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
		it.Event = new(UsdoUnpaused)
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
func (it *UsdoUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdoUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdoUnpaused represents a Unpaused event raised by the Usdo contract.
type UsdoUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Usdo *UsdoFilterer) FilterUnpaused(opts *bind.FilterOpts) (*UsdoUnpausedIterator, error) {

	logs, sub, err := _Usdo.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &UsdoUnpausedIterator{contract: _Usdo.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Usdo *UsdoFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *UsdoUnpaused) (event.Subscription, error) {

	logs, sub, err := _Usdo.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdoUnpaused)
				if err := _Usdo.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_Usdo *UsdoFilterer) ParseUnpaused(log types.Log) (*UsdoUnpaused, error) {
	event := new(UsdoUnpaused)
	if err := _Usdo.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdoUsd0ppUnlockedFloorPriceIterator is returned from FilterUsd0ppUnlockedFloorPrice and is used to iterate over the raw logs and unpacked data for Usd0ppUnlockedFloorPrice events raised by the Usdo contract.
type UsdoUsd0ppUnlockedFloorPriceIterator struct {
	Event *UsdoUsd0ppUnlockedFloorPrice // Event containing the contract specifics and raw log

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
func (it *UsdoUsd0ppUnlockedFloorPriceIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdoUsd0ppUnlockedFloorPrice)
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
		it.Event = new(UsdoUsd0ppUnlockedFloorPrice)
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
func (it *UsdoUsd0ppUnlockedFloorPriceIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdoUsd0ppUnlockedFloorPriceIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdoUsd0ppUnlockedFloorPrice represents a Usd0ppUnlockedFloorPrice event raised by the Usdo contract.
type UsdoUsd0ppUnlockedFloorPrice struct {
	User         common.Address
	Usd0ppAmount *big.Int
	Usd0Amount   *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterUsd0ppUnlockedFloorPrice is a free log retrieval operation binding the contract event 0xc7322042dc401aed40b7bf243f8dadccefb0f8d07e596d6fa2f7b652e7247d68.
//
// Solidity: event Usd0ppUnlockedFloorPrice(address indexed user, uint256 usd0ppAmount, uint256 usd0Amount)
func (_Usdo *UsdoFilterer) FilterUsd0ppUnlockedFloorPrice(opts *bind.FilterOpts, user []common.Address) (*UsdoUsd0ppUnlockedFloorPriceIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Usdo.contract.FilterLogs(opts, "Usd0ppUnlockedFloorPrice", userRule)
	if err != nil {
		return nil, err
	}
	return &UsdoUsd0ppUnlockedFloorPriceIterator{contract: _Usdo.contract, event: "Usd0ppUnlockedFloorPrice", logs: logs, sub: sub}, nil
}

// WatchUsd0ppUnlockedFloorPrice is a free log subscription operation binding the contract event 0xc7322042dc401aed40b7bf243f8dadccefb0f8d07e596d6fa2f7b652e7247d68.
//
// Solidity: event Usd0ppUnlockedFloorPrice(address indexed user, uint256 usd0ppAmount, uint256 usd0Amount)
func (_Usdo *UsdoFilterer) WatchUsd0ppUnlockedFloorPrice(opts *bind.WatchOpts, sink chan<- *UsdoUsd0ppUnlockedFloorPrice, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Usdo.contract.WatchLogs(opts, "Usd0ppUnlockedFloorPrice", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdoUsd0ppUnlockedFloorPrice)
				if err := _Usdo.contract.UnpackLog(event, "Usd0ppUnlockedFloorPrice", log); err != nil {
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
func (_Usdo *UsdoFilterer) ParseUsd0ppUnlockedFloorPrice(log types.Log) (*UsdoUsd0ppUnlockedFloorPrice, error) {
	event := new(UsdoUsd0ppUnlockedFloorPrice)
	if err := _Usdo.contract.UnpackLog(event, "Usd0ppUnlockedFloorPrice", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
