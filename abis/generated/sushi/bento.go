// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package sushi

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

// BentoBoxMetaData contains all meta data concerning the BentoBox contract.
var BentoBoxMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"wethToken_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"masterContract\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"cloneAddress\",\"type\":\"address\"}],\"name\":\"LogDeploy\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"share\",\"type\":\"uint256\"}],\"name\":\"LogDeposit\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"borrower\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"feeAmount\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"LogFlashLoan\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"protocol\",\"type\":\"address\"}],\"name\":\"LogRegisterProtocol\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"masterContract\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"LogSetMasterContractApproval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"LogStrategyDivest\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"LogStrategyInvest\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"LogStrategyLoss\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"LogStrategyProfit\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIStrategy\",\"name\":\"strategy\",\"type\":\"address\"}],\"name\":\"LogStrategyQueued\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIStrategy\",\"name\":\"strategy\",\"type\":\"address\"}],\"name\":\"LogStrategySet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"targetPercentage\",\"type\":\"uint256\"}],\"name\":\"LogStrategyTargetPercentage\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"share\",\"type\":\"uint256\"}],\"name\":\"LogTransfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"masterContract\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"LogWhiteListMasterContract\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"share\",\"type\":\"uint256\"}],\"name\":\"LogWithdraw\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes[]\",\"name\":\"calls\",\"type\":\"bytes[]\"},{\"internalType\":\"bool\",\"name\":\"revertOnFail\",\"type\":\"bool\"}],\"name\":\"batch\",\"outputs\":[{\"internalType\":\"bool[]\",\"name\":\"successes\",\"type\":\"bool[]\"},{\"internalType\":\"bytes[]\",\"name\":\"results\",\"type\":\"bytes[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIBatchFlashBorrower\",\"name\":\"borrower\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"receivers\",\"type\":\"address[]\"},{\"internalType\":\"contractIERC20[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amounts\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"batchFlashLoan\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"claimOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"masterContract\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"},{\"internalType\":\"bool\",\"name\":\"useCreate2\",\"type\":\"bool\"}],\"name\":\"deploy\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"cloneAddress\",\"type\":\"address\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"share\",\"type\":\"uint256\"}],\"name\":\"deposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"shareOut\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIFlashBorrower\",\"name\":\"borrower\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"flashLoan\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"balance\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"maxChangeAmount\",\"type\":\"uint256\"}],\"name\":\"harvest\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"masterContractApproved\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"masterContractOf\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"pendingStrategy\",\"outputs\":[{\"internalType\":\"contractIStrategy\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permitToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"registerProtocol\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"masterContract\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"setMasterContractApproval\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"contractIStrategy\",\"name\":\"newStrategy\",\"type\":\"address\"}],\"name\":\"setStrategy\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"targetPercentage_\",\"type\":\"uint64\"}],\"name\":\"setStrategyTargetPercentage\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"strategy\",\"outputs\":[{\"internalType\":\"contractIStrategy\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"strategyData\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"strategyStartDate\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"targetPercentage\",\"type\":\"uint64\"},{\"internalType\":\"uint128\",\"name\":\"balance\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"share\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"roundUp\",\"type\":\"bool\"}],\"name\":\"toAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"roundUp\",\"type\":\"bool\"}],\"name\":\"toShare\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"share\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"totals\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"elastic\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"base\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"share\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"tos\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"shares\",\"type\":\"uint256[]\"}],\"name\":\"transferMultiple\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"direct\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"renounce\",\"type\":\"bool\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"masterContract\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"whitelistMasterContract\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"whitelistedMasterContracts\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"share\",\"type\":\"uint256\"}],\"name\":\"withdraw\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"shareOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// BentoBoxABI is the input ABI used to generate the binding from.
// Deprecated: Use BentoBoxMetaData.ABI instead.
var BentoBoxABI = BentoBoxMetaData.ABI

// BentoBox is an auto generated Go binding around an Ethereum contract.
type BentoBox struct {
	BentoBoxCaller     // Read-only binding to the contract
	BentoBoxTransactor // Write-only binding to the contract
	BentoBoxFilterer   // Log filterer for contract events
}

// BentoBoxCaller is an auto generated read-only Go binding around an Ethereum contract.
type BentoBoxCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BentoBoxTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BentoBoxTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BentoBoxFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BentoBoxFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BentoBoxSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BentoBoxSession struct {
	Contract     *BentoBox         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// BentoBoxCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BentoBoxCallerSession struct {
	Contract *BentoBoxCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// BentoBoxTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BentoBoxTransactorSession struct {
	Contract     *BentoBoxTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// BentoBoxRaw is an auto generated low-level Go binding around an Ethereum contract.
type BentoBoxRaw struct {
	Contract *BentoBox // Generic contract binding to access the raw methods on
}

// BentoBoxCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BentoBoxCallerRaw struct {
	Contract *BentoBoxCaller // Generic read-only contract binding to access the raw methods on
}

// BentoBoxTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BentoBoxTransactorRaw struct {
	Contract *BentoBoxTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBentoBox creates a new instance of BentoBox, bound to a specific deployed contract.
func NewBentoBox(address common.Address, backend bind.ContractBackend) (*BentoBox, error) {
	contract, err := bindBentoBox(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &BentoBox{BentoBoxCaller: BentoBoxCaller{contract: contract}, BentoBoxTransactor: BentoBoxTransactor{contract: contract}, BentoBoxFilterer: BentoBoxFilterer{contract: contract}}, nil
}

// NewBentoBoxCaller creates a new read-only instance of BentoBox, bound to a specific deployed contract.
func NewBentoBoxCaller(address common.Address, caller bind.ContractCaller) (*BentoBoxCaller, error) {
	contract, err := bindBentoBox(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BentoBoxCaller{contract: contract}, nil
}

// NewBentoBoxTransactor creates a new write-only instance of BentoBox, bound to a specific deployed contract.
func NewBentoBoxTransactor(address common.Address, transactor bind.ContractTransactor) (*BentoBoxTransactor, error) {
	contract, err := bindBentoBox(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BentoBoxTransactor{contract: contract}, nil
}

// NewBentoBoxFilterer creates a new log filterer instance of BentoBox, bound to a specific deployed contract.
func NewBentoBoxFilterer(address common.Address, filterer bind.ContractFilterer) (*BentoBoxFilterer, error) {
	contract, err := bindBentoBox(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BentoBoxFilterer{contract: contract}, nil
}

// bindBentoBox binds a generic wrapper to an already deployed contract.
func bindBentoBox(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BentoBoxMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BentoBox *BentoBoxRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BentoBox.Contract.BentoBoxCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BentoBox *BentoBoxRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BentoBox.Contract.BentoBoxTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BentoBox *BentoBoxRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BentoBox.Contract.BentoBoxTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BentoBox *BentoBoxCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BentoBox.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BentoBox *BentoBoxTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BentoBox.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BentoBox *BentoBoxTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BentoBox.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BentoBox *BentoBoxCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BentoBox.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BentoBox *BentoBoxSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _BentoBox.Contract.DOMAINSEPARATOR(&_BentoBox.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BentoBox *BentoBoxCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _BentoBox.Contract.DOMAINSEPARATOR(&_BentoBox.CallOpts)
}

// BalanceOf is a free data retrieval call binding the contract method 0xf7888aec.
//
// Solidity: function balanceOf(address , address ) view returns(uint256)
func (_BentoBox *BentoBoxCaller) BalanceOf(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BentoBox.contract.Call(opts, &out, "balanceOf", arg0, arg1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0xf7888aec.
//
// Solidity: function balanceOf(address , address ) view returns(uint256)
func (_BentoBox *BentoBoxSession) BalanceOf(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _BentoBox.Contract.BalanceOf(&_BentoBox.CallOpts, arg0, arg1)
}

// BalanceOf is a free data retrieval call binding the contract method 0xf7888aec.
//
// Solidity: function balanceOf(address , address ) view returns(uint256)
func (_BentoBox *BentoBoxCallerSession) BalanceOf(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _BentoBox.Contract.BalanceOf(&_BentoBox.CallOpts, arg0, arg1)
}

// MasterContractApproved is a free data retrieval call binding the contract method 0x91e0eab5.
//
// Solidity: function masterContractApproved(address , address ) view returns(bool)
func (_BentoBox *BentoBoxCaller) MasterContractApproved(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (bool, error) {
	var out []interface{}
	err := _BentoBox.contract.Call(opts, &out, "masterContractApproved", arg0, arg1)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// MasterContractApproved is a free data retrieval call binding the contract method 0x91e0eab5.
//
// Solidity: function masterContractApproved(address , address ) view returns(bool)
func (_BentoBox *BentoBoxSession) MasterContractApproved(arg0 common.Address, arg1 common.Address) (bool, error) {
	return _BentoBox.Contract.MasterContractApproved(&_BentoBox.CallOpts, arg0, arg1)
}

// MasterContractApproved is a free data retrieval call binding the contract method 0x91e0eab5.
//
// Solidity: function masterContractApproved(address , address ) view returns(bool)
func (_BentoBox *BentoBoxCallerSession) MasterContractApproved(arg0 common.Address, arg1 common.Address) (bool, error) {
	return _BentoBox.Contract.MasterContractApproved(&_BentoBox.CallOpts, arg0, arg1)
}

// MasterContractOf is a free data retrieval call binding the contract method 0xbafe4f14.
//
// Solidity: function masterContractOf(address ) view returns(address)
func (_BentoBox *BentoBoxCaller) MasterContractOf(opts *bind.CallOpts, arg0 common.Address) (common.Address, error) {
	var out []interface{}
	err := _BentoBox.contract.Call(opts, &out, "masterContractOf", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MasterContractOf is a free data retrieval call binding the contract method 0xbafe4f14.
//
// Solidity: function masterContractOf(address ) view returns(address)
func (_BentoBox *BentoBoxSession) MasterContractOf(arg0 common.Address) (common.Address, error) {
	return _BentoBox.Contract.MasterContractOf(&_BentoBox.CallOpts, arg0)
}

// MasterContractOf is a free data retrieval call binding the contract method 0xbafe4f14.
//
// Solidity: function masterContractOf(address ) view returns(address)
func (_BentoBox *BentoBoxCallerSession) MasterContractOf(arg0 common.Address) (common.Address, error) {
	return _BentoBox.Contract.MasterContractOf(&_BentoBox.CallOpts, arg0)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_BentoBox *BentoBoxCaller) Nonces(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BentoBox.contract.Call(opts, &out, "nonces", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_BentoBox *BentoBoxSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _BentoBox.Contract.Nonces(&_BentoBox.CallOpts, arg0)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_BentoBox *BentoBoxCallerSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _BentoBox.Contract.Nonces(&_BentoBox.CallOpts, arg0)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_BentoBox *BentoBoxCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BentoBox.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_BentoBox *BentoBoxSession) Owner() (common.Address, error) {
	return _BentoBox.Contract.Owner(&_BentoBox.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_BentoBox *BentoBoxCallerSession) Owner() (common.Address, error) {
	return _BentoBox.Contract.Owner(&_BentoBox.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_BentoBox *BentoBoxCaller) PendingOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BentoBox.contract.Call(opts, &out, "pendingOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_BentoBox *BentoBoxSession) PendingOwner() (common.Address, error) {
	return _BentoBox.Contract.PendingOwner(&_BentoBox.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_BentoBox *BentoBoxCallerSession) PendingOwner() (common.Address, error) {
	return _BentoBox.Contract.PendingOwner(&_BentoBox.CallOpts)
}

// PendingStrategy is a free data retrieval call binding the contract method 0x5108a558.
//
// Solidity: function pendingStrategy(address ) view returns(address)
func (_BentoBox *BentoBoxCaller) PendingStrategy(opts *bind.CallOpts, arg0 common.Address) (common.Address, error) {
	var out []interface{}
	err := _BentoBox.contract.Call(opts, &out, "pendingStrategy", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingStrategy is a free data retrieval call binding the contract method 0x5108a558.
//
// Solidity: function pendingStrategy(address ) view returns(address)
func (_BentoBox *BentoBoxSession) PendingStrategy(arg0 common.Address) (common.Address, error) {
	return _BentoBox.Contract.PendingStrategy(&_BentoBox.CallOpts, arg0)
}

// PendingStrategy is a free data retrieval call binding the contract method 0x5108a558.
//
// Solidity: function pendingStrategy(address ) view returns(address)
func (_BentoBox *BentoBoxCallerSession) PendingStrategy(arg0 common.Address) (common.Address, error) {
	return _BentoBox.Contract.PendingStrategy(&_BentoBox.CallOpts, arg0)
}

// Strategy is a free data retrieval call binding the contract method 0x228bfd9f.
//
// Solidity: function strategy(address ) view returns(address)
func (_BentoBox *BentoBoxCaller) Strategy(opts *bind.CallOpts, arg0 common.Address) (common.Address, error) {
	var out []interface{}
	err := _BentoBox.contract.Call(opts, &out, "strategy", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Strategy is a free data retrieval call binding the contract method 0x228bfd9f.
//
// Solidity: function strategy(address ) view returns(address)
func (_BentoBox *BentoBoxSession) Strategy(arg0 common.Address) (common.Address, error) {
	return _BentoBox.Contract.Strategy(&_BentoBox.CallOpts, arg0)
}

// Strategy is a free data retrieval call binding the contract method 0x228bfd9f.
//
// Solidity: function strategy(address ) view returns(address)
func (_BentoBox *BentoBoxCallerSession) Strategy(arg0 common.Address) (common.Address, error) {
	return _BentoBox.Contract.Strategy(&_BentoBox.CallOpts, arg0)
}

// StrategyData is a free data retrieval call binding the contract method 0xdf23b45b.
//
// Solidity: function strategyData(address ) view returns(uint64 strategyStartDate, uint64 targetPercentage, uint128 balance)
func (_BentoBox *BentoBoxCaller) StrategyData(opts *bind.CallOpts, arg0 common.Address) (struct {
	StrategyStartDate uint64
	TargetPercentage  uint64
	Balance           *big.Int
}, error) {
	var out []interface{}
	err := _BentoBox.contract.Call(opts, &out, "strategyData", arg0)

	outstruct := new(struct {
		StrategyStartDate uint64
		TargetPercentage  uint64
		Balance           *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.StrategyStartDate = *abi.ConvertType(out[0], new(uint64)).(*uint64)
	outstruct.TargetPercentage = *abi.ConvertType(out[1], new(uint64)).(*uint64)
	outstruct.Balance = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// StrategyData is a free data retrieval call binding the contract method 0xdf23b45b.
//
// Solidity: function strategyData(address ) view returns(uint64 strategyStartDate, uint64 targetPercentage, uint128 balance)
func (_BentoBox *BentoBoxSession) StrategyData(arg0 common.Address) (struct {
	StrategyStartDate uint64
	TargetPercentage  uint64
	Balance           *big.Int
}, error) {
	return _BentoBox.Contract.StrategyData(&_BentoBox.CallOpts, arg0)
}

// StrategyData is a free data retrieval call binding the contract method 0xdf23b45b.
//
// Solidity: function strategyData(address ) view returns(uint64 strategyStartDate, uint64 targetPercentage, uint128 balance)
func (_BentoBox *BentoBoxCallerSession) StrategyData(arg0 common.Address) (struct {
	StrategyStartDate uint64
	TargetPercentage  uint64
	Balance           *big.Int
}, error) {
	return _BentoBox.Contract.StrategyData(&_BentoBox.CallOpts, arg0)
}

// ToAmount is a free data retrieval call binding the contract method 0x56623118.
//
// Solidity: function toAmount(address token, uint256 share, bool roundUp) view returns(uint256 amount)
func (_BentoBox *BentoBoxCaller) ToAmount(opts *bind.CallOpts, token common.Address, share *big.Int, roundUp bool) (*big.Int, error) {
	var out []interface{}
	err := _BentoBox.contract.Call(opts, &out, "toAmount", token, share, roundUp)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ToAmount is a free data retrieval call binding the contract method 0x56623118.
//
// Solidity: function toAmount(address token, uint256 share, bool roundUp) view returns(uint256 amount)
func (_BentoBox *BentoBoxSession) ToAmount(token common.Address, share *big.Int, roundUp bool) (*big.Int, error) {
	return _BentoBox.Contract.ToAmount(&_BentoBox.CallOpts, token, share, roundUp)
}

// ToAmount is a free data retrieval call binding the contract method 0x56623118.
//
// Solidity: function toAmount(address token, uint256 share, bool roundUp) view returns(uint256 amount)
func (_BentoBox *BentoBoxCallerSession) ToAmount(token common.Address, share *big.Int, roundUp bool) (*big.Int, error) {
	return _BentoBox.Contract.ToAmount(&_BentoBox.CallOpts, token, share, roundUp)
}

// ToShare is a free data retrieval call binding the contract method 0xda5139ca.
//
// Solidity: function toShare(address token, uint256 amount, bool roundUp) view returns(uint256 share)
func (_BentoBox *BentoBoxCaller) ToShare(opts *bind.CallOpts, token common.Address, amount *big.Int, roundUp bool) (*big.Int, error) {
	var out []interface{}
	err := _BentoBox.contract.Call(opts, &out, "toShare", token, amount, roundUp)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ToShare is a free data retrieval call binding the contract method 0xda5139ca.
//
// Solidity: function toShare(address token, uint256 amount, bool roundUp) view returns(uint256 share)
func (_BentoBox *BentoBoxSession) ToShare(token common.Address, amount *big.Int, roundUp bool) (*big.Int, error) {
	return _BentoBox.Contract.ToShare(&_BentoBox.CallOpts, token, amount, roundUp)
}

// ToShare is a free data retrieval call binding the contract method 0xda5139ca.
//
// Solidity: function toShare(address token, uint256 amount, bool roundUp) view returns(uint256 share)
func (_BentoBox *BentoBoxCallerSession) ToShare(token common.Address, amount *big.Int, roundUp bool) (*big.Int, error) {
	return _BentoBox.Contract.ToShare(&_BentoBox.CallOpts, token, amount, roundUp)
}

// Totals is a free data retrieval call binding the contract method 0x4ffe34db.
//
// Solidity: function totals(address ) view returns(uint128 elastic, uint128 base)
func (_BentoBox *BentoBoxCaller) Totals(opts *bind.CallOpts, arg0 common.Address) (struct {
	Elastic *big.Int
	Base    *big.Int
}, error) {
	var out []interface{}
	err := _BentoBox.contract.Call(opts, &out, "totals", arg0)

	outstruct := new(struct {
		Elastic *big.Int
		Base    *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Elastic = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Base = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Totals is a free data retrieval call binding the contract method 0x4ffe34db.
//
// Solidity: function totals(address ) view returns(uint128 elastic, uint128 base)
func (_BentoBox *BentoBoxSession) Totals(arg0 common.Address) (struct {
	Elastic *big.Int
	Base    *big.Int
}, error) {
	return _BentoBox.Contract.Totals(&_BentoBox.CallOpts, arg0)
}

// Totals is a free data retrieval call binding the contract method 0x4ffe34db.
//
// Solidity: function totals(address ) view returns(uint128 elastic, uint128 base)
func (_BentoBox *BentoBoxCallerSession) Totals(arg0 common.Address) (struct {
	Elastic *big.Int
	Base    *big.Int
}, error) {
	return _BentoBox.Contract.Totals(&_BentoBox.CallOpts, arg0)
}

// WhitelistedMasterContracts is a free data retrieval call binding the contract method 0x12a90c8a.
//
// Solidity: function whitelistedMasterContracts(address ) view returns(bool)
func (_BentoBox *BentoBoxCaller) WhitelistedMasterContracts(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _BentoBox.contract.Call(opts, &out, "whitelistedMasterContracts", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// WhitelistedMasterContracts is a free data retrieval call binding the contract method 0x12a90c8a.
//
// Solidity: function whitelistedMasterContracts(address ) view returns(bool)
func (_BentoBox *BentoBoxSession) WhitelistedMasterContracts(arg0 common.Address) (bool, error) {
	return _BentoBox.Contract.WhitelistedMasterContracts(&_BentoBox.CallOpts, arg0)
}

// WhitelistedMasterContracts is a free data retrieval call binding the contract method 0x12a90c8a.
//
// Solidity: function whitelistedMasterContracts(address ) view returns(bool)
func (_BentoBox *BentoBoxCallerSession) WhitelistedMasterContracts(arg0 common.Address) (bool, error) {
	return _BentoBox.Contract.WhitelistedMasterContracts(&_BentoBox.CallOpts, arg0)
}

// Batch is a paid mutator transaction binding the contract method 0xd2423b51.
//
// Solidity: function batch(bytes[] calls, bool revertOnFail) payable returns(bool[] successes, bytes[] results)
func (_BentoBox *BentoBoxTransactor) Batch(opts *bind.TransactOpts, calls [][]byte, revertOnFail bool) (*types.Transaction, error) {
	return _BentoBox.contract.Transact(opts, "batch", calls, revertOnFail)
}

// Batch is a paid mutator transaction binding the contract method 0xd2423b51.
//
// Solidity: function batch(bytes[] calls, bool revertOnFail) payable returns(bool[] successes, bytes[] results)
func (_BentoBox *BentoBoxSession) Batch(calls [][]byte, revertOnFail bool) (*types.Transaction, error) {
	return _BentoBox.Contract.Batch(&_BentoBox.TransactOpts, calls, revertOnFail)
}

// Batch is a paid mutator transaction binding the contract method 0xd2423b51.
//
// Solidity: function batch(bytes[] calls, bool revertOnFail) payable returns(bool[] successes, bytes[] results)
func (_BentoBox *BentoBoxTransactorSession) Batch(calls [][]byte, revertOnFail bool) (*types.Transaction, error) {
	return _BentoBox.Contract.Batch(&_BentoBox.TransactOpts, calls, revertOnFail)
}

// BatchFlashLoan is a paid mutator transaction binding the contract method 0xf483b3da.
//
// Solidity: function batchFlashLoan(address borrower, address[] receivers, address[] tokens, uint256[] amounts, bytes data) returns()
func (_BentoBox *BentoBoxTransactor) BatchFlashLoan(opts *bind.TransactOpts, borrower common.Address, receivers []common.Address, tokens []common.Address, amounts []*big.Int, data []byte) (*types.Transaction, error) {
	return _BentoBox.contract.Transact(opts, "batchFlashLoan", borrower, receivers, tokens, amounts, data)
}

// BatchFlashLoan is a paid mutator transaction binding the contract method 0xf483b3da.
//
// Solidity: function batchFlashLoan(address borrower, address[] receivers, address[] tokens, uint256[] amounts, bytes data) returns()
func (_BentoBox *BentoBoxSession) BatchFlashLoan(borrower common.Address, receivers []common.Address, tokens []common.Address, amounts []*big.Int, data []byte) (*types.Transaction, error) {
	return _BentoBox.Contract.BatchFlashLoan(&_BentoBox.TransactOpts, borrower, receivers, tokens, amounts, data)
}

// BatchFlashLoan is a paid mutator transaction binding the contract method 0xf483b3da.
//
// Solidity: function batchFlashLoan(address borrower, address[] receivers, address[] tokens, uint256[] amounts, bytes data) returns()
func (_BentoBox *BentoBoxTransactorSession) BatchFlashLoan(borrower common.Address, receivers []common.Address, tokens []common.Address, amounts []*big.Int, data []byte) (*types.Transaction, error) {
	return _BentoBox.Contract.BatchFlashLoan(&_BentoBox.TransactOpts, borrower, receivers, tokens, amounts, data)
}

// ClaimOwnership is a paid mutator transaction binding the contract method 0x4e71e0c8.
//
// Solidity: function claimOwnership() returns()
func (_BentoBox *BentoBoxTransactor) ClaimOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BentoBox.contract.Transact(opts, "claimOwnership")
}

// ClaimOwnership is a paid mutator transaction binding the contract method 0x4e71e0c8.
//
// Solidity: function claimOwnership() returns()
func (_BentoBox *BentoBoxSession) ClaimOwnership() (*types.Transaction, error) {
	return _BentoBox.Contract.ClaimOwnership(&_BentoBox.TransactOpts)
}

// ClaimOwnership is a paid mutator transaction binding the contract method 0x4e71e0c8.
//
// Solidity: function claimOwnership() returns()
func (_BentoBox *BentoBoxTransactorSession) ClaimOwnership() (*types.Transaction, error) {
	return _BentoBox.Contract.ClaimOwnership(&_BentoBox.TransactOpts)
}

// Deploy is a paid mutator transaction binding the contract method 0x1f54245b.
//
// Solidity: function deploy(address masterContract, bytes data, bool useCreate2) payable returns(address cloneAddress)
func (_BentoBox *BentoBoxTransactor) Deploy(opts *bind.TransactOpts, masterContract common.Address, data []byte, useCreate2 bool) (*types.Transaction, error) {
	return _BentoBox.contract.Transact(opts, "deploy", masterContract, data, useCreate2)
}

// Deploy is a paid mutator transaction binding the contract method 0x1f54245b.
//
// Solidity: function deploy(address masterContract, bytes data, bool useCreate2) payable returns(address cloneAddress)
func (_BentoBox *BentoBoxSession) Deploy(masterContract common.Address, data []byte, useCreate2 bool) (*types.Transaction, error) {
	return _BentoBox.Contract.Deploy(&_BentoBox.TransactOpts, masterContract, data, useCreate2)
}

// Deploy is a paid mutator transaction binding the contract method 0x1f54245b.
//
// Solidity: function deploy(address masterContract, bytes data, bool useCreate2) payable returns(address cloneAddress)
func (_BentoBox *BentoBoxTransactorSession) Deploy(masterContract common.Address, data []byte, useCreate2 bool) (*types.Transaction, error) {
	return _BentoBox.Contract.Deploy(&_BentoBox.TransactOpts, masterContract, data, useCreate2)
}

// Deposit is a paid mutator transaction binding the contract method 0x02b9446c.
//
// Solidity: function deposit(address token_, address from, address to, uint256 amount, uint256 share) payable returns(uint256 amountOut, uint256 shareOut)
func (_BentoBox *BentoBoxTransactor) Deposit(opts *bind.TransactOpts, token_ common.Address, from common.Address, to common.Address, amount *big.Int, share *big.Int) (*types.Transaction, error) {
	return _BentoBox.contract.Transact(opts, "deposit", token_, from, to, amount, share)
}

// Deposit is a paid mutator transaction binding the contract method 0x02b9446c.
//
// Solidity: function deposit(address token_, address from, address to, uint256 amount, uint256 share) payable returns(uint256 amountOut, uint256 shareOut)
func (_BentoBox *BentoBoxSession) Deposit(token_ common.Address, from common.Address, to common.Address, amount *big.Int, share *big.Int) (*types.Transaction, error) {
	return _BentoBox.Contract.Deposit(&_BentoBox.TransactOpts, token_, from, to, amount, share)
}

// Deposit is a paid mutator transaction binding the contract method 0x02b9446c.
//
// Solidity: function deposit(address token_, address from, address to, uint256 amount, uint256 share) payable returns(uint256 amountOut, uint256 shareOut)
func (_BentoBox *BentoBoxTransactorSession) Deposit(token_ common.Address, from common.Address, to common.Address, amount *big.Int, share *big.Int) (*types.Transaction, error) {
	return _BentoBox.Contract.Deposit(&_BentoBox.TransactOpts, token_, from, to, amount, share)
}

// FlashLoan is a paid mutator transaction binding the contract method 0xf1676d37.
//
// Solidity: function flashLoan(address borrower, address receiver, address token, uint256 amount, bytes data) returns()
func (_BentoBox *BentoBoxTransactor) FlashLoan(opts *bind.TransactOpts, borrower common.Address, receiver common.Address, token common.Address, amount *big.Int, data []byte) (*types.Transaction, error) {
	return _BentoBox.contract.Transact(opts, "flashLoan", borrower, receiver, token, amount, data)
}

// FlashLoan is a paid mutator transaction binding the contract method 0xf1676d37.
//
// Solidity: function flashLoan(address borrower, address receiver, address token, uint256 amount, bytes data) returns()
func (_BentoBox *BentoBoxSession) FlashLoan(borrower common.Address, receiver common.Address, token common.Address, amount *big.Int, data []byte) (*types.Transaction, error) {
	return _BentoBox.Contract.FlashLoan(&_BentoBox.TransactOpts, borrower, receiver, token, amount, data)
}

// FlashLoan is a paid mutator transaction binding the contract method 0xf1676d37.
//
// Solidity: function flashLoan(address borrower, address receiver, address token, uint256 amount, bytes data) returns()
func (_BentoBox *BentoBoxTransactorSession) FlashLoan(borrower common.Address, receiver common.Address, token common.Address, amount *big.Int, data []byte) (*types.Transaction, error) {
	return _BentoBox.Contract.FlashLoan(&_BentoBox.TransactOpts, borrower, receiver, token, amount, data)
}

// Harvest is a paid mutator transaction binding the contract method 0x66c6bb0b.
//
// Solidity: function harvest(address token, bool balance, uint256 maxChangeAmount) returns()
func (_BentoBox *BentoBoxTransactor) Harvest(opts *bind.TransactOpts, token common.Address, balance bool, maxChangeAmount *big.Int) (*types.Transaction, error) {
	return _BentoBox.contract.Transact(opts, "harvest", token, balance, maxChangeAmount)
}

// Harvest is a paid mutator transaction binding the contract method 0x66c6bb0b.
//
// Solidity: function harvest(address token, bool balance, uint256 maxChangeAmount) returns()
func (_BentoBox *BentoBoxSession) Harvest(token common.Address, balance bool, maxChangeAmount *big.Int) (*types.Transaction, error) {
	return _BentoBox.Contract.Harvest(&_BentoBox.TransactOpts, token, balance, maxChangeAmount)
}

// Harvest is a paid mutator transaction binding the contract method 0x66c6bb0b.
//
// Solidity: function harvest(address token, bool balance, uint256 maxChangeAmount) returns()
func (_BentoBox *BentoBoxTransactorSession) Harvest(token common.Address, balance bool, maxChangeAmount *big.Int) (*types.Transaction, error) {
	return _BentoBox.Contract.Harvest(&_BentoBox.TransactOpts, token, balance, maxChangeAmount)
}

// PermitToken is a paid mutator transaction binding the contract method 0x7c516e94.
//
// Solidity: function permitToken(address token, address from, address to, uint256 amount, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BentoBox *BentoBoxTransactor) PermitToken(opts *bind.TransactOpts, token common.Address, from common.Address, to common.Address, amount *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BentoBox.contract.Transact(opts, "permitToken", token, from, to, amount, deadline, v, r, s)
}

// PermitToken is a paid mutator transaction binding the contract method 0x7c516e94.
//
// Solidity: function permitToken(address token, address from, address to, uint256 amount, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BentoBox *BentoBoxSession) PermitToken(token common.Address, from common.Address, to common.Address, amount *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BentoBox.Contract.PermitToken(&_BentoBox.TransactOpts, token, from, to, amount, deadline, v, r, s)
}

// PermitToken is a paid mutator transaction binding the contract method 0x7c516e94.
//
// Solidity: function permitToken(address token, address from, address to, uint256 amount, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BentoBox *BentoBoxTransactorSession) PermitToken(token common.Address, from common.Address, to common.Address, amount *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BentoBox.Contract.PermitToken(&_BentoBox.TransactOpts, token, from, to, amount, deadline, v, r, s)
}

// RegisterProtocol is a paid mutator transaction binding the contract method 0xaee4d1b2.
//
// Solidity: function registerProtocol() returns()
func (_BentoBox *BentoBoxTransactor) RegisterProtocol(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BentoBox.contract.Transact(opts, "registerProtocol")
}

// RegisterProtocol is a paid mutator transaction binding the contract method 0xaee4d1b2.
//
// Solidity: function registerProtocol() returns()
func (_BentoBox *BentoBoxSession) RegisterProtocol() (*types.Transaction, error) {
	return _BentoBox.Contract.RegisterProtocol(&_BentoBox.TransactOpts)
}

// RegisterProtocol is a paid mutator transaction binding the contract method 0xaee4d1b2.
//
// Solidity: function registerProtocol() returns()
func (_BentoBox *BentoBoxTransactorSession) RegisterProtocol() (*types.Transaction, error) {
	return _BentoBox.Contract.RegisterProtocol(&_BentoBox.TransactOpts)
}

// SetMasterContractApproval is a paid mutator transaction binding the contract method 0xc0a47c93.
//
// Solidity: function setMasterContractApproval(address user, address masterContract, bool approved, uint8 v, bytes32 r, bytes32 s) returns()
func (_BentoBox *BentoBoxTransactor) SetMasterContractApproval(opts *bind.TransactOpts, user common.Address, masterContract common.Address, approved bool, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BentoBox.contract.Transact(opts, "setMasterContractApproval", user, masterContract, approved, v, r, s)
}

// SetMasterContractApproval is a paid mutator transaction binding the contract method 0xc0a47c93.
//
// Solidity: function setMasterContractApproval(address user, address masterContract, bool approved, uint8 v, bytes32 r, bytes32 s) returns()
func (_BentoBox *BentoBoxSession) SetMasterContractApproval(user common.Address, masterContract common.Address, approved bool, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BentoBox.Contract.SetMasterContractApproval(&_BentoBox.TransactOpts, user, masterContract, approved, v, r, s)
}

// SetMasterContractApproval is a paid mutator transaction binding the contract method 0xc0a47c93.
//
// Solidity: function setMasterContractApproval(address user, address masterContract, bool approved, uint8 v, bytes32 r, bytes32 s) returns()
func (_BentoBox *BentoBoxTransactorSession) SetMasterContractApproval(user common.Address, masterContract common.Address, approved bool, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BentoBox.Contract.SetMasterContractApproval(&_BentoBox.TransactOpts, user, masterContract, approved, v, r, s)
}

// SetStrategy is a paid mutator transaction binding the contract method 0x72cb5d97.
//
// Solidity: function setStrategy(address token, address newStrategy) returns()
func (_BentoBox *BentoBoxTransactor) SetStrategy(opts *bind.TransactOpts, token common.Address, newStrategy common.Address) (*types.Transaction, error) {
	return _BentoBox.contract.Transact(opts, "setStrategy", token, newStrategy)
}

// SetStrategy is a paid mutator transaction binding the contract method 0x72cb5d97.
//
// Solidity: function setStrategy(address token, address newStrategy) returns()
func (_BentoBox *BentoBoxSession) SetStrategy(token common.Address, newStrategy common.Address) (*types.Transaction, error) {
	return _BentoBox.Contract.SetStrategy(&_BentoBox.TransactOpts, token, newStrategy)
}

// SetStrategy is a paid mutator transaction binding the contract method 0x72cb5d97.
//
// Solidity: function setStrategy(address token, address newStrategy) returns()
func (_BentoBox *BentoBoxTransactorSession) SetStrategy(token common.Address, newStrategy common.Address) (*types.Transaction, error) {
	return _BentoBox.Contract.SetStrategy(&_BentoBox.TransactOpts, token, newStrategy)
}

// SetStrategyTargetPercentage is a paid mutator transaction binding the contract method 0x3e2a9d4e.
//
// Solidity: function setStrategyTargetPercentage(address token, uint64 targetPercentage_) returns()
func (_BentoBox *BentoBoxTransactor) SetStrategyTargetPercentage(opts *bind.TransactOpts, token common.Address, targetPercentage_ uint64) (*types.Transaction, error) {
	return _BentoBox.contract.Transact(opts, "setStrategyTargetPercentage", token, targetPercentage_)
}

// SetStrategyTargetPercentage is a paid mutator transaction binding the contract method 0x3e2a9d4e.
//
// Solidity: function setStrategyTargetPercentage(address token, uint64 targetPercentage_) returns()
func (_BentoBox *BentoBoxSession) SetStrategyTargetPercentage(token common.Address, targetPercentage_ uint64) (*types.Transaction, error) {
	return _BentoBox.Contract.SetStrategyTargetPercentage(&_BentoBox.TransactOpts, token, targetPercentage_)
}

// SetStrategyTargetPercentage is a paid mutator transaction binding the contract method 0x3e2a9d4e.
//
// Solidity: function setStrategyTargetPercentage(address token, uint64 targetPercentage_) returns()
func (_BentoBox *BentoBoxTransactorSession) SetStrategyTargetPercentage(token common.Address, targetPercentage_ uint64) (*types.Transaction, error) {
	return _BentoBox.Contract.SetStrategyTargetPercentage(&_BentoBox.TransactOpts, token, targetPercentage_)
}

// Transfer is a paid mutator transaction binding the contract method 0xf18d03cc.
//
// Solidity: function transfer(address token, address from, address to, uint256 share) returns()
func (_BentoBox *BentoBoxTransactor) Transfer(opts *bind.TransactOpts, token common.Address, from common.Address, to common.Address, share *big.Int) (*types.Transaction, error) {
	return _BentoBox.contract.Transact(opts, "transfer", token, from, to, share)
}

// Transfer is a paid mutator transaction binding the contract method 0xf18d03cc.
//
// Solidity: function transfer(address token, address from, address to, uint256 share) returns()
func (_BentoBox *BentoBoxSession) Transfer(token common.Address, from common.Address, to common.Address, share *big.Int) (*types.Transaction, error) {
	return _BentoBox.Contract.Transfer(&_BentoBox.TransactOpts, token, from, to, share)
}

// Transfer is a paid mutator transaction binding the contract method 0xf18d03cc.
//
// Solidity: function transfer(address token, address from, address to, uint256 share) returns()
func (_BentoBox *BentoBoxTransactorSession) Transfer(token common.Address, from common.Address, to common.Address, share *big.Int) (*types.Transaction, error) {
	return _BentoBox.Contract.Transfer(&_BentoBox.TransactOpts, token, from, to, share)
}

// TransferMultiple is a paid mutator transaction binding the contract method 0x0fca8843.
//
// Solidity: function transferMultiple(address token, address from, address[] tos, uint256[] shares) returns()
func (_BentoBox *BentoBoxTransactor) TransferMultiple(opts *bind.TransactOpts, token common.Address, from common.Address, tos []common.Address, shares []*big.Int) (*types.Transaction, error) {
	return _BentoBox.contract.Transact(opts, "transferMultiple", token, from, tos, shares)
}

// TransferMultiple is a paid mutator transaction binding the contract method 0x0fca8843.
//
// Solidity: function transferMultiple(address token, address from, address[] tos, uint256[] shares) returns()
func (_BentoBox *BentoBoxSession) TransferMultiple(token common.Address, from common.Address, tos []common.Address, shares []*big.Int) (*types.Transaction, error) {
	return _BentoBox.Contract.TransferMultiple(&_BentoBox.TransactOpts, token, from, tos, shares)
}

// TransferMultiple is a paid mutator transaction binding the contract method 0x0fca8843.
//
// Solidity: function transferMultiple(address token, address from, address[] tos, uint256[] shares) returns()
func (_BentoBox *BentoBoxTransactorSession) TransferMultiple(token common.Address, from common.Address, tos []common.Address, shares []*big.Int) (*types.Transaction, error) {
	return _BentoBox.Contract.TransferMultiple(&_BentoBox.TransactOpts, token, from, tos, shares)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0x078dfbe7.
//
// Solidity: function transferOwnership(address newOwner, bool direct, bool renounce) returns()
func (_BentoBox *BentoBoxTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address, direct bool, renounce bool) (*types.Transaction, error) {
	return _BentoBox.contract.Transact(opts, "transferOwnership", newOwner, direct, renounce)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0x078dfbe7.
//
// Solidity: function transferOwnership(address newOwner, bool direct, bool renounce) returns()
func (_BentoBox *BentoBoxSession) TransferOwnership(newOwner common.Address, direct bool, renounce bool) (*types.Transaction, error) {
	return _BentoBox.Contract.TransferOwnership(&_BentoBox.TransactOpts, newOwner, direct, renounce)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0x078dfbe7.
//
// Solidity: function transferOwnership(address newOwner, bool direct, bool renounce) returns()
func (_BentoBox *BentoBoxTransactorSession) TransferOwnership(newOwner common.Address, direct bool, renounce bool) (*types.Transaction, error) {
	return _BentoBox.Contract.TransferOwnership(&_BentoBox.TransactOpts, newOwner, direct, renounce)
}

// WhitelistMasterContract is a paid mutator transaction binding the contract method 0x733a9d7c.
//
// Solidity: function whitelistMasterContract(address masterContract, bool approved) returns()
func (_BentoBox *BentoBoxTransactor) WhitelistMasterContract(opts *bind.TransactOpts, masterContract common.Address, approved bool) (*types.Transaction, error) {
	return _BentoBox.contract.Transact(opts, "whitelistMasterContract", masterContract, approved)
}

// WhitelistMasterContract is a paid mutator transaction binding the contract method 0x733a9d7c.
//
// Solidity: function whitelistMasterContract(address masterContract, bool approved) returns()
func (_BentoBox *BentoBoxSession) WhitelistMasterContract(masterContract common.Address, approved bool) (*types.Transaction, error) {
	return _BentoBox.Contract.WhitelistMasterContract(&_BentoBox.TransactOpts, masterContract, approved)
}

// WhitelistMasterContract is a paid mutator transaction binding the contract method 0x733a9d7c.
//
// Solidity: function whitelistMasterContract(address masterContract, bool approved) returns()
func (_BentoBox *BentoBoxTransactorSession) WhitelistMasterContract(masterContract common.Address, approved bool) (*types.Transaction, error) {
	return _BentoBox.Contract.WhitelistMasterContract(&_BentoBox.TransactOpts, masterContract, approved)
}

// Withdraw is a paid mutator transaction binding the contract method 0x97da6d30.
//
// Solidity: function withdraw(address token_, address from, address to, uint256 amount, uint256 share) returns(uint256 amountOut, uint256 shareOut)
func (_BentoBox *BentoBoxTransactor) Withdraw(opts *bind.TransactOpts, token_ common.Address, from common.Address, to common.Address, amount *big.Int, share *big.Int) (*types.Transaction, error) {
	return _BentoBox.contract.Transact(opts, "withdraw", token_, from, to, amount, share)
}

// Withdraw is a paid mutator transaction binding the contract method 0x97da6d30.
//
// Solidity: function withdraw(address token_, address from, address to, uint256 amount, uint256 share) returns(uint256 amountOut, uint256 shareOut)
func (_BentoBox *BentoBoxSession) Withdraw(token_ common.Address, from common.Address, to common.Address, amount *big.Int, share *big.Int) (*types.Transaction, error) {
	return _BentoBox.Contract.Withdraw(&_BentoBox.TransactOpts, token_, from, to, amount, share)
}

// Withdraw is a paid mutator transaction binding the contract method 0x97da6d30.
//
// Solidity: function withdraw(address token_, address from, address to, uint256 amount, uint256 share) returns(uint256 amountOut, uint256 shareOut)
func (_BentoBox *BentoBoxTransactorSession) Withdraw(token_ common.Address, from common.Address, to common.Address, amount *big.Int, share *big.Int) (*types.Transaction, error) {
	return _BentoBox.Contract.Withdraw(&_BentoBox.TransactOpts, token_, from, to, amount, share)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_BentoBox *BentoBoxTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BentoBox.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_BentoBox *BentoBoxSession) Receive() (*types.Transaction, error) {
	return _BentoBox.Contract.Receive(&_BentoBox.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_BentoBox *BentoBoxTransactorSession) Receive() (*types.Transaction, error) {
	return _BentoBox.Contract.Receive(&_BentoBox.TransactOpts)
}

// BentoBoxLogDeployIterator is returned from FilterLogDeploy and is used to iterate over the raw logs and unpacked data for LogDeploy events raised by the BentoBox contract.
type BentoBoxLogDeployIterator struct {
	Event *BentoBoxLogDeploy // Event containing the contract specifics and raw log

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
func (it *BentoBoxLogDeployIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BentoBoxLogDeploy)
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
		it.Event = new(BentoBoxLogDeploy)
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
func (it *BentoBoxLogDeployIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BentoBoxLogDeployIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BentoBoxLogDeploy represents a LogDeploy event raised by the BentoBox contract.
type BentoBoxLogDeploy struct {
	MasterContract common.Address
	Data           []byte
	CloneAddress   common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterLogDeploy is a free log retrieval operation binding the contract event 0xd62166f3c2149208e51788b1401cc356bf5da1fc6c7886a32e18570f57d88b3b.
//
// Solidity: event LogDeploy(address indexed masterContract, bytes data, address indexed cloneAddress)
func (_BentoBox *BentoBoxFilterer) FilterLogDeploy(opts *bind.FilterOpts, masterContract []common.Address, cloneAddress []common.Address) (*BentoBoxLogDeployIterator, error) {

	var masterContractRule []interface{}
	for _, masterContractItem := range masterContract {
		masterContractRule = append(masterContractRule, masterContractItem)
	}

	var cloneAddressRule []interface{}
	for _, cloneAddressItem := range cloneAddress {
		cloneAddressRule = append(cloneAddressRule, cloneAddressItem)
	}

	logs, sub, err := _BentoBox.contract.FilterLogs(opts, "LogDeploy", masterContractRule, cloneAddressRule)
	if err != nil {
		return nil, err
	}
	return &BentoBoxLogDeployIterator{contract: _BentoBox.contract, event: "LogDeploy", logs: logs, sub: sub}, nil
}

// WatchLogDeploy is a free log subscription operation binding the contract event 0xd62166f3c2149208e51788b1401cc356bf5da1fc6c7886a32e18570f57d88b3b.
//
// Solidity: event LogDeploy(address indexed masterContract, bytes data, address indexed cloneAddress)
func (_BentoBox *BentoBoxFilterer) WatchLogDeploy(opts *bind.WatchOpts, sink chan<- *BentoBoxLogDeploy, masterContract []common.Address, cloneAddress []common.Address) (event.Subscription, error) {

	var masterContractRule []interface{}
	for _, masterContractItem := range masterContract {
		masterContractRule = append(masterContractRule, masterContractItem)
	}

	var cloneAddressRule []interface{}
	for _, cloneAddressItem := range cloneAddress {
		cloneAddressRule = append(cloneAddressRule, cloneAddressItem)
	}

	logs, sub, err := _BentoBox.contract.WatchLogs(opts, "LogDeploy", masterContractRule, cloneAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BentoBoxLogDeploy)
				if err := _BentoBox.contract.UnpackLog(event, "LogDeploy", log); err != nil {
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

// ParseLogDeploy is a log parse operation binding the contract event 0xd62166f3c2149208e51788b1401cc356bf5da1fc6c7886a32e18570f57d88b3b.
//
// Solidity: event LogDeploy(address indexed masterContract, bytes data, address indexed cloneAddress)
func (_BentoBox *BentoBoxFilterer) ParseLogDeploy(log types.Log) (*BentoBoxLogDeploy, error) {
	event := new(BentoBoxLogDeploy)
	if err := _BentoBox.contract.UnpackLog(event, "LogDeploy", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BentoBoxLogDepositIterator is returned from FilterLogDeposit and is used to iterate over the raw logs and unpacked data for LogDeposit events raised by the BentoBox contract.
type BentoBoxLogDepositIterator struct {
	Event *BentoBoxLogDeposit // Event containing the contract specifics and raw log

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
func (it *BentoBoxLogDepositIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BentoBoxLogDeposit)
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
		it.Event = new(BentoBoxLogDeposit)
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
func (it *BentoBoxLogDepositIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BentoBoxLogDepositIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BentoBoxLogDeposit represents a LogDeposit event raised by the BentoBox contract.
type BentoBoxLogDeposit struct {
	Token  common.Address
	From   common.Address
	To     common.Address
	Amount *big.Int
	Share  *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterLogDeposit is a free log retrieval operation binding the contract event 0xb2346165e782564f17f5b7e555c21f4fd96fbc93458572bf0113ea35a958fc55.
//
// Solidity: event LogDeposit(address indexed token, address indexed from, address indexed to, uint256 amount, uint256 share)
func (_BentoBox *BentoBoxFilterer) FilterLogDeposit(opts *bind.FilterOpts, token []common.Address, from []common.Address, to []common.Address) (*BentoBoxLogDepositIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BentoBox.contract.FilterLogs(opts, "LogDeposit", tokenRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &BentoBoxLogDepositIterator{contract: _BentoBox.contract, event: "LogDeposit", logs: logs, sub: sub}, nil
}

// WatchLogDeposit is a free log subscription operation binding the contract event 0xb2346165e782564f17f5b7e555c21f4fd96fbc93458572bf0113ea35a958fc55.
//
// Solidity: event LogDeposit(address indexed token, address indexed from, address indexed to, uint256 amount, uint256 share)
func (_BentoBox *BentoBoxFilterer) WatchLogDeposit(opts *bind.WatchOpts, sink chan<- *BentoBoxLogDeposit, token []common.Address, from []common.Address, to []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BentoBox.contract.WatchLogs(opts, "LogDeposit", tokenRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BentoBoxLogDeposit)
				if err := _BentoBox.contract.UnpackLog(event, "LogDeposit", log); err != nil {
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

// ParseLogDeposit is a log parse operation binding the contract event 0xb2346165e782564f17f5b7e555c21f4fd96fbc93458572bf0113ea35a958fc55.
//
// Solidity: event LogDeposit(address indexed token, address indexed from, address indexed to, uint256 amount, uint256 share)
func (_BentoBox *BentoBoxFilterer) ParseLogDeposit(log types.Log) (*BentoBoxLogDeposit, error) {
	event := new(BentoBoxLogDeposit)
	if err := _BentoBox.contract.UnpackLog(event, "LogDeposit", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BentoBoxLogFlashLoanIterator is returned from FilterLogFlashLoan and is used to iterate over the raw logs and unpacked data for LogFlashLoan events raised by the BentoBox contract.
type BentoBoxLogFlashLoanIterator struct {
	Event *BentoBoxLogFlashLoan // Event containing the contract specifics and raw log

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
func (it *BentoBoxLogFlashLoanIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BentoBoxLogFlashLoan)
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
		it.Event = new(BentoBoxLogFlashLoan)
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
func (it *BentoBoxLogFlashLoanIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BentoBoxLogFlashLoanIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BentoBoxLogFlashLoan represents a LogFlashLoan event raised by the BentoBox contract.
type BentoBoxLogFlashLoan struct {
	Borrower  common.Address
	Token     common.Address
	Amount    *big.Int
	FeeAmount *big.Int
	Receiver  common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterLogFlashLoan is a free log retrieval operation binding the contract event 0x3be9b85936d5d30a1655ea116a17ee3d827b2cd428cc026ce5bf2ac46a223204.
//
// Solidity: event LogFlashLoan(address indexed borrower, address indexed token, uint256 amount, uint256 feeAmount, address indexed receiver)
func (_BentoBox *BentoBoxFilterer) FilterLogFlashLoan(opts *bind.FilterOpts, borrower []common.Address, token []common.Address, receiver []common.Address) (*BentoBoxLogFlashLoanIterator, error) {

	var borrowerRule []interface{}
	for _, borrowerItem := range borrower {
		borrowerRule = append(borrowerRule, borrowerItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _BentoBox.contract.FilterLogs(opts, "LogFlashLoan", borrowerRule, tokenRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &BentoBoxLogFlashLoanIterator{contract: _BentoBox.contract, event: "LogFlashLoan", logs: logs, sub: sub}, nil
}

// WatchLogFlashLoan is a free log subscription operation binding the contract event 0x3be9b85936d5d30a1655ea116a17ee3d827b2cd428cc026ce5bf2ac46a223204.
//
// Solidity: event LogFlashLoan(address indexed borrower, address indexed token, uint256 amount, uint256 feeAmount, address indexed receiver)
func (_BentoBox *BentoBoxFilterer) WatchLogFlashLoan(opts *bind.WatchOpts, sink chan<- *BentoBoxLogFlashLoan, borrower []common.Address, token []common.Address, receiver []common.Address) (event.Subscription, error) {

	var borrowerRule []interface{}
	for _, borrowerItem := range borrower {
		borrowerRule = append(borrowerRule, borrowerItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _BentoBox.contract.WatchLogs(opts, "LogFlashLoan", borrowerRule, tokenRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BentoBoxLogFlashLoan)
				if err := _BentoBox.contract.UnpackLog(event, "LogFlashLoan", log); err != nil {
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

// ParseLogFlashLoan is a log parse operation binding the contract event 0x3be9b85936d5d30a1655ea116a17ee3d827b2cd428cc026ce5bf2ac46a223204.
//
// Solidity: event LogFlashLoan(address indexed borrower, address indexed token, uint256 amount, uint256 feeAmount, address indexed receiver)
func (_BentoBox *BentoBoxFilterer) ParseLogFlashLoan(log types.Log) (*BentoBoxLogFlashLoan, error) {
	event := new(BentoBoxLogFlashLoan)
	if err := _BentoBox.contract.UnpackLog(event, "LogFlashLoan", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BentoBoxLogRegisterProtocolIterator is returned from FilterLogRegisterProtocol and is used to iterate over the raw logs and unpacked data for LogRegisterProtocol events raised by the BentoBox contract.
type BentoBoxLogRegisterProtocolIterator struct {
	Event *BentoBoxLogRegisterProtocol // Event containing the contract specifics and raw log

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
func (it *BentoBoxLogRegisterProtocolIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BentoBoxLogRegisterProtocol)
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
		it.Event = new(BentoBoxLogRegisterProtocol)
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
func (it *BentoBoxLogRegisterProtocolIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BentoBoxLogRegisterProtocolIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BentoBoxLogRegisterProtocol represents a LogRegisterProtocol event raised by the BentoBox contract.
type BentoBoxLogRegisterProtocol struct {
	Protocol common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterLogRegisterProtocol is a free log retrieval operation binding the contract event 0xdfb44ffabf0d3a8f650d3ce43eff98f6d050e7ea1a396d5794f014e7dadabacb.
//
// Solidity: event LogRegisterProtocol(address indexed protocol)
func (_BentoBox *BentoBoxFilterer) FilterLogRegisterProtocol(opts *bind.FilterOpts, protocol []common.Address) (*BentoBoxLogRegisterProtocolIterator, error) {

	var protocolRule []interface{}
	for _, protocolItem := range protocol {
		protocolRule = append(protocolRule, protocolItem)
	}

	logs, sub, err := _BentoBox.contract.FilterLogs(opts, "LogRegisterProtocol", protocolRule)
	if err != nil {
		return nil, err
	}
	return &BentoBoxLogRegisterProtocolIterator{contract: _BentoBox.contract, event: "LogRegisterProtocol", logs: logs, sub: sub}, nil
}

// WatchLogRegisterProtocol is a free log subscription operation binding the contract event 0xdfb44ffabf0d3a8f650d3ce43eff98f6d050e7ea1a396d5794f014e7dadabacb.
//
// Solidity: event LogRegisterProtocol(address indexed protocol)
func (_BentoBox *BentoBoxFilterer) WatchLogRegisterProtocol(opts *bind.WatchOpts, sink chan<- *BentoBoxLogRegisterProtocol, protocol []common.Address) (event.Subscription, error) {

	var protocolRule []interface{}
	for _, protocolItem := range protocol {
		protocolRule = append(protocolRule, protocolItem)
	}

	logs, sub, err := _BentoBox.contract.WatchLogs(opts, "LogRegisterProtocol", protocolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BentoBoxLogRegisterProtocol)
				if err := _BentoBox.contract.UnpackLog(event, "LogRegisterProtocol", log); err != nil {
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

// ParseLogRegisterProtocol is a log parse operation binding the contract event 0xdfb44ffabf0d3a8f650d3ce43eff98f6d050e7ea1a396d5794f014e7dadabacb.
//
// Solidity: event LogRegisterProtocol(address indexed protocol)
func (_BentoBox *BentoBoxFilterer) ParseLogRegisterProtocol(log types.Log) (*BentoBoxLogRegisterProtocol, error) {
	event := new(BentoBoxLogRegisterProtocol)
	if err := _BentoBox.contract.UnpackLog(event, "LogRegisterProtocol", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BentoBoxLogSetMasterContractApprovalIterator is returned from FilterLogSetMasterContractApproval and is used to iterate over the raw logs and unpacked data for LogSetMasterContractApproval events raised by the BentoBox contract.
type BentoBoxLogSetMasterContractApprovalIterator struct {
	Event *BentoBoxLogSetMasterContractApproval // Event containing the contract specifics and raw log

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
func (it *BentoBoxLogSetMasterContractApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BentoBoxLogSetMasterContractApproval)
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
		it.Event = new(BentoBoxLogSetMasterContractApproval)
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
func (it *BentoBoxLogSetMasterContractApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BentoBoxLogSetMasterContractApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BentoBoxLogSetMasterContractApproval represents a LogSetMasterContractApproval event raised by the BentoBox contract.
type BentoBoxLogSetMasterContractApproval struct {
	MasterContract common.Address
	User           common.Address
	Approved       bool
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterLogSetMasterContractApproval is a free log retrieval operation binding the contract event 0x5f6ebb64ba012a851c6f014e6cad458ddf213d1512049b31cd06365c2b059257.
//
// Solidity: event LogSetMasterContractApproval(address indexed masterContract, address indexed user, bool approved)
func (_BentoBox *BentoBoxFilterer) FilterLogSetMasterContractApproval(opts *bind.FilterOpts, masterContract []common.Address, user []common.Address) (*BentoBoxLogSetMasterContractApprovalIterator, error) {

	var masterContractRule []interface{}
	for _, masterContractItem := range masterContract {
		masterContractRule = append(masterContractRule, masterContractItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _BentoBox.contract.FilterLogs(opts, "LogSetMasterContractApproval", masterContractRule, userRule)
	if err != nil {
		return nil, err
	}
	return &BentoBoxLogSetMasterContractApprovalIterator{contract: _BentoBox.contract, event: "LogSetMasterContractApproval", logs: logs, sub: sub}, nil
}

// WatchLogSetMasterContractApproval is a free log subscription operation binding the contract event 0x5f6ebb64ba012a851c6f014e6cad458ddf213d1512049b31cd06365c2b059257.
//
// Solidity: event LogSetMasterContractApproval(address indexed masterContract, address indexed user, bool approved)
func (_BentoBox *BentoBoxFilterer) WatchLogSetMasterContractApproval(opts *bind.WatchOpts, sink chan<- *BentoBoxLogSetMasterContractApproval, masterContract []common.Address, user []common.Address) (event.Subscription, error) {

	var masterContractRule []interface{}
	for _, masterContractItem := range masterContract {
		masterContractRule = append(masterContractRule, masterContractItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _BentoBox.contract.WatchLogs(opts, "LogSetMasterContractApproval", masterContractRule, userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BentoBoxLogSetMasterContractApproval)
				if err := _BentoBox.contract.UnpackLog(event, "LogSetMasterContractApproval", log); err != nil {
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

// ParseLogSetMasterContractApproval is a log parse operation binding the contract event 0x5f6ebb64ba012a851c6f014e6cad458ddf213d1512049b31cd06365c2b059257.
//
// Solidity: event LogSetMasterContractApproval(address indexed masterContract, address indexed user, bool approved)
func (_BentoBox *BentoBoxFilterer) ParseLogSetMasterContractApproval(log types.Log) (*BentoBoxLogSetMasterContractApproval, error) {
	event := new(BentoBoxLogSetMasterContractApproval)
	if err := _BentoBox.contract.UnpackLog(event, "LogSetMasterContractApproval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BentoBoxLogStrategyDivestIterator is returned from FilterLogStrategyDivest and is used to iterate over the raw logs and unpacked data for LogStrategyDivest events raised by the BentoBox contract.
type BentoBoxLogStrategyDivestIterator struct {
	Event *BentoBoxLogStrategyDivest // Event containing the contract specifics and raw log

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
func (it *BentoBoxLogStrategyDivestIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BentoBoxLogStrategyDivest)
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
		it.Event = new(BentoBoxLogStrategyDivest)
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
func (it *BentoBoxLogStrategyDivestIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BentoBoxLogStrategyDivestIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BentoBoxLogStrategyDivest represents a LogStrategyDivest event raised by the BentoBox contract.
type BentoBoxLogStrategyDivest struct {
	Token  common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterLogStrategyDivest is a free log retrieval operation binding the contract event 0x39aa22060f8dd4d291720311feedf3b72fef47c06c66ccf5c22b502c62e7550a.
//
// Solidity: event LogStrategyDivest(address indexed token, uint256 amount)
func (_BentoBox *BentoBoxFilterer) FilterLogStrategyDivest(opts *bind.FilterOpts, token []common.Address) (*BentoBoxLogStrategyDivestIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _BentoBox.contract.FilterLogs(opts, "LogStrategyDivest", tokenRule)
	if err != nil {
		return nil, err
	}
	return &BentoBoxLogStrategyDivestIterator{contract: _BentoBox.contract, event: "LogStrategyDivest", logs: logs, sub: sub}, nil
}

// WatchLogStrategyDivest is a free log subscription operation binding the contract event 0x39aa22060f8dd4d291720311feedf3b72fef47c06c66ccf5c22b502c62e7550a.
//
// Solidity: event LogStrategyDivest(address indexed token, uint256 amount)
func (_BentoBox *BentoBoxFilterer) WatchLogStrategyDivest(opts *bind.WatchOpts, sink chan<- *BentoBoxLogStrategyDivest, token []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _BentoBox.contract.WatchLogs(opts, "LogStrategyDivest", tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BentoBoxLogStrategyDivest)
				if err := _BentoBox.contract.UnpackLog(event, "LogStrategyDivest", log); err != nil {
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

// ParseLogStrategyDivest is a log parse operation binding the contract event 0x39aa22060f8dd4d291720311feedf3b72fef47c06c66ccf5c22b502c62e7550a.
//
// Solidity: event LogStrategyDivest(address indexed token, uint256 amount)
func (_BentoBox *BentoBoxFilterer) ParseLogStrategyDivest(log types.Log) (*BentoBoxLogStrategyDivest, error) {
	event := new(BentoBoxLogStrategyDivest)
	if err := _BentoBox.contract.UnpackLog(event, "LogStrategyDivest", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BentoBoxLogStrategyInvestIterator is returned from FilterLogStrategyInvest and is used to iterate over the raw logs and unpacked data for LogStrategyInvest events raised by the BentoBox contract.
type BentoBoxLogStrategyInvestIterator struct {
	Event *BentoBoxLogStrategyInvest // Event containing the contract specifics and raw log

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
func (it *BentoBoxLogStrategyInvestIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BentoBoxLogStrategyInvest)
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
		it.Event = new(BentoBoxLogStrategyInvest)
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
func (it *BentoBoxLogStrategyInvestIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BentoBoxLogStrategyInvestIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BentoBoxLogStrategyInvest represents a LogStrategyInvest event raised by the BentoBox contract.
type BentoBoxLogStrategyInvest struct {
	Token  common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterLogStrategyInvest is a free log retrieval operation binding the contract event 0xb18e7e4f6eac147a63a3bb6beb2d9039c88698623aff3efc4febbc20b0164ee5.
//
// Solidity: event LogStrategyInvest(address indexed token, uint256 amount)
func (_BentoBox *BentoBoxFilterer) FilterLogStrategyInvest(opts *bind.FilterOpts, token []common.Address) (*BentoBoxLogStrategyInvestIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _BentoBox.contract.FilterLogs(opts, "LogStrategyInvest", tokenRule)
	if err != nil {
		return nil, err
	}
	return &BentoBoxLogStrategyInvestIterator{contract: _BentoBox.contract, event: "LogStrategyInvest", logs: logs, sub: sub}, nil
}

// WatchLogStrategyInvest is a free log subscription operation binding the contract event 0xb18e7e4f6eac147a63a3bb6beb2d9039c88698623aff3efc4febbc20b0164ee5.
//
// Solidity: event LogStrategyInvest(address indexed token, uint256 amount)
func (_BentoBox *BentoBoxFilterer) WatchLogStrategyInvest(opts *bind.WatchOpts, sink chan<- *BentoBoxLogStrategyInvest, token []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _BentoBox.contract.WatchLogs(opts, "LogStrategyInvest", tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BentoBoxLogStrategyInvest)
				if err := _BentoBox.contract.UnpackLog(event, "LogStrategyInvest", log); err != nil {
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

// ParseLogStrategyInvest is a log parse operation binding the contract event 0xb18e7e4f6eac147a63a3bb6beb2d9039c88698623aff3efc4febbc20b0164ee5.
//
// Solidity: event LogStrategyInvest(address indexed token, uint256 amount)
func (_BentoBox *BentoBoxFilterer) ParseLogStrategyInvest(log types.Log) (*BentoBoxLogStrategyInvest, error) {
	event := new(BentoBoxLogStrategyInvest)
	if err := _BentoBox.contract.UnpackLog(event, "LogStrategyInvest", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BentoBoxLogStrategyLossIterator is returned from FilterLogStrategyLoss and is used to iterate over the raw logs and unpacked data for LogStrategyLoss events raised by the BentoBox contract.
type BentoBoxLogStrategyLossIterator struct {
	Event *BentoBoxLogStrategyLoss // Event containing the contract specifics and raw log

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
func (it *BentoBoxLogStrategyLossIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BentoBoxLogStrategyLoss)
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
		it.Event = new(BentoBoxLogStrategyLoss)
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
func (it *BentoBoxLogStrategyLossIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BentoBoxLogStrategyLossIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BentoBoxLogStrategyLoss represents a LogStrategyLoss event raised by the BentoBox contract.
type BentoBoxLogStrategyLoss struct {
	Token  common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterLogStrategyLoss is a free log retrieval operation binding the contract event 0x8f1f26eb9b6aa8689dbdd519ead1999d9c8819d4738e403b2003b18197d9cf97.
//
// Solidity: event LogStrategyLoss(address indexed token, uint256 amount)
func (_BentoBox *BentoBoxFilterer) FilterLogStrategyLoss(opts *bind.FilterOpts, token []common.Address) (*BentoBoxLogStrategyLossIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _BentoBox.contract.FilterLogs(opts, "LogStrategyLoss", tokenRule)
	if err != nil {
		return nil, err
	}
	return &BentoBoxLogStrategyLossIterator{contract: _BentoBox.contract, event: "LogStrategyLoss", logs: logs, sub: sub}, nil
}

// WatchLogStrategyLoss is a free log subscription operation binding the contract event 0x8f1f26eb9b6aa8689dbdd519ead1999d9c8819d4738e403b2003b18197d9cf97.
//
// Solidity: event LogStrategyLoss(address indexed token, uint256 amount)
func (_BentoBox *BentoBoxFilterer) WatchLogStrategyLoss(opts *bind.WatchOpts, sink chan<- *BentoBoxLogStrategyLoss, token []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _BentoBox.contract.WatchLogs(opts, "LogStrategyLoss", tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BentoBoxLogStrategyLoss)
				if err := _BentoBox.contract.UnpackLog(event, "LogStrategyLoss", log); err != nil {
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

// ParseLogStrategyLoss is a log parse operation binding the contract event 0x8f1f26eb9b6aa8689dbdd519ead1999d9c8819d4738e403b2003b18197d9cf97.
//
// Solidity: event LogStrategyLoss(address indexed token, uint256 amount)
func (_BentoBox *BentoBoxFilterer) ParseLogStrategyLoss(log types.Log) (*BentoBoxLogStrategyLoss, error) {
	event := new(BentoBoxLogStrategyLoss)
	if err := _BentoBox.contract.UnpackLog(event, "LogStrategyLoss", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BentoBoxLogStrategyProfitIterator is returned from FilterLogStrategyProfit and is used to iterate over the raw logs and unpacked data for LogStrategyProfit events raised by the BentoBox contract.
type BentoBoxLogStrategyProfitIterator struct {
	Event *BentoBoxLogStrategyProfit // Event containing the contract specifics and raw log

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
func (it *BentoBoxLogStrategyProfitIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BentoBoxLogStrategyProfit)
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
		it.Event = new(BentoBoxLogStrategyProfit)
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
func (it *BentoBoxLogStrategyProfitIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BentoBoxLogStrategyProfitIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BentoBoxLogStrategyProfit represents a LogStrategyProfit event raised by the BentoBox contract.
type BentoBoxLogStrategyProfit struct {
	Token  common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterLogStrategyProfit is a free log retrieval operation binding the contract event 0x911c9f20a03edabcbcbd18dca1174cce47a91b234ced7a5a3c60ba0d5b56c5d2.
//
// Solidity: event LogStrategyProfit(address indexed token, uint256 amount)
func (_BentoBox *BentoBoxFilterer) FilterLogStrategyProfit(opts *bind.FilterOpts, token []common.Address) (*BentoBoxLogStrategyProfitIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _BentoBox.contract.FilterLogs(opts, "LogStrategyProfit", tokenRule)
	if err != nil {
		return nil, err
	}
	return &BentoBoxLogStrategyProfitIterator{contract: _BentoBox.contract, event: "LogStrategyProfit", logs: logs, sub: sub}, nil
}

// WatchLogStrategyProfit is a free log subscription operation binding the contract event 0x911c9f20a03edabcbcbd18dca1174cce47a91b234ced7a5a3c60ba0d5b56c5d2.
//
// Solidity: event LogStrategyProfit(address indexed token, uint256 amount)
func (_BentoBox *BentoBoxFilterer) WatchLogStrategyProfit(opts *bind.WatchOpts, sink chan<- *BentoBoxLogStrategyProfit, token []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _BentoBox.contract.WatchLogs(opts, "LogStrategyProfit", tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BentoBoxLogStrategyProfit)
				if err := _BentoBox.contract.UnpackLog(event, "LogStrategyProfit", log); err != nil {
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

// ParseLogStrategyProfit is a log parse operation binding the contract event 0x911c9f20a03edabcbcbd18dca1174cce47a91b234ced7a5a3c60ba0d5b56c5d2.
//
// Solidity: event LogStrategyProfit(address indexed token, uint256 amount)
func (_BentoBox *BentoBoxFilterer) ParseLogStrategyProfit(log types.Log) (*BentoBoxLogStrategyProfit, error) {
	event := new(BentoBoxLogStrategyProfit)
	if err := _BentoBox.contract.UnpackLog(event, "LogStrategyProfit", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BentoBoxLogStrategyQueuedIterator is returned from FilterLogStrategyQueued and is used to iterate over the raw logs and unpacked data for LogStrategyQueued events raised by the BentoBox contract.
type BentoBoxLogStrategyQueuedIterator struct {
	Event *BentoBoxLogStrategyQueued // Event containing the contract specifics and raw log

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
func (it *BentoBoxLogStrategyQueuedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BentoBoxLogStrategyQueued)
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
		it.Event = new(BentoBoxLogStrategyQueued)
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
func (it *BentoBoxLogStrategyQueuedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BentoBoxLogStrategyQueuedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BentoBoxLogStrategyQueued represents a LogStrategyQueued event raised by the BentoBox contract.
type BentoBoxLogStrategyQueued struct {
	Token    common.Address
	Strategy common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterLogStrategyQueued is a free log retrieval operation binding the contract event 0x6f7ccdf3f86039e5a1dcf6028bf7b4773cbf7a234716ba2e5392b12bb0f8558f.
//
// Solidity: event LogStrategyQueued(address indexed token, address indexed strategy)
func (_BentoBox *BentoBoxFilterer) FilterLogStrategyQueued(opts *bind.FilterOpts, token []common.Address, strategy []common.Address) (*BentoBoxLogStrategyQueuedIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var strategyRule []interface{}
	for _, strategyItem := range strategy {
		strategyRule = append(strategyRule, strategyItem)
	}

	logs, sub, err := _BentoBox.contract.FilterLogs(opts, "LogStrategyQueued", tokenRule, strategyRule)
	if err != nil {
		return nil, err
	}
	return &BentoBoxLogStrategyQueuedIterator{contract: _BentoBox.contract, event: "LogStrategyQueued", logs: logs, sub: sub}, nil
}

// WatchLogStrategyQueued is a free log subscription operation binding the contract event 0x6f7ccdf3f86039e5a1dcf6028bf7b4773cbf7a234716ba2e5392b12bb0f8558f.
//
// Solidity: event LogStrategyQueued(address indexed token, address indexed strategy)
func (_BentoBox *BentoBoxFilterer) WatchLogStrategyQueued(opts *bind.WatchOpts, sink chan<- *BentoBoxLogStrategyQueued, token []common.Address, strategy []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var strategyRule []interface{}
	for _, strategyItem := range strategy {
		strategyRule = append(strategyRule, strategyItem)
	}

	logs, sub, err := _BentoBox.contract.WatchLogs(opts, "LogStrategyQueued", tokenRule, strategyRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BentoBoxLogStrategyQueued)
				if err := _BentoBox.contract.UnpackLog(event, "LogStrategyQueued", log); err != nil {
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

// ParseLogStrategyQueued is a log parse operation binding the contract event 0x6f7ccdf3f86039e5a1dcf6028bf7b4773cbf7a234716ba2e5392b12bb0f8558f.
//
// Solidity: event LogStrategyQueued(address indexed token, address indexed strategy)
func (_BentoBox *BentoBoxFilterer) ParseLogStrategyQueued(log types.Log) (*BentoBoxLogStrategyQueued, error) {
	event := new(BentoBoxLogStrategyQueued)
	if err := _BentoBox.contract.UnpackLog(event, "LogStrategyQueued", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BentoBoxLogStrategySetIterator is returned from FilterLogStrategySet and is used to iterate over the raw logs and unpacked data for LogStrategySet events raised by the BentoBox contract.
type BentoBoxLogStrategySetIterator struct {
	Event *BentoBoxLogStrategySet // Event containing the contract specifics and raw log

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
func (it *BentoBoxLogStrategySetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BentoBoxLogStrategySet)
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
		it.Event = new(BentoBoxLogStrategySet)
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
func (it *BentoBoxLogStrategySetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BentoBoxLogStrategySetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BentoBoxLogStrategySet represents a LogStrategySet event raised by the BentoBox contract.
type BentoBoxLogStrategySet struct {
	Token    common.Address
	Strategy common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterLogStrategySet is a free log retrieval operation binding the contract event 0x03e6352a885adc4cc54767592939c3b1bbd65685658c3beaaba66a888120e217.
//
// Solidity: event LogStrategySet(address indexed token, address indexed strategy)
func (_BentoBox *BentoBoxFilterer) FilterLogStrategySet(opts *bind.FilterOpts, token []common.Address, strategy []common.Address) (*BentoBoxLogStrategySetIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var strategyRule []interface{}
	for _, strategyItem := range strategy {
		strategyRule = append(strategyRule, strategyItem)
	}

	logs, sub, err := _BentoBox.contract.FilterLogs(opts, "LogStrategySet", tokenRule, strategyRule)
	if err != nil {
		return nil, err
	}
	return &BentoBoxLogStrategySetIterator{contract: _BentoBox.contract, event: "LogStrategySet", logs: logs, sub: sub}, nil
}

// WatchLogStrategySet is a free log subscription operation binding the contract event 0x03e6352a885adc4cc54767592939c3b1bbd65685658c3beaaba66a888120e217.
//
// Solidity: event LogStrategySet(address indexed token, address indexed strategy)
func (_BentoBox *BentoBoxFilterer) WatchLogStrategySet(opts *bind.WatchOpts, sink chan<- *BentoBoxLogStrategySet, token []common.Address, strategy []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var strategyRule []interface{}
	for _, strategyItem := range strategy {
		strategyRule = append(strategyRule, strategyItem)
	}

	logs, sub, err := _BentoBox.contract.WatchLogs(opts, "LogStrategySet", tokenRule, strategyRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BentoBoxLogStrategySet)
				if err := _BentoBox.contract.UnpackLog(event, "LogStrategySet", log); err != nil {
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

// ParseLogStrategySet is a log parse operation binding the contract event 0x03e6352a885adc4cc54767592939c3b1bbd65685658c3beaaba66a888120e217.
//
// Solidity: event LogStrategySet(address indexed token, address indexed strategy)
func (_BentoBox *BentoBoxFilterer) ParseLogStrategySet(log types.Log) (*BentoBoxLogStrategySet, error) {
	event := new(BentoBoxLogStrategySet)
	if err := _BentoBox.contract.UnpackLog(event, "LogStrategySet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BentoBoxLogStrategyTargetPercentageIterator is returned from FilterLogStrategyTargetPercentage and is used to iterate over the raw logs and unpacked data for LogStrategyTargetPercentage events raised by the BentoBox contract.
type BentoBoxLogStrategyTargetPercentageIterator struct {
	Event *BentoBoxLogStrategyTargetPercentage // Event containing the contract specifics and raw log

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
func (it *BentoBoxLogStrategyTargetPercentageIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BentoBoxLogStrategyTargetPercentage)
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
		it.Event = new(BentoBoxLogStrategyTargetPercentage)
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
func (it *BentoBoxLogStrategyTargetPercentageIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BentoBoxLogStrategyTargetPercentageIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BentoBoxLogStrategyTargetPercentage represents a LogStrategyTargetPercentage event raised by the BentoBox contract.
type BentoBoxLogStrategyTargetPercentage struct {
	Token            common.Address
	TargetPercentage *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterLogStrategyTargetPercentage is a free log retrieval operation binding the contract event 0x7543af99b5602c06e62da0631b5308489a5ff859150105a623b6eb15e8deae0b.
//
// Solidity: event LogStrategyTargetPercentage(address indexed token, uint256 targetPercentage)
func (_BentoBox *BentoBoxFilterer) FilterLogStrategyTargetPercentage(opts *bind.FilterOpts, token []common.Address) (*BentoBoxLogStrategyTargetPercentageIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _BentoBox.contract.FilterLogs(opts, "LogStrategyTargetPercentage", tokenRule)
	if err != nil {
		return nil, err
	}
	return &BentoBoxLogStrategyTargetPercentageIterator{contract: _BentoBox.contract, event: "LogStrategyTargetPercentage", logs: logs, sub: sub}, nil
}

// WatchLogStrategyTargetPercentage is a free log subscription operation binding the contract event 0x7543af99b5602c06e62da0631b5308489a5ff859150105a623b6eb15e8deae0b.
//
// Solidity: event LogStrategyTargetPercentage(address indexed token, uint256 targetPercentage)
func (_BentoBox *BentoBoxFilterer) WatchLogStrategyTargetPercentage(opts *bind.WatchOpts, sink chan<- *BentoBoxLogStrategyTargetPercentage, token []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _BentoBox.contract.WatchLogs(opts, "LogStrategyTargetPercentage", tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BentoBoxLogStrategyTargetPercentage)
				if err := _BentoBox.contract.UnpackLog(event, "LogStrategyTargetPercentage", log); err != nil {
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

// ParseLogStrategyTargetPercentage is a log parse operation binding the contract event 0x7543af99b5602c06e62da0631b5308489a5ff859150105a623b6eb15e8deae0b.
//
// Solidity: event LogStrategyTargetPercentage(address indexed token, uint256 targetPercentage)
func (_BentoBox *BentoBoxFilterer) ParseLogStrategyTargetPercentage(log types.Log) (*BentoBoxLogStrategyTargetPercentage, error) {
	event := new(BentoBoxLogStrategyTargetPercentage)
	if err := _BentoBox.contract.UnpackLog(event, "LogStrategyTargetPercentage", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BentoBoxLogTransferIterator is returned from FilterLogTransfer and is used to iterate over the raw logs and unpacked data for LogTransfer events raised by the BentoBox contract.
type BentoBoxLogTransferIterator struct {
	Event *BentoBoxLogTransfer // Event containing the contract specifics and raw log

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
func (it *BentoBoxLogTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BentoBoxLogTransfer)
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
		it.Event = new(BentoBoxLogTransfer)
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
func (it *BentoBoxLogTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BentoBoxLogTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BentoBoxLogTransfer represents a LogTransfer event raised by the BentoBox contract.
type BentoBoxLogTransfer struct {
	Token common.Address
	From  common.Address
	To    common.Address
	Share *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterLogTransfer is a free log retrieval operation binding the contract event 0x6eabe333476233fd382224f233210cb808a7bc4c4de64f9d76628bf63c677b1a.
//
// Solidity: event LogTransfer(address indexed token, address indexed from, address indexed to, uint256 share)
func (_BentoBox *BentoBoxFilterer) FilterLogTransfer(opts *bind.FilterOpts, token []common.Address, from []common.Address, to []common.Address) (*BentoBoxLogTransferIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BentoBox.contract.FilterLogs(opts, "LogTransfer", tokenRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &BentoBoxLogTransferIterator{contract: _BentoBox.contract, event: "LogTransfer", logs: logs, sub: sub}, nil
}

// WatchLogTransfer is a free log subscription operation binding the contract event 0x6eabe333476233fd382224f233210cb808a7bc4c4de64f9d76628bf63c677b1a.
//
// Solidity: event LogTransfer(address indexed token, address indexed from, address indexed to, uint256 share)
func (_BentoBox *BentoBoxFilterer) WatchLogTransfer(opts *bind.WatchOpts, sink chan<- *BentoBoxLogTransfer, token []common.Address, from []common.Address, to []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BentoBox.contract.WatchLogs(opts, "LogTransfer", tokenRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BentoBoxLogTransfer)
				if err := _BentoBox.contract.UnpackLog(event, "LogTransfer", log); err != nil {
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

// ParseLogTransfer is a log parse operation binding the contract event 0x6eabe333476233fd382224f233210cb808a7bc4c4de64f9d76628bf63c677b1a.
//
// Solidity: event LogTransfer(address indexed token, address indexed from, address indexed to, uint256 share)
func (_BentoBox *BentoBoxFilterer) ParseLogTransfer(log types.Log) (*BentoBoxLogTransfer, error) {
	event := new(BentoBoxLogTransfer)
	if err := _BentoBox.contract.UnpackLog(event, "LogTransfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BentoBoxLogWhiteListMasterContractIterator is returned from FilterLogWhiteListMasterContract and is used to iterate over the raw logs and unpacked data for LogWhiteListMasterContract events raised by the BentoBox contract.
type BentoBoxLogWhiteListMasterContractIterator struct {
	Event *BentoBoxLogWhiteListMasterContract // Event containing the contract specifics and raw log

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
func (it *BentoBoxLogWhiteListMasterContractIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BentoBoxLogWhiteListMasterContract)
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
		it.Event = new(BentoBoxLogWhiteListMasterContract)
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
func (it *BentoBoxLogWhiteListMasterContractIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BentoBoxLogWhiteListMasterContractIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BentoBoxLogWhiteListMasterContract represents a LogWhiteListMasterContract event raised by the BentoBox contract.
type BentoBoxLogWhiteListMasterContract struct {
	MasterContract common.Address
	Approved       bool
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterLogWhiteListMasterContract is a free log retrieval operation binding the contract event 0x31a1e0eac44b54ac6c2a2efa87e92c83405ffcf33fceef02a7bca695130e2600.
//
// Solidity: event LogWhiteListMasterContract(address indexed masterContract, bool approved)
func (_BentoBox *BentoBoxFilterer) FilterLogWhiteListMasterContract(opts *bind.FilterOpts, masterContract []common.Address) (*BentoBoxLogWhiteListMasterContractIterator, error) {

	var masterContractRule []interface{}
	for _, masterContractItem := range masterContract {
		masterContractRule = append(masterContractRule, masterContractItem)
	}

	logs, sub, err := _BentoBox.contract.FilterLogs(opts, "LogWhiteListMasterContract", masterContractRule)
	if err != nil {
		return nil, err
	}
	return &BentoBoxLogWhiteListMasterContractIterator{contract: _BentoBox.contract, event: "LogWhiteListMasterContract", logs: logs, sub: sub}, nil
}

// WatchLogWhiteListMasterContract is a free log subscription operation binding the contract event 0x31a1e0eac44b54ac6c2a2efa87e92c83405ffcf33fceef02a7bca695130e2600.
//
// Solidity: event LogWhiteListMasterContract(address indexed masterContract, bool approved)
func (_BentoBox *BentoBoxFilterer) WatchLogWhiteListMasterContract(opts *bind.WatchOpts, sink chan<- *BentoBoxLogWhiteListMasterContract, masterContract []common.Address) (event.Subscription, error) {

	var masterContractRule []interface{}
	for _, masterContractItem := range masterContract {
		masterContractRule = append(masterContractRule, masterContractItem)
	}

	logs, sub, err := _BentoBox.contract.WatchLogs(opts, "LogWhiteListMasterContract", masterContractRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BentoBoxLogWhiteListMasterContract)
				if err := _BentoBox.contract.UnpackLog(event, "LogWhiteListMasterContract", log); err != nil {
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

// ParseLogWhiteListMasterContract is a log parse operation binding the contract event 0x31a1e0eac44b54ac6c2a2efa87e92c83405ffcf33fceef02a7bca695130e2600.
//
// Solidity: event LogWhiteListMasterContract(address indexed masterContract, bool approved)
func (_BentoBox *BentoBoxFilterer) ParseLogWhiteListMasterContract(log types.Log) (*BentoBoxLogWhiteListMasterContract, error) {
	event := new(BentoBoxLogWhiteListMasterContract)
	if err := _BentoBox.contract.UnpackLog(event, "LogWhiteListMasterContract", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BentoBoxLogWithdrawIterator is returned from FilterLogWithdraw and is used to iterate over the raw logs and unpacked data for LogWithdraw events raised by the BentoBox contract.
type BentoBoxLogWithdrawIterator struct {
	Event *BentoBoxLogWithdraw // Event containing the contract specifics and raw log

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
func (it *BentoBoxLogWithdrawIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BentoBoxLogWithdraw)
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
		it.Event = new(BentoBoxLogWithdraw)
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
func (it *BentoBoxLogWithdrawIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BentoBoxLogWithdrawIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BentoBoxLogWithdraw represents a LogWithdraw event raised by the BentoBox contract.
type BentoBoxLogWithdraw struct {
	Token  common.Address
	From   common.Address
	To     common.Address
	Amount *big.Int
	Share  *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterLogWithdraw is a free log retrieval operation binding the contract event 0xad9ab9ee6953d4d177f4a03b3a3ac3178ffcb9816319f348060194aa76b14486.
//
// Solidity: event LogWithdraw(address indexed token, address indexed from, address indexed to, uint256 amount, uint256 share)
func (_BentoBox *BentoBoxFilterer) FilterLogWithdraw(opts *bind.FilterOpts, token []common.Address, from []common.Address, to []common.Address) (*BentoBoxLogWithdrawIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BentoBox.contract.FilterLogs(opts, "LogWithdraw", tokenRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &BentoBoxLogWithdrawIterator{contract: _BentoBox.contract, event: "LogWithdraw", logs: logs, sub: sub}, nil
}

// WatchLogWithdraw is a free log subscription operation binding the contract event 0xad9ab9ee6953d4d177f4a03b3a3ac3178ffcb9816319f348060194aa76b14486.
//
// Solidity: event LogWithdraw(address indexed token, address indexed from, address indexed to, uint256 amount, uint256 share)
func (_BentoBox *BentoBoxFilterer) WatchLogWithdraw(opts *bind.WatchOpts, sink chan<- *BentoBoxLogWithdraw, token []common.Address, from []common.Address, to []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BentoBox.contract.WatchLogs(opts, "LogWithdraw", tokenRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BentoBoxLogWithdraw)
				if err := _BentoBox.contract.UnpackLog(event, "LogWithdraw", log); err != nil {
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

// ParseLogWithdraw is a log parse operation binding the contract event 0xad9ab9ee6953d4d177f4a03b3a3ac3178ffcb9816319f348060194aa76b14486.
//
// Solidity: event LogWithdraw(address indexed token, address indexed from, address indexed to, uint256 amount, uint256 share)
func (_BentoBox *BentoBoxFilterer) ParseLogWithdraw(log types.Log) (*BentoBoxLogWithdraw, error) {
	event := new(BentoBoxLogWithdraw)
	if err := _BentoBox.contract.UnpackLog(event, "LogWithdraw", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BentoBoxOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the BentoBox contract.
type BentoBoxOwnershipTransferredIterator struct {
	Event *BentoBoxOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *BentoBoxOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BentoBoxOwnershipTransferred)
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
		it.Event = new(BentoBoxOwnershipTransferred)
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
func (it *BentoBoxOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BentoBoxOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BentoBoxOwnershipTransferred represents a OwnershipTransferred event raised by the BentoBox contract.
type BentoBoxOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_BentoBox *BentoBoxFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*BentoBoxOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _BentoBox.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &BentoBoxOwnershipTransferredIterator{contract: _BentoBox.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_BentoBox *BentoBoxFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *BentoBoxOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _BentoBox.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BentoBoxOwnershipTransferred)
				if err := _BentoBox.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_BentoBox *BentoBoxFilterer) ParseOwnershipTransferred(log types.Log) (*BentoBoxOwnershipTransferred, error) {
	event := new(BentoBoxOwnershipTransferred)
	if err := _BentoBox.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
