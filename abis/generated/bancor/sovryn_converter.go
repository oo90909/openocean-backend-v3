// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package bancor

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

// SovrynConverterMetaData contains all meta data concerning the SovrynConverter contract.
var SovrynConverterMetaData = &bind.MetaData{
	ABI: "[{\"constant\":true,\"inputs\":[{\"name\":\"_reserveToken\",\"type\":\"address\"}],\"name\":\"reserveStakedBalance\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_onlyOwnerCanUpdateRegistry\",\"type\":\"bool\"}],\"name\":\"restrictRegistryUpdate\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"primaryReserveToken\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"maxStakedBalanceEnabled\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"reserveRatio\",\"outputs\":[{\"name\":\"\",\"type\":\"uint32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"connectors\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"},{\"name\":\"\",\"type\":\"uint32\"},{\"name\":\"\",\"type\":\"bool\"},{\"name\":\"\",\"type\":\"bool\"},{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_primaryReserveToken\",\"type\":\"address\"},{\"name\":\"_primaryReserveOracle\",\"type\":\"address\"},{\"name\":\"_secondaryReserveOracle\",\"type\":\"address\"}],\"name\":\"activate\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"hasETHReserve\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[],\"name\":\"disableMaxStakedBalances\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"connectorTokens\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"_reserveToken\",\"type\":\"address\"}],\"name\":\"reserveWeight\",\"outputs\":[{\"name\":\"\",\"type\":\"uint32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"_sourceToken\",\"type\":\"address\"},{\"name\":\"_targetToken\",\"type\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"getReturn\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"},{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_newOwner\",\"type\":\"address\"}],\"name\":\"transferTokenOwnership\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"isActive\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"priceOracle\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"_reserveToken\",\"type\":\"address\"}],\"name\":\"reserveAmplifiedBalance\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"_poolToken\",\"type\":\"address\"}],\"name\":\"liquidationLimit\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"onlyOwnerCanUpdateRegistry\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[],\"name\":\"acceptTokenOwnership\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_token\",\"type\":\"address\"},{\"name\":\"_to\",\"type\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"withdrawFromAnchor\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"converterType\",\"outputs\":[{\"name\":\"\",\"type\":\"uint16\"}],\"payable\":false,\"stateMutability\":\"pure\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_reserve1MaxStakedBalance\",\"type\":\"uint256\"},{\"name\":\"_reserve2MaxStakedBalance\",\"type\":\"uint256\"}],\"name\":\"setMaxStakedBalances\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[],\"name\":\"updateRegistry\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_whitelist\",\"type\":\"address\"}],\"name\":\"setConversionWhitelist\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"name\":\"\",\"type\":\"uint16\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_reserveToken\",\"type\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\"},{\"name\":\"_minReturn\",\"type\":\"uint256\"}],\"name\":\"addLiquidity\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":true,\"stateMutability\":\"payable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"_reserveToken\",\"type\":\"address\"}],\"name\":\"poolToken\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"conversionFee\",\"outputs\":[{\"name\":\"\",\"type\":\"uint32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_token\",\"type\":\"address\"},{\"name\":\"_to\",\"type\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"withdrawTokens\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"prevRegistry\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_newOwner\",\"type\":\"address\"}],\"name\":\"transferAnchorOwnership\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"_poolToken\",\"type\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"removeLiquidityReturnAndFee\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"},{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_to\",\"type\":\"address\"}],\"name\":\"withdrawETH\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_dynamicFeeFactor\",\"type\":\"uint256\"}],\"name\":\"setDynamicFeeFactor\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_token\",\"type\":\"address\"},{\"name\":\"_weight\",\"type\":\"uint32\"}],\"name\":\"addReserve\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"connectorTokenCount\",\"outputs\":[{\"name\":\"\",\"type\":\"uint16\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"registry\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"maxConversionFee\",\"outputs\":[{\"name\":\"\",\"type\":\"uint32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"\",\"type\":\"address\"}],\"name\":\"maxStakedBalances\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"reserveTokenCount\",\"outputs\":[{\"name\":\"\",\"type\":\"uint16\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"referenceRate\",\"outputs\":[{\"name\":\"n\",\"type\":\"uint256\"},{\"name\":\"d\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"_sourceToken\",\"type\":\"address\"},{\"name\":\"_targetToken\",\"type\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"targetAmountAndFee\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"},{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[],\"name\":\"restoreRegistry\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"conversionsEnabled\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_reserveToken\",\"type\":\"address\"},{\"name\":\"_balance\",\"type\":\"uint256\"}],\"name\":\"setReserveStakedBalance\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"referenceRateUpdateTime\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"conversionWhitelist\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[],\"name\":\"acceptAnchorOwnership\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"reserveTokens\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"isV28OrHigher\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"pure\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"anchor\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"newOwner\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[],\"name\":\"upgrade\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"amplificationFactor\",\"outputs\":[{\"name\":\"\",\"type\":\"uint8\"}],\"payable\":false,\"stateMutability\":\"pure\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"\",\"type\":\"address\"}],\"name\":\"reserves\",\"outputs\":[{\"name\":\"balance\",\"type\":\"uint256\"},{\"name\":\"weight\",\"type\":\"uint32\"},{\"name\":\"deprecated1\",\"type\":\"bool\"},{\"name\":\"deprecated2\",\"type\":\"bool\"},{\"name\":\"isSet\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"_connectorToken\",\"type\":\"address\"}],\"name\":\"getConnectorBalance\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"effectiveTokensRate\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"},{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"secondaryReserveToken\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"_reserveToken\",\"type\":\"address\"}],\"name\":\"reserveBalance\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_poolToken\",\"type\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\"},{\"name\":\"_minReturn\",\"type\":\"uint256\"}],\"name\":\"removeLiquidity\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"dynamicFeeFactor\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_sourceToken\",\"type\":\"address\"},{\"name\":\"_targetToken\",\"type\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\"},{\"name\":\"_trader\",\"type\":\"address\"},{\"name\":\"_beneficiary\",\"type\":\"address\"}],\"name\":\"convert\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":true,\"stateMutability\":\"payable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"effectiveReserveWeights\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"},{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_conversionFee\",\"type\":\"uint32\"}],\"name\":\"setConversionFee\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"lastConversionRate\",\"outputs\":[{\"name\":\"n\",\"type\":\"uint256\"},{\"name\":\"d\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"token\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"name\":\"_poolTokensContainer\",\"type\":\"address\"},{\"name\":\"_registry\",\"type\":\"address\"},{\"name\":\"_maxConversionFee\",\"type\":\"uint32\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"payable\":true,\"stateMutability\":\"payable\",\"type\":\"fallback\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"_prevFactor\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"_newFactor\",\"type\":\"uint256\"}],\"name\":\"DynamicFeeFactorUpdate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"_provider\",\"type\":\"address\"},{\"indexed\":true,\"name\":\"_reserveToken\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"_amount\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"_newBalance\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"_newSupply\",\"type\":\"uint256\"}],\"name\":\"LiquidityAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"_provider\",\"type\":\"address\"},{\"indexed\":true,\"name\":\"_reserveToken\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"_amount\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"_newBalance\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"_newSupply\",\"type\":\"uint256\"}],\"name\":\"LiquidityRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"_type\",\"type\":\"uint16\"},{\"indexed\":true,\"name\":\"_anchor\",\"type\":\"address\"},{\"indexed\":true,\"name\":\"_activated\",\"type\":\"bool\"}],\"name\":\"Activation\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"_fromToken\",\"type\":\"address\"},{\"indexed\":true,\"name\":\"_toToken\",\"type\":\"address\"},{\"indexed\":true,\"name\":\"_trader\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"_amount\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"_return\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"_conversionFee\",\"type\":\"int256\"}],\"name\":\"Conversion\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"_token1\",\"type\":\"address\"},{\"indexed\":true,\"name\":\"_token2\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"_rateN\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"_rateD\",\"type\":\"uint256\"}],\"name\":\"TokenRateUpdate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"_prevFee\",\"type\":\"uint32\"},{\"indexed\":false,\"name\":\"_newFee\",\"type\":\"uint32\"}],\"name\":\"ConversionFeeUpdate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"_prevOwner\",\"type\":\"address\"},{\"indexed\":true,\"name\":\"_newOwner\",\"type\":\"address\"}],\"name\":\"OwnerUpdate\",\"type\":\"event\"}]",
}

// SovrynConverterABI is the input ABI used to generate the binding from.
// Deprecated: Use SovrynConverterMetaData.ABI instead.
var SovrynConverterABI = SovrynConverterMetaData.ABI

// SovrynConverter is an auto generated Go binding around an Ethereum contract.
type SovrynConverter struct {
	SovrynConverterCaller     // Read-only binding to the contract
	SovrynConverterTransactor // Write-only binding to the contract
	SovrynConverterFilterer   // Log filterer for contract events
}

// SovrynConverterCaller is an auto generated read-only Go binding around an Ethereum contract.
type SovrynConverterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SovrynConverterTransactor is an auto generated write-only Go binding around an Ethereum contract.
type SovrynConverterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SovrynConverterFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SovrynConverterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SovrynConverterSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SovrynConverterSession struct {
	Contract     *SovrynConverter  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// SovrynConverterCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SovrynConverterCallerSession struct {
	Contract *SovrynConverterCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// SovrynConverterTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SovrynConverterTransactorSession struct {
	Contract     *SovrynConverterTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// SovrynConverterRaw is an auto generated low-level Go binding around an Ethereum contract.
type SovrynConverterRaw struct {
	Contract *SovrynConverter // Generic contract binding to access the raw methods on
}

// SovrynConverterCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SovrynConverterCallerRaw struct {
	Contract *SovrynConverterCaller // Generic read-only contract binding to access the raw methods on
}

// SovrynConverterTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SovrynConverterTransactorRaw struct {
	Contract *SovrynConverterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewSovrynConverter creates a new instance of SovrynConverter, bound to a specific deployed contract.
func NewSovrynConverter(address common.Address, backend bind.ContractBackend) (*SovrynConverter, error) {
	contract, err := bindSovrynConverter(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SovrynConverter{SovrynConverterCaller: SovrynConverterCaller{contract: contract}, SovrynConverterTransactor: SovrynConverterTransactor{contract: contract}, SovrynConverterFilterer: SovrynConverterFilterer{contract: contract}}, nil
}

// NewSovrynConverterCaller creates a new read-only instance of SovrynConverter, bound to a specific deployed contract.
func NewSovrynConverterCaller(address common.Address, caller bind.ContractCaller) (*SovrynConverterCaller, error) {
	contract, err := bindSovrynConverter(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SovrynConverterCaller{contract: contract}, nil
}

// NewSovrynConverterTransactor creates a new write-only instance of SovrynConverter, bound to a specific deployed contract.
func NewSovrynConverterTransactor(address common.Address, transactor bind.ContractTransactor) (*SovrynConverterTransactor, error) {
	contract, err := bindSovrynConverter(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SovrynConverterTransactor{contract: contract}, nil
}

// NewSovrynConverterFilterer creates a new log filterer instance of SovrynConverter, bound to a specific deployed contract.
func NewSovrynConverterFilterer(address common.Address, filterer bind.ContractFilterer) (*SovrynConverterFilterer, error) {
	contract, err := bindSovrynConverter(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SovrynConverterFilterer{contract: contract}, nil
}

// bindSovrynConverter binds a generic wrapper to an already deployed contract.
func bindSovrynConverter(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SovrynConverterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SovrynConverter *SovrynConverterRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SovrynConverter.Contract.SovrynConverterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SovrynConverter *SovrynConverterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SovrynConverter.Contract.SovrynConverterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SovrynConverter *SovrynConverterRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SovrynConverter.Contract.SovrynConverterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SovrynConverter *SovrynConverterCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SovrynConverter.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SovrynConverter *SovrynConverterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SovrynConverter.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SovrynConverter *SovrynConverterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SovrynConverter.Contract.contract.Transact(opts, method, params...)
}

// AmplificationFactor is a free data retrieval call binding the contract method 0xd64c5a1a.
//
// Solidity: function amplificationFactor() pure returns(uint8)
func (_SovrynConverter *SovrynConverterCaller) AmplificationFactor(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "amplificationFactor")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// AmplificationFactor is a free data retrieval call binding the contract method 0xd64c5a1a.
//
// Solidity: function amplificationFactor() pure returns(uint8)
func (_SovrynConverter *SovrynConverterSession) AmplificationFactor() (uint8, error) {
	return _SovrynConverter.Contract.AmplificationFactor(&_SovrynConverter.CallOpts)
}

// AmplificationFactor is a free data retrieval call binding the contract method 0xd64c5a1a.
//
// Solidity: function amplificationFactor() pure returns(uint8)
func (_SovrynConverter *SovrynConverterCallerSession) AmplificationFactor() (uint8, error) {
	return _SovrynConverter.Contract.AmplificationFactor(&_SovrynConverter.CallOpts)
}

// Anchor is a free data retrieval call binding the contract method 0xd3fb73b4.
//
// Solidity: function anchor() view returns(address)
func (_SovrynConverter *SovrynConverterCaller) Anchor(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "anchor")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Anchor is a free data retrieval call binding the contract method 0xd3fb73b4.
//
// Solidity: function anchor() view returns(address)
func (_SovrynConverter *SovrynConverterSession) Anchor() (common.Address, error) {
	return _SovrynConverter.Contract.Anchor(&_SovrynConverter.CallOpts)
}

// Anchor is a free data retrieval call binding the contract method 0xd3fb73b4.
//
// Solidity: function anchor() view returns(address)
func (_SovrynConverter *SovrynConverterCallerSession) Anchor() (common.Address, error) {
	return _SovrynConverter.Contract.Anchor(&_SovrynConverter.CallOpts)
}

// ConnectorTokenCount is a free data retrieval call binding the contract method 0x71f52bf3.
//
// Solidity: function connectorTokenCount() view returns(uint16)
func (_SovrynConverter *SovrynConverterCaller) ConnectorTokenCount(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "connectorTokenCount")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// ConnectorTokenCount is a free data retrieval call binding the contract method 0x71f52bf3.
//
// Solidity: function connectorTokenCount() view returns(uint16)
func (_SovrynConverter *SovrynConverterSession) ConnectorTokenCount() (uint16, error) {
	return _SovrynConverter.Contract.ConnectorTokenCount(&_SovrynConverter.CallOpts)
}

// ConnectorTokenCount is a free data retrieval call binding the contract method 0x71f52bf3.
//
// Solidity: function connectorTokenCount() view returns(uint16)
func (_SovrynConverter *SovrynConverterCallerSession) ConnectorTokenCount() (uint16, error) {
	return _SovrynConverter.Contract.ConnectorTokenCount(&_SovrynConverter.CallOpts)
}

// ConnectorTokens is a free data retrieval call binding the contract method 0x19b64015.
//
// Solidity: function connectorTokens(uint256 _index) view returns(address)
func (_SovrynConverter *SovrynConverterCaller) ConnectorTokens(opts *bind.CallOpts, _index *big.Int) (common.Address, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "connectorTokens", _index)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ConnectorTokens is a free data retrieval call binding the contract method 0x19b64015.
//
// Solidity: function connectorTokens(uint256 _index) view returns(address)
func (_SovrynConverter *SovrynConverterSession) ConnectorTokens(_index *big.Int) (common.Address, error) {
	return _SovrynConverter.Contract.ConnectorTokens(&_SovrynConverter.CallOpts, _index)
}

// ConnectorTokens is a free data retrieval call binding the contract method 0x19b64015.
//
// Solidity: function connectorTokens(uint256 _index) view returns(address)
func (_SovrynConverter *SovrynConverterCallerSession) ConnectorTokens(_index *big.Int) (common.Address, error) {
	return _SovrynConverter.Contract.ConnectorTokens(&_SovrynConverter.CallOpts, _index)
}

// Connectors is a free data retrieval call binding the contract method 0x0e53aae9.
//
// Solidity: function connectors(address _address) view returns(uint256, uint32, bool, bool, bool)
func (_SovrynConverter *SovrynConverterCaller) Connectors(opts *bind.CallOpts, _address common.Address) (*big.Int, uint32, bool, bool, bool, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "connectors", _address)

	if err != nil {
		return *new(*big.Int), *new(uint32), *new(bool), *new(bool), *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(uint32)).(*uint32)
	out2 := *abi.ConvertType(out[2], new(bool)).(*bool)
	out3 := *abi.ConvertType(out[3], new(bool)).(*bool)
	out4 := *abi.ConvertType(out[4], new(bool)).(*bool)

	return out0, out1, out2, out3, out4, err

}

// Connectors is a free data retrieval call binding the contract method 0x0e53aae9.
//
// Solidity: function connectors(address _address) view returns(uint256, uint32, bool, bool, bool)
func (_SovrynConverter *SovrynConverterSession) Connectors(_address common.Address) (*big.Int, uint32, bool, bool, bool, error) {
	return _SovrynConverter.Contract.Connectors(&_SovrynConverter.CallOpts, _address)
}

// Connectors is a free data retrieval call binding the contract method 0x0e53aae9.
//
// Solidity: function connectors(address _address) view returns(uint256, uint32, bool, bool, bool)
func (_SovrynConverter *SovrynConverterCallerSession) Connectors(_address common.Address) (*big.Int, uint32, bool, bool, bool, error) {
	return _SovrynConverter.Contract.Connectors(&_SovrynConverter.CallOpts, _address)
}

// ConversionFee is a free data retrieval call binding the contract method 0x579cd3ca.
//
// Solidity: function conversionFee() view returns(uint32)
func (_SovrynConverter *SovrynConverterCaller) ConversionFee(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "conversionFee")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// ConversionFee is a free data retrieval call binding the contract method 0x579cd3ca.
//
// Solidity: function conversionFee() view returns(uint32)
func (_SovrynConverter *SovrynConverterSession) ConversionFee() (uint32, error) {
	return _SovrynConverter.Contract.ConversionFee(&_SovrynConverter.CallOpts)
}

// ConversionFee is a free data retrieval call binding the contract method 0x579cd3ca.
//
// Solidity: function conversionFee() view returns(uint32)
func (_SovrynConverter *SovrynConverterCallerSession) ConversionFee() (uint32, error) {
	return _SovrynConverter.Contract.ConversionFee(&_SovrynConverter.CallOpts)
}

// ConversionWhitelist is a free data retrieval call binding the contract method 0xc45d3d92.
//
// Solidity: function conversionWhitelist() view returns(address)
func (_SovrynConverter *SovrynConverterCaller) ConversionWhitelist(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "conversionWhitelist")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ConversionWhitelist is a free data retrieval call binding the contract method 0xc45d3d92.
//
// Solidity: function conversionWhitelist() view returns(address)
func (_SovrynConverter *SovrynConverterSession) ConversionWhitelist() (common.Address, error) {
	return _SovrynConverter.Contract.ConversionWhitelist(&_SovrynConverter.CallOpts)
}

// ConversionWhitelist is a free data retrieval call binding the contract method 0xc45d3d92.
//
// Solidity: function conversionWhitelist() view returns(address)
func (_SovrynConverter *SovrynConverterCallerSession) ConversionWhitelist() (common.Address, error) {
	return _SovrynConverter.Contract.ConversionWhitelist(&_SovrynConverter.CallOpts)
}

// ConversionsEnabled is a free data retrieval call binding the contract method 0xbf754558.
//
// Solidity: function conversionsEnabled() view returns(bool)
func (_SovrynConverter *SovrynConverterCaller) ConversionsEnabled(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "conversionsEnabled")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ConversionsEnabled is a free data retrieval call binding the contract method 0xbf754558.
//
// Solidity: function conversionsEnabled() view returns(bool)
func (_SovrynConverter *SovrynConverterSession) ConversionsEnabled() (bool, error) {
	return _SovrynConverter.Contract.ConversionsEnabled(&_SovrynConverter.CallOpts)
}

// ConversionsEnabled is a free data retrieval call binding the contract method 0xbf754558.
//
// Solidity: function conversionsEnabled() view returns(bool)
func (_SovrynConverter *SovrynConverterCallerSession) ConversionsEnabled() (bool, error) {
	return _SovrynConverter.Contract.ConversionsEnabled(&_SovrynConverter.CallOpts)
}

// ConverterType is a free data retrieval call binding the contract method 0x3e8ff43f.
//
// Solidity: function converterType() pure returns(uint16)
func (_SovrynConverter *SovrynConverterCaller) ConverterType(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "converterType")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// ConverterType is a free data retrieval call binding the contract method 0x3e8ff43f.
//
// Solidity: function converterType() pure returns(uint16)
func (_SovrynConverter *SovrynConverterSession) ConverterType() (uint16, error) {
	return _SovrynConverter.Contract.ConverterType(&_SovrynConverter.CallOpts)
}

// ConverterType is a free data retrieval call binding the contract method 0x3e8ff43f.
//
// Solidity: function converterType() pure returns(uint16)
func (_SovrynConverter *SovrynConverterCallerSession) ConverterType() (uint16, error) {
	return _SovrynConverter.Contract.ConverterType(&_SovrynConverter.CallOpts)
}

// DynamicFeeFactor is a free data retrieval call binding the contract method 0xe8104af9.
//
// Solidity: function dynamicFeeFactor() view returns(uint256)
func (_SovrynConverter *SovrynConverterCaller) DynamicFeeFactor(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "dynamicFeeFactor")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DynamicFeeFactor is a free data retrieval call binding the contract method 0xe8104af9.
//
// Solidity: function dynamicFeeFactor() view returns(uint256)
func (_SovrynConverter *SovrynConverterSession) DynamicFeeFactor() (*big.Int, error) {
	return _SovrynConverter.Contract.DynamicFeeFactor(&_SovrynConverter.CallOpts)
}

// DynamicFeeFactor is a free data retrieval call binding the contract method 0xe8104af9.
//
// Solidity: function dynamicFeeFactor() view returns(uint256)
func (_SovrynConverter *SovrynConverterCallerSession) DynamicFeeFactor() (*big.Int, error) {
	return _SovrynConverter.Contract.DynamicFeeFactor(&_SovrynConverter.CallOpts)
}

// EffectiveReserveWeights is a free data retrieval call binding the contract method 0xec2240f5.
//
// Solidity: function effectiveReserveWeights() view returns(uint256, uint256)
func (_SovrynConverter *SovrynConverterCaller) EffectiveReserveWeights(opts *bind.CallOpts) (*big.Int, *big.Int, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "effectiveReserveWeights")

	if err != nil {
		return *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return out0, out1, err

}

// EffectiveReserveWeights is a free data retrieval call binding the contract method 0xec2240f5.
//
// Solidity: function effectiveReserveWeights() view returns(uint256, uint256)
func (_SovrynConverter *SovrynConverterSession) EffectiveReserveWeights() (*big.Int, *big.Int, error) {
	return _SovrynConverter.Contract.EffectiveReserveWeights(&_SovrynConverter.CallOpts)
}

// EffectiveReserveWeights is a free data retrieval call binding the contract method 0xec2240f5.
//
// Solidity: function effectiveReserveWeights() view returns(uint256, uint256)
func (_SovrynConverter *SovrynConverterCallerSession) EffectiveReserveWeights() (*big.Int, *big.Int, error) {
	return _SovrynConverter.Contract.EffectiveReserveWeights(&_SovrynConverter.CallOpts)
}

// EffectiveTokensRate is a free data retrieval call binding the contract method 0xdb2830a4.
//
// Solidity: function effectiveTokensRate() view returns(uint256, uint256)
func (_SovrynConverter *SovrynConverterCaller) EffectiveTokensRate(opts *bind.CallOpts) (*big.Int, *big.Int, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "effectiveTokensRate")

	if err != nil {
		return *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return out0, out1, err

}

// EffectiveTokensRate is a free data retrieval call binding the contract method 0xdb2830a4.
//
// Solidity: function effectiveTokensRate() view returns(uint256, uint256)
func (_SovrynConverter *SovrynConverterSession) EffectiveTokensRate() (*big.Int, *big.Int, error) {
	return _SovrynConverter.Contract.EffectiveTokensRate(&_SovrynConverter.CallOpts)
}

// EffectiveTokensRate is a free data retrieval call binding the contract method 0xdb2830a4.
//
// Solidity: function effectiveTokensRate() view returns(uint256, uint256)
func (_SovrynConverter *SovrynConverterCallerSession) EffectiveTokensRate() (*big.Int, *big.Int, error) {
	return _SovrynConverter.Contract.EffectiveTokensRate(&_SovrynConverter.CallOpts)
}

// GetConnectorBalance is a free data retrieval call binding the contract method 0xd8959512.
//
// Solidity: function getConnectorBalance(address _connectorToken) view returns(uint256)
func (_SovrynConverter *SovrynConverterCaller) GetConnectorBalance(opts *bind.CallOpts, _connectorToken common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "getConnectorBalance", _connectorToken)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetConnectorBalance is a free data retrieval call binding the contract method 0xd8959512.
//
// Solidity: function getConnectorBalance(address _connectorToken) view returns(uint256)
func (_SovrynConverter *SovrynConverterSession) GetConnectorBalance(_connectorToken common.Address) (*big.Int, error) {
	return _SovrynConverter.Contract.GetConnectorBalance(&_SovrynConverter.CallOpts, _connectorToken)
}

// GetConnectorBalance is a free data retrieval call binding the contract method 0xd8959512.
//
// Solidity: function getConnectorBalance(address _connectorToken) view returns(uint256)
func (_SovrynConverter *SovrynConverterCallerSession) GetConnectorBalance(_connectorToken common.Address) (*big.Int, error) {
	return _SovrynConverter.Contract.GetConnectorBalance(&_SovrynConverter.CallOpts, _connectorToken)
}

// GetReturn is a free data retrieval call binding the contract method 0x1e1401f8.
//
// Solidity: function getReturn(address _sourceToken, address _targetToken, uint256 _amount) view returns(uint256, uint256)
func (_SovrynConverter *SovrynConverterCaller) GetReturn(opts *bind.CallOpts, _sourceToken common.Address, _targetToken common.Address, _amount *big.Int) (*big.Int, *big.Int, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "getReturn", _sourceToken, _targetToken, _amount)

	if err != nil {
		return *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return out0, out1, err

}

// GetReturn is a free data retrieval call binding the contract method 0x1e1401f8.
//
// Solidity: function getReturn(address _sourceToken, address _targetToken, uint256 _amount) view returns(uint256, uint256)
func (_SovrynConverter *SovrynConverterSession) GetReturn(_sourceToken common.Address, _targetToken common.Address, _amount *big.Int) (*big.Int, *big.Int, error) {
	return _SovrynConverter.Contract.GetReturn(&_SovrynConverter.CallOpts, _sourceToken, _targetToken, _amount)
}

// GetReturn is a free data retrieval call binding the contract method 0x1e1401f8.
//
// Solidity: function getReturn(address _sourceToken, address _targetToken, uint256 _amount) view returns(uint256, uint256)
func (_SovrynConverter *SovrynConverterCallerSession) GetReturn(_sourceToken common.Address, _targetToken common.Address, _amount *big.Int) (*big.Int, *big.Int, error) {
	return _SovrynConverter.Contract.GetReturn(&_SovrynConverter.CallOpts, _sourceToken, _targetToken, _amount)
}

// HasETHReserve is a free data retrieval call binding the contract method 0x12c2aca4.
//
// Solidity: function hasETHReserve() view returns(bool)
func (_SovrynConverter *SovrynConverterCaller) HasETHReserve(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "hasETHReserve")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasETHReserve is a free data retrieval call binding the contract method 0x12c2aca4.
//
// Solidity: function hasETHReserve() view returns(bool)
func (_SovrynConverter *SovrynConverterSession) HasETHReserve() (bool, error) {
	return _SovrynConverter.Contract.HasETHReserve(&_SovrynConverter.CallOpts)
}

// HasETHReserve is a free data retrieval call binding the contract method 0x12c2aca4.
//
// Solidity: function hasETHReserve() view returns(bool)
func (_SovrynConverter *SovrynConverterCallerSession) HasETHReserve() (bool, error) {
	return _SovrynConverter.Contract.HasETHReserve(&_SovrynConverter.CallOpts)
}

// IsActive is a free data retrieval call binding the contract method 0x22f3e2d4.
//
// Solidity: function isActive() view returns(bool)
func (_SovrynConverter *SovrynConverterCaller) IsActive(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "isActive")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsActive is a free data retrieval call binding the contract method 0x22f3e2d4.
//
// Solidity: function isActive() view returns(bool)
func (_SovrynConverter *SovrynConverterSession) IsActive() (bool, error) {
	return _SovrynConverter.Contract.IsActive(&_SovrynConverter.CallOpts)
}

// IsActive is a free data retrieval call binding the contract method 0x22f3e2d4.
//
// Solidity: function isActive() view returns(bool)
func (_SovrynConverter *SovrynConverterCallerSession) IsActive() (bool, error) {
	return _SovrynConverter.Contract.IsActive(&_SovrynConverter.CallOpts)
}

// IsV28OrHigher is a free data retrieval call binding the contract method 0xd260529c.
//
// Solidity: function isV28OrHigher() pure returns(bool)
func (_SovrynConverter *SovrynConverterCaller) IsV28OrHigher(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "isV28OrHigher")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsV28OrHigher is a free data retrieval call binding the contract method 0xd260529c.
//
// Solidity: function isV28OrHigher() pure returns(bool)
func (_SovrynConverter *SovrynConverterSession) IsV28OrHigher() (bool, error) {
	return _SovrynConverter.Contract.IsV28OrHigher(&_SovrynConverter.CallOpts)
}

// IsV28OrHigher is a free data retrieval call binding the contract method 0xd260529c.
//
// Solidity: function isV28OrHigher() pure returns(bool)
func (_SovrynConverter *SovrynConverterCallerSession) IsV28OrHigher() (bool, error) {
	return _SovrynConverter.Contract.IsV28OrHigher(&_SovrynConverter.CallOpts)
}

// LastConversionRate is a free data retrieval call binding the contract method 0xf9cddde2.
//
// Solidity: function lastConversionRate() view returns(uint256 n, uint256 d)
func (_SovrynConverter *SovrynConverterCaller) LastConversionRate(opts *bind.CallOpts) (struct {
	N *big.Int
	D *big.Int
}, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "lastConversionRate")

	outstruct := new(struct {
		N *big.Int
		D *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.N = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.D = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// LastConversionRate is a free data retrieval call binding the contract method 0xf9cddde2.
//
// Solidity: function lastConversionRate() view returns(uint256 n, uint256 d)
func (_SovrynConverter *SovrynConverterSession) LastConversionRate() (struct {
	N *big.Int
	D *big.Int
}, error) {
	return _SovrynConverter.Contract.LastConversionRate(&_SovrynConverter.CallOpts)
}

// LastConversionRate is a free data retrieval call binding the contract method 0xf9cddde2.
//
// Solidity: function lastConversionRate() view returns(uint256 n, uint256 d)
func (_SovrynConverter *SovrynConverterCallerSession) LastConversionRate() (struct {
	N *big.Int
	D *big.Int
}, error) {
	return _SovrynConverter.Contract.LastConversionRate(&_SovrynConverter.CallOpts)
}

// LiquidationLimit is a free data retrieval call binding the contract method 0x2bf0c985.
//
// Solidity: function liquidationLimit(address _poolToken) view returns(uint256)
func (_SovrynConverter *SovrynConverterCaller) LiquidationLimit(opts *bind.CallOpts, _poolToken common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "liquidationLimit", _poolToken)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LiquidationLimit is a free data retrieval call binding the contract method 0x2bf0c985.
//
// Solidity: function liquidationLimit(address _poolToken) view returns(uint256)
func (_SovrynConverter *SovrynConverterSession) LiquidationLimit(_poolToken common.Address) (*big.Int, error) {
	return _SovrynConverter.Contract.LiquidationLimit(&_SovrynConverter.CallOpts, _poolToken)
}

// LiquidationLimit is a free data retrieval call binding the contract method 0x2bf0c985.
//
// Solidity: function liquidationLimit(address _poolToken) view returns(uint256)
func (_SovrynConverter *SovrynConverterCallerSession) LiquidationLimit(_poolToken common.Address) (*big.Int, error) {
	return _SovrynConverter.Contract.LiquidationLimit(&_SovrynConverter.CallOpts, _poolToken)
}

// MaxConversionFee is a free data retrieval call binding the contract method 0x94c275ad.
//
// Solidity: function maxConversionFee() view returns(uint32)
func (_SovrynConverter *SovrynConverterCaller) MaxConversionFee(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "maxConversionFee")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// MaxConversionFee is a free data retrieval call binding the contract method 0x94c275ad.
//
// Solidity: function maxConversionFee() view returns(uint32)
func (_SovrynConverter *SovrynConverterSession) MaxConversionFee() (uint32, error) {
	return _SovrynConverter.Contract.MaxConversionFee(&_SovrynConverter.CallOpts)
}

// MaxConversionFee is a free data retrieval call binding the contract method 0x94c275ad.
//
// Solidity: function maxConversionFee() view returns(uint32)
func (_SovrynConverter *SovrynConverterCallerSession) MaxConversionFee() (uint32, error) {
	return _SovrynConverter.Contract.MaxConversionFee(&_SovrynConverter.CallOpts)
}

// MaxStakedBalanceEnabled is a free data retrieval call binding the contract method 0x0a55fb3d.
//
// Solidity: function maxStakedBalanceEnabled() view returns(bool)
func (_SovrynConverter *SovrynConverterCaller) MaxStakedBalanceEnabled(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "maxStakedBalanceEnabled")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// MaxStakedBalanceEnabled is a free data retrieval call binding the contract method 0x0a55fb3d.
//
// Solidity: function maxStakedBalanceEnabled() view returns(bool)
func (_SovrynConverter *SovrynConverterSession) MaxStakedBalanceEnabled() (bool, error) {
	return _SovrynConverter.Contract.MaxStakedBalanceEnabled(&_SovrynConverter.CallOpts)
}

// MaxStakedBalanceEnabled is a free data retrieval call binding the contract method 0x0a55fb3d.
//
// Solidity: function maxStakedBalanceEnabled() view returns(bool)
func (_SovrynConverter *SovrynConverterCallerSession) MaxStakedBalanceEnabled() (bool, error) {
	return _SovrynConverter.Contract.MaxStakedBalanceEnabled(&_SovrynConverter.CallOpts)
}

// MaxStakedBalances is a free data retrieval call binding the contract method 0x98a71dcb.
//
// Solidity: function maxStakedBalances(address ) view returns(uint256)
func (_SovrynConverter *SovrynConverterCaller) MaxStakedBalances(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "maxStakedBalances", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxStakedBalances is a free data retrieval call binding the contract method 0x98a71dcb.
//
// Solidity: function maxStakedBalances(address ) view returns(uint256)
func (_SovrynConverter *SovrynConverterSession) MaxStakedBalances(arg0 common.Address) (*big.Int, error) {
	return _SovrynConverter.Contract.MaxStakedBalances(&_SovrynConverter.CallOpts, arg0)
}

// MaxStakedBalances is a free data retrieval call binding the contract method 0x98a71dcb.
//
// Solidity: function maxStakedBalances(address ) view returns(uint256)
func (_SovrynConverter *SovrynConverterCallerSession) MaxStakedBalances(arg0 common.Address) (*big.Int, error) {
	return _SovrynConverter.Contract.MaxStakedBalances(&_SovrynConverter.CallOpts, arg0)
}

// NewOwner is a free data retrieval call binding the contract method 0xd4ee1d90.
//
// Solidity: function newOwner() view returns(address)
func (_SovrynConverter *SovrynConverterCaller) NewOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "newOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NewOwner is a free data retrieval call binding the contract method 0xd4ee1d90.
//
// Solidity: function newOwner() view returns(address)
func (_SovrynConverter *SovrynConverterSession) NewOwner() (common.Address, error) {
	return _SovrynConverter.Contract.NewOwner(&_SovrynConverter.CallOpts)
}

// NewOwner is a free data retrieval call binding the contract method 0xd4ee1d90.
//
// Solidity: function newOwner() view returns(address)
func (_SovrynConverter *SovrynConverterCallerSession) NewOwner() (common.Address, error) {
	return _SovrynConverter.Contract.NewOwner(&_SovrynConverter.CallOpts)
}

// OnlyOwnerCanUpdateRegistry is a free data retrieval call binding the contract method 0x2fe8a6ad.
//
// Solidity: function onlyOwnerCanUpdateRegistry() view returns(bool)
func (_SovrynConverter *SovrynConverterCaller) OnlyOwnerCanUpdateRegistry(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "onlyOwnerCanUpdateRegistry")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// OnlyOwnerCanUpdateRegistry is a free data retrieval call binding the contract method 0x2fe8a6ad.
//
// Solidity: function onlyOwnerCanUpdateRegistry() view returns(bool)
func (_SovrynConverter *SovrynConverterSession) OnlyOwnerCanUpdateRegistry() (bool, error) {
	return _SovrynConverter.Contract.OnlyOwnerCanUpdateRegistry(&_SovrynConverter.CallOpts)
}

// OnlyOwnerCanUpdateRegistry is a free data retrieval call binding the contract method 0x2fe8a6ad.
//
// Solidity: function onlyOwnerCanUpdateRegistry() view returns(bool)
func (_SovrynConverter *SovrynConverterCallerSession) OnlyOwnerCanUpdateRegistry() (bool, error) {
	return _SovrynConverter.Contract.OnlyOwnerCanUpdateRegistry(&_SovrynConverter.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SovrynConverter *SovrynConverterCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SovrynConverter *SovrynConverterSession) Owner() (common.Address, error) {
	return _SovrynConverter.Contract.Owner(&_SovrynConverter.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SovrynConverter *SovrynConverterCallerSession) Owner() (common.Address, error) {
	return _SovrynConverter.Contract.Owner(&_SovrynConverter.CallOpts)
}

// PoolToken is a free data retrieval call binding the contract method 0x5768adcf.
//
// Solidity: function poolToken(address _reserveToken) view returns(address)
func (_SovrynConverter *SovrynConverterCaller) PoolToken(opts *bind.CallOpts, _reserveToken common.Address) (common.Address, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "poolToken", _reserveToken)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PoolToken is a free data retrieval call binding the contract method 0x5768adcf.
//
// Solidity: function poolToken(address _reserveToken) view returns(address)
func (_SovrynConverter *SovrynConverterSession) PoolToken(_reserveToken common.Address) (common.Address, error) {
	return _SovrynConverter.Contract.PoolToken(&_SovrynConverter.CallOpts, _reserveToken)
}

// PoolToken is a free data retrieval call binding the contract method 0x5768adcf.
//
// Solidity: function poolToken(address _reserveToken) view returns(address)
func (_SovrynConverter *SovrynConverterCallerSession) PoolToken(_reserveToken common.Address) (common.Address, error) {
	return _SovrynConverter.Contract.PoolToken(&_SovrynConverter.CallOpts, _reserveToken)
}

// PrevRegistry is a free data retrieval call binding the contract method 0x61cd756e.
//
// Solidity: function prevRegistry() view returns(address)
func (_SovrynConverter *SovrynConverterCaller) PrevRegistry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "prevRegistry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PrevRegistry is a free data retrieval call binding the contract method 0x61cd756e.
//
// Solidity: function prevRegistry() view returns(address)
func (_SovrynConverter *SovrynConverterSession) PrevRegistry() (common.Address, error) {
	return _SovrynConverter.Contract.PrevRegistry(&_SovrynConverter.CallOpts)
}

// PrevRegistry is a free data retrieval call binding the contract method 0x61cd756e.
//
// Solidity: function prevRegistry() view returns(address)
func (_SovrynConverter *SovrynConverterCallerSession) PrevRegistry() (common.Address, error) {
	return _SovrynConverter.Contract.PrevRegistry(&_SovrynConverter.CallOpts)
}

// PriceOracle is a free data retrieval call binding the contract method 0x2630c12f.
//
// Solidity: function priceOracle() view returns(address)
func (_SovrynConverter *SovrynConverterCaller) PriceOracle(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "priceOracle")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PriceOracle is a free data retrieval call binding the contract method 0x2630c12f.
//
// Solidity: function priceOracle() view returns(address)
func (_SovrynConverter *SovrynConverterSession) PriceOracle() (common.Address, error) {
	return _SovrynConverter.Contract.PriceOracle(&_SovrynConverter.CallOpts)
}

// PriceOracle is a free data retrieval call binding the contract method 0x2630c12f.
//
// Solidity: function priceOracle() view returns(address)
func (_SovrynConverter *SovrynConverterCallerSession) PriceOracle() (common.Address, error) {
	return _SovrynConverter.Contract.PriceOracle(&_SovrynConverter.CallOpts)
}

// PrimaryReserveToken is a free data retrieval call binding the contract method 0x0337e3fb.
//
// Solidity: function primaryReserveToken() view returns(address)
func (_SovrynConverter *SovrynConverterCaller) PrimaryReserveToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "primaryReserveToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PrimaryReserveToken is a free data retrieval call binding the contract method 0x0337e3fb.
//
// Solidity: function primaryReserveToken() view returns(address)
func (_SovrynConverter *SovrynConverterSession) PrimaryReserveToken() (common.Address, error) {
	return _SovrynConverter.Contract.PrimaryReserveToken(&_SovrynConverter.CallOpts)
}

// PrimaryReserveToken is a free data retrieval call binding the contract method 0x0337e3fb.
//
// Solidity: function primaryReserveToken() view returns(address)
func (_SovrynConverter *SovrynConverterCallerSession) PrimaryReserveToken() (common.Address, error) {
	return _SovrynConverter.Contract.PrimaryReserveToken(&_SovrynConverter.CallOpts)
}

// ReferenceRate is a free data retrieval call binding the contract method 0xa32bff44.
//
// Solidity: function referenceRate() view returns(uint256 n, uint256 d)
func (_SovrynConverter *SovrynConverterCaller) ReferenceRate(opts *bind.CallOpts) (struct {
	N *big.Int
	D *big.Int
}, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "referenceRate")

	outstruct := new(struct {
		N *big.Int
		D *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.N = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.D = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// ReferenceRate is a free data retrieval call binding the contract method 0xa32bff44.
//
// Solidity: function referenceRate() view returns(uint256 n, uint256 d)
func (_SovrynConverter *SovrynConverterSession) ReferenceRate() (struct {
	N *big.Int
	D *big.Int
}, error) {
	return _SovrynConverter.Contract.ReferenceRate(&_SovrynConverter.CallOpts)
}

// ReferenceRate is a free data retrieval call binding the contract method 0xa32bff44.
//
// Solidity: function referenceRate() view returns(uint256 n, uint256 d)
func (_SovrynConverter *SovrynConverterCallerSession) ReferenceRate() (struct {
	N *big.Int
	D *big.Int
}, error) {
	return _SovrynConverter.Contract.ReferenceRate(&_SovrynConverter.CallOpts)
}

// ReferenceRateUpdateTime is a free data retrieval call binding the contract method 0xc3321fb0.
//
// Solidity: function referenceRateUpdateTime() view returns(uint256)
func (_SovrynConverter *SovrynConverterCaller) ReferenceRateUpdateTime(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "referenceRateUpdateTime")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ReferenceRateUpdateTime is a free data retrieval call binding the contract method 0xc3321fb0.
//
// Solidity: function referenceRateUpdateTime() view returns(uint256)
func (_SovrynConverter *SovrynConverterSession) ReferenceRateUpdateTime() (*big.Int, error) {
	return _SovrynConverter.Contract.ReferenceRateUpdateTime(&_SovrynConverter.CallOpts)
}

// ReferenceRateUpdateTime is a free data retrieval call binding the contract method 0xc3321fb0.
//
// Solidity: function referenceRateUpdateTime() view returns(uint256)
func (_SovrynConverter *SovrynConverterCallerSession) ReferenceRateUpdateTime() (*big.Int, error) {
	return _SovrynConverter.Contract.ReferenceRateUpdateTime(&_SovrynConverter.CallOpts)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_SovrynConverter *SovrynConverterCaller) Registry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "registry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_SovrynConverter *SovrynConverterSession) Registry() (common.Address, error) {
	return _SovrynConverter.Contract.Registry(&_SovrynConverter.CallOpts)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_SovrynConverter *SovrynConverterCallerSession) Registry() (common.Address, error) {
	return _SovrynConverter.Contract.Registry(&_SovrynConverter.CallOpts)
}

// RemoveLiquidityReturnAndFee is a free data retrieval call binding the contract method 0x69067d95.
//
// Solidity: function removeLiquidityReturnAndFee(address _poolToken, uint256 _amount) view returns(uint256, uint256)
func (_SovrynConverter *SovrynConverterCaller) RemoveLiquidityReturnAndFee(opts *bind.CallOpts, _poolToken common.Address, _amount *big.Int) (*big.Int, *big.Int, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "removeLiquidityReturnAndFee", _poolToken, _amount)

	if err != nil {
		return *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return out0, out1, err

}

// RemoveLiquidityReturnAndFee is a free data retrieval call binding the contract method 0x69067d95.
//
// Solidity: function removeLiquidityReturnAndFee(address _poolToken, uint256 _amount) view returns(uint256, uint256)
func (_SovrynConverter *SovrynConverterSession) RemoveLiquidityReturnAndFee(_poolToken common.Address, _amount *big.Int) (*big.Int, *big.Int, error) {
	return _SovrynConverter.Contract.RemoveLiquidityReturnAndFee(&_SovrynConverter.CallOpts, _poolToken, _amount)
}

// RemoveLiquidityReturnAndFee is a free data retrieval call binding the contract method 0x69067d95.
//
// Solidity: function removeLiquidityReturnAndFee(address _poolToken, uint256 _amount) view returns(uint256, uint256)
func (_SovrynConverter *SovrynConverterCallerSession) RemoveLiquidityReturnAndFee(_poolToken common.Address, _amount *big.Int) (*big.Int, *big.Int, error) {
	return _SovrynConverter.Contract.RemoveLiquidityReturnAndFee(&_SovrynConverter.CallOpts, _poolToken, _amount)
}

// ReserveAmplifiedBalance is a free data retrieval call binding the contract method 0x2bd3c107.
//
// Solidity: function reserveAmplifiedBalance(address _reserveToken) view returns(uint256)
func (_SovrynConverter *SovrynConverterCaller) ReserveAmplifiedBalance(opts *bind.CallOpts, _reserveToken common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "reserveAmplifiedBalance", _reserveToken)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ReserveAmplifiedBalance is a free data retrieval call binding the contract method 0x2bd3c107.
//
// Solidity: function reserveAmplifiedBalance(address _reserveToken) view returns(uint256)
func (_SovrynConverter *SovrynConverterSession) ReserveAmplifiedBalance(_reserveToken common.Address) (*big.Int, error) {
	return _SovrynConverter.Contract.ReserveAmplifiedBalance(&_SovrynConverter.CallOpts, _reserveToken)
}

// ReserveAmplifiedBalance is a free data retrieval call binding the contract method 0x2bd3c107.
//
// Solidity: function reserveAmplifiedBalance(address _reserveToken) view returns(uint256)
func (_SovrynConverter *SovrynConverterCallerSession) ReserveAmplifiedBalance(_reserveToken common.Address) (*big.Int, error) {
	return _SovrynConverter.Contract.ReserveAmplifiedBalance(&_SovrynConverter.CallOpts, _reserveToken)
}

// ReserveBalance is a free data retrieval call binding the contract method 0xdc8de379.
//
// Solidity: function reserveBalance(address _reserveToken) view returns(uint256)
func (_SovrynConverter *SovrynConverterCaller) ReserveBalance(opts *bind.CallOpts, _reserveToken common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "reserveBalance", _reserveToken)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ReserveBalance is a free data retrieval call binding the contract method 0xdc8de379.
//
// Solidity: function reserveBalance(address _reserveToken) view returns(uint256)
func (_SovrynConverter *SovrynConverterSession) ReserveBalance(_reserveToken common.Address) (*big.Int, error) {
	return _SovrynConverter.Contract.ReserveBalance(&_SovrynConverter.CallOpts, _reserveToken)
}

// ReserveBalance is a free data retrieval call binding the contract method 0xdc8de379.
//
// Solidity: function reserveBalance(address _reserveToken) view returns(uint256)
func (_SovrynConverter *SovrynConverterCallerSession) ReserveBalance(_reserveToken common.Address) (*big.Int, error) {
	return _SovrynConverter.Contract.ReserveBalance(&_SovrynConverter.CallOpts, _reserveToken)
}

// ReserveRatio is a free data retrieval call binding the contract method 0x0c7d5cd8.
//
// Solidity: function reserveRatio() view returns(uint32)
func (_SovrynConverter *SovrynConverterCaller) ReserveRatio(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "reserveRatio")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// ReserveRatio is a free data retrieval call binding the contract method 0x0c7d5cd8.
//
// Solidity: function reserveRatio() view returns(uint32)
func (_SovrynConverter *SovrynConverterSession) ReserveRatio() (uint32, error) {
	return _SovrynConverter.Contract.ReserveRatio(&_SovrynConverter.CallOpts)
}

// ReserveRatio is a free data retrieval call binding the contract method 0x0c7d5cd8.
//
// Solidity: function reserveRatio() view returns(uint32)
func (_SovrynConverter *SovrynConverterCallerSession) ReserveRatio() (uint32, error) {
	return _SovrynConverter.Contract.ReserveRatio(&_SovrynConverter.CallOpts)
}

// ReserveStakedBalance is a free data retrieval call binding the contract method 0x005e319c.
//
// Solidity: function reserveStakedBalance(address _reserveToken) view returns(uint256)
func (_SovrynConverter *SovrynConverterCaller) ReserveStakedBalance(opts *bind.CallOpts, _reserveToken common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "reserveStakedBalance", _reserveToken)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ReserveStakedBalance is a free data retrieval call binding the contract method 0x005e319c.
//
// Solidity: function reserveStakedBalance(address _reserveToken) view returns(uint256)
func (_SovrynConverter *SovrynConverterSession) ReserveStakedBalance(_reserveToken common.Address) (*big.Int, error) {
	return _SovrynConverter.Contract.ReserveStakedBalance(&_SovrynConverter.CallOpts, _reserveToken)
}

// ReserveStakedBalance is a free data retrieval call binding the contract method 0x005e319c.
//
// Solidity: function reserveStakedBalance(address _reserveToken) view returns(uint256)
func (_SovrynConverter *SovrynConverterCallerSession) ReserveStakedBalance(_reserveToken common.Address) (*big.Int, error) {
	return _SovrynConverter.Contract.ReserveStakedBalance(&_SovrynConverter.CallOpts, _reserveToken)
}

// ReserveTokenCount is a free data retrieval call binding the contract method 0x9b99a8e2.
//
// Solidity: function reserveTokenCount() view returns(uint16)
func (_SovrynConverter *SovrynConverterCaller) ReserveTokenCount(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "reserveTokenCount")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// ReserveTokenCount is a free data retrieval call binding the contract method 0x9b99a8e2.
//
// Solidity: function reserveTokenCount() view returns(uint16)
func (_SovrynConverter *SovrynConverterSession) ReserveTokenCount() (uint16, error) {
	return _SovrynConverter.Contract.ReserveTokenCount(&_SovrynConverter.CallOpts)
}

// ReserveTokenCount is a free data retrieval call binding the contract method 0x9b99a8e2.
//
// Solidity: function reserveTokenCount() view returns(uint16)
func (_SovrynConverter *SovrynConverterCallerSession) ReserveTokenCount() (uint16, error) {
	return _SovrynConverter.Contract.ReserveTokenCount(&_SovrynConverter.CallOpts)
}

// ReserveTokens is a free data retrieval call binding the contract method 0xd031370b.
//
// Solidity: function reserveTokens(uint256 ) view returns(address)
func (_SovrynConverter *SovrynConverterCaller) ReserveTokens(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "reserveTokens", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ReserveTokens is a free data retrieval call binding the contract method 0xd031370b.
//
// Solidity: function reserveTokens(uint256 ) view returns(address)
func (_SovrynConverter *SovrynConverterSession) ReserveTokens(arg0 *big.Int) (common.Address, error) {
	return _SovrynConverter.Contract.ReserveTokens(&_SovrynConverter.CallOpts, arg0)
}

// ReserveTokens is a free data retrieval call binding the contract method 0xd031370b.
//
// Solidity: function reserveTokens(uint256 ) view returns(address)
func (_SovrynConverter *SovrynConverterCallerSession) ReserveTokens(arg0 *big.Int) (common.Address, error) {
	return _SovrynConverter.Contract.ReserveTokens(&_SovrynConverter.CallOpts, arg0)
}

// ReserveWeight is a free data retrieval call binding the contract method 0x1cfab290.
//
// Solidity: function reserveWeight(address _reserveToken) view returns(uint32)
func (_SovrynConverter *SovrynConverterCaller) ReserveWeight(opts *bind.CallOpts, _reserveToken common.Address) (uint32, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "reserveWeight", _reserveToken)

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// ReserveWeight is a free data retrieval call binding the contract method 0x1cfab290.
//
// Solidity: function reserveWeight(address _reserveToken) view returns(uint32)
func (_SovrynConverter *SovrynConverterSession) ReserveWeight(_reserveToken common.Address) (uint32, error) {
	return _SovrynConverter.Contract.ReserveWeight(&_SovrynConverter.CallOpts, _reserveToken)
}

// ReserveWeight is a free data retrieval call binding the contract method 0x1cfab290.
//
// Solidity: function reserveWeight(address _reserveToken) view returns(uint32)
func (_SovrynConverter *SovrynConverterCallerSession) ReserveWeight(_reserveToken common.Address) (uint32, error) {
	return _SovrynConverter.Contract.ReserveWeight(&_SovrynConverter.CallOpts, _reserveToken)
}

// Reserves is a free data retrieval call binding the contract method 0xd66bd524.
//
// Solidity: function reserves(address ) view returns(uint256 balance, uint32 weight, bool deprecated1, bool deprecated2, bool isSet)
func (_SovrynConverter *SovrynConverterCaller) Reserves(opts *bind.CallOpts, arg0 common.Address) (struct {
	Balance     *big.Int
	Weight      uint32
	Deprecated1 bool
	Deprecated2 bool
	IsSet       bool
}, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "reserves", arg0)

	outstruct := new(struct {
		Balance     *big.Int
		Weight      uint32
		Deprecated1 bool
		Deprecated2 bool
		IsSet       bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Balance = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Weight = *abi.ConvertType(out[1], new(uint32)).(*uint32)
	outstruct.Deprecated1 = *abi.ConvertType(out[2], new(bool)).(*bool)
	outstruct.Deprecated2 = *abi.ConvertType(out[3], new(bool)).(*bool)
	outstruct.IsSet = *abi.ConvertType(out[4], new(bool)).(*bool)

	return *outstruct, err

}

// Reserves is a free data retrieval call binding the contract method 0xd66bd524.
//
// Solidity: function reserves(address ) view returns(uint256 balance, uint32 weight, bool deprecated1, bool deprecated2, bool isSet)
func (_SovrynConverter *SovrynConverterSession) Reserves(arg0 common.Address) (struct {
	Balance     *big.Int
	Weight      uint32
	Deprecated1 bool
	Deprecated2 bool
	IsSet       bool
}, error) {
	return _SovrynConverter.Contract.Reserves(&_SovrynConverter.CallOpts, arg0)
}

// Reserves is a free data retrieval call binding the contract method 0xd66bd524.
//
// Solidity: function reserves(address ) view returns(uint256 balance, uint32 weight, bool deprecated1, bool deprecated2, bool isSet)
func (_SovrynConverter *SovrynConverterCallerSession) Reserves(arg0 common.Address) (struct {
	Balance     *big.Int
	Weight      uint32
	Deprecated1 bool
	Deprecated2 bool
	IsSet       bool
}, error) {
	return _SovrynConverter.Contract.Reserves(&_SovrynConverter.CallOpts, arg0)
}

// SecondaryReserveToken is a free data retrieval call binding the contract method 0xdc75eb9a.
//
// Solidity: function secondaryReserveToken() view returns(address)
func (_SovrynConverter *SovrynConverterCaller) SecondaryReserveToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "secondaryReserveToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SecondaryReserveToken is a free data retrieval call binding the contract method 0xdc75eb9a.
//
// Solidity: function secondaryReserveToken() view returns(address)
func (_SovrynConverter *SovrynConverterSession) SecondaryReserveToken() (common.Address, error) {
	return _SovrynConverter.Contract.SecondaryReserveToken(&_SovrynConverter.CallOpts)
}

// SecondaryReserveToken is a free data retrieval call binding the contract method 0xdc75eb9a.
//
// Solidity: function secondaryReserveToken() view returns(address)
func (_SovrynConverter *SovrynConverterCallerSession) SecondaryReserveToken() (common.Address, error) {
	return _SovrynConverter.Contract.SecondaryReserveToken(&_SovrynConverter.CallOpts)
}

// TargetAmountAndFee is a free data retrieval call binding the contract method 0xaf94b8d8.
//
// Solidity: function targetAmountAndFee(address _sourceToken, address _targetToken, uint256 _amount) view returns(uint256, uint256)
func (_SovrynConverter *SovrynConverterCaller) TargetAmountAndFee(opts *bind.CallOpts, _sourceToken common.Address, _targetToken common.Address, _amount *big.Int) (*big.Int, *big.Int, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "targetAmountAndFee", _sourceToken, _targetToken, _amount)

	if err != nil {
		return *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return out0, out1, err

}

// TargetAmountAndFee is a free data retrieval call binding the contract method 0xaf94b8d8.
//
// Solidity: function targetAmountAndFee(address _sourceToken, address _targetToken, uint256 _amount) view returns(uint256, uint256)
func (_SovrynConverter *SovrynConverterSession) TargetAmountAndFee(_sourceToken common.Address, _targetToken common.Address, _amount *big.Int) (*big.Int, *big.Int, error) {
	return _SovrynConverter.Contract.TargetAmountAndFee(&_SovrynConverter.CallOpts, _sourceToken, _targetToken, _amount)
}

// TargetAmountAndFee is a free data retrieval call binding the contract method 0xaf94b8d8.
//
// Solidity: function targetAmountAndFee(address _sourceToken, address _targetToken, uint256 _amount) view returns(uint256, uint256)
func (_SovrynConverter *SovrynConverterCallerSession) TargetAmountAndFee(_sourceToken common.Address, _targetToken common.Address, _amount *big.Int) (*big.Int, *big.Int, error) {
	return _SovrynConverter.Contract.TargetAmountAndFee(&_SovrynConverter.CallOpts, _sourceToken, _targetToken, _amount)
}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_SovrynConverter *SovrynConverterCaller) Token(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "token")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_SovrynConverter *SovrynConverterSession) Token() (common.Address, error) {
	return _SovrynConverter.Contract.Token(&_SovrynConverter.CallOpts)
}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_SovrynConverter *SovrynConverterCallerSession) Token() (common.Address, error) {
	return _SovrynConverter.Contract.Token(&_SovrynConverter.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(uint16)
func (_SovrynConverter *SovrynConverterCaller) Version(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _SovrynConverter.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(uint16)
func (_SovrynConverter *SovrynConverterSession) Version() (uint16, error) {
	return _SovrynConverter.Contract.Version(&_SovrynConverter.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(uint16)
func (_SovrynConverter *SovrynConverterCallerSession) Version() (uint16, error) {
	return _SovrynConverter.Contract.Version(&_SovrynConverter.CallOpts)
}

// AcceptAnchorOwnership is a paid mutator transaction binding the contract method 0xcdc91c69.
//
// Solidity: function acceptAnchorOwnership() returns()
func (_SovrynConverter *SovrynConverterTransactor) AcceptAnchorOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "acceptAnchorOwnership")
}

// AcceptAnchorOwnership is a paid mutator transaction binding the contract method 0xcdc91c69.
//
// Solidity: function acceptAnchorOwnership() returns()
func (_SovrynConverter *SovrynConverterSession) AcceptAnchorOwnership() (*types.Transaction, error) {
	return _SovrynConverter.Contract.AcceptAnchorOwnership(&_SovrynConverter.TransactOpts)
}

// AcceptAnchorOwnership is a paid mutator transaction binding the contract method 0xcdc91c69.
//
// Solidity: function acceptAnchorOwnership() returns()
func (_SovrynConverter *SovrynConverterTransactorSession) AcceptAnchorOwnership() (*types.Transaction, error) {
	return _SovrynConverter.Contract.AcceptAnchorOwnership(&_SovrynConverter.TransactOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_SovrynConverter *SovrynConverterTransactor) AcceptOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "acceptOwnership")
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_SovrynConverter *SovrynConverterSession) AcceptOwnership() (*types.Transaction, error) {
	return _SovrynConverter.Contract.AcceptOwnership(&_SovrynConverter.TransactOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_SovrynConverter *SovrynConverterTransactorSession) AcceptOwnership() (*types.Transaction, error) {
	return _SovrynConverter.Contract.AcceptOwnership(&_SovrynConverter.TransactOpts)
}

// AcceptTokenOwnership is a paid mutator transaction binding the contract method 0x38a5e016.
//
// Solidity: function acceptTokenOwnership() returns()
func (_SovrynConverter *SovrynConverterTransactor) AcceptTokenOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "acceptTokenOwnership")
}

// AcceptTokenOwnership is a paid mutator transaction binding the contract method 0x38a5e016.
//
// Solidity: function acceptTokenOwnership() returns()
func (_SovrynConverter *SovrynConverterSession) AcceptTokenOwnership() (*types.Transaction, error) {
	return _SovrynConverter.Contract.AcceptTokenOwnership(&_SovrynConverter.TransactOpts)
}

// AcceptTokenOwnership is a paid mutator transaction binding the contract method 0x38a5e016.
//
// Solidity: function acceptTokenOwnership() returns()
func (_SovrynConverter *SovrynConverterTransactorSession) AcceptTokenOwnership() (*types.Transaction, error) {
	return _SovrynConverter.Contract.AcceptTokenOwnership(&_SovrynConverter.TransactOpts)
}

// Activate is a paid mutator transaction binding the contract method 0x119b90cd.
//
// Solidity: function activate(address _primaryReserveToken, address _primaryReserveOracle, address _secondaryReserveOracle) returns()
func (_SovrynConverter *SovrynConverterTransactor) Activate(opts *bind.TransactOpts, _primaryReserveToken common.Address, _primaryReserveOracle common.Address, _secondaryReserveOracle common.Address) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "activate", _primaryReserveToken, _primaryReserveOracle, _secondaryReserveOracle)
}

// Activate is a paid mutator transaction binding the contract method 0x119b90cd.
//
// Solidity: function activate(address _primaryReserveToken, address _primaryReserveOracle, address _secondaryReserveOracle) returns()
func (_SovrynConverter *SovrynConverterSession) Activate(_primaryReserveToken common.Address, _primaryReserveOracle common.Address, _secondaryReserveOracle common.Address) (*types.Transaction, error) {
	return _SovrynConverter.Contract.Activate(&_SovrynConverter.TransactOpts, _primaryReserveToken, _primaryReserveOracle, _secondaryReserveOracle)
}

// Activate is a paid mutator transaction binding the contract method 0x119b90cd.
//
// Solidity: function activate(address _primaryReserveToken, address _primaryReserveOracle, address _secondaryReserveOracle) returns()
func (_SovrynConverter *SovrynConverterTransactorSession) Activate(_primaryReserveToken common.Address, _primaryReserveOracle common.Address, _secondaryReserveOracle common.Address) (*types.Transaction, error) {
	return _SovrynConverter.Contract.Activate(&_SovrynConverter.TransactOpts, _primaryReserveToken, _primaryReserveOracle, _secondaryReserveOracle)
}

// AddLiquidity is a paid mutator transaction binding the contract method 0x55776b77.
//
// Solidity: function addLiquidity(address _reserveToken, uint256 _amount, uint256 _minReturn) payable returns(uint256)
func (_SovrynConverter *SovrynConverterTransactor) AddLiquidity(opts *bind.TransactOpts, _reserveToken common.Address, _amount *big.Int, _minReturn *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "addLiquidity", _reserveToken, _amount, _minReturn)
}

// AddLiquidity is a paid mutator transaction binding the contract method 0x55776b77.
//
// Solidity: function addLiquidity(address _reserveToken, uint256 _amount, uint256 _minReturn) payable returns(uint256)
func (_SovrynConverter *SovrynConverterSession) AddLiquidity(_reserveToken common.Address, _amount *big.Int, _minReturn *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.Contract.AddLiquidity(&_SovrynConverter.TransactOpts, _reserveToken, _amount, _minReturn)
}

// AddLiquidity is a paid mutator transaction binding the contract method 0x55776b77.
//
// Solidity: function addLiquidity(address _reserveToken, uint256 _amount, uint256 _minReturn) payable returns(uint256)
func (_SovrynConverter *SovrynConverterTransactorSession) AddLiquidity(_reserveToken common.Address, _amount *big.Int, _minReturn *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.Contract.AddLiquidity(&_SovrynConverter.TransactOpts, _reserveToken, _amount, _minReturn)
}

// AddReserve is a paid mutator transaction binding the contract method 0x6a49d2c4.
//
// Solidity: function addReserve(address _token, uint32 _weight) returns()
func (_SovrynConverter *SovrynConverterTransactor) AddReserve(opts *bind.TransactOpts, _token common.Address, _weight uint32) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "addReserve", _token, _weight)
}

// AddReserve is a paid mutator transaction binding the contract method 0x6a49d2c4.
//
// Solidity: function addReserve(address _token, uint32 _weight) returns()
func (_SovrynConverter *SovrynConverterSession) AddReserve(_token common.Address, _weight uint32) (*types.Transaction, error) {
	return _SovrynConverter.Contract.AddReserve(&_SovrynConverter.TransactOpts, _token, _weight)
}

// AddReserve is a paid mutator transaction binding the contract method 0x6a49d2c4.
//
// Solidity: function addReserve(address _token, uint32 _weight) returns()
func (_SovrynConverter *SovrynConverterTransactorSession) AddReserve(_token common.Address, _weight uint32) (*types.Transaction, error) {
	return _SovrynConverter.Contract.AddReserve(&_SovrynConverter.TransactOpts, _token, _weight)
}

// Convert is a paid mutator transaction binding the contract method 0xe8dc12ff.
//
// Solidity: function convert(address _sourceToken, address _targetToken, uint256 _amount, address _trader, address _beneficiary) payable returns(uint256)
func (_SovrynConverter *SovrynConverterTransactor) Convert(opts *bind.TransactOpts, _sourceToken common.Address, _targetToken common.Address, _amount *big.Int, _trader common.Address, _beneficiary common.Address) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "convert", _sourceToken, _targetToken, _amount, _trader, _beneficiary)
}

// Convert is a paid mutator transaction binding the contract method 0xe8dc12ff.
//
// Solidity: function convert(address _sourceToken, address _targetToken, uint256 _amount, address _trader, address _beneficiary) payable returns(uint256)
func (_SovrynConverter *SovrynConverterSession) Convert(_sourceToken common.Address, _targetToken common.Address, _amount *big.Int, _trader common.Address, _beneficiary common.Address) (*types.Transaction, error) {
	return _SovrynConverter.Contract.Convert(&_SovrynConverter.TransactOpts, _sourceToken, _targetToken, _amount, _trader, _beneficiary)
}

// Convert is a paid mutator transaction binding the contract method 0xe8dc12ff.
//
// Solidity: function convert(address _sourceToken, address _targetToken, uint256 _amount, address _trader, address _beneficiary) payable returns(uint256)
func (_SovrynConverter *SovrynConverterTransactorSession) Convert(_sourceToken common.Address, _targetToken common.Address, _amount *big.Int, _trader common.Address, _beneficiary common.Address) (*types.Transaction, error) {
	return _SovrynConverter.Contract.Convert(&_SovrynConverter.TransactOpts, _sourceToken, _targetToken, _amount, _trader, _beneficiary)
}

// DisableMaxStakedBalances is a paid mutator transaction binding the contract method 0x16912f96.
//
// Solidity: function disableMaxStakedBalances() returns()
func (_SovrynConverter *SovrynConverterTransactor) DisableMaxStakedBalances(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "disableMaxStakedBalances")
}

// DisableMaxStakedBalances is a paid mutator transaction binding the contract method 0x16912f96.
//
// Solidity: function disableMaxStakedBalances() returns()
func (_SovrynConverter *SovrynConverterSession) DisableMaxStakedBalances() (*types.Transaction, error) {
	return _SovrynConverter.Contract.DisableMaxStakedBalances(&_SovrynConverter.TransactOpts)
}

// DisableMaxStakedBalances is a paid mutator transaction binding the contract method 0x16912f96.
//
// Solidity: function disableMaxStakedBalances() returns()
func (_SovrynConverter *SovrynConverterTransactorSession) DisableMaxStakedBalances() (*types.Transaction, error) {
	return _SovrynConverter.Contract.DisableMaxStakedBalances(&_SovrynConverter.TransactOpts)
}

// RemoveLiquidity is a paid mutator transaction binding the contract method 0xe38192e3.
//
// Solidity: function removeLiquidity(address _poolToken, uint256 _amount, uint256 _minReturn) returns(uint256)
func (_SovrynConverter *SovrynConverterTransactor) RemoveLiquidity(opts *bind.TransactOpts, _poolToken common.Address, _amount *big.Int, _minReturn *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "removeLiquidity", _poolToken, _amount, _minReturn)
}

// RemoveLiquidity is a paid mutator transaction binding the contract method 0xe38192e3.
//
// Solidity: function removeLiquidity(address _poolToken, uint256 _amount, uint256 _minReturn) returns(uint256)
func (_SovrynConverter *SovrynConverterSession) RemoveLiquidity(_poolToken common.Address, _amount *big.Int, _minReturn *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.Contract.RemoveLiquidity(&_SovrynConverter.TransactOpts, _poolToken, _amount, _minReturn)
}

// RemoveLiquidity is a paid mutator transaction binding the contract method 0xe38192e3.
//
// Solidity: function removeLiquidity(address _poolToken, uint256 _amount, uint256 _minReturn) returns(uint256)
func (_SovrynConverter *SovrynConverterTransactorSession) RemoveLiquidity(_poolToken common.Address, _amount *big.Int, _minReturn *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.Contract.RemoveLiquidity(&_SovrynConverter.TransactOpts, _poolToken, _amount, _minReturn)
}

// RestoreRegistry is a paid mutator transaction binding the contract method 0xb4a176d3.
//
// Solidity: function restoreRegistry() returns()
func (_SovrynConverter *SovrynConverterTransactor) RestoreRegistry(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "restoreRegistry")
}

// RestoreRegistry is a paid mutator transaction binding the contract method 0xb4a176d3.
//
// Solidity: function restoreRegistry() returns()
func (_SovrynConverter *SovrynConverterSession) RestoreRegistry() (*types.Transaction, error) {
	return _SovrynConverter.Contract.RestoreRegistry(&_SovrynConverter.TransactOpts)
}

// RestoreRegistry is a paid mutator transaction binding the contract method 0xb4a176d3.
//
// Solidity: function restoreRegistry() returns()
func (_SovrynConverter *SovrynConverterTransactorSession) RestoreRegistry() (*types.Transaction, error) {
	return _SovrynConverter.Contract.RestoreRegistry(&_SovrynConverter.TransactOpts)
}

// RestrictRegistryUpdate is a paid mutator transaction binding the contract method 0x024c7ec7.
//
// Solidity: function restrictRegistryUpdate(bool _onlyOwnerCanUpdateRegistry) returns()
func (_SovrynConverter *SovrynConverterTransactor) RestrictRegistryUpdate(opts *bind.TransactOpts, _onlyOwnerCanUpdateRegistry bool) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "restrictRegistryUpdate", _onlyOwnerCanUpdateRegistry)
}

// RestrictRegistryUpdate is a paid mutator transaction binding the contract method 0x024c7ec7.
//
// Solidity: function restrictRegistryUpdate(bool _onlyOwnerCanUpdateRegistry) returns()
func (_SovrynConverter *SovrynConverterSession) RestrictRegistryUpdate(_onlyOwnerCanUpdateRegistry bool) (*types.Transaction, error) {
	return _SovrynConverter.Contract.RestrictRegistryUpdate(&_SovrynConverter.TransactOpts, _onlyOwnerCanUpdateRegistry)
}

// RestrictRegistryUpdate is a paid mutator transaction binding the contract method 0x024c7ec7.
//
// Solidity: function restrictRegistryUpdate(bool _onlyOwnerCanUpdateRegistry) returns()
func (_SovrynConverter *SovrynConverterTransactorSession) RestrictRegistryUpdate(_onlyOwnerCanUpdateRegistry bool) (*types.Transaction, error) {
	return _SovrynConverter.Contract.RestrictRegistryUpdate(&_SovrynConverter.TransactOpts, _onlyOwnerCanUpdateRegistry)
}

// SetConversionFee is a paid mutator transaction binding the contract method 0xecbca55d.
//
// Solidity: function setConversionFee(uint32 _conversionFee) returns()
func (_SovrynConverter *SovrynConverterTransactor) SetConversionFee(opts *bind.TransactOpts, _conversionFee uint32) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "setConversionFee", _conversionFee)
}

// SetConversionFee is a paid mutator transaction binding the contract method 0xecbca55d.
//
// Solidity: function setConversionFee(uint32 _conversionFee) returns()
func (_SovrynConverter *SovrynConverterSession) SetConversionFee(_conversionFee uint32) (*types.Transaction, error) {
	return _SovrynConverter.Contract.SetConversionFee(&_SovrynConverter.TransactOpts, _conversionFee)
}

// SetConversionFee is a paid mutator transaction binding the contract method 0xecbca55d.
//
// Solidity: function setConversionFee(uint32 _conversionFee) returns()
func (_SovrynConverter *SovrynConverterTransactorSession) SetConversionFee(_conversionFee uint32) (*types.Transaction, error) {
	return _SovrynConverter.Contract.SetConversionFee(&_SovrynConverter.TransactOpts, _conversionFee)
}

// SetConversionWhitelist is a paid mutator transaction binding the contract method 0x4af80f0e.
//
// Solidity: function setConversionWhitelist(address _whitelist) returns()
func (_SovrynConverter *SovrynConverterTransactor) SetConversionWhitelist(opts *bind.TransactOpts, _whitelist common.Address) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "setConversionWhitelist", _whitelist)
}

// SetConversionWhitelist is a paid mutator transaction binding the contract method 0x4af80f0e.
//
// Solidity: function setConversionWhitelist(address _whitelist) returns()
func (_SovrynConverter *SovrynConverterSession) SetConversionWhitelist(_whitelist common.Address) (*types.Transaction, error) {
	return _SovrynConverter.Contract.SetConversionWhitelist(&_SovrynConverter.TransactOpts, _whitelist)
}

// SetConversionWhitelist is a paid mutator transaction binding the contract method 0x4af80f0e.
//
// Solidity: function setConversionWhitelist(address _whitelist) returns()
func (_SovrynConverter *SovrynConverterTransactorSession) SetConversionWhitelist(_whitelist common.Address) (*types.Transaction, error) {
	return _SovrynConverter.Contract.SetConversionWhitelist(&_SovrynConverter.TransactOpts, _whitelist)
}

// SetDynamicFeeFactor is a paid mutator transaction binding the contract method 0x69d1354a.
//
// Solidity: function setDynamicFeeFactor(uint256 _dynamicFeeFactor) returns()
func (_SovrynConverter *SovrynConverterTransactor) SetDynamicFeeFactor(opts *bind.TransactOpts, _dynamicFeeFactor *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "setDynamicFeeFactor", _dynamicFeeFactor)
}

// SetDynamicFeeFactor is a paid mutator transaction binding the contract method 0x69d1354a.
//
// Solidity: function setDynamicFeeFactor(uint256 _dynamicFeeFactor) returns()
func (_SovrynConverter *SovrynConverterSession) SetDynamicFeeFactor(_dynamicFeeFactor *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.Contract.SetDynamicFeeFactor(&_SovrynConverter.TransactOpts, _dynamicFeeFactor)
}

// SetDynamicFeeFactor is a paid mutator transaction binding the contract method 0x69d1354a.
//
// Solidity: function setDynamicFeeFactor(uint256 _dynamicFeeFactor) returns()
func (_SovrynConverter *SovrynConverterTransactorSession) SetDynamicFeeFactor(_dynamicFeeFactor *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.Contract.SetDynamicFeeFactor(&_SovrynConverter.TransactOpts, _dynamicFeeFactor)
}

// SetMaxStakedBalances is a paid mutator transaction binding the contract method 0x46749468.
//
// Solidity: function setMaxStakedBalances(uint256 _reserve1MaxStakedBalance, uint256 _reserve2MaxStakedBalance) returns()
func (_SovrynConverter *SovrynConverterTransactor) SetMaxStakedBalances(opts *bind.TransactOpts, _reserve1MaxStakedBalance *big.Int, _reserve2MaxStakedBalance *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "setMaxStakedBalances", _reserve1MaxStakedBalance, _reserve2MaxStakedBalance)
}

// SetMaxStakedBalances is a paid mutator transaction binding the contract method 0x46749468.
//
// Solidity: function setMaxStakedBalances(uint256 _reserve1MaxStakedBalance, uint256 _reserve2MaxStakedBalance) returns()
func (_SovrynConverter *SovrynConverterSession) SetMaxStakedBalances(_reserve1MaxStakedBalance *big.Int, _reserve2MaxStakedBalance *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.Contract.SetMaxStakedBalances(&_SovrynConverter.TransactOpts, _reserve1MaxStakedBalance, _reserve2MaxStakedBalance)
}

// SetMaxStakedBalances is a paid mutator transaction binding the contract method 0x46749468.
//
// Solidity: function setMaxStakedBalances(uint256 _reserve1MaxStakedBalance, uint256 _reserve2MaxStakedBalance) returns()
func (_SovrynConverter *SovrynConverterTransactorSession) SetMaxStakedBalances(_reserve1MaxStakedBalance *big.Int, _reserve2MaxStakedBalance *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.Contract.SetMaxStakedBalances(&_SovrynConverter.TransactOpts, _reserve1MaxStakedBalance, _reserve2MaxStakedBalance)
}

// SetReserveStakedBalance is a paid mutator transaction binding the contract method 0xbf7da6ba.
//
// Solidity: function setReserveStakedBalance(address _reserveToken, uint256 _balance) returns()
func (_SovrynConverter *SovrynConverterTransactor) SetReserveStakedBalance(opts *bind.TransactOpts, _reserveToken common.Address, _balance *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "setReserveStakedBalance", _reserveToken, _balance)
}

// SetReserveStakedBalance is a paid mutator transaction binding the contract method 0xbf7da6ba.
//
// Solidity: function setReserveStakedBalance(address _reserveToken, uint256 _balance) returns()
func (_SovrynConverter *SovrynConverterSession) SetReserveStakedBalance(_reserveToken common.Address, _balance *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.Contract.SetReserveStakedBalance(&_SovrynConverter.TransactOpts, _reserveToken, _balance)
}

// SetReserveStakedBalance is a paid mutator transaction binding the contract method 0xbf7da6ba.
//
// Solidity: function setReserveStakedBalance(address _reserveToken, uint256 _balance) returns()
func (_SovrynConverter *SovrynConverterTransactorSession) SetReserveStakedBalance(_reserveToken common.Address, _balance *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.Contract.SetReserveStakedBalance(&_SovrynConverter.TransactOpts, _reserveToken, _balance)
}

// TransferAnchorOwnership is a paid mutator transaction binding the contract method 0x67b6d57c.
//
// Solidity: function transferAnchorOwnership(address _newOwner) returns()
func (_SovrynConverter *SovrynConverterTransactor) TransferAnchorOwnership(opts *bind.TransactOpts, _newOwner common.Address) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "transferAnchorOwnership", _newOwner)
}

// TransferAnchorOwnership is a paid mutator transaction binding the contract method 0x67b6d57c.
//
// Solidity: function transferAnchorOwnership(address _newOwner) returns()
func (_SovrynConverter *SovrynConverterSession) TransferAnchorOwnership(_newOwner common.Address) (*types.Transaction, error) {
	return _SovrynConverter.Contract.TransferAnchorOwnership(&_SovrynConverter.TransactOpts, _newOwner)
}

// TransferAnchorOwnership is a paid mutator transaction binding the contract method 0x67b6d57c.
//
// Solidity: function transferAnchorOwnership(address _newOwner) returns()
func (_SovrynConverter *SovrynConverterTransactorSession) TransferAnchorOwnership(_newOwner common.Address) (*types.Transaction, error) {
	return _SovrynConverter.Contract.TransferAnchorOwnership(&_SovrynConverter.TransactOpts, _newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address _newOwner) returns()
func (_SovrynConverter *SovrynConverterTransactor) TransferOwnership(opts *bind.TransactOpts, _newOwner common.Address) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "transferOwnership", _newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address _newOwner) returns()
func (_SovrynConverter *SovrynConverterSession) TransferOwnership(_newOwner common.Address) (*types.Transaction, error) {
	return _SovrynConverter.Contract.TransferOwnership(&_SovrynConverter.TransactOpts, _newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address _newOwner) returns()
func (_SovrynConverter *SovrynConverterTransactorSession) TransferOwnership(_newOwner common.Address) (*types.Transaction, error) {
	return _SovrynConverter.Contract.TransferOwnership(&_SovrynConverter.TransactOpts, _newOwner)
}

// TransferTokenOwnership is a paid mutator transaction binding the contract method 0x21e6b53d.
//
// Solidity: function transferTokenOwnership(address _newOwner) returns()
func (_SovrynConverter *SovrynConverterTransactor) TransferTokenOwnership(opts *bind.TransactOpts, _newOwner common.Address) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "transferTokenOwnership", _newOwner)
}

// TransferTokenOwnership is a paid mutator transaction binding the contract method 0x21e6b53d.
//
// Solidity: function transferTokenOwnership(address _newOwner) returns()
func (_SovrynConverter *SovrynConverterSession) TransferTokenOwnership(_newOwner common.Address) (*types.Transaction, error) {
	return _SovrynConverter.Contract.TransferTokenOwnership(&_SovrynConverter.TransactOpts, _newOwner)
}

// TransferTokenOwnership is a paid mutator transaction binding the contract method 0x21e6b53d.
//
// Solidity: function transferTokenOwnership(address _newOwner) returns()
func (_SovrynConverter *SovrynConverterTransactorSession) TransferTokenOwnership(_newOwner common.Address) (*types.Transaction, error) {
	return _SovrynConverter.Contract.TransferTokenOwnership(&_SovrynConverter.TransactOpts, _newOwner)
}

// UpdateRegistry is a paid mutator transaction binding the contract method 0x49d10b64.
//
// Solidity: function updateRegistry() returns()
func (_SovrynConverter *SovrynConverterTransactor) UpdateRegistry(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "updateRegistry")
}

// UpdateRegistry is a paid mutator transaction binding the contract method 0x49d10b64.
//
// Solidity: function updateRegistry() returns()
func (_SovrynConverter *SovrynConverterSession) UpdateRegistry() (*types.Transaction, error) {
	return _SovrynConverter.Contract.UpdateRegistry(&_SovrynConverter.TransactOpts)
}

// UpdateRegistry is a paid mutator transaction binding the contract method 0x49d10b64.
//
// Solidity: function updateRegistry() returns()
func (_SovrynConverter *SovrynConverterTransactorSession) UpdateRegistry() (*types.Transaction, error) {
	return _SovrynConverter.Contract.UpdateRegistry(&_SovrynConverter.TransactOpts)
}

// Upgrade is a paid mutator transaction binding the contract method 0xd55ec697.
//
// Solidity: function upgrade() returns()
func (_SovrynConverter *SovrynConverterTransactor) Upgrade(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "upgrade")
}

// Upgrade is a paid mutator transaction binding the contract method 0xd55ec697.
//
// Solidity: function upgrade() returns()
func (_SovrynConverter *SovrynConverterSession) Upgrade() (*types.Transaction, error) {
	return _SovrynConverter.Contract.Upgrade(&_SovrynConverter.TransactOpts)
}

// Upgrade is a paid mutator transaction binding the contract method 0xd55ec697.
//
// Solidity: function upgrade() returns()
func (_SovrynConverter *SovrynConverterTransactorSession) Upgrade() (*types.Transaction, error) {
	return _SovrynConverter.Contract.Upgrade(&_SovrynConverter.TransactOpts)
}

// WithdrawETH is a paid mutator transaction binding the contract method 0x690d8320.
//
// Solidity: function withdrawETH(address _to) returns()
func (_SovrynConverter *SovrynConverterTransactor) WithdrawETH(opts *bind.TransactOpts, _to common.Address) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "withdrawETH", _to)
}

// WithdrawETH is a paid mutator transaction binding the contract method 0x690d8320.
//
// Solidity: function withdrawETH(address _to) returns()
func (_SovrynConverter *SovrynConverterSession) WithdrawETH(_to common.Address) (*types.Transaction, error) {
	return _SovrynConverter.Contract.WithdrawETH(&_SovrynConverter.TransactOpts, _to)
}

// WithdrawETH is a paid mutator transaction binding the contract method 0x690d8320.
//
// Solidity: function withdrawETH(address _to) returns()
func (_SovrynConverter *SovrynConverterTransactorSession) WithdrawETH(_to common.Address) (*types.Transaction, error) {
	return _SovrynConverter.Contract.WithdrawETH(&_SovrynConverter.TransactOpts, _to)
}

// WithdrawFromAnchor is a paid mutator transaction binding the contract method 0x395900d4.
//
// Solidity: function withdrawFromAnchor(address _token, address _to, uint256 _amount) returns()
func (_SovrynConverter *SovrynConverterTransactor) WithdrawFromAnchor(opts *bind.TransactOpts, _token common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "withdrawFromAnchor", _token, _to, _amount)
}

// WithdrawFromAnchor is a paid mutator transaction binding the contract method 0x395900d4.
//
// Solidity: function withdrawFromAnchor(address _token, address _to, uint256 _amount) returns()
func (_SovrynConverter *SovrynConverterSession) WithdrawFromAnchor(_token common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.Contract.WithdrawFromAnchor(&_SovrynConverter.TransactOpts, _token, _to, _amount)
}

// WithdrawFromAnchor is a paid mutator transaction binding the contract method 0x395900d4.
//
// Solidity: function withdrawFromAnchor(address _token, address _to, uint256 _amount) returns()
func (_SovrynConverter *SovrynConverterTransactorSession) WithdrawFromAnchor(_token common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.Contract.WithdrawFromAnchor(&_SovrynConverter.TransactOpts, _token, _to, _amount)
}

// WithdrawTokens is a paid mutator transaction binding the contract method 0x5e35359e.
//
// Solidity: function withdrawTokens(address _token, address _to, uint256 _amount) returns()
func (_SovrynConverter *SovrynConverterTransactor) WithdrawTokens(opts *bind.TransactOpts, _token common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.contract.Transact(opts, "withdrawTokens", _token, _to, _amount)
}

// WithdrawTokens is a paid mutator transaction binding the contract method 0x5e35359e.
//
// Solidity: function withdrawTokens(address _token, address _to, uint256 _amount) returns()
func (_SovrynConverter *SovrynConverterSession) WithdrawTokens(_token common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.Contract.WithdrawTokens(&_SovrynConverter.TransactOpts, _token, _to, _amount)
}

// WithdrawTokens is a paid mutator transaction binding the contract method 0x5e35359e.
//
// Solidity: function withdrawTokens(address _token, address _to, uint256 _amount) returns()
func (_SovrynConverter *SovrynConverterTransactorSession) WithdrawTokens(_token common.Address, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _SovrynConverter.Contract.WithdrawTokens(&_SovrynConverter.TransactOpts, _token, _to, _amount)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_SovrynConverter *SovrynConverterTransactor) Fallback(opts *bind.TransactOpts, calldata []byte) (*types.Transaction, error) {
	return _SovrynConverter.contract.RawTransact(opts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_SovrynConverter *SovrynConverterSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _SovrynConverter.Contract.Fallback(&_SovrynConverter.TransactOpts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_SovrynConverter *SovrynConverterTransactorSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _SovrynConverter.Contract.Fallback(&_SovrynConverter.TransactOpts, calldata)
}

// SovrynConverterActivationIterator is returned from FilterActivation and is used to iterate over the raw logs and unpacked data for Activation events raised by the SovrynConverter contract.
type SovrynConverterActivationIterator struct {
	Event *SovrynConverterActivation // Event containing the contract specifics and raw log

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
func (it *SovrynConverterActivationIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SovrynConverterActivation)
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
		it.Event = new(SovrynConverterActivation)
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
func (it *SovrynConverterActivationIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SovrynConverterActivationIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SovrynConverterActivation represents a Activation event raised by the SovrynConverter contract.
type SovrynConverterActivation struct {
	Type      uint16
	Anchor    common.Address
	Activated bool
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterActivation is a free log retrieval operation binding the contract event 0x6b08c2e2c9969e55a647a764db9b554d64dc42f1a704da11a6d5b129ad163f2c.
//
// Solidity: event Activation(uint16 indexed _type, address indexed _anchor, bool indexed _activated)
func (_SovrynConverter *SovrynConverterFilterer) FilterActivation(opts *bind.FilterOpts, _type []uint16, _anchor []common.Address, _activated []bool) (*SovrynConverterActivationIterator, error) {

	var _typeRule []interface{}
	for _, _typeItem := range _type {
		_typeRule = append(_typeRule, _typeItem)
	}
	var _anchorRule []interface{}
	for _, _anchorItem := range _anchor {
		_anchorRule = append(_anchorRule, _anchorItem)
	}
	var _activatedRule []interface{}
	for _, _activatedItem := range _activated {
		_activatedRule = append(_activatedRule, _activatedItem)
	}

	logs, sub, err := _SovrynConverter.contract.FilterLogs(opts, "Activation", _typeRule, _anchorRule, _activatedRule)
	if err != nil {
		return nil, err
	}
	return &SovrynConverterActivationIterator{contract: _SovrynConverter.contract, event: "Activation", logs: logs, sub: sub}, nil
}

// WatchActivation is a free log subscription operation binding the contract event 0x6b08c2e2c9969e55a647a764db9b554d64dc42f1a704da11a6d5b129ad163f2c.
//
// Solidity: event Activation(uint16 indexed _type, address indexed _anchor, bool indexed _activated)
func (_SovrynConverter *SovrynConverterFilterer) WatchActivation(opts *bind.WatchOpts, sink chan<- *SovrynConverterActivation, _type []uint16, _anchor []common.Address, _activated []bool) (event.Subscription, error) {

	var _typeRule []interface{}
	for _, _typeItem := range _type {
		_typeRule = append(_typeRule, _typeItem)
	}
	var _anchorRule []interface{}
	for _, _anchorItem := range _anchor {
		_anchorRule = append(_anchorRule, _anchorItem)
	}
	var _activatedRule []interface{}
	for _, _activatedItem := range _activated {
		_activatedRule = append(_activatedRule, _activatedItem)
	}

	logs, sub, err := _SovrynConverter.contract.WatchLogs(opts, "Activation", _typeRule, _anchorRule, _activatedRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SovrynConverterActivation)
				if err := _SovrynConverter.contract.UnpackLog(event, "Activation", log); err != nil {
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

// ParseActivation is a log parse operation binding the contract event 0x6b08c2e2c9969e55a647a764db9b554d64dc42f1a704da11a6d5b129ad163f2c.
//
// Solidity: event Activation(uint16 indexed _type, address indexed _anchor, bool indexed _activated)
func (_SovrynConverter *SovrynConverterFilterer) ParseActivation(log types.Log) (*SovrynConverterActivation, error) {
	event := new(SovrynConverterActivation)
	if err := _SovrynConverter.contract.UnpackLog(event, "Activation", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SovrynConverterConversionIterator is returned from FilterConversion and is used to iterate over the raw logs and unpacked data for Conversion events raised by the SovrynConverter contract.
type SovrynConverterConversionIterator struct {
	Event *SovrynConverterConversion // Event containing the contract specifics and raw log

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
func (it *SovrynConverterConversionIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SovrynConverterConversion)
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
		it.Event = new(SovrynConverterConversion)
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
func (it *SovrynConverterConversionIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SovrynConverterConversionIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SovrynConverterConversion represents a Conversion event raised by the SovrynConverter contract.
type SovrynConverterConversion struct {
	FromToken     common.Address
	ToToken       common.Address
	Trader        common.Address
	Amount        *big.Int
	Return        *big.Int
	ConversionFee *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterConversion is a free log retrieval operation binding the contract event 0x276856b36cbc45526a0ba64f44611557a2a8b68662c5388e9fe6d72e86e1c8cb.
//
// Solidity: event Conversion(address indexed _fromToken, address indexed _toToken, address indexed _trader, uint256 _amount, uint256 _return, int256 _conversionFee)
func (_SovrynConverter *SovrynConverterFilterer) FilterConversion(opts *bind.FilterOpts, _fromToken []common.Address, _toToken []common.Address, _trader []common.Address) (*SovrynConverterConversionIterator, error) {

	var _fromTokenRule []interface{}
	for _, _fromTokenItem := range _fromToken {
		_fromTokenRule = append(_fromTokenRule, _fromTokenItem)
	}
	var _toTokenRule []interface{}
	for _, _toTokenItem := range _toToken {
		_toTokenRule = append(_toTokenRule, _toTokenItem)
	}
	var _traderRule []interface{}
	for _, _traderItem := range _trader {
		_traderRule = append(_traderRule, _traderItem)
	}

	logs, sub, err := _SovrynConverter.contract.FilterLogs(opts, "Conversion", _fromTokenRule, _toTokenRule, _traderRule)
	if err != nil {
		return nil, err
	}
	return &SovrynConverterConversionIterator{contract: _SovrynConverter.contract, event: "Conversion", logs: logs, sub: sub}, nil
}

// WatchConversion is a free log subscription operation binding the contract event 0x276856b36cbc45526a0ba64f44611557a2a8b68662c5388e9fe6d72e86e1c8cb.
//
// Solidity: event Conversion(address indexed _fromToken, address indexed _toToken, address indexed _trader, uint256 _amount, uint256 _return, int256 _conversionFee)
func (_SovrynConverter *SovrynConverterFilterer) WatchConversion(opts *bind.WatchOpts, sink chan<- *SovrynConverterConversion, _fromToken []common.Address, _toToken []common.Address, _trader []common.Address) (event.Subscription, error) {

	var _fromTokenRule []interface{}
	for _, _fromTokenItem := range _fromToken {
		_fromTokenRule = append(_fromTokenRule, _fromTokenItem)
	}
	var _toTokenRule []interface{}
	for _, _toTokenItem := range _toToken {
		_toTokenRule = append(_toTokenRule, _toTokenItem)
	}
	var _traderRule []interface{}
	for _, _traderItem := range _trader {
		_traderRule = append(_traderRule, _traderItem)
	}

	logs, sub, err := _SovrynConverter.contract.WatchLogs(opts, "Conversion", _fromTokenRule, _toTokenRule, _traderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SovrynConverterConversion)
				if err := _SovrynConverter.contract.UnpackLog(event, "Conversion", log); err != nil {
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

// ParseConversion is a log parse operation binding the contract event 0x276856b36cbc45526a0ba64f44611557a2a8b68662c5388e9fe6d72e86e1c8cb.
//
// Solidity: event Conversion(address indexed _fromToken, address indexed _toToken, address indexed _trader, uint256 _amount, uint256 _return, int256 _conversionFee)
func (_SovrynConverter *SovrynConverterFilterer) ParseConversion(log types.Log) (*SovrynConverterConversion, error) {
	event := new(SovrynConverterConversion)
	if err := _SovrynConverter.contract.UnpackLog(event, "Conversion", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SovrynConverterConversionFeeUpdateIterator is returned from FilterConversionFeeUpdate and is used to iterate over the raw logs and unpacked data for ConversionFeeUpdate events raised by the SovrynConverter contract.
type SovrynConverterConversionFeeUpdateIterator struct {
	Event *SovrynConverterConversionFeeUpdate // Event containing the contract specifics and raw log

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
func (it *SovrynConverterConversionFeeUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SovrynConverterConversionFeeUpdate)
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
		it.Event = new(SovrynConverterConversionFeeUpdate)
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
func (it *SovrynConverterConversionFeeUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SovrynConverterConversionFeeUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SovrynConverterConversionFeeUpdate represents a ConversionFeeUpdate event raised by the SovrynConverter contract.
type SovrynConverterConversionFeeUpdate struct {
	PrevFee uint32
	NewFee  uint32
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterConversionFeeUpdate is a free log retrieval operation binding the contract event 0x81cd2ffb37dd237c0e4e2a3de5265fcf9deb43d3e7801e80db9f1ccfba7ee600.
//
// Solidity: event ConversionFeeUpdate(uint32 _prevFee, uint32 _newFee)
func (_SovrynConverter *SovrynConverterFilterer) FilterConversionFeeUpdate(opts *bind.FilterOpts) (*SovrynConverterConversionFeeUpdateIterator, error) {

	logs, sub, err := _SovrynConverter.contract.FilterLogs(opts, "ConversionFeeUpdate")
	if err != nil {
		return nil, err
	}
	return &SovrynConverterConversionFeeUpdateIterator{contract: _SovrynConverter.contract, event: "ConversionFeeUpdate", logs: logs, sub: sub}, nil
}

// WatchConversionFeeUpdate is a free log subscription operation binding the contract event 0x81cd2ffb37dd237c0e4e2a3de5265fcf9deb43d3e7801e80db9f1ccfba7ee600.
//
// Solidity: event ConversionFeeUpdate(uint32 _prevFee, uint32 _newFee)
func (_SovrynConverter *SovrynConverterFilterer) WatchConversionFeeUpdate(opts *bind.WatchOpts, sink chan<- *SovrynConverterConversionFeeUpdate) (event.Subscription, error) {

	logs, sub, err := _SovrynConverter.contract.WatchLogs(opts, "ConversionFeeUpdate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SovrynConverterConversionFeeUpdate)
				if err := _SovrynConverter.contract.UnpackLog(event, "ConversionFeeUpdate", log); err != nil {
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

// ParseConversionFeeUpdate is a log parse operation binding the contract event 0x81cd2ffb37dd237c0e4e2a3de5265fcf9deb43d3e7801e80db9f1ccfba7ee600.
//
// Solidity: event ConversionFeeUpdate(uint32 _prevFee, uint32 _newFee)
func (_SovrynConverter *SovrynConverterFilterer) ParseConversionFeeUpdate(log types.Log) (*SovrynConverterConversionFeeUpdate, error) {
	event := new(SovrynConverterConversionFeeUpdate)
	if err := _SovrynConverter.contract.UnpackLog(event, "ConversionFeeUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SovrynConverterDynamicFeeFactorUpdateIterator is returned from FilterDynamicFeeFactorUpdate and is used to iterate over the raw logs and unpacked data for DynamicFeeFactorUpdate events raised by the SovrynConverter contract.
type SovrynConverterDynamicFeeFactorUpdateIterator struct {
	Event *SovrynConverterDynamicFeeFactorUpdate // Event containing the contract specifics and raw log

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
func (it *SovrynConverterDynamicFeeFactorUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SovrynConverterDynamicFeeFactorUpdate)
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
		it.Event = new(SovrynConverterDynamicFeeFactorUpdate)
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
func (it *SovrynConverterDynamicFeeFactorUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SovrynConverterDynamicFeeFactorUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SovrynConverterDynamicFeeFactorUpdate represents a DynamicFeeFactorUpdate event raised by the SovrynConverter contract.
type SovrynConverterDynamicFeeFactorUpdate struct {
	PrevFactor *big.Int
	NewFactor  *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterDynamicFeeFactorUpdate is a free log retrieval operation binding the contract event 0x382fd3516344712a511dcd464ff8e6ab54139d6a28f64087a3253353ee7a5679.
//
// Solidity: event DynamicFeeFactorUpdate(uint256 _prevFactor, uint256 _newFactor)
func (_SovrynConverter *SovrynConverterFilterer) FilterDynamicFeeFactorUpdate(opts *bind.FilterOpts) (*SovrynConverterDynamicFeeFactorUpdateIterator, error) {

	logs, sub, err := _SovrynConverter.contract.FilterLogs(opts, "DynamicFeeFactorUpdate")
	if err != nil {
		return nil, err
	}
	return &SovrynConverterDynamicFeeFactorUpdateIterator{contract: _SovrynConverter.contract, event: "DynamicFeeFactorUpdate", logs: logs, sub: sub}, nil
}

// WatchDynamicFeeFactorUpdate is a free log subscription operation binding the contract event 0x382fd3516344712a511dcd464ff8e6ab54139d6a28f64087a3253353ee7a5679.
//
// Solidity: event DynamicFeeFactorUpdate(uint256 _prevFactor, uint256 _newFactor)
func (_SovrynConverter *SovrynConverterFilterer) WatchDynamicFeeFactorUpdate(opts *bind.WatchOpts, sink chan<- *SovrynConverterDynamicFeeFactorUpdate) (event.Subscription, error) {

	logs, sub, err := _SovrynConverter.contract.WatchLogs(opts, "DynamicFeeFactorUpdate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SovrynConverterDynamicFeeFactorUpdate)
				if err := _SovrynConverter.contract.UnpackLog(event, "DynamicFeeFactorUpdate", log); err != nil {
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

// ParseDynamicFeeFactorUpdate is a log parse operation binding the contract event 0x382fd3516344712a511dcd464ff8e6ab54139d6a28f64087a3253353ee7a5679.
//
// Solidity: event DynamicFeeFactorUpdate(uint256 _prevFactor, uint256 _newFactor)
func (_SovrynConverter *SovrynConverterFilterer) ParseDynamicFeeFactorUpdate(log types.Log) (*SovrynConverterDynamicFeeFactorUpdate, error) {
	event := new(SovrynConverterDynamicFeeFactorUpdate)
	if err := _SovrynConverter.contract.UnpackLog(event, "DynamicFeeFactorUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SovrynConverterLiquidityAddedIterator is returned from FilterLiquidityAdded and is used to iterate over the raw logs and unpacked data for LiquidityAdded events raised by the SovrynConverter contract.
type SovrynConverterLiquidityAddedIterator struct {
	Event *SovrynConverterLiquidityAdded // Event containing the contract specifics and raw log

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
func (it *SovrynConverterLiquidityAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SovrynConverterLiquidityAdded)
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
		it.Event = new(SovrynConverterLiquidityAdded)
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
func (it *SovrynConverterLiquidityAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SovrynConverterLiquidityAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SovrynConverterLiquidityAdded represents a LiquidityAdded event raised by the SovrynConverter contract.
type SovrynConverterLiquidityAdded struct {
	Provider     common.Address
	ReserveToken common.Address
	Amount       *big.Int
	NewBalance   *big.Int
	NewSupply    *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterLiquidityAdded is a free log retrieval operation binding the contract event 0x4a1a2a6176e9646d9e3157f7c2ab3c499f18337c0b0828cfb28e0a61de4a11f7.
//
// Solidity: event LiquidityAdded(address indexed _provider, address indexed _reserveToken, uint256 _amount, uint256 _newBalance, uint256 _newSupply)
func (_SovrynConverter *SovrynConverterFilterer) FilterLiquidityAdded(opts *bind.FilterOpts, _provider []common.Address, _reserveToken []common.Address) (*SovrynConverterLiquidityAddedIterator, error) {

	var _providerRule []interface{}
	for _, _providerItem := range _provider {
		_providerRule = append(_providerRule, _providerItem)
	}
	var _reserveTokenRule []interface{}
	for _, _reserveTokenItem := range _reserveToken {
		_reserveTokenRule = append(_reserveTokenRule, _reserveTokenItem)
	}

	logs, sub, err := _SovrynConverter.contract.FilterLogs(opts, "LiquidityAdded", _providerRule, _reserveTokenRule)
	if err != nil {
		return nil, err
	}
	return &SovrynConverterLiquidityAddedIterator{contract: _SovrynConverter.contract, event: "LiquidityAdded", logs: logs, sub: sub}, nil
}

// WatchLiquidityAdded is a free log subscription operation binding the contract event 0x4a1a2a6176e9646d9e3157f7c2ab3c499f18337c0b0828cfb28e0a61de4a11f7.
//
// Solidity: event LiquidityAdded(address indexed _provider, address indexed _reserveToken, uint256 _amount, uint256 _newBalance, uint256 _newSupply)
func (_SovrynConverter *SovrynConverterFilterer) WatchLiquidityAdded(opts *bind.WatchOpts, sink chan<- *SovrynConverterLiquidityAdded, _provider []common.Address, _reserveToken []common.Address) (event.Subscription, error) {

	var _providerRule []interface{}
	for _, _providerItem := range _provider {
		_providerRule = append(_providerRule, _providerItem)
	}
	var _reserveTokenRule []interface{}
	for _, _reserveTokenItem := range _reserveToken {
		_reserveTokenRule = append(_reserveTokenRule, _reserveTokenItem)
	}

	logs, sub, err := _SovrynConverter.contract.WatchLogs(opts, "LiquidityAdded", _providerRule, _reserveTokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SovrynConverterLiquidityAdded)
				if err := _SovrynConverter.contract.UnpackLog(event, "LiquidityAdded", log); err != nil {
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

// ParseLiquidityAdded is a log parse operation binding the contract event 0x4a1a2a6176e9646d9e3157f7c2ab3c499f18337c0b0828cfb28e0a61de4a11f7.
//
// Solidity: event LiquidityAdded(address indexed _provider, address indexed _reserveToken, uint256 _amount, uint256 _newBalance, uint256 _newSupply)
func (_SovrynConverter *SovrynConverterFilterer) ParseLiquidityAdded(log types.Log) (*SovrynConverterLiquidityAdded, error) {
	event := new(SovrynConverterLiquidityAdded)
	if err := _SovrynConverter.contract.UnpackLog(event, "LiquidityAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SovrynConverterLiquidityRemovedIterator is returned from FilterLiquidityRemoved and is used to iterate over the raw logs and unpacked data for LiquidityRemoved events raised by the SovrynConverter contract.
type SovrynConverterLiquidityRemovedIterator struct {
	Event *SovrynConverterLiquidityRemoved // Event containing the contract specifics and raw log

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
func (it *SovrynConverterLiquidityRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SovrynConverterLiquidityRemoved)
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
		it.Event = new(SovrynConverterLiquidityRemoved)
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
func (it *SovrynConverterLiquidityRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SovrynConverterLiquidityRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SovrynConverterLiquidityRemoved represents a LiquidityRemoved event raised by the SovrynConverter contract.
type SovrynConverterLiquidityRemoved struct {
	Provider     common.Address
	ReserveToken common.Address
	Amount       *big.Int
	NewBalance   *big.Int
	NewSupply    *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterLiquidityRemoved is a free log retrieval operation binding the contract event 0xbc7d19d505c7ec4db83f3b51f19fb98c4c8a99922e7839d1ee608dfbee29501b.
//
// Solidity: event LiquidityRemoved(address indexed _provider, address indexed _reserveToken, uint256 _amount, uint256 _newBalance, uint256 _newSupply)
func (_SovrynConverter *SovrynConverterFilterer) FilterLiquidityRemoved(opts *bind.FilterOpts, _provider []common.Address, _reserveToken []common.Address) (*SovrynConverterLiquidityRemovedIterator, error) {

	var _providerRule []interface{}
	for _, _providerItem := range _provider {
		_providerRule = append(_providerRule, _providerItem)
	}
	var _reserveTokenRule []interface{}
	for _, _reserveTokenItem := range _reserveToken {
		_reserveTokenRule = append(_reserveTokenRule, _reserveTokenItem)
	}

	logs, sub, err := _SovrynConverter.contract.FilterLogs(opts, "LiquidityRemoved", _providerRule, _reserveTokenRule)
	if err != nil {
		return nil, err
	}
	return &SovrynConverterLiquidityRemovedIterator{contract: _SovrynConverter.contract, event: "LiquidityRemoved", logs: logs, sub: sub}, nil
}

// WatchLiquidityRemoved is a free log subscription operation binding the contract event 0xbc7d19d505c7ec4db83f3b51f19fb98c4c8a99922e7839d1ee608dfbee29501b.
//
// Solidity: event LiquidityRemoved(address indexed _provider, address indexed _reserveToken, uint256 _amount, uint256 _newBalance, uint256 _newSupply)
func (_SovrynConverter *SovrynConverterFilterer) WatchLiquidityRemoved(opts *bind.WatchOpts, sink chan<- *SovrynConverterLiquidityRemoved, _provider []common.Address, _reserveToken []common.Address) (event.Subscription, error) {

	var _providerRule []interface{}
	for _, _providerItem := range _provider {
		_providerRule = append(_providerRule, _providerItem)
	}
	var _reserveTokenRule []interface{}
	for _, _reserveTokenItem := range _reserveToken {
		_reserveTokenRule = append(_reserveTokenRule, _reserveTokenItem)
	}

	logs, sub, err := _SovrynConverter.contract.WatchLogs(opts, "LiquidityRemoved", _providerRule, _reserveTokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SovrynConverterLiquidityRemoved)
				if err := _SovrynConverter.contract.UnpackLog(event, "LiquidityRemoved", log); err != nil {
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

// ParseLiquidityRemoved is a log parse operation binding the contract event 0xbc7d19d505c7ec4db83f3b51f19fb98c4c8a99922e7839d1ee608dfbee29501b.
//
// Solidity: event LiquidityRemoved(address indexed _provider, address indexed _reserveToken, uint256 _amount, uint256 _newBalance, uint256 _newSupply)
func (_SovrynConverter *SovrynConverterFilterer) ParseLiquidityRemoved(log types.Log) (*SovrynConverterLiquidityRemoved, error) {
	event := new(SovrynConverterLiquidityRemoved)
	if err := _SovrynConverter.contract.UnpackLog(event, "LiquidityRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SovrynConverterOwnerUpdateIterator is returned from FilterOwnerUpdate and is used to iterate over the raw logs and unpacked data for OwnerUpdate events raised by the SovrynConverter contract.
type SovrynConverterOwnerUpdateIterator struct {
	Event *SovrynConverterOwnerUpdate // Event containing the contract specifics and raw log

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
func (it *SovrynConverterOwnerUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SovrynConverterOwnerUpdate)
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
		it.Event = new(SovrynConverterOwnerUpdate)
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
func (it *SovrynConverterOwnerUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SovrynConverterOwnerUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SovrynConverterOwnerUpdate represents a OwnerUpdate event raised by the SovrynConverter contract.
type SovrynConverterOwnerUpdate struct {
	PrevOwner common.Address
	NewOwner  common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterOwnerUpdate is a free log retrieval operation binding the contract event 0x343765429aea5a34b3ff6a3785a98a5abb2597aca87bfbb58632c173d585373a.
//
// Solidity: event OwnerUpdate(address indexed _prevOwner, address indexed _newOwner)
func (_SovrynConverter *SovrynConverterFilterer) FilterOwnerUpdate(opts *bind.FilterOpts, _prevOwner []common.Address, _newOwner []common.Address) (*SovrynConverterOwnerUpdateIterator, error) {

	var _prevOwnerRule []interface{}
	for _, _prevOwnerItem := range _prevOwner {
		_prevOwnerRule = append(_prevOwnerRule, _prevOwnerItem)
	}
	var _newOwnerRule []interface{}
	for _, _newOwnerItem := range _newOwner {
		_newOwnerRule = append(_newOwnerRule, _newOwnerItem)
	}

	logs, sub, err := _SovrynConverter.contract.FilterLogs(opts, "OwnerUpdate", _prevOwnerRule, _newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &SovrynConverterOwnerUpdateIterator{contract: _SovrynConverter.contract, event: "OwnerUpdate", logs: logs, sub: sub}, nil
}

// WatchOwnerUpdate is a free log subscription operation binding the contract event 0x343765429aea5a34b3ff6a3785a98a5abb2597aca87bfbb58632c173d585373a.
//
// Solidity: event OwnerUpdate(address indexed _prevOwner, address indexed _newOwner)
func (_SovrynConverter *SovrynConverterFilterer) WatchOwnerUpdate(opts *bind.WatchOpts, sink chan<- *SovrynConverterOwnerUpdate, _prevOwner []common.Address, _newOwner []common.Address) (event.Subscription, error) {

	var _prevOwnerRule []interface{}
	for _, _prevOwnerItem := range _prevOwner {
		_prevOwnerRule = append(_prevOwnerRule, _prevOwnerItem)
	}
	var _newOwnerRule []interface{}
	for _, _newOwnerItem := range _newOwner {
		_newOwnerRule = append(_newOwnerRule, _newOwnerItem)
	}

	logs, sub, err := _SovrynConverter.contract.WatchLogs(opts, "OwnerUpdate", _prevOwnerRule, _newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SovrynConverterOwnerUpdate)
				if err := _SovrynConverter.contract.UnpackLog(event, "OwnerUpdate", log); err != nil {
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

// ParseOwnerUpdate is a log parse operation binding the contract event 0x343765429aea5a34b3ff6a3785a98a5abb2597aca87bfbb58632c173d585373a.
//
// Solidity: event OwnerUpdate(address indexed _prevOwner, address indexed _newOwner)
func (_SovrynConverter *SovrynConverterFilterer) ParseOwnerUpdate(log types.Log) (*SovrynConverterOwnerUpdate, error) {
	event := new(SovrynConverterOwnerUpdate)
	if err := _SovrynConverter.contract.UnpackLog(event, "OwnerUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SovrynConverterTokenRateUpdateIterator is returned from FilterTokenRateUpdate and is used to iterate over the raw logs and unpacked data for TokenRateUpdate events raised by the SovrynConverter contract.
type SovrynConverterTokenRateUpdateIterator struct {
	Event *SovrynConverterTokenRateUpdate // Event containing the contract specifics and raw log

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
func (it *SovrynConverterTokenRateUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SovrynConverterTokenRateUpdate)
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
		it.Event = new(SovrynConverterTokenRateUpdate)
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
func (it *SovrynConverterTokenRateUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SovrynConverterTokenRateUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SovrynConverterTokenRateUpdate represents a TokenRateUpdate event raised by the SovrynConverter contract.
type SovrynConverterTokenRateUpdate struct {
	Token1 common.Address
	Token2 common.Address
	RateN  *big.Int
	RateD  *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterTokenRateUpdate is a free log retrieval operation binding the contract event 0x77f29993cf2c084e726f7e802da0719d6a0ade3e204badc7a3ffd57ecb768c24.
//
// Solidity: event TokenRateUpdate(address indexed _token1, address indexed _token2, uint256 _rateN, uint256 _rateD)
func (_SovrynConverter *SovrynConverterFilterer) FilterTokenRateUpdate(opts *bind.FilterOpts, _token1 []common.Address, _token2 []common.Address) (*SovrynConverterTokenRateUpdateIterator, error) {

	var _token1Rule []interface{}
	for _, _token1Item := range _token1 {
		_token1Rule = append(_token1Rule, _token1Item)
	}
	var _token2Rule []interface{}
	for _, _token2Item := range _token2 {
		_token2Rule = append(_token2Rule, _token2Item)
	}

	logs, sub, err := _SovrynConverter.contract.FilterLogs(opts, "TokenRateUpdate", _token1Rule, _token2Rule)
	if err != nil {
		return nil, err
	}
	return &SovrynConverterTokenRateUpdateIterator{contract: _SovrynConverter.contract, event: "TokenRateUpdate", logs: logs, sub: sub}, nil
}

// WatchTokenRateUpdate is a free log subscription operation binding the contract event 0x77f29993cf2c084e726f7e802da0719d6a0ade3e204badc7a3ffd57ecb768c24.
//
// Solidity: event TokenRateUpdate(address indexed _token1, address indexed _token2, uint256 _rateN, uint256 _rateD)
func (_SovrynConverter *SovrynConverterFilterer) WatchTokenRateUpdate(opts *bind.WatchOpts, sink chan<- *SovrynConverterTokenRateUpdate, _token1 []common.Address, _token2 []common.Address) (event.Subscription, error) {

	var _token1Rule []interface{}
	for _, _token1Item := range _token1 {
		_token1Rule = append(_token1Rule, _token1Item)
	}
	var _token2Rule []interface{}
	for _, _token2Item := range _token2 {
		_token2Rule = append(_token2Rule, _token2Item)
	}

	logs, sub, err := _SovrynConverter.contract.WatchLogs(opts, "TokenRateUpdate", _token1Rule, _token2Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SovrynConverterTokenRateUpdate)
				if err := _SovrynConverter.contract.UnpackLog(event, "TokenRateUpdate", log); err != nil {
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

// ParseTokenRateUpdate is a log parse operation binding the contract event 0x77f29993cf2c084e726f7e802da0719d6a0ade3e204badc7a3ffd57ecb768c24.
//
// Solidity: event TokenRateUpdate(address indexed _token1, address indexed _token2, uint256 _rateN, uint256 _rateD)
func (_SovrynConverter *SovrynConverterFilterer) ParseTokenRateUpdate(log types.Log) (*SovrynConverterTokenRateUpdate, error) {
	event := new(SovrynConverterTokenRateUpdate)
	if err := _SovrynConverter.contract.UnpackLog(event, "TokenRateUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
