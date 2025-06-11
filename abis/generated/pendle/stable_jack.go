// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package pendle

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

// DProtocolMintParams is an auto generated low-level Go binding around an user-defined struct.
type DProtocolMintParams struct {
	OperationType uint8
	BaseIn        *big.Int
	Slippage      *big.Int
	PaymentToken  common.Address
	HookData      []byte
}

// DProtocolMintResult is an auto generated low-level Go binding around an user-defined struct.
type DProtocolMintResult struct {
	YtMinted *big.Int
	VtMinted *big.Int
}

// DProtocolRedeemParams is an auto generated low-level Go binding around an user-defined struct.
type DProtocolRedeemParams struct {
	OperationType     uint8
	BaseOut           *big.Int
	Slippage          *big.Int
	DesiredCollateral common.Address
	HookData          []byte
}

// DTokenRegistryGroupCore is an auto generated low-level Go binding around an user-defined struct.
type DTokenRegistryGroupCore struct {
	AToken            common.Address
	XToken            common.Address
	BaseToken         common.Address
	YieldBearingToken common.Address
	WethToken         common.Address
}

// GroupKey is an auto generated low-level Go binding around an user-defined struct.
type GroupKey struct {
	Core DTokenRegistryGroupCore
}

// JackMetaData contains all meta data concerning the Jack contract.
var JackMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"ArrayLengthMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DeadlineExpired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrorParameterUnchanged\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientOutput\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAdapter\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidConfiguration\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidMinTokenMinted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidPath\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidToken\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidValue\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotPermitted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SlippageExceeded\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAmount\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"}],\"name\":\"AddAcceptedToken\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"ytMinted\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"vtMinted\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"}],\"name\":\"Minted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"baseTokenAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"finalAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"}],\"name\":\"Redeemed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"}],\"name\":\"RemoveAcceptedToken\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"stateMutability\":\"payable\",\"type\":\"fallback\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"OPERATOR_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PAUSER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"baseCollateral\",\"outputs\":[{\"internalType\":\"Currency\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"}],\"name\":\"emergencyWithdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_admin\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_protocol\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_ytToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_vtToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_baseCollateral\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_tokenWrapper\",\"type\":\"address\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"aToken\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"xToken\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"baseToken\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"yieldBearingToken\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"wethToken\",\"type\":\"address\"}],\"internalType\":\"structDTokenRegistry.GroupCore\",\"name\":\"core\",\"type\":\"tuple\"}],\"internalType\":\"structGroupKey\",\"name\":\"groupKey\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"operationType\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"baseIn\",\"type\":\"uint256\"},{\"internalType\":\"uint24\",\"name\":\"slippage\",\"type\":\"uint24\"},{\"internalType\":\"address\",\"name\":\"paymentToken\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"internalType\":\"structDProtocol.MintParams\",\"name\":\"mintParams\",\"type\":\"tuple\"}],\"name\":\"mintToken\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"ytMinted\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"vtMinted\",\"type\":\"uint256\"}],\"internalType\":\"structDProtocol.MintResult\",\"name\":\"result\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"protocol\",\"outputs\":[{\"internalType\":\"contractIProtocol\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"aToken\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"xToken\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"baseToken\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"yieldBearingToken\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"wethToken\",\"type\":\"address\"}],\"internalType\":\"structDTokenRegistry.GroupCore\",\"name\":\"core\",\"type\":\"tuple\"}],\"internalType\":\"structGroupKey\",\"name\":\"groupKey\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"operationType\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"baseOut\",\"type\":\"uint256\"},{\"internalType\":\"uint24\",\"name\":\"slippage\",\"type\":\"uint24\"},{\"internalType\":\"address\",\"name\":\"desiredCollateral\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"internalType\":\"structDProtocol.RedeemParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"redeemToken\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"finalBalance\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenWrapper\",\"outputs\":[{\"internalType\":\"contractITokenWrapper\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vtToken\",\"outputs\":[{\"internalType\":\"Currency\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"wrappedToken\",\"outputs\":[{\"internalType\":\"Currency\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"ytToken\",\"outputs\":[{\"internalType\":\"Currency\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// JackABI is the input ABI used to generate the binding from.
// Deprecated: Use JackMetaData.ABI instead.
var JackABI = JackMetaData.ABI

// Jack is an auto generated Go binding around an Ethereum contract.
type Jack struct {
	JackCaller     // Read-only binding to the contract
	JackTransactor // Write-only binding to the contract
	JackFilterer   // Log filterer for contract events
}

// JackCaller is an auto generated read-only Go binding around an Ethereum contract.
type JackCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// JackTransactor is an auto generated write-only Go binding around an Ethereum contract.
type JackTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// JackFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type JackFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// JackSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type JackSession struct {
	Contract     *Jack             // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// JackCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type JackCallerSession struct {
	Contract *JackCaller   // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// JackTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type JackTransactorSession struct {
	Contract     *JackTransactor   // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// JackRaw is an auto generated low-level Go binding around an Ethereum contract.
type JackRaw struct {
	Contract *Jack // Generic contract binding to access the raw methods on
}

// JackCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type JackCallerRaw struct {
	Contract *JackCaller // Generic read-only contract binding to access the raw methods on
}

// JackTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type JackTransactorRaw struct {
	Contract *JackTransactor // Generic write-only contract binding to access the raw methods on
}

// NewJack creates a new instance of Jack, bound to a specific deployed contract.
func NewJack(address common.Address, backend bind.ContractBackend) (*Jack, error) {
	contract, err := bindJack(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Jack{JackCaller: JackCaller{contract: contract}, JackTransactor: JackTransactor{contract: contract}, JackFilterer: JackFilterer{contract: contract}}, nil
}

// NewJackCaller creates a new read-only instance of Jack, bound to a specific deployed contract.
func NewJackCaller(address common.Address, caller bind.ContractCaller) (*JackCaller, error) {
	contract, err := bindJack(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &JackCaller{contract: contract}, nil
}

// NewJackTransactor creates a new write-only instance of Jack, bound to a specific deployed contract.
func NewJackTransactor(address common.Address, transactor bind.ContractTransactor) (*JackTransactor, error) {
	contract, err := bindJack(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &JackTransactor{contract: contract}, nil
}

// NewJackFilterer creates a new log filterer instance of Jack, bound to a specific deployed contract.
func NewJackFilterer(address common.Address, filterer bind.ContractFilterer) (*JackFilterer, error) {
	contract, err := bindJack(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &JackFilterer{contract: contract}, nil
}

// bindJack binds a generic wrapper to an already deployed contract.
func bindJack(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := JackMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Jack *JackRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Jack.Contract.JackCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Jack *JackRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Jack.Contract.JackTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Jack *JackRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Jack.Contract.JackTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Jack *JackCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Jack.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Jack *JackTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Jack.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Jack *JackTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Jack.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Jack *JackCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Jack.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Jack *JackSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _Jack.Contract.DEFAULTADMINROLE(&_Jack.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Jack *JackCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _Jack.Contract.DEFAULTADMINROLE(&_Jack.CallOpts)
}

// OPERATORROLE is a free data retrieval call binding the contract method 0xf5b541a6.
//
// Solidity: function OPERATOR_ROLE() view returns(bytes32)
func (_Jack *JackCaller) OPERATORROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Jack.contract.Call(opts, &out, "OPERATOR_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// OPERATORROLE is a free data retrieval call binding the contract method 0xf5b541a6.
//
// Solidity: function OPERATOR_ROLE() view returns(bytes32)
func (_Jack *JackSession) OPERATORROLE() ([32]byte, error) {
	return _Jack.Contract.OPERATORROLE(&_Jack.CallOpts)
}

// OPERATORROLE is a free data retrieval call binding the contract method 0xf5b541a6.
//
// Solidity: function OPERATOR_ROLE() view returns(bytes32)
func (_Jack *JackCallerSession) OPERATORROLE() ([32]byte, error) {
	return _Jack.Contract.OPERATORROLE(&_Jack.CallOpts)
}

// PAUSERROLE is a free data retrieval call binding the contract method 0xe63ab1e9.
//
// Solidity: function PAUSER_ROLE() view returns(bytes32)
func (_Jack *JackCaller) PAUSERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Jack.contract.Call(opts, &out, "PAUSER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PAUSERROLE is a free data retrieval call binding the contract method 0xe63ab1e9.
//
// Solidity: function PAUSER_ROLE() view returns(bytes32)
func (_Jack *JackSession) PAUSERROLE() ([32]byte, error) {
	return _Jack.Contract.PAUSERROLE(&_Jack.CallOpts)
}

// PAUSERROLE is a free data retrieval call binding the contract method 0xe63ab1e9.
//
// Solidity: function PAUSER_ROLE() view returns(bytes32)
func (_Jack *JackCallerSession) PAUSERROLE() ([32]byte, error) {
	return _Jack.Contract.PAUSERROLE(&_Jack.CallOpts)
}

// BaseCollateral is a free data retrieval call binding the contract method 0x9b5ddf09.
//
// Solidity: function baseCollateral() view returns(address)
func (_Jack *JackCaller) BaseCollateral(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Jack.contract.Call(opts, &out, "baseCollateral")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BaseCollateral is a free data retrieval call binding the contract method 0x9b5ddf09.
//
// Solidity: function baseCollateral() view returns(address)
func (_Jack *JackSession) BaseCollateral() (common.Address, error) {
	return _Jack.Contract.BaseCollateral(&_Jack.CallOpts)
}

// BaseCollateral is a free data retrieval call binding the contract method 0x9b5ddf09.
//
// Solidity: function baseCollateral() view returns(address)
func (_Jack *JackCallerSession) BaseCollateral() (common.Address, error) {
	return _Jack.Contract.BaseCollateral(&_Jack.CallOpts)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Jack *JackCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _Jack.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Jack *JackSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _Jack.Contract.GetRoleAdmin(&_Jack.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Jack *JackCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _Jack.Contract.GetRoleAdmin(&_Jack.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Jack *JackCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _Jack.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Jack *JackSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _Jack.Contract.HasRole(&_Jack.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Jack *JackCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _Jack.Contract.HasRole(&_Jack.CallOpts, role, account)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Jack *JackCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Jack.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Jack *JackSession) Paused() (bool, error) {
	return _Jack.Contract.Paused(&_Jack.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Jack *JackCallerSession) Paused() (bool, error) {
	return _Jack.Contract.Paused(&_Jack.CallOpts)
}

// Protocol is a free data retrieval call binding the contract method 0x8ce74426.
//
// Solidity: function protocol() view returns(address)
func (_Jack *JackCaller) Protocol(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Jack.contract.Call(opts, &out, "protocol")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Protocol is a free data retrieval call binding the contract method 0x8ce74426.
//
// Solidity: function protocol() view returns(address)
func (_Jack *JackSession) Protocol() (common.Address, error) {
	return _Jack.Contract.Protocol(&_Jack.CallOpts)
}

// Protocol is a free data retrieval call binding the contract method 0x8ce74426.
//
// Solidity: function protocol() view returns(address)
func (_Jack *JackCallerSession) Protocol() (common.Address, error) {
	return _Jack.Contract.Protocol(&_Jack.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Jack *JackCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _Jack.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Jack *JackSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Jack.Contract.SupportsInterface(&_Jack.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Jack *JackCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Jack.Contract.SupportsInterface(&_Jack.CallOpts, interfaceId)
}

// TokenWrapper is a free data retrieval call binding the contract method 0xc5e3dfd8.
//
// Solidity: function tokenWrapper() view returns(address)
func (_Jack *JackCaller) TokenWrapper(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Jack.contract.Call(opts, &out, "tokenWrapper")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenWrapper is a free data retrieval call binding the contract method 0xc5e3dfd8.
//
// Solidity: function tokenWrapper() view returns(address)
func (_Jack *JackSession) TokenWrapper() (common.Address, error) {
	return _Jack.Contract.TokenWrapper(&_Jack.CallOpts)
}

// TokenWrapper is a free data retrieval call binding the contract method 0xc5e3dfd8.
//
// Solidity: function tokenWrapper() view returns(address)
func (_Jack *JackCallerSession) TokenWrapper() (common.Address, error) {
	return _Jack.Contract.TokenWrapper(&_Jack.CallOpts)
}

// VtToken is a free data retrieval call binding the contract method 0x27c0cdab.
//
// Solidity: function vtToken() view returns(address)
func (_Jack *JackCaller) VtToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Jack.contract.Call(opts, &out, "vtToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// VtToken is a free data retrieval call binding the contract method 0x27c0cdab.
//
// Solidity: function vtToken() view returns(address)
func (_Jack *JackSession) VtToken() (common.Address, error) {
	return _Jack.Contract.VtToken(&_Jack.CallOpts)
}

// VtToken is a free data retrieval call binding the contract method 0x27c0cdab.
//
// Solidity: function vtToken() view returns(address)
func (_Jack *JackCallerSession) VtToken() (common.Address, error) {
	return _Jack.Contract.VtToken(&_Jack.CallOpts)
}

// WrappedToken is a free data retrieval call binding the contract method 0x996c6cc3.
//
// Solidity: function wrappedToken() view returns(address)
func (_Jack *JackCaller) WrappedToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Jack.contract.Call(opts, &out, "wrappedToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WrappedToken is a free data retrieval call binding the contract method 0x996c6cc3.
//
// Solidity: function wrappedToken() view returns(address)
func (_Jack *JackSession) WrappedToken() (common.Address, error) {
	return _Jack.Contract.WrappedToken(&_Jack.CallOpts)
}

// WrappedToken is a free data retrieval call binding the contract method 0x996c6cc3.
//
// Solidity: function wrappedToken() view returns(address)
func (_Jack *JackCallerSession) WrappedToken() (common.Address, error) {
	return _Jack.Contract.WrappedToken(&_Jack.CallOpts)
}

// YtToken is a free data retrieval call binding the contract method 0x42203015.
//
// Solidity: function ytToken() view returns(address)
func (_Jack *JackCaller) YtToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Jack.contract.Call(opts, &out, "ytToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// YtToken is a free data retrieval call binding the contract method 0x42203015.
//
// Solidity: function ytToken() view returns(address)
func (_Jack *JackSession) YtToken() (common.Address, error) {
	return _Jack.Contract.YtToken(&_Jack.CallOpts)
}

// YtToken is a free data retrieval call binding the contract method 0x42203015.
//
// Solidity: function ytToken() view returns(address)
func (_Jack *JackCallerSession) YtToken() (common.Address, error) {
	return _Jack.Contract.YtToken(&_Jack.CallOpts)
}

// EmergencyWithdraw is a paid mutator transaction binding the contract method 0x6382d9ad.
//
// Solidity: function emergencyWithdraw(address token, address recipient) returns()
func (_Jack *JackTransactor) EmergencyWithdraw(opts *bind.TransactOpts, token common.Address, recipient common.Address) (*types.Transaction, error) {
	return _Jack.contract.Transact(opts, "emergencyWithdraw", token, recipient)
}

// EmergencyWithdraw is a paid mutator transaction binding the contract method 0x6382d9ad.
//
// Solidity: function emergencyWithdraw(address token, address recipient) returns()
func (_Jack *JackSession) EmergencyWithdraw(token common.Address, recipient common.Address) (*types.Transaction, error) {
	return _Jack.Contract.EmergencyWithdraw(&_Jack.TransactOpts, token, recipient)
}

// EmergencyWithdraw is a paid mutator transaction binding the contract method 0x6382d9ad.
//
// Solidity: function emergencyWithdraw(address token, address recipient) returns()
func (_Jack *JackTransactorSession) EmergencyWithdraw(token common.Address, recipient common.Address) (*types.Transaction, error) {
	return _Jack.Contract.EmergencyWithdraw(&_Jack.TransactOpts, token, recipient)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Jack *JackTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Jack.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Jack *JackSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Jack.Contract.GrantRole(&_Jack.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Jack *JackTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Jack.Contract.GrantRole(&_Jack.TransactOpts, role, account)
}

// Initialize is a paid mutator transaction binding the contract method 0xcc2a9a5b.
//
// Solidity: function initialize(address _admin, address _protocol, address _ytToken, address _vtToken, address _baseCollateral, address _tokenWrapper) returns()
func (_Jack *JackTransactor) Initialize(opts *bind.TransactOpts, _admin common.Address, _protocol common.Address, _ytToken common.Address, _vtToken common.Address, _baseCollateral common.Address, _tokenWrapper common.Address) (*types.Transaction, error) {
	return _Jack.contract.Transact(opts, "initialize", _admin, _protocol, _ytToken, _vtToken, _baseCollateral, _tokenWrapper)
}

// Initialize is a paid mutator transaction binding the contract method 0xcc2a9a5b.
//
// Solidity: function initialize(address _admin, address _protocol, address _ytToken, address _vtToken, address _baseCollateral, address _tokenWrapper) returns()
func (_Jack *JackSession) Initialize(_admin common.Address, _protocol common.Address, _ytToken common.Address, _vtToken common.Address, _baseCollateral common.Address, _tokenWrapper common.Address) (*types.Transaction, error) {
	return _Jack.Contract.Initialize(&_Jack.TransactOpts, _admin, _protocol, _ytToken, _vtToken, _baseCollateral, _tokenWrapper)
}

// Initialize is a paid mutator transaction binding the contract method 0xcc2a9a5b.
//
// Solidity: function initialize(address _admin, address _protocol, address _ytToken, address _vtToken, address _baseCollateral, address _tokenWrapper) returns()
func (_Jack *JackTransactorSession) Initialize(_admin common.Address, _protocol common.Address, _ytToken common.Address, _vtToken common.Address, _baseCollateral common.Address, _tokenWrapper common.Address) (*types.Transaction, error) {
	return _Jack.Contract.Initialize(&_Jack.TransactOpts, _admin, _protocol, _ytToken, _vtToken, _baseCollateral, _tokenWrapper)
}

// MintToken is a paid mutator transaction binding the contract method 0x0587bcf3.
//
// Solidity: function mintToken(((address,address,address,address,address)) groupKey, (uint8,uint256,uint24,address,bytes) mintParams) returns((uint256,uint256) result)
func (_Jack *JackTransactor) MintToken(opts *bind.TransactOpts, groupKey GroupKey, mintParams DProtocolMintParams) (*types.Transaction, error) {
	return _Jack.contract.Transact(opts, "mintToken", groupKey, mintParams)
}

// MintToken is a paid mutator transaction binding the contract method 0x0587bcf3.
//
// Solidity: function mintToken(((address,address,address,address,address)) groupKey, (uint8,uint256,uint24,address,bytes) mintParams) returns((uint256,uint256) result)
func (_Jack *JackSession) MintToken(groupKey GroupKey, mintParams DProtocolMintParams) (*types.Transaction, error) {
	return _Jack.Contract.MintToken(&_Jack.TransactOpts, groupKey, mintParams)
}

// MintToken is a paid mutator transaction binding the contract method 0x0587bcf3.
//
// Solidity: function mintToken(((address,address,address,address,address)) groupKey, (uint8,uint256,uint24,address,bytes) mintParams) returns((uint256,uint256) result)
func (_Jack *JackTransactorSession) MintToken(groupKey GroupKey, mintParams DProtocolMintParams) (*types.Transaction, error) {
	return _Jack.Contract.MintToken(&_Jack.TransactOpts, groupKey, mintParams)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Jack *JackTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Jack.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Jack *JackSession) Pause() (*types.Transaction, error) {
	return _Jack.Contract.Pause(&_Jack.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Jack *JackTransactorSession) Pause() (*types.Transaction, error) {
	return _Jack.Contract.Pause(&_Jack.TransactOpts)
}

// RedeemToken is a paid mutator transaction binding the contract method 0xfa7f0c4e.
//
// Solidity: function redeemToken(((address,address,address,address,address)) groupKey, (uint8,uint256,uint24,address,bytes) params) returns(uint256 finalBalance)
func (_Jack *JackTransactor) RedeemToken(opts *bind.TransactOpts, groupKey GroupKey, params DProtocolRedeemParams) (*types.Transaction, error) {
	return _Jack.contract.Transact(opts, "redeemToken", groupKey, params)
}

// RedeemToken is a paid mutator transaction binding the contract method 0xfa7f0c4e.
//
// Solidity: function redeemToken(((address,address,address,address,address)) groupKey, (uint8,uint256,uint24,address,bytes) params) returns(uint256 finalBalance)
func (_Jack *JackSession) RedeemToken(groupKey GroupKey, params DProtocolRedeemParams) (*types.Transaction, error) {
	return _Jack.Contract.RedeemToken(&_Jack.TransactOpts, groupKey, params)
}

// RedeemToken is a paid mutator transaction binding the contract method 0xfa7f0c4e.
//
// Solidity: function redeemToken(((address,address,address,address,address)) groupKey, (uint8,uint256,uint24,address,bytes) params) returns(uint256 finalBalance)
func (_Jack *JackTransactorSession) RedeemToken(groupKey GroupKey, params DProtocolRedeemParams) (*types.Transaction, error) {
	return _Jack.Contract.RedeemToken(&_Jack.TransactOpts, groupKey, params)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 , address ) returns()
func (_Jack *JackTransactor) RenounceRole(opts *bind.TransactOpts, arg0 [32]byte, arg1 common.Address) (*types.Transaction, error) {
	return _Jack.contract.Transact(opts, "renounceRole", arg0, arg1)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 , address ) returns()
func (_Jack *JackSession) RenounceRole(arg0 [32]byte, arg1 common.Address) (*types.Transaction, error) {
	return _Jack.Contract.RenounceRole(&_Jack.TransactOpts, arg0, arg1)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 , address ) returns()
func (_Jack *JackTransactorSession) RenounceRole(arg0 [32]byte, arg1 common.Address) (*types.Transaction, error) {
	return _Jack.Contract.RenounceRole(&_Jack.TransactOpts, arg0, arg1)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Jack *JackTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Jack.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Jack *JackSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Jack.Contract.RevokeRole(&_Jack.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Jack *JackTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Jack.Contract.RevokeRole(&_Jack.TransactOpts, role, account)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Jack *JackTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Jack.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Jack *JackSession) Unpause() (*types.Transaction, error) {
	return _Jack.Contract.Unpause(&_Jack.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Jack *JackTransactorSession) Unpause() (*types.Transaction, error) {
	return _Jack.Contract.Unpause(&_Jack.TransactOpts)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_Jack *JackTransactor) Fallback(opts *bind.TransactOpts, calldata []byte) (*types.Transaction, error) {
	return _Jack.contract.RawTransact(opts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_Jack *JackSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _Jack.Contract.Fallback(&_Jack.TransactOpts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_Jack *JackTransactorSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _Jack.Contract.Fallback(&_Jack.TransactOpts, calldata)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_Jack *JackTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Jack.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_Jack *JackSession) Receive() (*types.Transaction, error) {
	return _Jack.Contract.Receive(&_Jack.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_Jack *JackTransactorSession) Receive() (*types.Transaction, error) {
	return _Jack.Contract.Receive(&_Jack.TransactOpts)
}

// JackAddAcceptedTokenIterator is returned from FilterAddAcceptedToken and is used to iterate over the raw logs and unpacked data for AddAcceptedToken events raised by the Jack contract.
type JackAddAcceptedTokenIterator struct {
	Event *JackAddAcceptedToken // Event containing the contract specifics and raw log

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
func (it *JackAddAcceptedTokenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(JackAddAcceptedToken)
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
		it.Event = new(JackAddAcceptedToken)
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
func (it *JackAddAcceptedTokenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *JackAddAcceptedTokenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// JackAddAcceptedToken represents a AddAcceptedToken event raised by the Jack contract.
type JackAddAcceptedToken struct {
	TokenAddress common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterAddAcceptedToken is a free log retrieval operation binding the contract event 0x8d12536a26e1c757d393b039469ce97499ed4a5c39f067cd950f9295a269061b.
//
// Solidity: event AddAcceptedToken(address indexed tokenAddress)
func (_Jack *JackFilterer) FilterAddAcceptedToken(opts *bind.FilterOpts, tokenAddress []common.Address) (*JackAddAcceptedTokenIterator, error) {

	var tokenAddressRule []interface{}
	for _, tokenAddressItem := range tokenAddress {
		tokenAddressRule = append(tokenAddressRule, tokenAddressItem)
	}

	logs, sub, err := _Jack.contract.FilterLogs(opts, "AddAcceptedToken", tokenAddressRule)
	if err != nil {
		return nil, err
	}
	return &JackAddAcceptedTokenIterator{contract: _Jack.contract, event: "AddAcceptedToken", logs: logs, sub: sub}, nil
}

// WatchAddAcceptedToken is a free log subscription operation binding the contract event 0x8d12536a26e1c757d393b039469ce97499ed4a5c39f067cd950f9295a269061b.
//
// Solidity: event AddAcceptedToken(address indexed tokenAddress)
func (_Jack *JackFilterer) WatchAddAcceptedToken(opts *bind.WatchOpts, sink chan<- *JackAddAcceptedToken, tokenAddress []common.Address) (event.Subscription, error) {

	var tokenAddressRule []interface{}
	for _, tokenAddressItem := range tokenAddress {
		tokenAddressRule = append(tokenAddressRule, tokenAddressItem)
	}

	logs, sub, err := _Jack.contract.WatchLogs(opts, "AddAcceptedToken", tokenAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(JackAddAcceptedToken)
				if err := _Jack.contract.UnpackLog(event, "AddAcceptedToken", log); err != nil {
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

// ParseAddAcceptedToken is a log parse operation binding the contract event 0x8d12536a26e1c757d393b039469ce97499ed4a5c39f067cd950f9295a269061b.
//
// Solidity: event AddAcceptedToken(address indexed tokenAddress)
func (_Jack *JackFilterer) ParseAddAcceptedToken(log types.Log) (*JackAddAcceptedToken, error) {
	event := new(JackAddAcceptedToken)
	if err := _Jack.contract.UnpackLog(event, "AddAcceptedToken", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// JackInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the Jack contract.
type JackInitializedIterator struct {
	Event *JackInitialized // Event containing the contract specifics and raw log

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
func (it *JackInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(JackInitialized)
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
		it.Event = new(JackInitialized)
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
func (it *JackInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *JackInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// JackInitialized represents a Initialized event raised by the Jack contract.
type JackInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_Jack *JackFilterer) FilterInitialized(opts *bind.FilterOpts) (*JackInitializedIterator, error) {

	logs, sub, err := _Jack.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &JackInitializedIterator{contract: _Jack.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_Jack *JackFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *JackInitialized) (event.Subscription, error) {

	logs, sub, err := _Jack.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(JackInitialized)
				if err := _Jack.contract.UnpackLog(event, "Initialized", log); err != nil {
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

// ParseInitialized is a log parse operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_Jack *JackFilterer) ParseInitialized(log types.Log) (*JackInitialized, error) {
	event := new(JackInitialized)
	if err := _Jack.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// JackMintedIterator is returned from FilterMinted and is used to iterate over the raw logs and unpacked data for Minted events raised by the Jack contract.
type JackMintedIterator struct {
	Event *JackMinted // Event containing the contract specifics and raw log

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
func (it *JackMintedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(JackMinted)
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
		it.Event = new(JackMinted)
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
func (it *JackMintedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *JackMintedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// JackMinted represents a Minted event raised by the Jack contract.
type JackMinted struct {
	User     common.Address
	YtMinted *big.Int
	VtMinted *big.Int
	AmountIn *big.Int
	TokenIn  common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterMinted is a free log retrieval operation binding the contract event 0xce70ddb1d37ae749c63426376c5604e40cdf4080af1d1cef87553eb945b82ce1.
//
// Solidity: event Minted(address indexed user, uint256 ytMinted, uint256 vtMinted, uint256 amountIn, address tokenIn)
func (_Jack *JackFilterer) FilterMinted(opts *bind.FilterOpts, user []common.Address) (*JackMintedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Jack.contract.FilterLogs(opts, "Minted", userRule)
	if err != nil {
		return nil, err
	}
	return &JackMintedIterator{contract: _Jack.contract, event: "Minted", logs: logs, sub: sub}, nil
}

// WatchMinted is a free log subscription operation binding the contract event 0xce70ddb1d37ae749c63426376c5604e40cdf4080af1d1cef87553eb945b82ce1.
//
// Solidity: event Minted(address indexed user, uint256 ytMinted, uint256 vtMinted, uint256 amountIn, address tokenIn)
func (_Jack *JackFilterer) WatchMinted(opts *bind.WatchOpts, sink chan<- *JackMinted, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Jack.contract.WatchLogs(opts, "Minted", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(JackMinted)
				if err := _Jack.contract.UnpackLog(event, "Minted", log); err != nil {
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

// ParseMinted is a log parse operation binding the contract event 0xce70ddb1d37ae749c63426376c5604e40cdf4080af1d1cef87553eb945b82ce1.
//
// Solidity: event Minted(address indexed user, uint256 ytMinted, uint256 vtMinted, uint256 amountIn, address tokenIn)
func (_Jack *JackFilterer) ParseMinted(log types.Log) (*JackMinted, error) {
	event := new(JackMinted)
	if err := _Jack.contract.UnpackLog(event, "Minted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// JackPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the Jack contract.
type JackPausedIterator struct {
	Event *JackPaused // Event containing the contract specifics and raw log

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
func (it *JackPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(JackPaused)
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
		it.Event = new(JackPaused)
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
func (it *JackPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *JackPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// JackPaused represents a Paused event raised by the Jack contract.
type JackPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Jack *JackFilterer) FilterPaused(opts *bind.FilterOpts) (*JackPausedIterator, error) {

	logs, sub, err := _Jack.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &JackPausedIterator{contract: _Jack.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Jack *JackFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *JackPaused) (event.Subscription, error) {

	logs, sub, err := _Jack.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(JackPaused)
				if err := _Jack.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_Jack *JackFilterer) ParsePaused(log types.Log) (*JackPaused, error) {
	event := new(JackPaused)
	if err := _Jack.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// JackRedeemedIterator is returned from FilterRedeemed and is used to iterate over the raw logs and unpacked data for Redeemed events raised by the Jack contract.
type JackRedeemedIterator struct {
	Event *JackRedeemed // Event containing the contract specifics and raw log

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
func (it *JackRedeemedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(JackRedeemed)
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
		it.Event = new(JackRedeemed)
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
func (it *JackRedeemedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *JackRedeemedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// JackRedeemed represents a Redeemed event raised by the Jack contract.
type JackRedeemed struct {
	User            common.Address
	BaseTokenAmount *big.Int
	FinalAmount     *big.Int
	TokenOut        common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterRedeemed is a free log retrieval operation binding the contract event 0x78f7518a9bfa5235f579b4135fb9d2264cd63311a3b1d0c577d1b2bf65ed0936.
//
// Solidity: event Redeemed(address indexed user, uint256 baseTokenAmount, uint256 finalAmount, address tokenOut)
func (_Jack *JackFilterer) FilterRedeemed(opts *bind.FilterOpts, user []common.Address) (*JackRedeemedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Jack.contract.FilterLogs(opts, "Redeemed", userRule)
	if err != nil {
		return nil, err
	}
	return &JackRedeemedIterator{contract: _Jack.contract, event: "Redeemed", logs: logs, sub: sub}, nil
}

// WatchRedeemed is a free log subscription operation binding the contract event 0x78f7518a9bfa5235f579b4135fb9d2264cd63311a3b1d0c577d1b2bf65ed0936.
//
// Solidity: event Redeemed(address indexed user, uint256 baseTokenAmount, uint256 finalAmount, address tokenOut)
func (_Jack *JackFilterer) WatchRedeemed(opts *bind.WatchOpts, sink chan<- *JackRedeemed, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Jack.contract.WatchLogs(opts, "Redeemed", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(JackRedeemed)
				if err := _Jack.contract.UnpackLog(event, "Redeemed", log); err != nil {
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

// ParseRedeemed is a log parse operation binding the contract event 0x78f7518a9bfa5235f579b4135fb9d2264cd63311a3b1d0c577d1b2bf65ed0936.
//
// Solidity: event Redeemed(address indexed user, uint256 baseTokenAmount, uint256 finalAmount, address tokenOut)
func (_Jack *JackFilterer) ParseRedeemed(log types.Log) (*JackRedeemed, error) {
	event := new(JackRedeemed)
	if err := _Jack.contract.UnpackLog(event, "Redeemed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// JackRemoveAcceptedTokenIterator is returned from FilterRemoveAcceptedToken and is used to iterate over the raw logs and unpacked data for RemoveAcceptedToken events raised by the Jack contract.
type JackRemoveAcceptedTokenIterator struct {
	Event *JackRemoveAcceptedToken // Event containing the contract specifics and raw log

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
func (it *JackRemoveAcceptedTokenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(JackRemoveAcceptedToken)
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
		it.Event = new(JackRemoveAcceptedToken)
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
func (it *JackRemoveAcceptedTokenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *JackRemoveAcceptedTokenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// JackRemoveAcceptedToken represents a RemoveAcceptedToken event raised by the Jack contract.
type JackRemoveAcceptedToken struct {
	TokenAddress common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterRemoveAcceptedToken is a free log retrieval operation binding the contract event 0xd45f8e69dd1637935a0de01b2f0d707b0f009e604d60d445d28ed36e6281925c.
//
// Solidity: event RemoveAcceptedToken(address indexed tokenAddress)
func (_Jack *JackFilterer) FilterRemoveAcceptedToken(opts *bind.FilterOpts, tokenAddress []common.Address) (*JackRemoveAcceptedTokenIterator, error) {

	var tokenAddressRule []interface{}
	for _, tokenAddressItem := range tokenAddress {
		tokenAddressRule = append(tokenAddressRule, tokenAddressItem)
	}

	logs, sub, err := _Jack.contract.FilterLogs(opts, "RemoveAcceptedToken", tokenAddressRule)
	if err != nil {
		return nil, err
	}
	return &JackRemoveAcceptedTokenIterator{contract: _Jack.contract, event: "RemoveAcceptedToken", logs: logs, sub: sub}, nil
}

// WatchRemoveAcceptedToken is a free log subscription operation binding the contract event 0xd45f8e69dd1637935a0de01b2f0d707b0f009e604d60d445d28ed36e6281925c.
//
// Solidity: event RemoveAcceptedToken(address indexed tokenAddress)
func (_Jack *JackFilterer) WatchRemoveAcceptedToken(opts *bind.WatchOpts, sink chan<- *JackRemoveAcceptedToken, tokenAddress []common.Address) (event.Subscription, error) {

	var tokenAddressRule []interface{}
	for _, tokenAddressItem := range tokenAddress {
		tokenAddressRule = append(tokenAddressRule, tokenAddressItem)
	}

	logs, sub, err := _Jack.contract.WatchLogs(opts, "RemoveAcceptedToken", tokenAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(JackRemoveAcceptedToken)
				if err := _Jack.contract.UnpackLog(event, "RemoveAcceptedToken", log); err != nil {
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

// ParseRemoveAcceptedToken is a log parse operation binding the contract event 0xd45f8e69dd1637935a0de01b2f0d707b0f009e604d60d445d28ed36e6281925c.
//
// Solidity: event RemoveAcceptedToken(address indexed tokenAddress)
func (_Jack *JackFilterer) ParseRemoveAcceptedToken(log types.Log) (*JackRemoveAcceptedToken, error) {
	event := new(JackRemoveAcceptedToken)
	if err := _Jack.contract.UnpackLog(event, "RemoveAcceptedToken", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// JackRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the Jack contract.
type JackRoleAdminChangedIterator struct {
	Event *JackRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *JackRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(JackRoleAdminChanged)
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
		it.Event = new(JackRoleAdminChanged)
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
func (it *JackRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *JackRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// JackRoleAdminChanged represents a RoleAdminChanged event raised by the Jack contract.
type JackRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Jack *JackFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*JackRoleAdminChangedIterator, error) {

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

	logs, sub, err := _Jack.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &JackRoleAdminChangedIterator{contract: _Jack.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Jack *JackFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *JackRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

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

	logs, sub, err := _Jack.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(JackRoleAdminChanged)
				if err := _Jack.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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
func (_Jack *JackFilterer) ParseRoleAdminChanged(log types.Log) (*JackRoleAdminChanged, error) {
	event := new(JackRoleAdminChanged)
	if err := _Jack.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// JackRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the Jack contract.
type JackRoleGrantedIterator struct {
	Event *JackRoleGranted // Event containing the contract specifics and raw log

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
func (it *JackRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(JackRoleGranted)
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
		it.Event = new(JackRoleGranted)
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
func (it *JackRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *JackRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// JackRoleGranted represents a RoleGranted event raised by the Jack contract.
type JackRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Jack *JackFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*JackRoleGrantedIterator, error) {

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

	logs, sub, err := _Jack.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &JackRoleGrantedIterator{contract: _Jack.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Jack *JackFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *JackRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _Jack.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(JackRoleGranted)
				if err := _Jack.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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
func (_Jack *JackFilterer) ParseRoleGranted(log types.Log) (*JackRoleGranted, error) {
	event := new(JackRoleGranted)
	if err := _Jack.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// JackRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the Jack contract.
type JackRoleRevokedIterator struct {
	Event *JackRoleRevoked // Event containing the contract specifics and raw log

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
func (it *JackRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(JackRoleRevoked)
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
		it.Event = new(JackRoleRevoked)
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
func (it *JackRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *JackRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// JackRoleRevoked represents a RoleRevoked event raised by the Jack contract.
type JackRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Jack *JackFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*JackRoleRevokedIterator, error) {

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

	logs, sub, err := _Jack.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &JackRoleRevokedIterator{contract: _Jack.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Jack *JackFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *JackRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _Jack.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(JackRoleRevoked)
				if err := _Jack.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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
func (_Jack *JackFilterer) ParseRoleRevoked(log types.Log) (*JackRoleRevoked, error) {
	event := new(JackRoleRevoked)
	if err := _Jack.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// JackUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the Jack contract.
type JackUnpausedIterator struct {
	Event *JackUnpaused // Event containing the contract specifics and raw log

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
func (it *JackUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(JackUnpaused)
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
		it.Event = new(JackUnpaused)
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
func (it *JackUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *JackUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// JackUnpaused represents a Unpaused event raised by the Jack contract.
type JackUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Jack *JackFilterer) FilterUnpaused(opts *bind.FilterOpts) (*JackUnpausedIterator, error) {

	logs, sub, err := _Jack.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &JackUnpausedIterator{contract: _Jack.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Jack *JackFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *JackUnpaused) (event.Subscription, error) {

	logs, sub, err := _Jack.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(JackUnpaused)
				if err := _Jack.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_Jack *JackFilterer) ParseUnpaused(log types.Log) (*JackUnpaused, error) {
	event := new(JackUnpaused)
	if err := _Jack.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
