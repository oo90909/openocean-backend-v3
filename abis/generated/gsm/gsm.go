// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package gsm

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

// GsmMetaData contains all meta data concerning the Gsm contract.
var GsmMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"ghoToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"underlyingAsset\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"priceStrategy\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"burner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"ghoOutstanding\",\"type\":\"uint256\"}],\"name\":\"BurnAfterSeize\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"originator\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"underlyingAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"ghoAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"name\":\"BuyAsset\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldExposureCap\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newExposureCap\",\"type\":\"uint256\"}],\"name\":\"ExposureCapUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldFeeStrategy\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newFeeStrategy\",\"type\":\"address\"}],\"name\":\"FeeStrategyUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"ghoTreasury\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"FeesDistributedToTreasury\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldGhoTreasury\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newGhoTreasury\",\"type\":\"address\"}],\"name\":\"GhoTreasuryUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"seizer\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"underlyingAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"ghoOutstanding\",\"type\":\"uint256\"}],\"name\":\"Seized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"originator\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"underlyingAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"ghoAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"name\":\"SellAsset\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"freezer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"enabled\",\"type\":\"bool\"}],\"name\":\"SwapFreeze\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenRescued\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountRescued\",\"type\":\"uint256\"}],\"name\":\"TokensRescued\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"BUY_ASSET_WITH_SIG_TYPEHASH\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"CONFIGURATOR_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"GHO_TOKEN\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"GSM_REVISION\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"LIQUIDATOR_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PRICE_STRATEGY\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"SELL_ASSET_WITH_SIG_TYPEHASH\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"SWAP_FREEZER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"TOKEN_RESCUER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"UNDERLYING_ASSET\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"burnAfterSeize\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"minAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"buyAsset\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"originator\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"minAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"}],\"name\":\"buyAssetWithSig\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"canSwap\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"distributeFeesToTreasury\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAccruedFees\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"maxGhoAmount\",\"type\":\"uint256\"}],\"name\":\"getAssetAmountForBuyAsset\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"minGhoAmount\",\"type\":\"uint256\"}],\"name\":\"getAssetAmountForSellAsset\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAvailableLiquidity\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAvailableUnderlyingExposure\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getExposureCap\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFeeStrategy\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"minAssetAmount\",\"type\":\"uint256\"}],\"name\":\"getGhoAmountForBuyAsset\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"maxAssetAmount\",\"type\":\"uint256\"}],\"name\":\"getGhoAmountForSellAsset\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getGhoTreasury\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getIsFrozen\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getIsSeized\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"ghoTreasury\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"exposureCap\",\"type\":\"uint128\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"rescueTokens\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"seize\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"maxAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"sellAsset\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"originator\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"maxAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"}],\"name\":\"sellAssetWithSig\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"enable\",\"type\":\"bool\"}],\"name\":\"setSwapFreeze\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint128\",\"name\":\"exposureCap\",\"type\":\"uint128\"}],\"name\":\"updateExposureCap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"feeStrategy\",\"type\":\"address\"}],\"name\":\"updateFeeStrategy\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newGhoTreasury\",\"type\":\"address\"}],\"name\":\"updateGhoTreasury\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// GsmABI is the input ABI used to generate the binding from.
// Deprecated: Use GsmMetaData.ABI instead.
var GsmABI = GsmMetaData.ABI

// Gsm is an auto generated Go binding around an Ethereum contract.
type Gsm struct {
	GsmCaller     // Read-only binding to the contract
	GsmTransactor // Write-only binding to the contract
	GsmFilterer   // Log filterer for contract events
}

// GsmCaller is an auto generated read-only Go binding around an Ethereum contract.
type GsmCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// GsmTransactor is an auto generated write-only Go binding around an Ethereum contract.
type GsmTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// GsmFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type GsmFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// GsmSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type GsmSession struct {
	Contract     *Gsm              // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// GsmCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type GsmCallerSession struct {
	Contract *GsmCaller    // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// GsmTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type GsmTransactorSession struct {
	Contract     *GsmTransactor    // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// GsmRaw is an auto generated low-level Go binding around an Ethereum contract.
type GsmRaw struct {
	Contract *Gsm // Generic contract binding to access the raw methods on
}

// GsmCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type GsmCallerRaw struct {
	Contract *GsmCaller // Generic read-only contract binding to access the raw methods on
}

// GsmTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type GsmTransactorRaw struct {
	Contract *GsmTransactor // Generic write-only contract binding to access the raw methods on
}

// NewGsm creates a new instance of Gsm, bound to a specific deployed contract.
func NewGsm(address common.Address, backend bind.ContractBackend) (*Gsm, error) {
	contract, err := bindGsm(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Gsm{GsmCaller: GsmCaller{contract: contract}, GsmTransactor: GsmTransactor{contract: contract}, GsmFilterer: GsmFilterer{contract: contract}}, nil
}

// NewGsmCaller creates a new read-only instance of Gsm, bound to a specific deployed contract.
func NewGsmCaller(address common.Address, caller bind.ContractCaller) (*GsmCaller, error) {
	contract, err := bindGsm(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &GsmCaller{contract: contract}, nil
}

// NewGsmTransactor creates a new write-only instance of Gsm, bound to a specific deployed contract.
func NewGsmTransactor(address common.Address, transactor bind.ContractTransactor) (*GsmTransactor, error) {
	contract, err := bindGsm(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &GsmTransactor{contract: contract}, nil
}

// NewGsmFilterer creates a new log filterer instance of Gsm, bound to a specific deployed contract.
func NewGsmFilterer(address common.Address, filterer bind.ContractFilterer) (*GsmFilterer, error) {
	contract, err := bindGsm(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &GsmFilterer{contract: contract}, nil
}

// bindGsm binds a generic wrapper to an already deployed contract.
func bindGsm(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := GsmMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Gsm *GsmRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Gsm.Contract.GsmCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Gsm *GsmRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Gsm.Contract.GsmTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Gsm *GsmRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Gsm.Contract.GsmTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Gsm *GsmCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Gsm.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Gsm *GsmTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Gsm.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Gsm *GsmTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Gsm.Contract.contract.Transact(opts, method, params...)
}

// BUYASSETWITHSIGTYPEHASH is a free data retrieval call binding the contract method 0x8a96e304.
//
// Solidity: function BUY_ASSET_WITH_SIG_TYPEHASH() view returns(bytes32)
func (_Gsm *GsmCaller) BUYASSETWITHSIGTYPEHASH(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "BUY_ASSET_WITH_SIG_TYPEHASH")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// BUYASSETWITHSIGTYPEHASH is a free data retrieval call binding the contract method 0x8a96e304.
//
// Solidity: function BUY_ASSET_WITH_SIG_TYPEHASH() view returns(bytes32)
func (_Gsm *GsmSession) BUYASSETWITHSIGTYPEHASH() ([32]byte, error) {
	return _Gsm.Contract.BUYASSETWITHSIGTYPEHASH(&_Gsm.CallOpts)
}

// BUYASSETWITHSIGTYPEHASH is a free data retrieval call binding the contract method 0x8a96e304.
//
// Solidity: function BUY_ASSET_WITH_SIG_TYPEHASH() view returns(bytes32)
func (_Gsm *GsmCallerSession) BUYASSETWITHSIGTYPEHASH() ([32]byte, error) {
	return _Gsm.Contract.BUYASSETWITHSIGTYPEHASH(&_Gsm.CallOpts)
}

// CONFIGURATORROLE is a free data retrieval call binding the contract method 0xd853015e.
//
// Solidity: function CONFIGURATOR_ROLE() view returns(bytes32)
func (_Gsm *GsmCaller) CONFIGURATORROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "CONFIGURATOR_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// CONFIGURATORROLE is a free data retrieval call binding the contract method 0xd853015e.
//
// Solidity: function CONFIGURATOR_ROLE() view returns(bytes32)
func (_Gsm *GsmSession) CONFIGURATORROLE() ([32]byte, error) {
	return _Gsm.Contract.CONFIGURATORROLE(&_Gsm.CallOpts)
}

// CONFIGURATORROLE is a free data retrieval call binding the contract method 0xd853015e.
//
// Solidity: function CONFIGURATOR_ROLE() view returns(bytes32)
func (_Gsm *GsmCallerSession) CONFIGURATORROLE() ([32]byte, error) {
	return _Gsm.Contract.CONFIGURATORROLE(&_Gsm.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Gsm *GsmCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Gsm *GsmSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _Gsm.Contract.DEFAULTADMINROLE(&_Gsm.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Gsm *GsmCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _Gsm.Contract.DEFAULTADMINROLE(&_Gsm.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_Gsm *GsmCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_Gsm *GsmSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _Gsm.Contract.DOMAINSEPARATOR(&_Gsm.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_Gsm *GsmCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _Gsm.Contract.DOMAINSEPARATOR(&_Gsm.CallOpts)
}

// GHOTOKEN is a free data retrieval call binding the contract method 0xb1c660f7.
//
// Solidity: function GHO_TOKEN() view returns(address)
func (_Gsm *GsmCaller) GHOTOKEN(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "GHO_TOKEN")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GHOTOKEN is a free data retrieval call binding the contract method 0xb1c660f7.
//
// Solidity: function GHO_TOKEN() view returns(address)
func (_Gsm *GsmSession) GHOTOKEN() (common.Address, error) {
	return _Gsm.Contract.GHOTOKEN(&_Gsm.CallOpts)
}

// GHOTOKEN is a free data retrieval call binding the contract method 0xb1c660f7.
//
// Solidity: function GHO_TOKEN() view returns(address)
func (_Gsm *GsmCallerSession) GHOTOKEN() (common.Address, error) {
	return _Gsm.Contract.GHOTOKEN(&_Gsm.CallOpts)
}

// GSMREVISION is a free data retrieval call binding the contract method 0x78cf12b2.
//
// Solidity: function GSM_REVISION() pure returns(uint256)
func (_Gsm *GsmCaller) GSMREVISION(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "GSM_REVISION")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GSMREVISION is a free data retrieval call binding the contract method 0x78cf12b2.
//
// Solidity: function GSM_REVISION() pure returns(uint256)
func (_Gsm *GsmSession) GSMREVISION() (*big.Int, error) {
	return _Gsm.Contract.GSMREVISION(&_Gsm.CallOpts)
}

// GSMREVISION is a free data retrieval call binding the contract method 0x78cf12b2.
//
// Solidity: function GSM_REVISION() pure returns(uint256)
func (_Gsm *GsmCallerSession) GSMREVISION() (*big.Int, error) {
	return _Gsm.Contract.GSMREVISION(&_Gsm.CallOpts)
}

// LIQUIDATORROLE is a free data retrieval call binding the contract method 0x16d8887a.
//
// Solidity: function LIQUIDATOR_ROLE() view returns(bytes32)
func (_Gsm *GsmCaller) LIQUIDATORROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "LIQUIDATOR_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// LIQUIDATORROLE is a free data retrieval call binding the contract method 0x16d8887a.
//
// Solidity: function LIQUIDATOR_ROLE() view returns(bytes32)
func (_Gsm *GsmSession) LIQUIDATORROLE() ([32]byte, error) {
	return _Gsm.Contract.LIQUIDATORROLE(&_Gsm.CallOpts)
}

// LIQUIDATORROLE is a free data retrieval call binding the contract method 0x16d8887a.
//
// Solidity: function LIQUIDATOR_ROLE() view returns(bytes32)
func (_Gsm *GsmCallerSession) LIQUIDATORROLE() ([32]byte, error) {
	return _Gsm.Contract.LIQUIDATORROLE(&_Gsm.CallOpts)
}

// PRICESTRATEGY is a free data retrieval call binding the contract method 0xab16b58a.
//
// Solidity: function PRICE_STRATEGY() view returns(address)
func (_Gsm *GsmCaller) PRICESTRATEGY(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "PRICE_STRATEGY")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PRICESTRATEGY is a free data retrieval call binding the contract method 0xab16b58a.
//
// Solidity: function PRICE_STRATEGY() view returns(address)
func (_Gsm *GsmSession) PRICESTRATEGY() (common.Address, error) {
	return _Gsm.Contract.PRICESTRATEGY(&_Gsm.CallOpts)
}

// PRICESTRATEGY is a free data retrieval call binding the contract method 0xab16b58a.
//
// Solidity: function PRICE_STRATEGY() view returns(address)
func (_Gsm *GsmCallerSession) PRICESTRATEGY() (common.Address, error) {
	return _Gsm.Contract.PRICESTRATEGY(&_Gsm.CallOpts)
}

// SELLASSETWITHSIGTYPEHASH is a free data retrieval call binding the contract method 0x6400a4af.
//
// Solidity: function SELL_ASSET_WITH_SIG_TYPEHASH() view returns(bytes32)
func (_Gsm *GsmCaller) SELLASSETWITHSIGTYPEHASH(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "SELL_ASSET_WITH_SIG_TYPEHASH")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// SELLASSETWITHSIGTYPEHASH is a free data retrieval call binding the contract method 0x6400a4af.
//
// Solidity: function SELL_ASSET_WITH_SIG_TYPEHASH() view returns(bytes32)
func (_Gsm *GsmSession) SELLASSETWITHSIGTYPEHASH() ([32]byte, error) {
	return _Gsm.Contract.SELLASSETWITHSIGTYPEHASH(&_Gsm.CallOpts)
}

// SELLASSETWITHSIGTYPEHASH is a free data retrieval call binding the contract method 0x6400a4af.
//
// Solidity: function SELL_ASSET_WITH_SIG_TYPEHASH() view returns(bytes32)
func (_Gsm *GsmCallerSession) SELLASSETWITHSIGTYPEHASH() ([32]byte, error) {
	return _Gsm.Contract.SELLASSETWITHSIGTYPEHASH(&_Gsm.CallOpts)
}

// SWAPFREEZERROLE is a free data retrieval call binding the contract method 0x353f03bd.
//
// Solidity: function SWAP_FREEZER_ROLE() view returns(bytes32)
func (_Gsm *GsmCaller) SWAPFREEZERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "SWAP_FREEZER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// SWAPFREEZERROLE is a free data retrieval call binding the contract method 0x353f03bd.
//
// Solidity: function SWAP_FREEZER_ROLE() view returns(bytes32)
func (_Gsm *GsmSession) SWAPFREEZERROLE() ([32]byte, error) {
	return _Gsm.Contract.SWAPFREEZERROLE(&_Gsm.CallOpts)
}

// SWAPFREEZERROLE is a free data retrieval call binding the contract method 0x353f03bd.
//
// Solidity: function SWAP_FREEZER_ROLE() view returns(bytes32)
func (_Gsm *GsmCallerSession) SWAPFREEZERROLE() ([32]byte, error) {
	return _Gsm.Contract.SWAPFREEZERROLE(&_Gsm.CallOpts)
}

// TOKENRESCUERROLE is a free data retrieval call binding the contract method 0x8bcd9797.
//
// Solidity: function TOKEN_RESCUER_ROLE() view returns(bytes32)
func (_Gsm *GsmCaller) TOKENRESCUERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "TOKEN_RESCUER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// TOKENRESCUERROLE is a free data retrieval call binding the contract method 0x8bcd9797.
//
// Solidity: function TOKEN_RESCUER_ROLE() view returns(bytes32)
func (_Gsm *GsmSession) TOKENRESCUERROLE() ([32]byte, error) {
	return _Gsm.Contract.TOKENRESCUERROLE(&_Gsm.CallOpts)
}

// TOKENRESCUERROLE is a free data retrieval call binding the contract method 0x8bcd9797.
//
// Solidity: function TOKEN_RESCUER_ROLE() view returns(bytes32)
func (_Gsm *GsmCallerSession) TOKENRESCUERROLE() ([32]byte, error) {
	return _Gsm.Contract.TOKENRESCUERROLE(&_Gsm.CallOpts)
}

// UNDERLYINGASSET is a free data retrieval call binding the contract method 0xe6025393.
//
// Solidity: function UNDERLYING_ASSET() view returns(address)
func (_Gsm *GsmCaller) UNDERLYINGASSET(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "UNDERLYING_ASSET")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// UNDERLYINGASSET is a free data retrieval call binding the contract method 0xe6025393.
//
// Solidity: function UNDERLYING_ASSET() view returns(address)
func (_Gsm *GsmSession) UNDERLYINGASSET() (common.Address, error) {
	return _Gsm.Contract.UNDERLYINGASSET(&_Gsm.CallOpts)
}

// UNDERLYINGASSET is a free data retrieval call binding the contract method 0xe6025393.
//
// Solidity: function UNDERLYING_ASSET() view returns(address)
func (_Gsm *GsmCallerSession) UNDERLYINGASSET() (common.Address, error) {
	return _Gsm.Contract.UNDERLYINGASSET(&_Gsm.CallOpts)
}

// CanSwap is a free data retrieval call binding the contract method 0x10ce0516.
//
// Solidity: function canSwap() view returns(bool)
func (_Gsm *GsmCaller) CanSwap(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "canSwap")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// CanSwap is a free data retrieval call binding the contract method 0x10ce0516.
//
// Solidity: function canSwap() view returns(bool)
func (_Gsm *GsmSession) CanSwap() (bool, error) {
	return _Gsm.Contract.CanSwap(&_Gsm.CallOpts)
}

// CanSwap is a free data retrieval call binding the contract method 0x10ce0516.
//
// Solidity: function canSwap() view returns(bool)
func (_Gsm *GsmCallerSession) CanSwap() (bool, error) {
	return _Gsm.Contract.CanSwap(&_Gsm.CallOpts)
}

// GetAccruedFees is a free data retrieval call binding the contract method 0x1f3da150.
//
// Solidity: function getAccruedFees() view returns(uint256)
func (_Gsm *GsmCaller) GetAccruedFees(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "getAccruedFees")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAccruedFees is a free data retrieval call binding the contract method 0x1f3da150.
//
// Solidity: function getAccruedFees() view returns(uint256)
func (_Gsm *GsmSession) GetAccruedFees() (*big.Int, error) {
	return _Gsm.Contract.GetAccruedFees(&_Gsm.CallOpts)
}

// GetAccruedFees is a free data retrieval call binding the contract method 0x1f3da150.
//
// Solidity: function getAccruedFees() view returns(uint256)
func (_Gsm *GsmCallerSession) GetAccruedFees() (*big.Int, error) {
	return _Gsm.Contract.GetAccruedFees(&_Gsm.CallOpts)
}

// GetAssetAmountForBuyAsset is a free data retrieval call binding the contract method 0xaa278b03.
//
// Solidity: function getAssetAmountForBuyAsset(uint256 maxGhoAmount) view returns(uint256, uint256, uint256, uint256)
func (_Gsm *GsmCaller) GetAssetAmountForBuyAsset(opts *bind.CallOpts, maxGhoAmount *big.Int) (*big.Int, *big.Int, *big.Int, *big.Int, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "getAssetAmountForBuyAsset", maxGhoAmount)

	if err != nil {
		return *new(*big.Int), *new(*big.Int), *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	out2 := *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	out3 := *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return out0, out1, out2, out3, err

}

// GetAssetAmountForBuyAsset is a free data retrieval call binding the contract method 0xaa278b03.
//
// Solidity: function getAssetAmountForBuyAsset(uint256 maxGhoAmount) view returns(uint256, uint256, uint256, uint256)
func (_Gsm *GsmSession) GetAssetAmountForBuyAsset(maxGhoAmount *big.Int) (*big.Int, *big.Int, *big.Int, *big.Int, error) {
	return _Gsm.Contract.GetAssetAmountForBuyAsset(&_Gsm.CallOpts, maxGhoAmount)
}

// GetAssetAmountForBuyAsset is a free data retrieval call binding the contract method 0xaa278b03.
//
// Solidity: function getAssetAmountForBuyAsset(uint256 maxGhoAmount) view returns(uint256, uint256, uint256, uint256)
func (_Gsm *GsmCallerSession) GetAssetAmountForBuyAsset(maxGhoAmount *big.Int) (*big.Int, *big.Int, *big.Int, *big.Int, error) {
	return _Gsm.Contract.GetAssetAmountForBuyAsset(&_Gsm.CallOpts, maxGhoAmount)
}

// GetAssetAmountForSellAsset is a free data retrieval call binding the contract method 0xa9c3ebda.
//
// Solidity: function getAssetAmountForSellAsset(uint256 minGhoAmount) view returns(uint256, uint256, uint256, uint256)
func (_Gsm *GsmCaller) GetAssetAmountForSellAsset(opts *bind.CallOpts, minGhoAmount *big.Int) (*big.Int, *big.Int, *big.Int, *big.Int, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "getAssetAmountForSellAsset", minGhoAmount)

	if err != nil {
		return *new(*big.Int), *new(*big.Int), *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	out2 := *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	out3 := *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return out0, out1, out2, out3, err

}

// GetAssetAmountForSellAsset is a free data retrieval call binding the contract method 0xa9c3ebda.
//
// Solidity: function getAssetAmountForSellAsset(uint256 minGhoAmount) view returns(uint256, uint256, uint256, uint256)
func (_Gsm *GsmSession) GetAssetAmountForSellAsset(minGhoAmount *big.Int) (*big.Int, *big.Int, *big.Int, *big.Int, error) {
	return _Gsm.Contract.GetAssetAmountForSellAsset(&_Gsm.CallOpts, minGhoAmount)
}

// GetAssetAmountForSellAsset is a free data retrieval call binding the contract method 0xa9c3ebda.
//
// Solidity: function getAssetAmountForSellAsset(uint256 minGhoAmount) view returns(uint256, uint256, uint256, uint256)
func (_Gsm *GsmCallerSession) GetAssetAmountForSellAsset(minGhoAmount *big.Int) (*big.Int, *big.Int, *big.Int, *big.Int, error) {
	return _Gsm.Contract.GetAssetAmountForSellAsset(&_Gsm.CallOpts, minGhoAmount)
}

// GetAvailableLiquidity is a free data retrieval call binding the contract method 0x9b745aec.
//
// Solidity: function getAvailableLiquidity() view returns(uint256)
func (_Gsm *GsmCaller) GetAvailableLiquidity(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "getAvailableLiquidity")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAvailableLiquidity is a free data retrieval call binding the contract method 0x9b745aec.
//
// Solidity: function getAvailableLiquidity() view returns(uint256)
func (_Gsm *GsmSession) GetAvailableLiquidity() (*big.Int, error) {
	return _Gsm.Contract.GetAvailableLiquidity(&_Gsm.CallOpts)
}

// GetAvailableLiquidity is a free data retrieval call binding the contract method 0x9b745aec.
//
// Solidity: function getAvailableLiquidity() view returns(uint256)
func (_Gsm *GsmCallerSession) GetAvailableLiquidity() (*big.Int, error) {
	return _Gsm.Contract.GetAvailableLiquidity(&_Gsm.CallOpts)
}

// GetAvailableUnderlyingExposure is a free data retrieval call binding the contract method 0x110934d6.
//
// Solidity: function getAvailableUnderlyingExposure() view returns(uint256)
func (_Gsm *GsmCaller) GetAvailableUnderlyingExposure(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "getAvailableUnderlyingExposure")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAvailableUnderlyingExposure is a free data retrieval call binding the contract method 0x110934d6.
//
// Solidity: function getAvailableUnderlyingExposure() view returns(uint256)
func (_Gsm *GsmSession) GetAvailableUnderlyingExposure() (*big.Int, error) {
	return _Gsm.Contract.GetAvailableUnderlyingExposure(&_Gsm.CallOpts)
}

// GetAvailableUnderlyingExposure is a free data retrieval call binding the contract method 0x110934d6.
//
// Solidity: function getAvailableUnderlyingExposure() view returns(uint256)
func (_Gsm *GsmCallerSession) GetAvailableUnderlyingExposure() (*big.Int, error) {
	return _Gsm.Contract.GetAvailableUnderlyingExposure(&_Gsm.CallOpts)
}

// GetExposureCap is a free data retrieval call binding the contract method 0x8fa46890.
//
// Solidity: function getExposureCap() view returns(uint128)
func (_Gsm *GsmCaller) GetExposureCap(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "getExposureCap")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetExposureCap is a free data retrieval call binding the contract method 0x8fa46890.
//
// Solidity: function getExposureCap() view returns(uint128)
func (_Gsm *GsmSession) GetExposureCap() (*big.Int, error) {
	return _Gsm.Contract.GetExposureCap(&_Gsm.CallOpts)
}

// GetExposureCap is a free data retrieval call binding the contract method 0x8fa46890.
//
// Solidity: function getExposureCap() view returns(uint128)
func (_Gsm *GsmCallerSession) GetExposureCap() (*big.Int, error) {
	return _Gsm.Contract.GetExposureCap(&_Gsm.CallOpts)
}

// GetFeeStrategy is a free data retrieval call binding the contract method 0x4101d9f4.
//
// Solidity: function getFeeStrategy() view returns(address)
func (_Gsm *GsmCaller) GetFeeStrategy(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "getFeeStrategy")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetFeeStrategy is a free data retrieval call binding the contract method 0x4101d9f4.
//
// Solidity: function getFeeStrategy() view returns(address)
func (_Gsm *GsmSession) GetFeeStrategy() (common.Address, error) {
	return _Gsm.Contract.GetFeeStrategy(&_Gsm.CallOpts)
}

// GetFeeStrategy is a free data retrieval call binding the contract method 0x4101d9f4.
//
// Solidity: function getFeeStrategy() view returns(address)
func (_Gsm *GsmCallerSession) GetFeeStrategy() (common.Address, error) {
	return _Gsm.Contract.GetFeeStrategy(&_Gsm.CallOpts)
}

// GetGhoAmountForBuyAsset is a free data retrieval call binding the contract method 0xcea46213.
//
// Solidity: function getGhoAmountForBuyAsset(uint256 minAssetAmount) view returns(uint256, uint256, uint256, uint256)
func (_Gsm *GsmCaller) GetGhoAmountForBuyAsset(opts *bind.CallOpts, minAssetAmount *big.Int) (*big.Int, *big.Int, *big.Int, *big.Int, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "getGhoAmountForBuyAsset", minAssetAmount)

	if err != nil {
		return *new(*big.Int), *new(*big.Int), *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	out2 := *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	out3 := *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return out0, out1, out2, out3, err

}

// GetGhoAmountForBuyAsset is a free data retrieval call binding the contract method 0xcea46213.
//
// Solidity: function getGhoAmountForBuyAsset(uint256 minAssetAmount) view returns(uint256, uint256, uint256, uint256)
func (_Gsm *GsmSession) GetGhoAmountForBuyAsset(minAssetAmount *big.Int) (*big.Int, *big.Int, *big.Int, *big.Int, error) {
	return _Gsm.Contract.GetGhoAmountForBuyAsset(&_Gsm.CallOpts, minAssetAmount)
}

// GetGhoAmountForBuyAsset is a free data retrieval call binding the contract method 0xcea46213.
//
// Solidity: function getGhoAmountForBuyAsset(uint256 minAssetAmount) view returns(uint256, uint256, uint256, uint256)
func (_Gsm *GsmCallerSession) GetGhoAmountForBuyAsset(minAssetAmount *big.Int) (*big.Int, *big.Int, *big.Int, *big.Int, error) {
	return _Gsm.Contract.GetGhoAmountForBuyAsset(&_Gsm.CallOpts, minAssetAmount)
}

// GetGhoAmountForSellAsset is a free data retrieval call binding the contract method 0xc431280e.
//
// Solidity: function getGhoAmountForSellAsset(uint256 maxAssetAmount) view returns(uint256, uint256, uint256, uint256)
func (_Gsm *GsmCaller) GetGhoAmountForSellAsset(opts *bind.CallOpts, maxAssetAmount *big.Int) (*big.Int, *big.Int, *big.Int, *big.Int, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "getGhoAmountForSellAsset", maxAssetAmount)

	if err != nil {
		return *new(*big.Int), *new(*big.Int), *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	out2 := *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	out3 := *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return out0, out1, out2, out3, err

}

// GetGhoAmountForSellAsset is a free data retrieval call binding the contract method 0xc431280e.
//
// Solidity: function getGhoAmountForSellAsset(uint256 maxAssetAmount) view returns(uint256, uint256, uint256, uint256)
func (_Gsm *GsmSession) GetGhoAmountForSellAsset(maxAssetAmount *big.Int) (*big.Int, *big.Int, *big.Int, *big.Int, error) {
	return _Gsm.Contract.GetGhoAmountForSellAsset(&_Gsm.CallOpts, maxAssetAmount)
}

// GetGhoAmountForSellAsset is a free data retrieval call binding the contract method 0xc431280e.
//
// Solidity: function getGhoAmountForSellAsset(uint256 maxAssetAmount) view returns(uint256, uint256, uint256, uint256)
func (_Gsm *GsmCallerSession) GetGhoAmountForSellAsset(maxAssetAmount *big.Int) (*big.Int, *big.Int, *big.Int, *big.Int, error) {
	return _Gsm.Contract.GetGhoAmountForSellAsset(&_Gsm.CallOpts, maxAssetAmount)
}

// GetGhoTreasury is a free data retrieval call binding the contract method 0xe28178cc.
//
// Solidity: function getGhoTreasury() view returns(address)
func (_Gsm *GsmCaller) GetGhoTreasury(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "getGhoTreasury")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetGhoTreasury is a free data retrieval call binding the contract method 0xe28178cc.
//
// Solidity: function getGhoTreasury() view returns(address)
func (_Gsm *GsmSession) GetGhoTreasury() (common.Address, error) {
	return _Gsm.Contract.GetGhoTreasury(&_Gsm.CallOpts)
}

// GetGhoTreasury is a free data retrieval call binding the contract method 0xe28178cc.
//
// Solidity: function getGhoTreasury() view returns(address)
func (_Gsm *GsmCallerSession) GetGhoTreasury() (common.Address, error) {
	return _Gsm.Contract.GetGhoTreasury(&_Gsm.CallOpts)
}

// GetIsFrozen is a free data retrieval call binding the contract method 0x236fc8ad.
//
// Solidity: function getIsFrozen() view returns(bool)
func (_Gsm *GsmCaller) GetIsFrozen(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "getIsFrozen")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// GetIsFrozen is a free data retrieval call binding the contract method 0x236fc8ad.
//
// Solidity: function getIsFrozen() view returns(bool)
func (_Gsm *GsmSession) GetIsFrozen() (bool, error) {
	return _Gsm.Contract.GetIsFrozen(&_Gsm.CallOpts)
}

// GetIsFrozen is a free data retrieval call binding the contract method 0x236fc8ad.
//
// Solidity: function getIsFrozen() view returns(bool)
func (_Gsm *GsmCallerSession) GetIsFrozen() (bool, error) {
	return _Gsm.Contract.GetIsFrozen(&_Gsm.CallOpts)
}

// GetIsSeized is a free data retrieval call binding the contract method 0x80bc659a.
//
// Solidity: function getIsSeized() view returns(bool)
func (_Gsm *GsmCaller) GetIsSeized(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "getIsSeized")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// GetIsSeized is a free data retrieval call binding the contract method 0x80bc659a.
//
// Solidity: function getIsSeized() view returns(bool)
func (_Gsm *GsmSession) GetIsSeized() (bool, error) {
	return _Gsm.Contract.GetIsSeized(&_Gsm.CallOpts)
}

// GetIsSeized is a free data retrieval call binding the contract method 0x80bc659a.
//
// Solidity: function getIsSeized() view returns(bool)
func (_Gsm *GsmCallerSession) GetIsSeized() (bool, error) {
	return _Gsm.Contract.GetIsSeized(&_Gsm.CallOpts)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Gsm *GsmCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Gsm *GsmSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _Gsm.Contract.GetRoleAdmin(&_Gsm.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Gsm *GsmCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _Gsm.Contract.GetRoleAdmin(&_Gsm.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Gsm *GsmCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Gsm *GsmSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _Gsm.Contract.HasRole(&_Gsm.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Gsm *GsmCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _Gsm.Contract.HasRole(&_Gsm.CallOpts, role, account)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_Gsm *GsmCaller) Nonces(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "nonces", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_Gsm *GsmSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _Gsm.Contract.Nonces(&_Gsm.CallOpts, arg0)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_Gsm *GsmCallerSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _Gsm.Contract.Nonces(&_Gsm.CallOpts, arg0)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Gsm *GsmCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _Gsm.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Gsm *GsmSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Gsm.Contract.SupportsInterface(&_Gsm.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Gsm *GsmCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Gsm.Contract.SupportsInterface(&_Gsm.CallOpts, interfaceId)
}

// BurnAfterSeize is a paid mutator transaction binding the contract method 0x5921c8e0.
//
// Solidity: function burnAfterSeize(uint256 amount) returns(uint256)
func (_Gsm *GsmTransactor) BurnAfterSeize(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _Gsm.contract.Transact(opts, "burnAfterSeize", amount)
}

// BurnAfterSeize is a paid mutator transaction binding the contract method 0x5921c8e0.
//
// Solidity: function burnAfterSeize(uint256 amount) returns(uint256)
func (_Gsm *GsmSession) BurnAfterSeize(amount *big.Int) (*types.Transaction, error) {
	return _Gsm.Contract.BurnAfterSeize(&_Gsm.TransactOpts, amount)
}

// BurnAfterSeize is a paid mutator transaction binding the contract method 0x5921c8e0.
//
// Solidity: function burnAfterSeize(uint256 amount) returns(uint256)
func (_Gsm *GsmTransactorSession) BurnAfterSeize(amount *big.Int) (*types.Transaction, error) {
	return _Gsm.Contract.BurnAfterSeize(&_Gsm.TransactOpts, amount)
}

// BuyAsset is a paid mutator transaction binding the contract method 0x40fb07a0.
//
// Solidity: function buyAsset(uint256 minAmount, address receiver) returns(uint256, uint256)
func (_Gsm *GsmTransactor) BuyAsset(opts *bind.TransactOpts, minAmount *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _Gsm.contract.Transact(opts, "buyAsset", minAmount, receiver)
}

// BuyAsset is a paid mutator transaction binding the contract method 0x40fb07a0.
//
// Solidity: function buyAsset(uint256 minAmount, address receiver) returns(uint256, uint256)
func (_Gsm *GsmSession) BuyAsset(minAmount *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _Gsm.Contract.BuyAsset(&_Gsm.TransactOpts, minAmount, receiver)
}

// BuyAsset is a paid mutator transaction binding the contract method 0x40fb07a0.
//
// Solidity: function buyAsset(uint256 minAmount, address receiver) returns(uint256, uint256)
func (_Gsm *GsmTransactorSession) BuyAsset(minAmount *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _Gsm.Contract.BuyAsset(&_Gsm.TransactOpts, minAmount, receiver)
}

// BuyAssetWithSig is a paid mutator transaction binding the contract method 0x954c1c0d.
//
// Solidity: function buyAssetWithSig(address originator, uint256 minAmount, address receiver, uint256 deadline, bytes signature) returns(uint256, uint256)
func (_Gsm *GsmTransactor) BuyAssetWithSig(opts *bind.TransactOpts, originator common.Address, minAmount *big.Int, receiver common.Address, deadline *big.Int, signature []byte) (*types.Transaction, error) {
	return _Gsm.contract.Transact(opts, "buyAssetWithSig", originator, minAmount, receiver, deadline, signature)
}

// BuyAssetWithSig is a paid mutator transaction binding the contract method 0x954c1c0d.
//
// Solidity: function buyAssetWithSig(address originator, uint256 minAmount, address receiver, uint256 deadline, bytes signature) returns(uint256, uint256)
func (_Gsm *GsmSession) BuyAssetWithSig(originator common.Address, minAmount *big.Int, receiver common.Address, deadline *big.Int, signature []byte) (*types.Transaction, error) {
	return _Gsm.Contract.BuyAssetWithSig(&_Gsm.TransactOpts, originator, minAmount, receiver, deadline, signature)
}

// BuyAssetWithSig is a paid mutator transaction binding the contract method 0x954c1c0d.
//
// Solidity: function buyAssetWithSig(address originator, uint256 minAmount, address receiver, uint256 deadline, bytes signature) returns(uint256, uint256)
func (_Gsm *GsmTransactorSession) BuyAssetWithSig(originator common.Address, minAmount *big.Int, receiver common.Address, deadline *big.Int, signature []byte) (*types.Transaction, error) {
	return _Gsm.Contract.BuyAssetWithSig(&_Gsm.TransactOpts, originator, minAmount, receiver, deadline, signature)
}

// DistributeFeesToTreasury is a paid mutator transaction binding the contract method 0xdc49a07b.
//
// Solidity: function distributeFeesToTreasury() returns()
func (_Gsm *GsmTransactor) DistributeFeesToTreasury(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Gsm.contract.Transact(opts, "distributeFeesToTreasury")
}

// DistributeFeesToTreasury is a paid mutator transaction binding the contract method 0xdc49a07b.
//
// Solidity: function distributeFeesToTreasury() returns()
func (_Gsm *GsmSession) DistributeFeesToTreasury() (*types.Transaction, error) {
	return _Gsm.Contract.DistributeFeesToTreasury(&_Gsm.TransactOpts)
}

// DistributeFeesToTreasury is a paid mutator transaction binding the contract method 0xdc49a07b.
//
// Solidity: function distributeFeesToTreasury() returns()
func (_Gsm *GsmTransactorSession) DistributeFeesToTreasury() (*types.Transaction, error) {
	return _Gsm.Contract.DistributeFeesToTreasury(&_Gsm.TransactOpts)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Gsm *GsmTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Gsm.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Gsm *GsmSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Gsm.Contract.GrantRole(&_Gsm.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Gsm *GsmTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Gsm.Contract.GrantRole(&_Gsm.TransactOpts, role, account)
}

// Initialize is a paid mutator transaction binding the contract method 0x7265580f.
//
// Solidity: function initialize(address admin, address ghoTreasury, uint128 exposureCap) returns()
func (_Gsm *GsmTransactor) Initialize(opts *bind.TransactOpts, admin common.Address, ghoTreasury common.Address, exposureCap *big.Int) (*types.Transaction, error) {
	return _Gsm.contract.Transact(opts, "initialize", admin, ghoTreasury, exposureCap)
}

// Initialize is a paid mutator transaction binding the contract method 0x7265580f.
//
// Solidity: function initialize(address admin, address ghoTreasury, uint128 exposureCap) returns()
func (_Gsm *GsmSession) Initialize(admin common.Address, ghoTreasury common.Address, exposureCap *big.Int) (*types.Transaction, error) {
	return _Gsm.Contract.Initialize(&_Gsm.TransactOpts, admin, ghoTreasury, exposureCap)
}

// Initialize is a paid mutator transaction binding the contract method 0x7265580f.
//
// Solidity: function initialize(address admin, address ghoTreasury, uint128 exposureCap) returns()
func (_Gsm *GsmTransactorSession) Initialize(admin common.Address, ghoTreasury common.Address, exposureCap *big.Int) (*types.Transaction, error) {
	return _Gsm.Contract.Initialize(&_Gsm.TransactOpts, admin, ghoTreasury, exposureCap)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_Gsm *GsmTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Gsm.contract.Transact(opts, "renounceRole", role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_Gsm *GsmSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Gsm.Contract.RenounceRole(&_Gsm.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_Gsm *GsmTransactorSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Gsm.Contract.RenounceRole(&_Gsm.TransactOpts, role, account)
}

// RescueTokens is a paid mutator transaction binding the contract method 0xcea9d26f.
//
// Solidity: function rescueTokens(address token, address to, uint256 amount) returns()
func (_Gsm *GsmTransactor) RescueTokens(opts *bind.TransactOpts, token common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Gsm.contract.Transact(opts, "rescueTokens", token, to, amount)
}

// RescueTokens is a paid mutator transaction binding the contract method 0xcea9d26f.
//
// Solidity: function rescueTokens(address token, address to, uint256 amount) returns()
func (_Gsm *GsmSession) RescueTokens(token common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Gsm.Contract.RescueTokens(&_Gsm.TransactOpts, token, to, amount)
}

// RescueTokens is a paid mutator transaction binding the contract method 0xcea9d26f.
//
// Solidity: function rescueTokens(address token, address to, uint256 amount) returns()
func (_Gsm *GsmTransactorSession) RescueTokens(token common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Gsm.Contract.RescueTokens(&_Gsm.TransactOpts, token, to, amount)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Gsm *GsmTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Gsm.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Gsm *GsmSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Gsm.Contract.RevokeRole(&_Gsm.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Gsm *GsmTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Gsm.Contract.RevokeRole(&_Gsm.TransactOpts, role, account)
}

// Seize is a paid mutator transaction binding the contract method 0x605297e1.
//
// Solidity: function seize() returns(uint256)
func (_Gsm *GsmTransactor) Seize(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Gsm.contract.Transact(opts, "seize")
}

// Seize is a paid mutator transaction binding the contract method 0x605297e1.
//
// Solidity: function seize() returns(uint256)
func (_Gsm *GsmSession) Seize() (*types.Transaction, error) {
	return _Gsm.Contract.Seize(&_Gsm.TransactOpts)
}

// Seize is a paid mutator transaction binding the contract method 0x605297e1.
//
// Solidity: function seize() returns(uint256)
func (_Gsm *GsmTransactorSession) Seize() (*types.Transaction, error) {
	return _Gsm.Contract.Seize(&_Gsm.TransactOpts)
}

// SellAsset is a paid mutator transaction binding the contract method 0xaa443ac0.
//
// Solidity: function sellAsset(uint256 maxAmount, address receiver) returns(uint256, uint256)
func (_Gsm *GsmTransactor) SellAsset(opts *bind.TransactOpts, maxAmount *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _Gsm.contract.Transact(opts, "sellAsset", maxAmount, receiver)
}

// SellAsset is a paid mutator transaction binding the contract method 0xaa443ac0.
//
// Solidity: function sellAsset(uint256 maxAmount, address receiver) returns(uint256, uint256)
func (_Gsm *GsmSession) SellAsset(maxAmount *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _Gsm.Contract.SellAsset(&_Gsm.TransactOpts, maxAmount, receiver)
}

// SellAsset is a paid mutator transaction binding the contract method 0xaa443ac0.
//
// Solidity: function sellAsset(uint256 maxAmount, address receiver) returns(uint256, uint256)
func (_Gsm *GsmTransactorSession) SellAsset(maxAmount *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _Gsm.Contract.SellAsset(&_Gsm.TransactOpts, maxAmount, receiver)
}

// SellAssetWithSig is a paid mutator transaction binding the contract method 0xf493ca70.
//
// Solidity: function sellAssetWithSig(address originator, uint256 maxAmount, address receiver, uint256 deadline, bytes signature) returns(uint256, uint256)
func (_Gsm *GsmTransactor) SellAssetWithSig(opts *bind.TransactOpts, originator common.Address, maxAmount *big.Int, receiver common.Address, deadline *big.Int, signature []byte) (*types.Transaction, error) {
	return _Gsm.contract.Transact(opts, "sellAssetWithSig", originator, maxAmount, receiver, deadline, signature)
}

// SellAssetWithSig is a paid mutator transaction binding the contract method 0xf493ca70.
//
// Solidity: function sellAssetWithSig(address originator, uint256 maxAmount, address receiver, uint256 deadline, bytes signature) returns(uint256, uint256)
func (_Gsm *GsmSession) SellAssetWithSig(originator common.Address, maxAmount *big.Int, receiver common.Address, deadline *big.Int, signature []byte) (*types.Transaction, error) {
	return _Gsm.Contract.SellAssetWithSig(&_Gsm.TransactOpts, originator, maxAmount, receiver, deadline, signature)
}

// SellAssetWithSig is a paid mutator transaction binding the contract method 0xf493ca70.
//
// Solidity: function sellAssetWithSig(address originator, uint256 maxAmount, address receiver, uint256 deadline, bytes signature) returns(uint256, uint256)
func (_Gsm *GsmTransactorSession) SellAssetWithSig(originator common.Address, maxAmount *big.Int, receiver common.Address, deadline *big.Int, signature []byte) (*types.Transaction, error) {
	return _Gsm.Contract.SellAssetWithSig(&_Gsm.TransactOpts, originator, maxAmount, receiver, deadline, signature)
}

// SetSwapFreeze is a paid mutator transaction binding the contract method 0xcab46bc6.
//
// Solidity: function setSwapFreeze(bool enable) returns()
func (_Gsm *GsmTransactor) SetSwapFreeze(opts *bind.TransactOpts, enable bool) (*types.Transaction, error) {
	return _Gsm.contract.Transact(opts, "setSwapFreeze", enable)
}

// SetSwapFreeze is a paid mutator transaction binding the contract method 0xcab46bc6.
//
// Solidity: function setSwapFreeze(bool enable) returns()
func (_Gsm *GsmSession) SetSwapFreeze(enable bool) (*types.Transaction, error) {
	return _Gsm.Contract.SetSwapFreeze(&_Gsm.TransactOpts, enable)
}

// SetSwapFreeze is a paid mutator transaction binding the contract method 0xcab46bc6.
//
// Solidity: function setSwapFreeze(bool enable) returns()
func (_Gsm *GsmTransactorSession) SetSwapFreeze(enable bool) (*types.Transaction, error) {
	return _Gsm.Contract.SetSwapFreeze(&_Gsm.TransactOpts, enable)
}

// UpdateExposureCap is a paid mutator transaction binding the contract method 0x430b0952.
//
// Solidity: function updateExposureCap(uint128 exposureCap) returns()
func (_Gsm *GsmTransactor) UpdateExposureCap(opts *bind.TransactOpts, exposureCap *big.Int) (*types.Transaction, error) {
	return _Gsm.contract.Transact(opts, "updateExposureCap", exposureCap)
}

// UpdateExposureCap is a paid mutator transaction binding the contract method 0x430b0952.
//
// Solidity: function updateExposureCap(uint128 exposureCap) returns()
func (_Gsm *GsmSession) UpdateExposureCap(exposureCap *big.Int) (*types.Transaction, error) {
	return _Gsm.Contract.UpdateExposureCap(&_Gsm.TransactOpts, exposureCap)
}

// UpdateExposureCap is a paid mutator transaction binding the contract method 0x430b0952.
//
// Solidity: function updateExposureCap(uint128 exposureCap) returns()
func (_Gsm *GsmTransactorSession) UpdateExposureCap(exposureCap *big.Int) (*types.Transaction, error) {
	return _Gsm.Contract.UpdateExposureCap(&_Gsm.TransactOpts, exposureCap)
}

// UpdateFeeStrategy is a paid mutator transaction binding the contract method 0xc876a2a7.
//
// Solidity: function updateFeeStrategy(address feeStrategy) returns()
func (_Gsm *GsmTransactor) UpdateFeeStrategy(opts *bind.TransactOpts, feeStrategy common.Address) (*types.Transaction, error) {
	return _Gsm.contract.Transact(opts, "updateFeeStrategy", feeStrategy)
}

// UpdateFeeStrategy is a paid mutator transaction binding the contract method 0xc876a2a7.
//
// Solidity: function updateFeeStrategy(address feeStrategy) returns()
func (_Gsm *GsmSession) UpdateFeeStrategy(feeStrategy common.Address) (*types.Transaction, error) {
	return _Gsm.Contract.UpdateFeeStrategy(&_Gsm.TransactOpts, feeStrategy)
}

// UpdateFeeStrategy is a paid mutator transaction binding the contract method 0xc876a2a7.
//
// Solidity: function updateFeeStrategy(address feeStrategy) returns()
func (_Gsm *GsmTransactorSession) UpdateFeeStrategy(feeStrategy common.Address) (*types.Transaction, error) {
	return _Gsm.Contract.UpdateFeeStrategy(&_Gsm.TransactOpts, feeStrategy)
}

// UpdateGhoTreasury is a paid mutator transaction binding the contract method 0x1fde40bb.
//
// Solidity: function updateGhoTreasury(address newGhoTreasury) returns()
func (_Gsm *GsmTransactor) UpdateGhoTreasury(opts *bind.TransactOpts, newGhoTreasury common.Address) (*types.Transaction, error) {
	return _Gsm.contract.Transact(opts, "updateGhoTreasury", newGhoTreasury)
}

// UpdateGhoTreasury is a paid mutator transaction binding the contract method 0x1fde40bb.
//
// Solidity: function updateGhoTreasury(address newGhoTreasury) returns()
func (_Gsm *GsmSession) UpdateGhoTreasury(newGhoTreasury common.Address) (*types.Transaction, error) {
	return _Gsm.Contract.UpdateGhoTreasury(&_Gsm.TransactOpts, newGhoTreasury)
}

// UpdateGhoTreasury is a paid mutator transaction binding the contract method 0x1fde40bb.
//
// Solidity: function updateGhoTreasury(address newGhoTreasury) returns()
func (_Gsm *GsmTransactorSession) UpdateGhoTreasury(newGhoTreasury common.Address) (*types.Transaction, error) {
	return _Gsm.Contract.UpdateGhoTreasury(&_Gsm.TransactOpts, newGhoTreasury)
}

// GsmBurnAfterSeizeIterator is returned from FilterBurnAfterSeize and is used to iterate over the raw logs and unpacked data for BurnAfterSeize events raised by the Gsm contract.
type GsmBurnAfterSeizeIterator struct {
	Event *GsmBurnAfterSeize // Event containing the contract specifics and raw log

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
func (it *GsmBurnAfterSeizeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GsmBurnAfterSeize)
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
		it.Event = new(GsmBurnAfterSeize)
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
func (it *GsmBurnAfterSeizeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GsmBurnAfterSeizeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GsmBurnAfterSeize represents a BurnAfterSeize event raised by the Gsm contract.
type GsmBurnAfterSeize struct {
	Burner         common.Address
	Amount         *big.Int
	GhoOutstanding *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterBurnAfterSeize is a free log retrieval operation binding the contract event 0x40812dae8a8ddfad8bbf45f53c5cdbca587edc4238cbcc7537ae84e204b1c8ae.
//
// Solidity: event BurnAfterSeize(address indexed burner, uint256 amount, uint256 ghoOutstanding)
func (_Gsm *GsmFilterer) FilterBurnAfterSeize(opts *bind.FilterOpts, burner []common.Address) (*GsmBurnAfterSeizeIterator, error) {

	var burnerRule []interface{}
	for _, burnerItem := range burner {
		burnerRule = append(burnerRule, burnerItem)
	}

	logs, sub, err := _Gsm.contract.FilterLogs(opts, "BurnAfterSeize", burnerRule)
	if err != nil {
		return nil, err
	}
	return &GsmBurnAfterSeizeIterator{contract: _Gsm.contract, event: "BurnAfterSeize", logs: logs, sub: sub}, nil
}

// WatchBurnAfterSeize is a free log subscription operation binding the contract event 0x40812dae8a8ddfad8bbf45f53c5cdbca587edc4238cbcc7537ae84e204b1c8ae.
//
// Solidity: event BurnAfterSeize(address indexed burner, uint256 amount, uint256 ghoOutstanding)
func (_Gsm *GsmFilterer) WatchBurnAfterSeize(opts *bind.WatchOpts, sink chan<- *GsmBurnAfterSeize, burner []common.Address) (event.Subscription, error) {

	var burnerRule []interface{}
	for _, burnerItem := range burner {
		burnerRule = append(burnerRule, burnerItem)
	}

	logs, sub, err := _Gsm.contract.WatchLogs(opts, "BurnAfterSeize", burnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GsmBurnAfterSeize)
				if err := _Gsm.contract.UnpackLog(event, "BurnAfterSeize", log); err != nil {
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

// ParseBurnAfterSeize is a log parse operation binding the contract event 0x40812dae8a8ddfad8bbf45f53c5cdbca587edc4238cbcc7537ae84e204b1c8ae.
//
// Solidity: event BurnAfterSeize(address indexed burner, uint256 amount, uint256 ghoOutstanding)
func (_Gsm *GsmFilterer) ParseBurnAfterSeize(log types.Log) (*GsmBurnAfterSeize, error) {
	event := new(GsmBurnAfterSeize)
	if err := _Gsm.contract.UnpackLog(event, "BurnAfterSeize", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GsmBuyAssetIterator is returned from FilterBuyAsset and is used to iterate over the raw logs and unpacked data for BuyAsset events raised by the Gsm contract.
type GsmBuyAssetIterator struct {
	Event *GsmBuyAsset // Event containing the contract specifics and raw log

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
func (it *GsmBuyAssetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GsmBuyAsset)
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
		it.Event = new(GsmBuyAsset)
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
func (it *GsmBuyAssetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GsmBuyAssetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GsmBuyAsset represents a BuyAsset event raised by the Gsm contract.
type GsmBuyAsset struct {
	Originator       common.Address
	Receiver         common.Address
	UnderlyingAmount *big.Int
	GhoAmount        *big.Int
	Fee              *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterBuyAsset is a free log retrieval operation binding the contract event 0x35b18eb91d0f8ce2968fdf81c1ed9ac429776c7260cdb8bf35c314564e714f66.
//
// Solidity: event BuyAsset(address indexed originator, address indexed receiver, uint256 underlyingAmount, uint256 ghoAmount, uint256 fee)
func (_Gsm *GsmFilterer) FilterBuyAsset(opts *bind.FilterOpts, originator []common.Address, receiver []common.Address) (*GsmBuyAssetIterator, error) {

	var originatorRule []interface{}
	for _, originatorItem := range originator {
		originatorRule = append(originatorRule, originatorItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Gsm.contract.FilterLogs(opts, "BuyAsset", originatorRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &GsmBuyAssetIterator{contract: _Gsm.contract, event: "BuyAsset", logs: logs, sub: sub}, nil
}

// WatchBuyAsset is a free log subscription operation binding the contract event 0x35b18eb91d0f8ce2968fdf81c1ed9ac429776c7260cdb8bf35c314564e714f66.
//
// Solidity: event BuyAsset(address indexed originator, address indexed receiver, uint256 underlyingAmount, uint256 ghoAmount, uint256 fee)
func (_Gsm *GsmFilterer) WatchBuyAsset(opts *bind.WatchOpts, sink chan<- *GsmBuyAsset, originator []common.Address, receiver []common.Address) (event.Subscription, error) {

	var originatorRule []interface{}
	for _, originatorItem := range originator {
		originatorRule = append(originatorRule, originatorItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Gsm.contract.WatchLogs(opts, "BuyAsset", originatorRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GsmBuyAsset)
				if err := _Gsm.contract.UnpackLog(event, "BuyAsset", log); err != nil {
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

// ParseBuyAsset is a log parse operation binding the contract event 0x35b18eb91d0f8ce2968fdf81c1ed9ac429776c7260cdb8bf35c314564e714f66.
//
// Solidity: event BuyAsset(address indexed originator, address indexed receiver, uint256 underlyingAmount, uint256 ghoAmount, uint256 fee)
func (_Gsm *GsmFilterer) ParseBuyAsset(log types.Log) (*GsmBuyAsset, error) {
	event := new(GsmBuyAsset)
	if err := _Gsm.contract.UnpackLog(event, "BuyAsset", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GsmExposureCapUpdatedIterator is returned from FilterExposureCapUpdated and is used to iterate over the raw logs and unpacked data for ExposureCapUpdated events raised by the Gsm contract.
type GsmExposureCapUpdatedIterator struct {
	Event *GsmExposureCapUpdated // Event containing the contract specifics and raw log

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
func (it *GsmExposureCapUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GsmExposureCapUpdated)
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
		it.Event = new(GsmExposureCapUpdated)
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
func (it *GsmExposureCapUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GsmExposureCapUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GsmExposureCapUpdated represents a ExposureCapUpdated event raised by the Gsm contract.
type GsmExposureCapUpdated struct {
	OldExposureCap *big.Int
	NewExposureCap *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterExposureCapUpdated is a free log retrieval operation binding the contract event 0xe0f222fd3dc07d1f2556e7d34819cc5fe0ab68fedb472dc2de611aa3398409ce.
//
// Solidity: event ExposureCapUpdated(uint256 oldExposureCap, uint256 newExposureCap)
func (_Gsm *GsmFilterer) FilterExposureCapUpdated(opts *bind.FilterOpts) (*GsmExposureCapUpdatedIterator, error) {

	logs, sub, err := _Gsm.contract.FilterLogs(opts, "ExposureCapUpdated")
	if err != nil {
		return nil, err
	}
	return &GsmExposureCapUpdatedIterator{contract: _Gsm.contract, event: "ExposureCapUpdated", logs: logs, sub: sub}, nil
}

// WatchExposureCapUpdated is a free log subscription operation binding the contract event 0xe0f222fd3dc07d1f2556e7d34819cc5fe0ab68fedb472dc2de611aa3398409ce.
//
// Solidity: event ExposureCapUpdated(uint256 oldExposureCap, uint256 newExposureCap)
func (_Gsm *GsmFilterer) WatchExposureCapUpdated(opts *bind.WatchOpts, sink chan<- *GsmExposureCapUpdated) (event.Subscription, error) {

	logs, sub, err := _Gsm.contract.WatchLogs(opts, "ExposureCapUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GsmExposureCapUpdated)
				if err := _Gsm.contract.UnpackLog(event, "ExposureCapUpdated", log); err != nil {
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

// ParseExposureCapUpdated is a log parse operation binding the contract event 0xe0f222fd3dc07d1f2556e7d34819cc5fe0ab68fedb472dc2de611aa3398409ce.
//
// Solidity: event ExposureCapUpdated(uint256 oldExposureCap, uint256 newExposureCap)
func (_Gsm *GsmFilterer) ParseExposureCapUpdated(log types.Log) (*GsmExposureCapUpdated, error) {
	event := new(GsmExposureCapUpdated)
	if err := _Gsm.contract.UnpackLog(event, "ExposureCapUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GsmFeeStrategyUpdatedIterator is returned from FilterFeeStrategyUpdated and is used to iterate over the raw logs and unpacked data for FeeStrategyUpdated events raised by the Gsm contract.
type GsmFeeStrategyUpdatedIterator struct {
	Event *GsmFeeStrategyUpdated // Event containing the contract specifics and raw log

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
func (it *GsmFeeStrategyUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GsmFeeStrategyUpdated)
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
		it.Event = new(GsmFeeStrategyUpdated)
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
func (it *GsmFeeStrategyUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GsmFeeStrategyUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GsmFeeStrategyUpdated represents a FeeStrategyUpdated event raised by the Gsm contract.
type GsmFeeStrategyUpdated struct {
	OldFeeStrategy common.Address
	NewFeeStrategy common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterFeeStrategyUpdated is a free log retrieval operation binding the contract event 0x8a53d8a38ee2969ab6c2a4793fc6d15aac23906030c4943495dd2e843b48f9d6.
//
// Solidity: event FeeStrategyUpdated(address indexed oldFeeStrategy, address indexed newFeeStrategy)
func (_Gsm *GsmFilterer) FilterFeeStrategyUpdated(opts *bind.FilterOpts, oldFeeStrategy []common.Address, newFeeStrategy []common.Address) (*GsmFeeStrategyUpdatedIterator, error) {

	var oldFeeStrategyRule []interface{}
	for _, oldFeeStrategyItem := range oldFeeStrategy {
		oldFeeStrategyRule = append(oldFeeStrategyRule, oldFeeStrategyItem)
	}
	var newFeeStrategyRule []interface{}
	for _, newFeeStrategyItem := range newFeeStrategy {
		newFeeStrategyRule = append(newFeeStrategyRule, newFeeStrategyItem)
	}

	logs, sub, err := _Gsm.contract.FilterLogs(opts, "FeeStrategyUpdated", oldFeeStrategyRule, newFeeStrategyRule)
	if err != nil {
		return nil, err
	}
	return &GsmFeeStrategyUpdatedIterator{contract: _Gsm.contract, event: "FeeStrategyUpdated", logs: logs, sub: sub}, nil
}

// WatchFeeStrategyUpdated is a free log subscription operation binding the contract event 0x8a53d8a38ee2969ab6c2a4793fc6d15aac23906030c4943495dd2e843b48f9d6.
//
// Solidity: event FeeStrategyUpdated(address indexed oldFeeStrategy, address indexed newFeeStrategy)
func (_Gsm *GsmFilterer) WatchFeeStrategyUpdated(opts *bind.WatchOpts, sink chan<- *GsmFeeStrategyUpdated, oldFeeStrategy []common.Address, newFeeStrategy []common.Address) (event.Subscription, error) {

	var oldFeeStrategyRule []interface{}
	for _, oldFeeStrategyItem := range oldFeeStrategy {
		oldFeeStrategyRule = append(oldFeeStrategyRule, oldFeeStrategyItem)
	}
	var newFeeStrategyRule []interface{}
	for _, newFeeStrategyItem := range newFeeStrategy {
		newFeeStrategyRule = append(newFeeStrategyRule, newFeeStrategyItem)
	}

	logs, sub, err := _Gsm.contract.WatchLogs(opts, "FeeStrategyUpdated", oldFeeStrategyRule, newFeeStrategyRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GsmFeeStrategyUpdated)
				if err := _Gsm.contract.UnpackLog(event, "FeeStrategyUpdated", log); err != nil {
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

// ParseFeeStrategyUpdated is a log parse operation binding the contract event 0x8a53d8a38ee2969ab6c2a4793fc6d15aac23906030c4943495dd2e843b48f9d6.
//
// Solidity: event FeeStrategyUpdated(address indexed oldFeeStrategy, address indexed newFeeStrategy)
func (_Gsm *GsmFilterer) ParseFeeStrategyUpdated(log types.Log) (*GsmFeeStrategyUpdated, error) {
	event := new(GsmFeeStrategyUpdated)
	if err := _Gsm.contract.UnpackLog(event, "FeeStrategyUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GsmFeesDistributedToTreasuryIterator is returned from FilterFeesDistributedToTreasury and is used to iterate over the raw logs and unpacked data for FeesDistributedToTreasury events raised by the Gsm contract.
type GsmFeesDistributedToTreasuryIterator struct {
	Event *GsmFeesDistributedToTreasury // Event containing the contract specifics and raw log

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
func (it *GsmFeesDistributedToTreasuryIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GsmFeesDistributedToTreasury)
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
		it.Event = new(GsmFeesDistributedToTreasury)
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
func (it *GsmFeesDistributedToTreasuryIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GsmFeesDistributedToTreasuryIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GsmFeesDistributedToTreasury represents a FeesDistributedToTreasury event raised by the Gsm contract.
type GsmFeesDistributedToTreasury struct {
	GhoTreasury common.Address
	Asset       common.Address
	Amount      *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterFeesDistributedToTreasury is a free log retrieval operation binding the contract event 0xb29fcda740927812f5a71075b62e132bead3769a455319c29b9a1cc461a65475.
//
// Solidity: event FeesDistributedToTreasury(address indexed ghoTreasury, address indexed asset, uint256 amount)
func (_Gsm *GsmFilterer) FilterFeesDistributedToTreasury(opts *bind.FilterOpts, ghoTreasury []common.Address, asset []common.Address) (*GsmFeesDistributedToTreasuryIterator, error) {

	var ghoTreasuryRule []interface{}
	for _, ghoTreasuryItem := range ghoTreasury {
		ghoTreasuryRule = append(ghoTreasuryRule, ghoTreasuryItem)
	}
	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _Gsm.contract.FilterLogs(opts, "FeesDistributedToTreasury", ghoTreasuryRule, assetRule)
	if err != nil {
		return nil, err
	}
	return &GsmFeesDistributedToTreasuryIterator{contract: _Gsm.contract, event: "FeesDistributedToTreasury", logs: logs, sub: sub}, nil
}

// WatchFeesDistributedToTreasury is a free log subscription operation binding the contract event 0xb29fcda740927812f5a71075b62e132bead3769a455319c29b9a1cc461a65475.
//
// Solidity: event FeesDistributedToTreasury(address indexed ghoTreasury, address indexed asset, uint256 amount)
func (_Gsm *GsmFilterer) WatchFeesDistributedToTreasury(opts *bind.WatchOpts, sink chan<- *GsmFeesDistributedToTreasury, ghoTreasury []common.Address, asset []common.Address) (event.Subscription, error) {

	var ghoTreasuryRule []interface{}
	for _, ghoTreasuryItem := range ghoTreasury {
		ghoTreasuryRule = append(ghoTreasuryRule, ghoTreasuryItem)
	}
	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _Gsm.contract.WatchLogs(opts, "FeesDistributedToTreasury", ghoTreasuryRule, assetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GsmFeesDistributedToTreasury)
				if err := _Gsm.contract.UnpackLog(event, "FeesDistributedToTreasury", log); err != nil {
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

// ParseFeesDistributedToTreasury is a log parse operation binding the contract event 0xb29fcda740927812f5a71075b62e132bead3769a455319c29b9a1cc461a65475.
//
// Solidity: event FeesDistributedToTreasury(address indexed ghoTreasury, address indexed asset, uint256 amount)
func (_Gsm *GsmFilterer) ParseFeesDistributedToTreasury(log types.Log) (*GsmFeesDistributedToTreasury, error) {
	event := new(GsmFeesDistributedToTreasury)
	if err := _Gsm.contract.UnpackLog(event, "FeesDistributedToTreasury", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GsmGhoTreasuryUpdatedIterator is returned from FilterGhoTreasuryUpdated and is used to iterate over the raw logs and unpacked data for GhoTreasuryUpdated events raised by the Gsm contract.
type GsmGhoTreasuryUpdatedIterator struct {
	Event *GsmGhoTreasuryUpdated // Event containing the contract specifics and raw log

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
func (it *GsmGhoTreasuryUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GsmGhoTreasuryUpdated)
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
		it.Event = new(GsmGhoTreasuryUpdated)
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
func (it *GsmGhoTreasuryUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GsmGhoTreasuryUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GsmGhoTreasuryUpdated represents a GhoTreasuryUpdated event raised by the Gsm contract.
type GsmGhoTreasuryUpdated struct {
	OldGhoTreasury common.Address
	NewGhoTreasury common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterGhoTreasuryUpdated is a free log retrieval operation binding the contract event 0x13f4413d8d93a259bd6c10f35095371f30ed50f81a73407e52e9f02000d5d16b.
//
// Solidity: event GhoTreasuryUpdated(address indexed oldGhoTreasury, address indexed newGhoTreasury)
func (_Gsm *GsmFilterer) FilterGhoTreasuryUpdated(opts *bind.FilterOpts, oldGhoTreasury []common.Address, newGhoTreasury []common.Address) (*GsmGhoTreasuryUpdatedIterator, error) {

	var oldGhoTreasuryRule []interface{}
	for _, oldGhoTreasuryItem := range oldGhoTreasury {
		oldGhoTreasuryRule = append(oldGhoTreasuryRule, oldGhoTreasuryItem)
	}
	var newGhoTreasuryRule []interface{}
	for _, newGhoTreasuryItem := range newGhoTreasury {
		newGhoTreasuryRule = append(newGhoTreasuryRule, newGhoTreasuryItem)
	}

	logs, sub, err := _Gsm.contract.FilterLogs(opts, "GhoTreasuryUpdated", oldGhoTreasuryRule, newGhoTreasuryRule)
	if err != nil {
		return nil, err
	}
	return &GsmGhoTreasuryUpdatedIterator{contract: _Gsm.contract, event: "GhoTreasuryUpdated", logs: logs, sub: sub}, nil
}

// WatchGhoTreasuryUpdated is a free log subscription operation binding the contract event 0x13f4413d8d93a259bd6c10f35095371f30ed50f81a73407e52e9f02000d5d16b.
//
// Solidity: event GhoTreasuryUpdated(address indexed oldGhoTreasury, address indexed newGhoTreasury)
func (_Gsm *GsmFilterer) WatchGhoTreasuryUpdated(opts *bind.WatchOpts, sink chan<- *GsmGhoTreasuryUpdated, oldGhoTreasury []common.Address, newGhoTreasury []common.Address) (event.Subscription, error) {

	var oldGhoTreasuryRule []interface{}
	for _, oldGhoTreasuryItem := range oldGhoTreasury {
		oldGhoTreasuryRule = append(oldGhoTreasuryRule, oldGhoTreasuryItem)
	}
	var newGhoTreasuryRule []interface{}
	for _, newGhoTreasuryItem := range newGhoTreasury {
		newGhoTreasuryRule = append(newGhoTreasuryRule, newGhoTreasuryItem)
	}

	logs, sub, err := _Gsm.contract.WatchLogs(opts, "GhoTreasuryUpdated", oldGhoTreasuryRule, newGhoTreasuryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GsmGhoTreasuryUpdated)
				if err := _Gsm.contract.UnpackLog(event, "GhoTreasuryUpdated", log); err != nil {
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

// ParseGhoTreasuryUpdated is a log parse operation binding the contract event 0x13f4413d8d93a259bd6c10f35095371f30ed50f81a73407e52e9f02000d5d16b.
//
// Solidity: event GhoTreasuryUpdated(address indexed oldGhoTreasury, address indexed newGhoTreasury)
func (_Gsm *GsmFilterer) ParseGhoTreasuryUpdated(log types.Log) (*GsmGhoTreasuryUpdated, error) {
	event := new(GsmGhoTreasuryUpdated)
	if err := _Gsm.contract.UnpackLog(event, "GhoTreasuryUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GsmRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the Gsm contract.
type GsmRoleAdminChangedIterator struct {
	Event *GsmRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *GsmRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GsmRoleAdminChanged)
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
		it.Event = new(GsmRoleAdminChanged)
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
func (it *GsmRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GsmRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GsmRoleAdminChanged represents a RoleAdminChanged event raised by the Gsm contract.
type GsmRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Gsm *GsmFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*GsmRoleAdminChangedIterator, error) {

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

	logs, sub, err := _Gsm.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &GsmRoleAdminChangedIterator{contract: _Gsm.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Gsm *GsmFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *GsmRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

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

	logs, sub, err := _Gsm.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GsmRoleAdminChanged)
				if err := _Gsm.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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
func (_Gsm *GsmFilterer) ParseRoleAdminChanged(log types.Log) (*GsmRoleAdminChanged, error) {
	event := new(GsmRoleAdminChanged)
	if err := _Gsm.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GsmRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the Gsm contract.
type GsmRoleGrantedIterator struct {
	Event *GsmRoleGranted // Event containing the contract specifics and raw log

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
func (it *GsmRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GsmRoleGranted)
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
		it.Event = new(GsmRoleGranted)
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
func (it *GsmRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GsmRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GsmRoleGranted represents a RoleGranted event raised by the Gsm contract.
type GsmRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Gsm *GsmFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*GsmRoleGrantedIterator, error) {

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

	logs, sub, err := _Gsm.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &GsmRoleGrantedIterator{contract: _Gsm.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Gsm *GsmFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *GsmRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _Gsm.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GsmRoleGranted)
				if err := _Gsm.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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
func (_Gsm *GsmFilterer) ParseRoleGranted(log types.Log) (*GsmRoleGranted, error) {
	event := new(GsmRoleGranted)
	if err := _Gsm.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GsmRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the Gsm contract.
type GsmRoleRevokedIterator struct {
	Event *GsmRoleRevoked // Event containing the contract specifics and raw log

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
func (it *GsmRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GsmRoleRevoked)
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
		it.Event = new(GsmRoleRevoked)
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
func (it *GsmRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GsmRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GsmRoleRevoked represents a RoleRevoked event raised by the Gsm contract.
type GsmRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Gsm *GsmFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*GsmRoleRevokedIterator, error) {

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

	logs, sub, err := _Gsm.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &GsmRoleRevokedIterator{contract: _Gsm.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Gsm *GsmFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *GsmRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _Gsm.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GsmRoleRevoked)
				if err := _Gsm.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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
func (_Gsm *GsmFilterer) ParseRoleRevoked(log types.Log) (*GsmRoleRevoked, error) {
	event := new(GsmRoleRevoked)
	if err := _Gsm.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GsmSeizedIterator is returned from FilterSeized and is used to iterate over the raw logs and unpacked data for Seized events raised by the Gsm contract.
type GsmSeizedIterator struct {
	Event *GsmSeized // Event containing the contract specifics and raw log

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
func (it *GsmSeizedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GsmSeized)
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
		it.Event = new(GsmSeized)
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
func (it *GsmSeizedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GsmSeizedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GsmSeized represents a Seized event raised by the Gsm contract.
type GsmSeized struct {
	Seizer           common.Address
	Recipient        common.Address
	UnderlyingAmount *big.Int
	GhoOutstanding   *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterSeized is a free log retrieval operation binding the contract event 0xe51b546a59a5440500bc9464ab1cb969d07a4508292c32e540ac0f37b644aca8.
//
// Solidity: event Seized(address indexed seizer, address indexed recipient, uint256 underlyingAmount, uint256 ghoOutstanding)
func (_Gsm *GsmFilterer) FilterSeized(opts *bind.FilterOpts, seizer []common.Address, recipient []common.Address) (*GsmSeizedIterator, error) {

	var seizerRule []interface{}
	for _, seizerItem := range seizer {
		seizerRule = append(seizerRule, seizerItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _Gsm.contract.FilterLogs(opts, "Seized", seizerRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return &GsmSeizedIterator{contract: _Gsm.contract, event: "Seized", logs: logs, sub: sub}, nil
}

// WatchSeized is a free log subscription operation binding the contract event 0xe51b546a59a5440500bc9464ab1cb969d07a4508292c32e540ac0f37b644aca8.
//
// Solidity: event Seized(address indexed seizer, address indexed recipient, uint256 underlyingAmount, uint256 ghoOutstanding)
func (_Gsm *GsmFilterer) WatchSeized(opts *bind.WatchOpts, sink chan<- *GsmSeized, seizer []common.Address, recipient []common.Address) (event.Subscription, error) {

	var seizerRule []interface{}
	for _, seizerItem := range seizer {
		seizerRule = append(seizerRule, seizerItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _Gsm.contract.WatchLogs(opts, "Seized", seizerRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GsmSeized)
				if err := _Gsm.contract.UnpackLog(event, "Seized", log); err != nil {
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

// ParseSeized is a log parse operation binding the contract event 0xe51b546a59a5440500bc9464ab1cb969d07a4508292c32e540ac0f37b644aca8.
//
// Solidity: event Seized(address indexed seizer, address indexed recipient, uint256 underlyingAmount, uint256 ghoOutstanding)
func (_Gsm *GsmFilterer) ParseSeized(log types.Log) (*GsmSeized, error) {
	event := new(GsmSeized)
	if err := _Gsm.contract.UnpackLog(event, "Seized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GsmSellAssetIterator is returned from FilterSellAsset and is used to iterate over the raw logs and unpacked data for SellAsset events raised by the Gsm contract.
type GsmSellAssetIterator struct {
	Event *GsmSellAsset // Event containing the contract specifics and raw log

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
func (it *GsmSellAssetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GsmSellAsset)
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
		it.Event = new(GsmSellAsset)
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
func (it *GsmSellAssetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GsmSellAssetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GsmSellAsset represents a SellAsset event raised by the Gsm contract.
type GsmSellAsset struct {
	Originator       common.Address
	Receiver         common.Address
	UnderlyingAmount *big.Int
	GhoAmount        *big.Int
	Fee              *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterSellAsset is a free log retrieval operation binding the contract event 0xefd9053c6d75eeb7635ae405072e58d5d1588e1ee0db5d212e6afcb529b975e3.
//
// Solidity: event SellAsset(address indexed originator, address indexed receiver, uint256 underlyingAmount, uint256 ghoAmount, uint256 fee)
func (_Gsm *GsmFilterer) FilterSellAsset(opts *bind.FilterOpts, originator []common.Address, receiver []common.Address) (*GsmSellAssetIterator, error) {

	var originatorRule []interface{}
	for _, originatorItem := range originator {
		originatorRule = append(originatorRule, originatorItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Gsm.contract.FilterLogs(opts, "SellAsset", originatorRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &GsmSellAssetIterator{contract: _Gsm.contract, event: "SellAsset", logs: logs, sub: sub}, nil
}

// WatchSellAsset is a free log subscription operation binding the contract event 0xefd9053c6d75eeb7635ae405072e58d5d1588e1ee0db5d212e6afcb529b975e3.
//
// Solidity: event SellAsset(address indexed originator, address indexed receiver, uint256 underlyingAmount, uint256 ghoAmount, uint256 fee)
func (_Gsm *GsmFilterer) WatchSellAsset(opts *bind.WatchOpts, sink chan<- *GsmSellAsset, originator []common.Address, receiver []common.Address) (event.Subscription, error) {

	var originatorRule []interface{}
	for _, originatorItem := range originator {
		originatorRule = append(originatorRule, originatorItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Gsm.contract.WatchLogs(opts, "SellAsset", originatorRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GsmSellAsset)
				if err := _Gsm.contract.UnpackLog(event, "SellAsset", log); err != nil {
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

// ParseSellAsset is a log parse operation binding the contract event 0xefd9053c6d75eeb7635ae405072e58d5d1588e1ee0db5d212e6afcb529b975e3.
//
// Solidity: event SellAsset(address indexed originator, address indexed receiver, uint256 underlyingAmount, uint256 ghoAmount, uint256 fee)
func (_Gsm *GsmFilterer) ParseSellAsset(log types.Log) (*GsmSellAsset, error) {
	event := new(GsmSellAsset)
	if err := _Gsm.contract.UnpackLog(event, "SellAsset", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GsmSwapFreezeIterator is returned from FilterSwapFreeze and is used to iterate over the raw logs and unpacked data for SwapFreeze events raised by the Gsm contract.
type GsmSwapFreezeIterator struct {
	Event *GsmSwapFreeze // Event containing the contract specifics and raw log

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
func (it *GsmSwapFreezeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GsmSwapFreeze)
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
		it.Event = new(GsmSwapFreeze)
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
func (it *GsmSwapFreezeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GsmSwapFreezeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GsmSwapFreeze represents a SwapFreeze event raised by the Gsm contract.
type GsmSwapFreeze struct {
	Freezer common.Address
	Enabled bool
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterSwapFreeze is a free log retrieval operation binding the contract event 0x2aa23821d2fd7524b53239d5f8398ea59652bbfea171645c0da0dbe82afb5d43.
//
// Solidity: event SwapFreeze(address indexed freezer, bool enabled)
func (_Gsm *GsmFilterer) FilterSwapFreeze(opts *bind.FilterOpts, freezer []common.Address) (*GsmSwapFreezeIterator, error) {

	var freezerRule []interface{}
	for _, freezerItem := range freezer {
		freezerRule = append(freezerRule, freezerItem)
	}

	logs, sub, err := _Gsm.contract.FilterLogs(opts, "SwapFreeze", freezerRule)
	if err != nil {
		return nil, err
	}
	return &GsmSwapFreezeIterator{contract: _Gsm.contract, event: "SwapFreeze", logs: logs, sub: sub}, nil
}

// WatchSwapFreeze is a free log subscription operation binding the contract event 0x2aa23821d2fd7524b53239d5f8398ea59652bbfea171645c0da0dbe82afb5d43.
//
// Solidity: event SwapFreeze(address indexed freezer, bool enabled)
func (_Gsm *GsmFilterer) WatchSwapFreeze(opts *bind.WatchOpts, sink chan<- *GsmSwapFreeze, freezer []common.Address) (event.Subscription, error) {

	var freezerRule []interface{}
	for _, freezerItem := range freezer {
		freezerRule = append(freezerRule, freezerItem)
	}

	logs, sub, err := _Gsm.contract.WatchLogs(opts, "SwapFreeze", freezerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GsmSwapFreeze)
				if err := _Gsm.contract.UnpackLog(event, "SwapFreeze", log); err != nil {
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

// ParseSwapFreeze is a log parse operation binding the contract event 0x2aa23821d2fd7524b53239d5f8398ea59652bbfea171645c0da0dbe82afb5d43.
//
// Solidity: event SwapFreeze(address indexed freezer, bool enabled)
func (_Gsm *GsmFilterer) ParseSwapFreeze(log types.Log) (*GsmSwapFreeze, error) {
	event := new(GsmSwapFreeze)
	if err := _Gsm.contract.UnpackLog(event, "SwapFreeze", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// GsmTokensRescuedIterator is returned from FilterTokensRescued and is used to iterate over the raw logs and unpacked data for TokensRescued events raised by the Gsm contract.
type GsmTokensRescuedIterator struct {
	Event *GsmTokensRescued // Event containing the contract specifics and raw log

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
func (it *GsmTokensRescuedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(GsmTokensRescued)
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
		it.Event = new(GsmTokensRescued)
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
func (it *GsmTokensRescuedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *GsmTokensRescuedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// GsmTokensRescued represents a TokensRescued event raised by the Gsm contract.
type GsmTokensRescued struct {
	TokenRescued  common.Address
	Recipient     common.Address
	AmountRescued *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterTokensRescued is a free log retrieval operation binding the contract event 0x77023e19c7343ad491fd706c36335ca0e738340a91f29b1fd81e2673d44896c4.
//
// Solidity: event TokensRescued(address indexed tokenRescued, address indexed recipient, uint256 amountRescued)
func (_Gsm *GsmFilterer) FilterTokensRescued(opts *bind.FilterOpts, tokenRescued []common.Address, recipient []common.Address) (*GsmTokensRescuedIterator, error) {

	var tokenRescuedRule []interface{}
	for _, tokenRescuedItem := range tokenRescued {
		tokenRescuedRule = append(tokenRescuedRule, tokenRescuedItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _Gsm.contract.FilterLogs(opts, "TokensRescued", tokenRescuedRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return &GsmTokensRescuedIterator{contract: _Gsm.contract, event: "TokensRescued", logs: logs, sub: sub}, nil
}

// WatchTokensRescued is a free log subscription operation binding the contract event 0x77023e19c7343ad491fd706c36335ca0e738340a91f29b1fd81e2673d44896c4.
//
// Solidity: event TokensRescued(address indexed tokenRescued, address indexed recipient, uint256 amountRescued)
func (_Gsm *GsmFilterer) WatchTokensRescued(opts *bind.WatchOpts, sink chan<- *GsmTokensRescued, tokenRescued []common.Address, recipient []common.Address) (event.Subscription, error) {

	var tokenRescuedRule []interface{}
	for _, tokenRescuedItem := range tokenRescued {
		tokenRescuedRule = append(tokenRescuedRule, tokenRescuedItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _Gsm.contract.WatchLogs(opts, "TokensRescued", tokenRescuedRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(GsmTokensRescued)
				if err := _Gsm.contract.UnpackLog(event, "TokensRescued", log); err != nil {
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

// ParseTokensRescued is a log parse operation binding the contract event 0x77023e19c7343ad491fd706c36335ca0e738340a91f29b1fd81e2673d44896c4.
//
// Solidity: event TokensRescued(address indexed tokenRescued, address indexed recipient, uint256 amountRescued)
func (_Gsm *GsmFilterer) ParseTokensRescued(log types.Log) (*GsmTokensRescued, error) {
	event := new(GsmTokensRescued)
	if err := _Gsm.contract.UnpackLog(event, "TokensRescued", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
