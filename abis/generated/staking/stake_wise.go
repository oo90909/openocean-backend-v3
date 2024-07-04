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

// IPoolValidatorsDepositData is an auto generated low-level Go binding around an user-defined struct.
type IPoolValidatorsDepositData struct {
	Operator              common.Address
	WithdrawalCredentials [32]byte
	DepositDataRoot       [32]byte
	PublicKey             []byte
	Signature             []byte
}

// StakeWiseMetaData contains all meta data concerning the StakeWise contract.
var StakeWiseMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"validatorIndex\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"Activated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"activatedValidators\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ActivatedValidatorsUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"validatorIndex\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"ActivationScheduled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"minActivatingDeposit\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"MinActivatingDepositUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"pendingValidatorsLimit\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"PendingValidatorsLimitUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"partner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"StakedWithPartner\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"referrer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"StakedWithReferrer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"publicKey\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"ValidatorRegistered\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PAUSER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"VALIDATOR_TOTAL_DEPOSIT\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"validatorIndex\",\"type\":\"uint256\"}],\"name\":\"activate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"validatorIndexes\",\"type\":\"uint256[]\"}],\"name\":\"activateMultiple\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"activatedValidators\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"activations\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_account\",\"type\":\"address\"}],\"name\":\"addAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_account\",\"type\":\"address\"}],\"name\":\"addPauser\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"validatorIndex\",\"type\":\"uint256\"}],\"name\":\"canActivate\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"getRoleMember\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleMemberCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_account\",\"type\":\"address\"}],\"name\":\"isAdmin\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_account\",\"type\":\"address\"}],\"name\":\"isPauser\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"minActivatingDeposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingValidators\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingValidatorsLimit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"receiveFees\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"withdrawalCredentials\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"depositDataRoot\",\"type\":\"bytes32\"},{\"internalType\":\"bytes\",\"name\":\"publicKey\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"}],\"internalType\":\"structIPoolValidators.DepositData\",\"name\":\"depositData\",\"type\":\"tuple\"}],\"name\":\"registerValidator\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_account\",\"type\":\"address\"}],\"name\":\"removeAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_account\",\"type\":\"address\"}],\"name\":\"removePauser\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newActivatedValidators\",\"type\":\"uint256\"}],\"name\":\"setActivatedValidators\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newMinActivatingDeposit\",\"type\":\"uint256\"}],\"name\":\"setMinActivatingDeposit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newPendingValidatorsLimit\",\"type\":\"uint256\"}],\"name\":\"setPendingValidatorsLimit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stake\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"}],\"name\":\"stakeOnBehalf\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"partner\",\"type\":\"address\"}],\"name\":\"stakeWithPartner\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"partner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"}],\"name\":\"stakeWithPartnerOnBehalf\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"referrer\",\"type\":\"address\"}],\"name\":\"stakeWithReferrer\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"referrer\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"}],\"name\":\"stakeWithReferrerOnBehalf\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"validatorRegistration\",\"outputs\":[{\"internalType\":\"contractIDepositContract\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdrawalCredentials\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// StakeWiseABI is the input ABI used to generate the binding from.
// Deprecated: Use StakeWiseMetaData.ABI instead.
var StakeWiseABI = StakeWiseMetaData.ABI

// StakeWise is an auto generated Go binding around an Ethereum contract.
type StakeWise struct {
	StakeWiseCaller     // Read-only binding to the contract
	StakeWiseTransactor // Write-only binding to the contract
	StakeWiseFilterer   // Log filterer for contract events
}

// StakeWiseCaller is an auto generated read-only Go binding around an Ethereum contract.
type StakeWiseCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StakeWiseTransactor is an auto generated write-only Go binding around an Ethereum contract.
type StakeWiseTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StakeWiseFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type StakeWiseFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StakeWiseSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type StakeWiseSession struct {
	Contract     *StakeWise        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// StakeWiseCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type StakeWiseCallerSession struct {
	Contract *StakeWiseCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// StakeWiseTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type StakeWiseTransactorSession struct {
	Contract     *StakeWiseTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// StakeWiseRaw is an auto generated low-level Go binding around an Ethereum contract.
type StakeWiseRaw struct {
	Contract *StakeWise // Generic contract binding to access the raw methods on
}

// StakeWiseCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type StakeWiseCallerRaw struct {
	Contract *StakeWiseCaller // Generic read-only contract binding to access the raw methods on
}

// StakeWiseTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type StakeWiseTransactorRaw struct {
	Contract *StakeWiseTransactor // Generic write-only contract binding to access the raw methods on
}

// NewStakeWise creates a new instance of StakeWise, bound to a specific deployed contract.
func NewStakeWise(address common.Address, backend bind.ContractBackend) (*StakeWise, error) {
	contract, err := bindStakeWise(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &StakeWise{StakeWiseCaller: StakeWiseCaller{contract: contract}, StakeWiseTransactor: StakeWiseTransactor{contract: contract}, StakeWiseFilterer: StakeWiseFilterer{contract: contract}}, nil
}

// NewStakeWiseCaller creates a new read-only instance of StakeWise, bound to a specific deployed contract.
func NewStakeWiseCaller(address common.Address, caller bind.ContractCaller) (*StakeWiseCaller, error) {
	contract, err := bindStakeWise(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &StakeWiseCaller{contract: contract}, nil
}

// NewStakeWiseTransactor creates a new write-only instance of StakeWise, bound to a specific deployed contract.
func NewStakeWiseTransactor(address common.Address, transactor bind.ContractTransactor) (*StakeWiseTransactor, error) {
	contract, err := bindStakeWise(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &StakeWiseTransactor{contract: contract}, nil
}

// NewStakeWiseFilterer creates a new log filterer instance of StakeWise, bound to a specific deployed contract.
func NewStakeWiseFilterer(address common.Address, filterer bind.ContractFilterer) (*StakeWiseFilterer, error) {
	contract, err := bindStakeWise(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &StakeWiseFilterer{contract: contract}, nil
}

// bindStakeWise binds a generic wrapper to an already deployed contract.
func bindStakeWise(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := StakeWiseMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_StakeWise *StakeWiseRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _StakeWise.Contract.StakeWiseCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_StakeWise *StakeWiseRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StakeWise.Contract.StakeWiseTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_StakeWise *StakeWiseRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _StakeWise.Contract.StakeWiseTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_StakeWise *StakeWiseCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _StakeWise.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_StakeWise *StakeWiseTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StakeWise.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_StakeWise *StakeWiseTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _StakeWise.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_StakeWise *StakeWiseCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _StakeWise.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_StakeWise *StakeWiseSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _StakeWise.Contract.DEFAULTADMINROLE(&_StakeWise.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_StakeWise *StakeWiseCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _StakeWise.Contract.DEFAULTADMINROLE(&_StakeWise.CallOpts)
}

// PAUSERROLE is a free data retrieval call binding the contract method 0xe63ab1e9.
//
// Solidity: function PAUSER_ROLE() view returns(bytes32)
func (_StakeWise *StakeWiseCaller) PAUSERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _StakeWise.contract.Call(opts, &out, "PAUSER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PAUSERROLE is a free data retrieval call binding the contract method 0xe63ab1e9.
//
// Solidity: function PAUSER_ROLE() view returns(bytes32)
func (_StakeWise *StakeWiseSession) PAUSERROLE() ([32]byte, error) {
	return _StakeWise.Contract.PAUSERROLE(&_StakeWise.CallOpts)
}

// PAUSERROLE is a free data retrieval call binding the contract method 0xe63ab1e9.
//
// Solidity: function PAUSER_ROLE() view returns(bytes32)
func (_StakeWise *StakeWiseCallerSession) PAUSERROLE() ([32]byte, error) {
	return _StakeWise.Contract.PAUSERROLE(&_StakeWise.CallOpts)
}

// VALIDATORTOTALDEPOSIT is a free data retrieval call binding the contract method 0x77aec521.
//
// Solidity: function VALIDATOR_TOTAL_DEPOSIT() view returns(uint256)
func (_StakeWise *StakeWiseCaller) VALIDATORTOTALDEPOSIT(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _StakeWise.contract.Call(opts, &out, "VALIDATOR_TOTAL_DEPOSIT")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// VALIDATORTOTALDEPOSIT is a free data retrieval call binding the contract method 0x77aec521.
//
// Solidity: function VALIDATOR_TOTAL_DEPOSIT() view returns(uint256)
func (_StakeWise *StakeWiseSession) VALIDATORTOTALDEPOSIT() (*big.Int, error) {
	return _StakeWise.Contract.VALIDATORTOTALDEPOSIT(&_StakeWise.CallOpts)
}

// VALIDATORTOTALDEPOSIT is a free data retrieval call binding the contract method 0x77aec521.
//
// Solidity: function VALIDATOR_TOTAL_DEPOSIT() view returns(uint256)
func (_StakeWise *StakeWiseCallerSession) VALIDATORTOTALDEPOSIT() (*big.Int, error) {
	return _StakeWise.Contract.VALIDATORTOTALDEPOSIT(&_StakeWise.CallOpts)
}

// ActivatedValidators is a free data retrieval call binding the contract method 0x899b7c74.
//
// Solidity: function activatedValidators() view returns(uint256)
func (_StakeWise *StakeWiseCaller) ActivatedValidators(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _StakeWise.contract.Call(opts, &out, "activatedValidators")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ActivatedValidators is a free data retrieval call binding the contract method 0x899b7c74.
//
// Solidity: function activatedValidators() view returns(uint256)
func (_StakeWise *StakeWiseSession) ActivatedValidators() (*big.Int, error) {
	return _StakeWise.Contract.ActivatedValidators(&_StakeWise.CallOpts)
}

// ActivatedValidators is a free data retrieval call binding the contract method 0x899b7c74.
//
// Solidity: function activatedValidators() view returns(uint256)
func (_StakeWise *StakeWiseCallerSession) ActivatedValidators() (*big.Int, error) {
	return _StakeWise.Contract.ActivatedValidators(&_StakeWise.CallOpts)
}

// Activations is a free data retrieval call binding the contract method 0xe7f95334.
//
// Solidity: function activations(address , uint256 ) view returns(uint256)
func (_StakeWise *StakeWiseCaller) Activations(opts *bind.CallOpts, arg0 common.Address, arg1 *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _StakeWise.contract.Call(opts, &out, "activations", arg0, arg1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Activations is a free data retrieval call binding the contract method 0xe7f95334.
//
// Solidity: function activations(address , uint256 ) view returns(uint256)
func (_StakeWise *StakeWiseSession) Activations(arg0 common.Address, arg1 *big.Int) (*big.Int, error) {
	return _StakeWise.Contract.Activations(&_StakeWise.CallOpts, arg0, arg1)
}

// Activations is a free data retrieval call binding the contract method 0xe7f95334.
//
// Solidity: function activations(address , uint256 ) view returns(uint256)
func (_StakeWise *StakeWiseCallerSession) Activations(arg0 common.Address, arg1 *big.Int) (*big.Int, error) {
	return _StakeWise.Contract.Activations(&_StakeWise.CallOpts, arg0, arg1)
}

// CanActivate is a free data retrieval call binding the contract method 0x5cfbd610.
//
// Solidity: function canActivate(uint256 validatorIndex) view returns(bool)
func (_StakeWise *StakeWiseCaller) CanActivate(opts *bind.CallOpts, validatorIndex *big.Int) (bool, error) {
	var out []interface{}
	err := _StakeWise.contract.Call(opts, &out, "canActivate", validatorIndex)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// CanActivate is a free data retrieval call binding the contract method 0x5cfbd610.
//
// Solidity: function canActivate(uint256 validatorIndex) view returns(bool)
func (_StakeWise *StakeWiseSession) CanActivate(validatorIndex *big.Int) (bool, error) {
	return _StakeWise.Contract.CanActivate(&_StakeWise.CallOpts, validatorIndex)
}

// CanActivate is a free data retrieval call binding the contract method 0x5cfbd610.
//
// Solidity: function canActivate(uint256 validatorIndex) view returns(bool)
func (_StakeWise *StakeWiseCallerSession) CanActivate(validatorIndex *big.Int) (bool, error) {
	return _StakeWise.Contract.CanActivate(&_StakeWise.CallOpts, validatorIndex)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_StakeWise *StakeWiseCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _StakeWise.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_StakeWise *StakeWiseSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _StakeWise.Contract.GetRoleAdmin(&_StakeWise.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_StakeWise *StakeWiseCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _StakeWise.Contract.GetRoleAdmin(&_StakeWise.CallOpts, role)
}

// GetRoleMember is a free data retrieval call binding the contract method 0x9010d07c.
//
// Solidity: function getRoleMember(bytes32 role, uint256 index) view returns(address)
func (_StakeWise *StakeWiseCaller) GetRoleMember(opts *bind.CallOpts, role [32]byte, index *big.Int) (common.Address, error) {
	var out []interface{}
	err := _StakeWise.contract.Call(opts, &out, "getRoleMember", role, index)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetRoleMember is a free data retrieval call binding the contract method 0x9010d07c.
//
// Solidity: function getRoleMember(bytes32 role, uint256 index) view returns(address)
func (_StakeWise *StakeWiseSession) GetRoleMember(role [32]byte, index *big.Int) (common.Address, error) {
	return _StakeWise.Contract.GetRoleMember(&_StakeWise.CallOpts, role, index)
}

// GetRoleMember is a free data retrieval call binding the contract method 0x9010d07c.
//
// Solidity: function getRoleMember(bytes32 role, uint256 index) view returns(address)
func (_StakeWise *StakeWiseCallerSession) GetRoleMember(role [32]byte, index *big.Int) (common.Address, error) {
	return _StakeWise.Contract.GetRoleMember(&_StakeWise.CallOpts, role, index)
}

// GetRoleMemberCount is a free data retrieval call binding the contract method 0xca15c873.
//
// Solidity: function getRoleMemberCount(bytes32 role) view returns(uint256)
func (_StakeWise *StakeWiseCaller) GetRoleMemberCount(opts *bind.CallOpts, role [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _StakeWise.contract.Call(opts, &out, "getRoleMemberCount", role)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRoleMemberCount is a free data retrieval call binding the contract method 0xca15c873.
//
// Solidity: function getRoleMemberCount(bytes32 role) view returns(uint256)
func (_StakeWise *StakeWiseSession) GetRoleMemberCount(role [32]byte) (*big.Int, error) {
	return _StakeWise.Contract.GetRoleMemberCount(&_StakeWise.CallOpts, role)
}

// GetRoleMemberCount is a free data retrieval call binding the contract method 0xca15c873.
//
// Solidity: function getRoleMemberCount(bytes32 role) view returns(uint256)
func (_StakeWise *StakeWiseCallerSession) GetRoleMemberCount(role [32]byte) (*big.Int, error) {
	return _StakeWise.Contract.GetRoleMemberCount(&_StakeWise.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_StakeWise *StakeWiseCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _StakeWise.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_StakeWise *StakeWiseSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _StakeWise.Contract.HasRole(&_StakeWise.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_StakeWise *StakeWiseCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _StakeWise.Contract.HasRole(&_StakeWise.CallOpts, role, account)
}

// IsAdmin is a free data retrieval call binding the contract method 0x24d7806c.
//
// Solidity: function isAdmin(address _account) view returns(bool)
func (_StakeWise *StakeWiseCaller) IsAdmin(opts *bind.CallOpts, _account common.Address) (bool, error) {
	var out []interface{}
	err := _StakeWise.contract.Call(opts, &out, "isAdmin", _account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAdmin is a free data retrieval call binding the contract method 0x24d7806c.
//
// Solidity: function isAdmin(address _account) view returns(bool)
func (_StakeWise *StakeWiseSession) IsAdmin(_account common.Address) (bool, error) {
	return _StakeWise.Contract.IsAdmin(&_StakeWise.CallOpts, _account)
}

// IsAdmin is a free data retrieval call binding the contract method 0x24d7806c.
//
// Solidity: function isAdmin(address _account) view returns(bool)
func (_StakeWise *StakeWiseCallerSession) IsAdmin(_account common.Address) (bool, error) {
	return _StakeWise.Contract.IsAdmin(&_StakeWise.CallOpts, _account)
}

// IsPauser is a free data retrieval call binding the contract method 0x46fbf68e.
//
// Solidity: function isPauser(address _account) view returns(bool)
func (_StakeWise *StakeWiseCaller) IsPauser(opts *bind.CallOpts, _account common.Address) (bool, error) {
	var out []interface{}
	err := _StakeWise.contract.Call(opts, &out, "isPauser", _account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPauser is a free data retrieval call binding the contract method 0x46fbf68e.
//
// Solidity: function isPauser(address _account) view returns(bool)
func (_StakeWise *StakeWiseSession) IsPauser(_account common.Address) (bool, error) {
	return _StakeWise.Contract.IsPauser(&_StakeWise.CallOpts, _account)
}

// IsPauser is a free data retrieval call binding the contract method 0x46fbf68e.
//
// Solidity: function isPauser(address _account) view returns(bool)
func (_StakeWise *StakeWiseCallerSession) IsPauser(_account common.Address) (bool, error) {
	return _StakeWise.Contract.IsPauser(&_StakeWise.CallOpts, _account)
}

// MinActivatingDeposit is a free data retrieval call binding the contract method 0xda44e9c5.
//
// Solidity: function minActivatingDeposit() view returns(uint256)
func (_StakeWise *StakeWiseCaller) MinActivatingDeposit(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _StakeWise.contract.Call(opts, &out, "minActivatingDeposit")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MinActivatingDeposit is a free data retrieval call binding the contract method 0xda44e9c5.
//
// Solidity: function minActivatingDeposit() view returns(uint256)
func (_StakeWise *StakeWiseSession) MinActivatingDeposit() (*big.Int, error) {
	return _StakeWise.Contract.MinActivatingDeposit(&_StakeWise.CallOpts)
}

// MinActivatingDeposit is a free data retrieval call binding the contract method 0xda44e9c5.
//
// Solidity: function minActivatingDeposit() view returns(uint256)
func (_StakeWise *StakeWiseCallerSession) MinActivatingDeposit() (*big.Int, error) {
	return _StakeWise.Contract.MinActivatingDeposit(&_StakeWise.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_StakeWise *StakeWiseCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _StakeWise.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_StakeWise *StakeWiseSession) Paused() (bool, error) {
	return _StakeWise.Contract.Paused(&_StakeWise.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_StakeWise *StakeWiseCallerSession) Paused() (bool, error) {
	return _StakeWise.Contract.Paused(&_StakeWise.CallOpts)
}

// PendingValidators is a free data retrieval call binding the contract method 0xa82f255b.
//
// Solidity: function pendingValidators() view returns(uint256)
func (_StakeWise *StakeWiseCaller) PendingValidators(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _StakeWise.contract.Call(opts, &out, "pendingValidators")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PendingValidators is a free data retrieval call binding the contract method 0xa82f255b.
//
// Solidity: function pendingValidators() view returns(uint256)
func (_StakeWise *StakeWiseSession) PendingValidators() (*big.Int, error) {
	return _StakeWise.Contract.PendingValidators(&_StakeWise.CallOpts)
}

// PendingValidators is a free data retrieval call binding the contract method 0xa82f255b.
//
// Solidity: function pendingValidators() view returns(uint256)
func (_StakeWise *StakeWiseCallerSession) PendingValidators() (*big.Int, error) {
	return _StakeWise.Contract.PendingValidators(&_StakeWise.CallOpts)
}

// PendingValidatorsLimit is a free data retrieval call binding the contract method 0x5b49dc08.
//
// Solidity: function pendingValidatorsLimit() view returns(uint256)
func (_StakeWise *StakeWiseCaller) PendingValidatorsLimit(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _StakeWise.contract.Call(opts, &out, "pendingValidatorsLimit")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PendingValidatorsLimit is a free data retrieval call binding the contract method 0x5b49dc08.
//
// Solidity: function pendingValidatorsLimit() view returns(uint256)
func (_StakeWise *StakeWiseSession) PendingValidatorsLimit() (*big.Int, error) {
	return _StakeWise.Contract.PendingValidatorsLimit(&_StakeWise.CallOpts)
}

// PendingValidatorsLimit is a free data retrieval call binding the contract method 0x5b49dc08.
//
// Solidity: function pendingValidatorsLimit() view returns(uint256)
func (_StakeWise *StakeWiseCallerSession) PendingValidatorsLimit() (*big.Int, error) {
	return _StakeWise.Contract.PendingValidatorsLimit(&_StakeWise.CallOpts)
}

// ValidatorRegistration is a free data retrieval call binding the contract method 0xf44e383f.
//
// Solidity: function validatorRegistration() view returns(address)
func (_StakeWise *StakeWiseCaller) ValidatorRegistration(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _StakeWise.contract.Call(opts, &out, "validatorRegistration")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ValidatorRegistration is a free data retrieval call binding the contract method 0xf44e383f.
//
// Solidity: function validatorRegistration() view returns(address)
func (_StakeWise *StakeWiseSession) ValidatorRegistration() (common.Address, error) {
	return _StakeWise.Contract.ValidatorRegistration(&_StakeWise.CallOpts)
}

// ValidatorRegistration is a free data retrieval call binding the contract method 0xf44e383f.
//
// Solidity: function validatorRegistration() view returns(address)
func (_StakeWise *StakeWiseCallerSession) ValidatorRegistration() (common.Address, error) {
	return _StakeWise.Contract.ValidatorRegistration(&_StakeWise.CallOpts)
}

// WithdrawalCredentials is a free data retrieval call binding the contract method 0x4cd79e0a.
//
// Solidity: function withdrawalCredentials() view returns(bytes32)
func (_StakeWise *StakeWiseCaller) WithdrawalCredentials(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _StakeWise.contract.Call(opts, &out, "withdrawalCredentials")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// WithdrawalCredentials is a free data retrieval call binding the contract method 0x4cd79e0a.
//
// Solidity: function withdrawalCredentials() view returns(bytes32)
func (_StakeWise *StakeWiseSession) WithdrawalCredentials() ([32]byte, error) {
	return _StakeWise.Contract.WithdrawalCredentials(&_StakeWise.CallOpts)
}

// WithdrawalCredentials is a free data retrieval call binding the contract method 0x4cd79e0a.
//
// Solidity: function withdrawalCredentials() view returns(bytes32)
func (_StakeWise *StakeWiseCallerSession) WithdrawalCredentials() ([32]byte, error) {
	return _StakeWise.Contract.WithdrawalCredentials(&_StakeWise.CallOpts)
}

// Activate is a paid mutator transaction binding the contract method 0xca11be69.
//
// Solidity: function activate(address account, uint256 validatorIndex) returns()
func (_StakeWise *StakeWiseTransactor) Activate(opts *bind.TransactOpts, account common.Address, validatorIndex *big.Int) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "activate", account, validatorIndex)
}

// Activate is a paid mutator transaction binding the contract method 0xca11be69.
//
// Solidity: function activate(address account, uint256 validatorIndex) returns()
func (_StakeWise *StakeWiseSession) Activate(account common.Address, validatorIndex *big.Int) (*types.Transaction, error) {
	return _StakeWise.Contract.Activate(&_StakeWise.TransactOpts, account, validatorIndex)
}

// Activate is a paid mutator transaction binding the contract method 0xca11be69.
//
// Solidity: function activate(address account, uint256 validatorIndex) returns()
func (_StakeWise *StakeWiseTransactorSession) Activate(account common.Address, validatorIndex *big.Int) (*types.Transaction, error) {
	return _StakeWise.Contract.Activate(&_StakeWise.TransactOpts, account, validatorIndex)
}

// ActivateMultiple is a paid mutator transaction binding the contract method 0x3a76e0a2.
//
// Solidity: function activateMultiple(address account, uint256[] validatorIndexes) returns()
func (_StakeWise *StakeWiseTransactor) ActivateMultiple(opts *bind.TransactOpts, account common.Address, validatorIndexes []*big.Int) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "activateMultiple", account, validatorIndexes)
}

// ActivateMultiple is a paid mutator transaction binding the contract method 0x3a76e0a2.
//
// Solidity: function activateMultiple(address account, uint256[] validatorIndexes) returns()
func (_StakeWise *StakeWiseSession) ActivateMultiple(account common.Address, validatorIndexes []*big.Int) (*types.Transaction, error) {
	return _StakeWise.Contract.ActivateMultiple(&_StakeWise.TransactOpts, account, validatorIndexes)
}

// ActivateMultiple is a paid mutator transaction binding the contract method 0x3a76e0a2.
//
// Solidity: function activateMultiple(address account, uint256[] validatorIndexes) returns()
func (_StakeWise *StakeWiseTransactorSession) ActivateMultiple(account common.Address, validatorIndexes []*big.Int) (*types.Transaction, error) {
	return _StakeWise.Contract.ActivateMultiple(&_StakeWise.TransactOpts, account, validatorIndexes)
}

// AddAdmin is a paid mutator transaction binding the contract method 0x70480275.
//
// Solidity: function addAdmin(address _account) returns()
func (_StakeWise *StakeWiseTransactor) AddAdmin(opts *bind.TransactOpts, _account common.Address) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "addAdmin", _account)
}

// AddAdmin is a paid mutator transaction binding the contract method 0x70480275.
//
// Solidity: function addAdmin(address _account) returns()
func (_StakeWise *StakeWiseSession) AddAdmin(_account common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.AddAdmin(&_StakeWise.TransactOpts, _account)
}

// AddAdmin is a paid mutator transaction binding the contract method 0x70480275.
//
// Solidity: function addAdmin(address _account) returns()
func (_StakeWise *StakeWiseTransactorSession) AddAdmin(_account common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.AddAdmin(&_StakeWise.TransactOpts, _account)
}

// AddPauser is a paid mutator transaction binding the contract method 0x82dc1ec4.
//
// Solidity: function addPauser(address _account) returns()
func (_StakeWise *StakeWiseTransactor) AddPauser(opts *bind.TransactOpts, _account common.Address) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "addPauser", _account)
}

// AddPauser is a paid mutator transaction binding the contract method 0x82dc1ec4.
//
// Solidity: function addPauser(address _account) returns()
func (_StakeWise *StakeWiseSession) AddPauser(_account common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.AddPauser(&_StakeWise.TransactOpts, _account)
}

// AddPauser is a paid mutator transaction binding the contract method 0x82dc1ec4.
//
// Solidity: function addPauser(address _account) returns()
func (_StakeWise *StakeWiseTransactorSession) AddPauser(_account common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.AddPauser(&_StakeWise.TransactOpts, _account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_StakeWise *StakeWiseTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_StakeWise *StakeWiseSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.GrantRole(&_StakeWise.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_StakeWise *StakeWiseTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.GrantRole(&_StakeWise.TransactOpts, role, account)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_StakeWise *StakeWiseTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_StakeWise *StakeWiseSession) Pause() (*types.Transaction, error) {
	return _StakeWise.Contract.Pause(&_StakeWise.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_StakeWise *StakeWiseTransactorSession) Pause() (*types.Transaction, error) {
	return _StakeWise.Contract.Pause(&_StakeWise.TransactOpts)
}

// ReceiveFees is a paid mutator transaction binding the contract method 0xf60bb720.
//
// Solidity: function receiveFees() payable returns()
func (_StakeWise *StakeWiseTransactor) ReceiveFees(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "receiveFees")
}

// ReceiveFees is a paid mutator transaction binding the contract method 0xf60bb720.
//
// Solidity: function receiveFees() payable returns()
func (_StakeWise *StakeWiseSession) ReceiveFees() (*types.Transaction, error) {
	return _StakeWise.Contract.ReceiveFees(&_StakeWise.TransactOpts)
}

// ReceiveFees is a paid mutator transaction binding the contract method 0xf60bb720.
//
// Solidity: function receiveFees() payable returns()
func (_StakeWise *StakeWiseTransactorSession) ReceiveFees() (*types.Transaction, error) {
	return _StakeWise.Contract.ReceiveFees(&_StakeWise.TransactOpts)
}

// RegisterValidator is a paid mutator transaction binding the contract method 0x359b4359.
//
// Solidity: function registerValidator((address,bytes32,bytes32,bytes,bytes) depositData) returns()
func (_StakeWise *StakeWiseTransactor) RegisterValidator(opts *bind.TransactOpts, depositData IPoolValidatorsDepositData) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "registerValidator", depositData)
}

// RegisterValidator is a paid mutator transaction binding the contract method 0x359b4359.
//
// Solidity: function registerValidator((address,bytes32,bytes32,bytes,bytes) depositData) returns()
func (_StakeWise *StakeWiseSession) RegisterValidator(depositData IPoolValidatorsDepositData) (*types.Transaction, error) {
	return _StakeWise.Contract.RegisterValidator(&_StakeWise.TransactOpts, depositData)
}

// RegisterValidator is a paid mutator transaction binding the contract method 0x359b4359.
//
// Solidity: function registerValidator((address,bytes32,bytes32,bytes,bytes) depositData) returns()
func (_StakeWise *StakeWiseTransactorSession) RegisterValidator(depositData IPoolValidatorsDepositData) (*types.Transaction, error) {
	return _StakeWise.Contract.RegisterValidator(&_StakeWise.TransactOpts, depositData)
}

// RemoveAdmin is a paid mutator transaction binding the contract method 0x1785f53c.
//
// Solidity: function removeAdmin(address _account) returns()
func (_StakeWise *StakeWiseTransactor) RemoveAdmin(opts *bind.TransactOpts, _account common.Address) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "removeAdmin", _account)
}

// RemoveAdmin is a paid mutator transaction binding the contract method 0x1785f53c.
//
// Solidity: function removeAdmin(address _account) returns()
func (_StakeWise *StakeWiseSession) RemoveAdmin(_account common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.RemoveAdmin(&_StakeWise.TransactOpts, _account)
}

// RemoveAdmin is a paid mutator transaction binding the contract method 0x1785f53c.
//
// Solidity: function removeAdmin(address _account) returns()
func (_StakeWise *StakeWiseTransactorSession) RemoveAdmin(_account common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.RemoveAdmin(&_StakeWise.TransactOpts, _account)
}

// RemovePauser is a paid mutator transaction binding the contract method 0x6b2c0f55.
//
// Solidity: function removePauser(address _account) returns()
func (_StakeWise *StakeWiseTransactor) RemovePauser(opts *bind.TransactOpts, _account common.Address) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "removePauser", _account)
}

// RemovePauser is a paid mutator transaction binding the contract method 0x6b2c0f55.
//
// Solidity: function removePauser(address _account) returns()
func (_StakeWise *StakeWiseSession) RemovePauser(_account common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.RemovePauser(&_StakeWise.TransactOpts, _account)
}

// RemovePauser is a paid mutator transaction binding the contract method 0x6b2c0f55.
//
// Solidity: function removePauser(address _account) returns()
func (_StakeWise *StakeWiseTransactorSession) RemovePauser(_account common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.RemovePauser(&_StakeWise.TransactOpts, _account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_StakeWise *StakeWiseTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "renounceRole", role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_StakeWise *StakeWiseSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.RenounceRole(&_StakeWise.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_StakeWise *StakeWiseTransactorSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.RenounceRole(&_StakeWise.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_StakeWise *StakeWiseTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_StakeWise *StakeWiseSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.RevokeRole(&_StakeWise.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_StakeWise *StakeWiseTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.RevokeRole(&_StakeWise.TransactOpts, role, account)
}

// SetActivatedValidators is a paid mutator transaction binding the contract method 0x59c53656.
//
// Solidity: function setActivatedValidators(uint256 newActivatedValidators) returns()
func (_StakeWise *StakeWiseTransactor) SetActivatedValidators(opts *bind.TransactOpts, newActivatedValidators *big.Int) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "setActivatedValidators", newActivatedValidators)
}

// SetActivatedValidators is a paid mutator transaction binding the contract method 0x59c53656.
//
// Solidity: function setActivatedValidators(uint256 newActivatedValidators) returns()
func (_StakeWise *StakeWiseSession) SetActivatedValidators(newActivatedValidators *big.Int) (*types.Transaction, error) {
	return _StakeWise.Contract.SetActivatedValidators(&_StakeWise.TransactOpts, newActivatedValidators)
}

// SetActivatedValidators is a paid mutator transaction binding the contract method 0x59c53656.
//
// Solidity: function setActivatedValidators(uint256 newActivatedValidators) returns()
func (_StakeWise *StakeWiseTransactorSession) SetActivatedValidators(newActivatedValidators *big.Int) (*types.Transaction, error) {
	return _StakeWise.Contract.SetActivatedValidators(&_StakeWise.TransactOpts, newActivatedValidators)
}

// SetMinActivatingDeposit is a paid mutator transaction binding the contract method 0x972d7ac9.
//
// Solidity: function setMinActivatingDeposit(uint256 newMinActivatingDeposit) returns()
func (_StakeWise *StakeWiseTransactor) SetMinActivatingDeposit(opts *bind.TransactOpts, newMinActivatingDeposit *big.Int) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "setMinActivatingDeposit", newMinActivatingDeposit)
}

// SetMinActivatingDeposit is a paid mutator transaction binding the contract method 0x972d7ac9.
//
// Solidity: function setMinActivatingDeposit(uint256 newMinActivatingDeposit) returns()
func (_StakeWise *StakeWiseSession) SetMinActivatingDeposit(newMinActivatingDeposit *big.Int) (*types.Transaction, error) {
	return _StakeWise.Contract.SetMinActivatingDeposit(&_StakeWise.TransactOpts, newMinActivatingDeposit)
}

// SetMinActivatingDeposit is a paid mutator transaction binding the contract method 0x972d7ac9.
//
// Solidity: function setMinActivatingDeposit(uint256 newMinActivatingDeposit) returns()
func (_StakeWise *StakeWiseTransactorSession) SetMinActivatingDeposit(newMinActivatingDeposit *big.Int) (*types.Transaction, error) {
	return _StakeWise.Contract.SetMinActivatingDeposit(&_StakeWise.TransactOpts, newMinActivatingDeposit)
}

// SetPendingValidatorsLimit is a paid mutator transaction binding the contract method 0x111f052c.
//
// Solidity: function setPendingValidatorsLimit(uint256 newPendingValidatorsLimit) returns()
func (_StakeWise *StakeWiseTransactor) SetPendingValidatorsLimit(opts *bind.TransactOpts, newPendingValidatorsLimit *big.Int) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "setPendingValidatorsLimit", newPendingValidatorsLimit)
}

// SetPendingValidatorsLimit is a paid mutator transaction binding the contract method 0x111f052c.
//
// Solidity: function setPendingValidatorsLimit(uint256 newPendingValidatorsLimit) returns()
func (_StakeWise *StakeWiseSession) SetPendingValidatorsLimit(newPendingValidatorsLimit *big.Int) (*types.Transaction, error) {
	return _StakeWise.Contract.SetPendingValidatorsLimit(&_StakeWise.TransactOpts, newPendingValidatorsLimit)
}

// SetPendingValidatorsLimit is a paid mutator transaction binding the contract method 0x111f052c.
//
// Solidity: function setPendingValidatorsLimit(uint256 newPendingValidatorsLimit) returns()
func (_StakeWise *StakeWiseTransactorSession) SetPendingValidatorsLimit(newPendingValidatorsLimit *big.Int) (*types.Transaction, error) {
	return _StakeWise.Contract.SetPendingValidatorsLimit(&_StakeWise.TransactOpts, newPendingValidatorsLimit)
}

// Stake is a paid mutator transaction binding the contract method 0x3a4b66f1.
//
// Solidity: function stake() payable returns()
func (_StakeWise *StakeWiseTransactor) Stake(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "stake")
}

// Stake is a paid mutator transaction binding the contract method 0x3a4b66f1.
//
// Solidity: function stake() payable returns()
func (_StakeWise *StakeWiseSession) Stake() (*types.Transaction, error) {
	return _StakeWise.Contract.Stake(&_StakeWise.TransactOpts)
}

// Stake is a paid mutator transaction binding the contract method 0x3a4b66f1.
//
// Solidity: function stake() payable returns()
func (_StakeWise *StakeWiseTransactorSession) Stake() (*types.Transaction, error) {
	return _StakeWise.Contract.Stake(&_StakeWise.TransactOpts)
}

// StakeOnBehalf is a paid mutator transaction binding the contract method 0x9cc776f5.
//
// Solidity: function stakeOnBehalf(address recipient) payable returns()
func (_StakeWise *StakeWiseTransactor) StakeOnBehalf(opts *bind.TransactOpts, recipient common.Address) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "stakeOnBehalf", recipient)
}

// StakeOnBehalf is a paid mutator transaction binding the contract method 0x9cc776f5.
//
// Solidity: function stakeOnBehalf(address recipient) payable returns()
func (_StakeWise *StakeWiseSession) StakeOnBehalf(recipient common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.StakeOnBehalf(&_StakeWise.TransactOpts, recipient)
}

// StakeOnBehalf is a paid mutator transaction binding the contract method 0x9cc776f5.
//
// Solidity: function stakeOnBehalf(address recipient) payable returns()
func (_StakeWise *StakeWiseTransactorSession) StakeOnBehalf(recipient common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.StakeOnBehalf(&_StakeWise.TransactOpts, recipient)
}

// StakeWithPartner is a paid mutator transaction binding the contract method 0x0395501f.
//
// Solidity: function stakeWithPartner(address partner) payable returns()
func (_StakeWise *StakeWiseTransactor) StakeWithPartner(opts *bind.TransactOpts, partner common.Address) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "stakeWithPartner", partner)
}

// StakeWithPartner is a paid mutator transaction binding the contract method 0x0395501f.
//
// Solidity: function stakeWithPartner(address partner) payable returns()
func (_StakeWise *StakeWiseSession) StakeWithPartner(partner common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.StakeWithPartner(&_StakeWise.TransactOpts, partner)
}

// StakeWithPartner is a paid mutator transaction binding the contract method 0x0395501f.
//
// Solidity: function stakeWithPartner(address partner) payable returns()
func (_StakeWise *StakeWiseTransactorSession) StakeWithPartner(partner common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.StakeWithPartner(&_StakeWise.TransactOpts, partner)
}

// StakeWithPartnerOnBehalf is a paid mutator transaction binding the contract method 0x9a548a44.
//
// Solidity: function stakeWithPartnerOnBehalf(address partner, address recipient) payable returns()
func (_StakeWise *StakeWiseTransactor) StakeWithPartnerOnBehalf(opts *bind.TransactOpts, partner common.Address, recipient common.Address) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "stakeWithPartnerOnBehalf", partner, recipient)
}

// StakeWithPartnerOnBehalf is a paid mutator transaction binding the contract method 0x9a548a44.
//
// Solidity: function stakeWithPartnerOnBehalf(address partner, address recipient) payable returns()
func (_StakeWise *StakeWiseSession) StakeWithPartnerOnBehalf(partner common.Address, recipient common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.StakeWithPartnerOnBehalf(&_StakeWise.TransactOpts, partner, recipient)
}

// StakeWithPartnerOnBehalf is a paid mutator transaction binding the contract method 0x9a548a44.
//
// Solidity: function stakeWithPartnerOnBehalf(address partner, address recipient) payable returns()
func (_StakeWise *StakeWiseTransactorSession) StakeWithPartnerOnBehalf(partner common.Address, recipient common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.StakeWithPartnerOnBehalf(&_StakeWise.TransactOpts, partner, recipient)
}

// StakeWithReferrer is a paid mutator transaction binding the contract method 0x461a9523.
//
// Solidity: function stakeWithReferrer(address referrer) payable returns()
func (_StakeWise *StakeWiseTransactor) StakeWithReferrer(opts *bind.TransactOpts, referrer common.Address) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "stakeWithReferrer", referrer)
}

// StakeWithReferrer is a paid mutator transaction binding the contract method 0x461a9523.
//
// Solidity: function stakeWithReferrer(address referrer) payable returns()
func (_StakeWise *StakeWiseSession) StakeWithReferrer(referrer common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.StakeWithReferrer(&_StakeWise.TransactOpts, referrer)
}

// StakeWithReferrer is a paid mutator transaction binding the contract method 0x461a9523.
//
// Solidity: function stakeWithReferrer(address referrer) payable returns()
func (_StakeWise *StakeWiseTransactorSession) StakeWithReferrer(referrer common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.StakeWithReferrer(&_StakeWise.TransactOpts, referrer)
}

// StakeWithReferrerOnBehalf is a paid mutator transaction binding the contract method 0x040dee8a.
//
// Solidity: function stakeWithReferrerOnBehalf(address referrer, address recipient) payable returns()
func (_StakeWise *StakeWiseTransactor) StakeWithReferrerOnBehalf(opts *bind.TransactOpts, referrer common.Address, recipient common.Address) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "stakeWithReferrerOnBehalf", referrer, recipient)
}

// StakeWithReferrerOnBehalf is a paid mutator transaction binding the contract method 0x040dee8a.
//
// Solidity: function stakeWithReferrerOnBehalf(address referrer, address recipient) payable returns()
func (_StakeWise *StakeWiseSession) StakeWithReferrerOnBehalf(referrer common.Address, recipient common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.StakeWithReferrerOnBehalf(&_StakeWise.TransactOpts, referrer, recipient)
}

// StakeWithReferrerOnBehalf is a paid mutator transaction binding the contract method 0x040dee8a.
//
// Solidity: function stakeWithReferrerOnBehalf(address referrer, address recipient) payable returns()
func (_StakeWise *StakeWiseTransactorSession) StakeWithReferrerOnBehalf(referrer common.Address, recipient common.Address) (*types.Transaction, error) {
	return _StakeWise.Contract.StakeWithReferrerOnBehalf(&_StakeWise.TransactOpts, referrer, recipient)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_StakeWise *StakeWiseTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StakeWise.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_StakeWise *StakeWiseSession) Unpause() (*types.Transaction, error) {
	return _StakeWise.Contract.Unpause(&_StakeWise.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_StakeWise *StakeWiseTransactorSession) Unpause() (*types.Transaction, error) {
	return _StakeWise.Contract.Unpause(&_StakeWise.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_StakeWise *StakeWiseTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StakeWise.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_StakeWise *StakeWiseSession) Receive() (*types.Transaction, error) {
	return _StakeWise.Contract.Receive(&_StakeWise.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_StakeWise *StakeWiseTransactorSession) Receive() (*types.Transaction, error) {
	return _StakeWise.Contract.Receive(&_StakeWise.TransactOpts)
}

// StakeWiseActivatedIterator is returned from FilterActivated and is used to iterate over the raw logs and unpacked data for Activated events raised by the StakeWise contract.
type StakeWiseActivatedIterator struct {
	Event *StakeWiseActivated // Event containing the contract specifics and raw log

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
func (it *StakeWiseActivatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakeWiseActivated)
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
		it.Event = new(StakeWiseActivated)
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
func (it *StakeWiseActivatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakeWiseActivatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakeWiseActivated represents a Activated event raised by the StakeWise contract.
type StakeWiseActivated struct {
	Account        common.Address
	ValidatorIndex *big.Int
	Value          *big.Int
	Sender         common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterActivated is a free log retrieval operation binding the contract event 0x5d5cc41341077fc8907130f1a5db8c754d0b286b8121170b6dc4741b1658849a.
//
// Solidity: event Activated(address indexed account, uint256 validatorIndex, uint256 value, address indexed sender)
func (_StakeWise *StakeWiseFilterer) FilterActivated(opts *bind.FilterOpts, account []common.Address, sender []common.Address) (*StakeWiseActivatedIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _StakeWise.contract.FilterLogs(opts, "Activated", accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &StakeWiseActivatedIterator{contract: _StakeWise.contract, event: "Activated", logs: logs, sub: sub}, nil
}

// WatchActivated is a free log subscription operation binding the contract event 0x5d5cc41341077fc8907130f1a5db8c754d0b286b8121170b6dc4741b1658849a.
//
// Solidity: event Activated(address indexed account, uint256 validatorIndex, uint256 value, address indexed sender)
func (_StakeWise *StakeWiseFilterer) WatchActivated(opts *bind.WatchOpts, sink chan<- *StakeWiseActivated, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _StakeWise.contract.WatchLogs(opts, "Activated", accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakeWiseActivated)
				if err := _StakeWise.contract.UnpackLog(event, "Activated", log); err != nil {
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

// ParseActivated is a log parse operation binding the contract event 0x5d5cc41341077fc8907130f1a5db8c754d0b286b8121170b6dc4741b1658849a.
//
// Solidity: event Activated(address indexed account, uint256 validatorIndex, uint256 value, address indexed sender)
func (_StakeWise *StakeWiseFilterer) ParseActivated(log types.Log) (*StakeWiseActivated, error) {
	event := new(StakeWiseActivated)
	if err := _StakeWise.contract.UnpackLog(event, "Activated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakeWiseActivatedValidatorsUpdatedIterator is returned from FilterActivatedValidatorsUpdated and is used to iterate over the raw logs and unpacked data for ActivatedValidatorsUpdated events raised by the StakeWise contract.
type StakeWiseActivatedValidatorsUpdatedIterator struct {
	Event *StakeWiseActivatedValidatorsUpdated // Event containing the contract specifics and raw log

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
func (it *StakeWiseActivatedValidatorsUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakeWiseActivatedValidatorsUpdated)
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
		it.Event = new(StakeWiseActivatedValidatorsUpdated)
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
func (it *StakeWiseActivatedValidatorsUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakeWiseActivatedValidatorsUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakeWiseActivatedValidatorsUpdated represents a ActivatedValidatorsUpdated event raised by the StakeWise contract.
type StakeWiseActivatedValidatorsUpdated struct {
	ActivatedValidators *big.Int
	Sender              common.Address
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterActivatedValidatorsUpdated is a free log retrieval operation binding the contract event 0x9a6b27e7e3aa16c645fb0310171319c2e6c6545b09b8cbc647aa105c06afca16.
//
// Solidity: event ActivatedValidatorsUpdated(uint256 activatedValidators, address sender)
func (_StakeWise *StakeWiseFilterer) FilterActivatedValidatorsUpdated(opts *bind.FilterOpts) (*StakeWiseActivatedValidatorsUpdatedIterator, error) {

	logs, sub, err := _StakeWise.contract.FilterLogs(opts, "ActivatedValidatorsUpdated")
	if err != nil {
		return nil, err
	}
	return &StakeWiseActivatedValidatorsUpdatedIterator{contract: _StakeWise.contract, event: "ActivatedValidatorsUpdated", logs: logs, sub: sub}, nil
}

// WatchActivatedValidatorsUpdated is a free log subscription operation binding the contract event 0x9a6b27e7e3aa16c645fb0310171319c2e6c6545b09b8cbc647aa105c06afca16.
//
// Solidity: event ActivatedValidatorsUpdated(uint256 activatedValidators, address sender)
func (_StakeWise *StakeWiseFilterer) WatchActivatedValidatorsUpdated(opts *bind.WatchOpts, sink chan<- *StakeWiseActivatedValidatorsUpdated) (event.Subscription, error) {

	logs, sub, err := _StakeWise.contract.WatchLogs(opts, "ActivatedValidatorsUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakeWiseActivatedValidatorsUpdated)
				if err := _StakeWise.contract.UnpackLog(event, "ActivatedValidatorsUpdated", log); err != nil {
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

// ParseActivatedValidatorsUpdated is a log parse operation binding the contract event 0x9a6b27e7e3aa16c645fb0310171319c2e6c6545b09b8cbc647aa105c06afca16.
//
// Solidity: event ActivatedValidatorsUpdated(uint256 activatedValidators, address sender)
func (_StakeWise *StakeWiseFilterer) ParseActivatedValidatorsUpdated(log types.Log) (*StakeWiseActivatedValidatorsUpdated, error) {
	event := new(StakeWiseActivatedValidatorsUpdated)
	if err := _StakeWise.contract.UnpackLog(event, "ActivatedValidatorsUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakeWiseActivationScheduledIterator is returned from FilterActivationScheduled and is used to iterate over the raw logs and unpacked data for ActivationScheduled events raised by the StakeWise contract.
type StakeWiseActivationScheduledIterator struct {
	Event *StakeWiseActivationScheduled // Event containing the contract specifics and raw log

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
func (it *StakeWiseActivationScheduledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakeWiseActivationScheduled)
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
		it.Event = new(StakeWiseActivationScheduled)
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
func (it *StakeWiseActivationScheduledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakeWiseActivationScheduledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakeWiseActivationScheduled represents a ActivationScheduled event raised by the StakeWise contract.
type StakeWiseActivationScheduled struct {
	Sender         common.Address
	ValidatorIndex *big.Int
	Value          *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterActivationScheduled is a free log retrieval operation binding the contract event 0x120d5ad3462d3df3f0abd736b8b4770ec826cf7b160eafb242311244031a0d41.
//
// Solidity: event ActivationScheduled(address indexed sender, uint256 validatorIndex, uint256 value)
func (_StakeWise *StakeWiseFilterer) FilterActivationScheduled(opts *bind.FilterOpts, sender []common.Address) (*StakeWiseActivationScheduledIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _StakeWise.contract.FilterLogs(opts, "ActivationScheduled", senderRule)
	if err != nil {
		return nil, err
	}
	return &StakeWiseActivationScheduledIterator{contract: _StakeWise.contract, event: "ActivationScheduled", logs: logs, sub: sub}, nil
}

// WatchActivationScheduled is a free log subscription operation binding the contract event 0x120d5ad3462d3df3f0abd736b8b4770ec826cf7b160eafb242311244031a0d41.
//
// Solidity: event ActivationScheduled(address indexed sender, uint256 validatorIndex, uint256 value)
func (_StakeWise *StakeWiseFilterer) WatchActivationScheduled(opts *bind.WatchOpts, sink chan<- *StakeWiseActivationScheduled, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _StakeWise.contract.WatchLogs(opts, "ActivationScheduled", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakeWiseActivationScheduled)
				if err := _StakeWise.contract.UnpackLog(event, "ActivationScheduled", log); err != nil {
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

// ParseActivationScheduled is a log parse operation binding the contract event 0x120d5ad3462d3df3f0abd736b8b4770ec826cf7b160eafb242311244031a0d41.
//
// Solidity: event ActivationScheduled(address indexed sender, uint256 validatorIndex, uint256 value)
func (_StakeWise *StakeWiseFilterer) ParseActivationScheduled(log types.Log) (*StakeWiseActivationScheduled, error) {
	event := new(StakeWiseActivationScheduled)
	if err := _StakeWise.contract.UnpackLog(event, "ActivationScheduled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakeWiseMinActivatingDepositUpdatedIterator is returned from FilterMinActivatingDepositUpdated and is used to iterate over the raw logs and unpacked data for MinActivatingDepositUpdated events raised by the StakeWise contract.
type StakeWiseMinActivatingDepositUpdatedIterator struct {
	Event *StakeWiseMinActivatingDepositUpdated // Event containing the contract specifics and raw log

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
func (it *StakeWiseMinActivatingDepositUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakeWiseMinActivatingDepositUpdated)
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
		it.Event = new(StakeWiseMinActivatingDepositUpdated)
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
func (it *StakeWiseMinActivatingDepositUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakeWiseMinActivatingDepositUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakeWiseMinActivatingDepositUpdated represents a MinActivatingDepositUpdated event raised by the StakeWise contract.
type StakeWiseMinActivatingDepositUpdated struct {
	MinActivatingDeposit *big.Int
	Sender               common.Address
	Raw                  types.Log // Blockchain specific contextual infos
}

// FilterMinActivatingDepositUpdated is a free log retrieval operation binding the contract event 0xb9fbf3c7352807cc0abd73e713e71e2b1592fd4ac8a6872e7ed12bfe8ebc3251.
//
// Solidity: event MinActivatingDepositUpdated(uint256 minActivatingDeposit, address sender)
func (_StakeWise *StakeWiseFilterer) FilterMinActivatingDepositUpdated(opts *bind.FilterOpts) (*StakeWiseMinActivatingDepositUpdatedIterator, error) {

	logs, sub, err := _StakeWise.contract.FilterLogs(opts, "MinActivatingDepositUpdated")
	if err != nil {
		return nil, err
	}
	return &StakeWiseMinActivatingDepositUpdatedIterator{contract: _StakeWise.contract, event: "MinActivatingDepositUpdated", logs: logs, sub: sub}, nil
}

// WatchMinActivatingDepositUpdated is a free log subscription operation binding the contract event 0xb9fbf3c7352807cc0abd73e713e71e2b1592fd4ac8a6872e7ed12bfe8ebc3251.
//
// Solidity: event MinActivatingDepositUpdated(uint256 minActivatingDeposit, address sender)
func (_StakeWise *StakeWiseFilterer) WatchMinActivatingDepositUpdated(opts *bind.WatchOpts, sink chan<- *StakeWiseMinActivatingDepositUpdated) (event.Subscription, error) {

	logs, sub, err := _StakeWise.contract.WatchLogs(opts, "MinActivatingDepositUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakeWiseMinActivatingDepositUpdated)
				if err := _StakeWise.contract.UnpackLog(event, "MinActivatingDepositUpdated", log); err != nil {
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

// ParseMinActivatingDepositUpdated is a log parse operation binding the contract event 0xb9fbf3c7352807cc0abd73e713e71e2b1592fd4ac8a6872e7ed12bfe8ebc3251.
//
// Solidity: event MinActivatingDepositUpdated(uint256 minActivatingDeposit, address sender)
func (_StakeWise *StakeWiseFilterer) ParseMinActivatingDepositUpdated(log types.Log) (*StakeWiseMinActivatingDepositUpdated, error) {
	event := new(StakeWiseMinActivatingDepositUpdated)
	if err := _StakeWise.contract.UnpackLog(event, "MinActivatingDepositUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakeWisePausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the StakeWise contract.
type StakeWisePausedIterator struct {
	Event *StakeWisePaused // Event containing the contract specifics and raw log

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
func (it *StakeWisePausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakeWisePaused)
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
		it.Event = new(StakeWisePaused)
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
func (it *StakeWisePausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakeWisePausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakeWisePaused represents a Paused event raised by the StakeWise contract.
type StakeWisePaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_StakeWise *StakeWiseFilterer) FilterPaused(opts *bind.FilterOpts) (*StakeWisePausedIterator, error) {

	logs, sub, err := _StakeWise.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &StakeWisePausedIterator{contract: _StakeWise.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_StakeWise *StakeWiseFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *StakeWisePaused) (event.Subscription, error) {

	logs, sub, err := _StakeWise.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakeWisePaused)
				if err := _StakeWise.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_StakeWise *StakeWiseFilterer) ParsePaused(log types.Log) (*StakeWisePaused, error) {
	event := new(StakeWisePaused)
	if err := _StakeWise.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakeWisePendingValidatorsLimitUpdatedIterator is returned from FilterPendingValidatorsLimitUpdated and is used to iterate over the raw logs and unpacked data for PendingValidatorsLimitUpdated events raised by the StakeWise contract.
type StakeWisePendingValidatorsLimitUpdatedIterator struct {
	Event *StakeWisePendingValidatorsLimitUpdated // Event containing the contract specifics and raw log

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
func (it *StakeWisePendingValidatorsLimitUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakeWisePendingValidatorsLimitUpdated)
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
		it.Event = new(StakeWisePendingValidatorsLimitUpdated)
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
func (it *StakeWisePendingValidatorsLimitUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakeWisePendingValidatorsLimitUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakeWisePendingValidatorsLimitUpdated represents a PendingValidatorsLimitUpdated event raised by the StakeWise contract.
type StakeWisePendingValidatorsLimitUpdated struct {
	PendingValidatorsLimit *big.Int
	Sender                 common.Address
	Raw                    types.Log // Blockchain specific contextual infos
}

// FilterPendingValidatorsLimitUpdated is a free log retrieval operation binding the contract event 0xa528a02bba19dba78e3479c018f780883587a8e5b68ccf22d26903e7b55ebd0f.
//
// Solidity: event PendingValidatorsLimitUpdated(uint256 pendingValidatorsLimit, address sender)
func (_StakeWise *StakeWiseFilterer) FilterPendingValidatorsLimitUpdated(opts *bind.FilterOpts) (*StakeWisePendingValidatorsLimitUpdatedIterator, error) {

	logs, sub, err := _StakeWise.contract.FilterLogs(opts, "PendingValidatorsLimitUpdated")
	if err != nil {
		return nil, err
	}
	return &StakeWisePendingValidatorsLimitUpdatedIterator{contract: _StakeWise.contract, event: "PendingValidatorsLimitUpdated", logs: logs, sub: sub}, nil
}

// WatchPendingValidatorsLimitUpdated is a free log subscription operation binding the contract event 0xa528a02bba19dba78e3479c018f780883587a8e5b68ccf22d26903e7b55ebd0f.
//
// Solidity: event PendingValidatorsLimitUpdated(uint256 pendingValidatorsLimit, address sender)
func (_StakeWise *StakeWiseFilterer) WatchPendingValidatorsLimitUpdated(opts *bind.WatchOpts, sink chan<- *StakeWisePendingValidatorsLimitUpdated) (event.Subscription, error) {

	logs, sub, err := _StakeWise.contract.WatchLogs(opts, "PendingValidatorsLimitUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakeWisePendingValidatorsLimitUpdated)
				if err := _StakeWise.contract.UnpackLog(event, "PendingValidatorsLimitUpdated", log); err != nil {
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

// ParsePendingValidatorsLimitUpdated is a log parse operation binding the contract event 0xa528a02bba19dba78e3479c018f780883587a8e5b68ccf22d26903e7b55ebd0f.
//
// Solidity: event PendingValidatorsLimitUpdated(uint256 pendingValidatorsLimit, address sender)
func (_StakeWise *StakeWiseFilterer) ParsePendingValidatorsLimitUpdated(log types.Log) (*StakeWisePendingValidatorsLimitUpdated, error) {
	event := new(StakeWisePendingValidatorsLimitUpdated)
	if err := _StakeWise.contract.UnpackLog(event, "PendingValidatorsLimitUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakeWiseRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the StakeWise contract.
type StakeWiseRoleAdminChangedIterator struct {
	Event *StakeWiseRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *StakeWiseRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakeWiseRoleAdminChanged)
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
		it.Event = new(StakeWiseRoleAdminChanged)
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
func (it *StakeWiseRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakeWiseRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakeWiseRoleAdminChanged represents a RoleAdminChanged event raised by the StakeWise contract.
type StakeWiseRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_StakeWise *StakeWiseFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*StakeWiseRoleAdminChangedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _StakeWise.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &StakeWiseRoleAdminChangedIterator{contract: _StakeWise.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_StakeWise *StakeWiseFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *StakeWiseRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _StakeWise.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakeWiseRoleAdminChanged)
				if err := _StakeWise.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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

// ParseRoleAdminChanged is a log parse operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_StakeWise *StakeWiseFilterer) ParseRoleAdminChanged(log types.Log) (*StakeWiseRoleAdminChanged, error) {
	event := new(StakeWiseRoleAdminChanged)
	if err := _StakeWise.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakeWiseRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the StakeWise contract.
type StakeWiseRoleGrantedIterator struct {
	Event *StakeWiseRoleGranted // Event containing the contract specifics and raw log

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
func (it *StakeWiseRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakeWiseRoleGranted)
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
		it.Event = new(StakeWiseRoleGranted)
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
func (it *StakeWiseRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakeWiseRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakeWiseRoleGranted represents a RoleGranted event raised by the StakeWise contract.
type StakeWiseRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_StakeWise *StakeWiseFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*StakeWiseRoleGrantedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _StakeWise.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &StakeWiseRoleGrantedIterator{contract: _StakeWise.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_StakeWise *StakeWiseFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *StakeWiseRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _StakeWise.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakeWiseRoleGranted)
				if err := _StakeWise.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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

// ParseRoleGranted is a log parse operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_StakeWise *StakeWiseFilterer) ParseRoleGranted(log types.Log) (*StakeWiseRoleGranted, error) {
	event := new(StakeWiseRoleGranted)
	if err := _StakeWise.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakeWiseRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the StakeWise contract.
type StakeWiseRoleRevokedIterator struct {
	Event *StakeWiseRoleRevoked // Event containing the contract specifics and raw log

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
func (it *StakeWiseRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakeWiseRoleRevoked)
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
		it.Event = new(StakeWiseRoleRevoked)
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
func (it *StakeWiseRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakeWiseRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakeWiseRoleRevoked represents a RoleRevoked event raised by the StakeWise contract.
type StakeWiseRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_StakeWise *StakeWiseFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*StakeWiseRoleRevokedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _StakeWise.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &StakeWiseRoleRevokedIterator{contract: _StakeWise.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_StakeWise *StakeWiseFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *StakeWiseRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _StakeWise.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakeWiseRoleRevoked)
				if err := _StakeWise.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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

// ParseRoleRevoked is a log parse operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_StakeWise *StakeWiseFilterer) ParseRoleRevoked(log types.Log) (*StakeWiseRoleRevoked, error) {
	event := new(StakeWiseRoleRevoked)
	if err := _StakeWise.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakeWiseStakedWithPartnerIterator is returned from FilterStakedWithPartner and is used to iterate over the raw logs and unpacked data for StakedWithPartner events raised by the StakeWise contract.
type StakeWiseStakedWithPartnerIterator struct {
	Event *StakeWiseStakedWithPartner // Event containing the contract specifics and raw log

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
func (it *StakeWiseStakedWithPartnerIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakeWiseStakedWithPartner)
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
		it.Event = new(StakeWiseStakedWithPartner)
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
func (it *StakeWiseStakedWithPartnerIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakeWiseStakedWithPartnerIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakeWiseStakedWithPartner represents a StakedWithPartner event raised by the StakeWise contract.
type StakeWiseStakedWithPartner struct {
	Partner common.Address
	Amount  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterStakedWithPartner is a free log retrieval operation binding the contract event 0x7453795bdd80e63f3d8595c0aa3a0e0b431b2ffedb3f2a3256b67975e9dbdcc9.
//
// Solidity: event StakedWithPartner(address indexed partner, uint256 amount)
func (_StakeWise *StakeWiseFilterer) FilterStakedWithPartner(opts *bind.FilterOpts, partner []common.Address) (*StakeWiseStakedWithPartnerIterator, error) {

	var partnerRule []interface{}
	for _, partnerItem := range partner {
		partnerRule = append(partnerRule, partnerItem)
	}

	logs, sub, err := _StakeWise.contract.FilterLogs(opts, "StakedWithPartner", partnerRule)
	if err != nil {
		return nil, err
	}
	return &StakeWiseStakedWithPartnerIterator{contract: _StakeWise.contract, event: "StakedWithPartner", logs: logs, sub: sub}, nil
}

// WatchStakedWithPartner is a free log subscription operation binding the contract event 0x7453795bdd80e63f3d8595c0aa3a0e0b431b2ffedb3f2a3256b67975e9dbdcc9.
//
// Solidity: event StakedWithPartner(address indexed partner, uint256 amount)
func (_StakeWise *StakeWiseFilterer) WatchStakedWithPartner(opts *bind.WatchOpts, sink chan<- *StakeWiseStakedWithPartner, partner []common.Address) (event.Subscription, error) {

	var partnerRule []interface{}
	for _, partnerItem := range partner {
		partnerRule = append(partnerRule, partnerItem)
	}

	logs, sub, err := _StakeWise.contract.WatchLogs(opts, "StakedWithPartner", partnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakeWiseStakedWithPartner)
				if err := _StakeWise.contract.UnpackLog(event, "StakedWithPartner", log); err != nil {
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

// ParseStakedWithPartner is a log parse operation binding the contract event 0x7453795bdd80e63f3d8595c0aa3a0e0b431b2ffedb3f2a3256b67975e9dbdcc9.
//
// Solidity: event StakedWithPartner(address indexed partner, uint256 amount)
func (_StakeWise *StakeWiseFilterer) ParseStakedWithPartner(log types.Log) (*StakeWiseStakedWithPartner, error) {
	event := new(StakeWiseStakedWithPartner)
	if err := _StakeWise.contract.UnpackLog(event, "StakedWithPartner", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakeWiseStakedWithReferrerIterator is returned from FilterStakedWithReferrer and is used to iterate over the raw logs and unpacked data for StakedWithReferrer events raised by the StakeWise contract.
type StakeWiseStakedWithReferrerIterator struct {
	Event *StakeWiseStakedWithReferrer // Event containing the contract specifics and raw log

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
func (it *StakeWiseStakedWithReferrerIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakeWiseStakedWithReferrer)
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
		it.Event = new(StakeWiseStakedWithReferrer)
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
func (it *StakeWiseStakedWithReferrerIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakeWiseStakedWithReferrerIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakeWiseStakedWithReferrer represents a StakedWithReferrer event raised by the StakeWise contract.
type StakeWiseStakedWithReferrer struct {
	Referrer common.Address
	Amount   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterStakedWithReferrer is a free log retrieval operation binding the contract event 0x2f6cbf015ae7f747147c62891da8bad454d58bd9fe94d218ecc3dbbfbd48c16e.
//
// Solidity: event StakedWithReferrer(address indexed referrer, uint256 amount)
func (_StakeWise *StakeWiseFilterer) FilterStakedWithReferrer(opts *bind.FilterOpts, referrer []common.Address) (*StakeWiseStakedWithReferrerIterator, error) {

	var referrerRule []interface{}
	for _, referrerItem := range referrer {
		referrerRule = append(referrerRule, referrerItem)
	}

	logs, sub, err := _StakeWise.contract.FilterLogs(opts, "StakedWithReferrer", referrerRule)
	if err != nil {
		return nil, err
	}
	return &StakeWiseStakedWithReferrerIterator{contract: _StakeWise.contract, event: "StakedWithReferrer", logs: logs, sub: sub}, nil
}

// WatchStakedWithReferrer is a free log subscription operation binding the contract event 0x2f6cbf015ae7f747147c62891da8bad454d58bd9fe94d218ecc3dbbfbd48c16e.
//
// Solidity: event StakedWithReferrer(address indexed referrer, uint256 amount)
func (_StakeWise *StakeWiseFilterer) WatchStakedWithReferrer(opts *bind.WatchOpts, sink chan<- *StakeWiseStakedWithReferrer, referrer []common.Address) (event.Subscription, error) {

	var referrerRule []interface{}
	for _, referrerItem := range referrer {
		referrerRule = append(referrerRule, referrerItem)
	}

	logs, sub, err := _StakeWise.contract.WatchLogs(opts, "StakedWithReferrer", referrerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakeWiseStakedWithReferrer)
				if err := _StakeWise.contract.UnpackLog(event, "StakedWithReferrer", log); err != nil {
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

// ParseStakedWithReferrer is a log parse operation binding the contract event 0x2f6cbf015ae7f747147c62891da8bad454d58bd9fe94d218ecc3dbbfbd48c16e.
//
// Solidity: event StakedWithReferrer(address indexed referrer, uint256 amount)
func (_StakeWise *StakeWiseFilterer) ParseStakedWithReferrer(log types.Log) (*StakeWiseStakedWithReferrer, error) {
	event := new(StakeWiseStakedWithReferrer)
	if err := _StakeWise.contract.UnpackLog(event, "StakedWithReferrer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakeWiseUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the StakeWise contract.
type StakeWiseUnpausedIterator struct {
	Event *StakeWiseUnpaused // Event containing the contract specifics and raw log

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
func (it *StakeWiseUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakeWiseUnpaused)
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
		it.Event = new(StakeWiseUnpaused)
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
func (it *StakeWiseUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakeWiseUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakeWiseUnpaused represents a Unpaused event raised by the StakeWise contract.
type StakeWiseUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_StakeWise *StakeWiseFilterer) FilterUnpaused(opts *bind.FilterOpts) (*StakeWiseUnpausedIterator, error) {

	logs, sub, err := _StakeWise.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &StakeWiseUnpausedIterator{contract: _StakeWise.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_StakeWise *StakeWiseFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *StakeWiseUnpaused) (event.Subscription, error) {

	logs, sub, err := _StakeWise.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakeWiseUnpaused)
				if err := _StakeWise.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_StakeWise *StakeWiseFilterer) ParseUnpaused(log types.Log) (*StakeWiseUnpaused, error) {
	event := new(StakeWiseUnpaused)
	if err := _StakeWise.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakeWiseValidatorRegisteredIterator is returned from FilterValidatorRegistered and is used to iterate over the raw logs and unpacked data for ValidatorRegistered events raised by the StakeWise contract.
type StakeWiseValidatorRegisteredIterator struct {
	Event *StakeWiseValidatorRegistered // Event containing the contract specifics and raw log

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
func (it *StakeWiseValidatorRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakeWiseValidatorRegistered)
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
		it.Event = new(StakeWiseValidatorRegistered)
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
func (it *StakeWiseValidatorRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakeWiseValidatorRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakeWiseValidatorRegistered represents a ValidatorRegistered event raised by the StakeWise contract.
type StakeWiseValidatorRegistered struct {
	PublicKey []byte
	Operator  common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterValidatorRegistered is a free log retrieval operation binding the contract event 0x7cb7aef9bd2e5ee3f6073019691bb332fe3ef290465065aca1b9983f3dc66c56.
//
// Solidity: event ValidatorRegistered(bytes publicKey, address operator)
func (_StakeWise *StakeWiseFilterer) FilterValidatorRegistered(opts *bind.FilterOpts) (*StakeWiseValidatorRegisteredIterator, error) {

	logs, sub, err := _StakeWise.contract.FilterLogs(opts, "ValidatorRegistered")
	if err != nil {
		return nil, err
	}
	return &StakeWiseValidatorRegisteredIterator{contract: _StakeWise.contract, event: "ValidatorRegistered", logs: logs, sub: sub}, nil
}

// WatchValidatorRegistered is a free log subscription operation binding the contract event 0x7cb7aef9bd2e5ee3f6073019691bb332fe3ef290465065aca1b9983f3dc66c56.
//
// Solidity: event ValidatorRegistered(bytes publicKey, address operator)
func (_StakeWise *StakeWiseFilterer) WatchValidatorRegistered(opts *bind.WatchOpts, sink chan<- *StakeWiseValidatorRegistered) (event.Subscription, error) {

	logs, sub, err := _StakeWise.contract.WatchLogs(opts, "ValidatorRegistered")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakeWiseValidatorRegistered)
				if err := _StakeWise.contract.UnpackLog(event, "ValidatorRegistered", log); err != nil {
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

// ParseValidatorRegistered is a log parse operation binding the contract event 0x7cb7aef9bd2e5ee3f6073019691bb332fe3ef290465065aca1b9983f3dc66c56.
//
// Solidity: event ValidatorRegistered(bytes publicKey, address operator)
func (_StakeWise *StakeWiseFilterer) ParseValidatorRegistered(log types.Log) (*StakeWiseValidatorRegistered, error) {
	event := new(StakeWiseValidatorRegistered)
	if err := _StakeWise.contract.UnpackLog(event, "ValidatorRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
