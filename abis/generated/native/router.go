// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package native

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

// INativeRouterExactInputParams is an auto generated low-level Go binding around an user-defined struct.
type INativeRouterExactInputParams struct {
	Orders                []byte
	Recipient             common.Address
	AmountIn              *big.Int
	AmountOutMinimum      *big.Int
	WidgetFee             INativeRouterWidgetFee
	WidgetFeeSignature    []byte
	FallbackSwapDataArray [][]byte
}

// INativeRouterWidgetFee is an auto generated low-level Go binding around an user-defined struct.
type INativeRouterWidgetFee struct {
	Signer       common.Address
	FeeRecipient common.Address
	FeeRate      *big.Int
}

// NativeRouterMetaData contains all meta data concerning the NativeRouter contract.
var NativeRouterMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"BuyerAmountTooLargeOverflow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"CallbackNotFromOrderBuyer\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CallerNotEOAAndNotWhitelisted\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"msgSender\",\"type\":\"address\"}],\"name\":\"CallerNotMsgSender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"name\":\"ExternalCallFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientTokenToSweep\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAmountInValue\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"amount0Delta\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"amount1Delta\",\"type\":\"int256\"}],\"name\":\"InvalidDeltaValue\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"}],\"name\":\"InvalidFunctionSelectorInCalldata\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidOrderBuyer\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"name\":\"InvalidUniswapV3FeeTierInput\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidWidgetFeeRate\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidWidgetFeeSignature\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidZeroAddressInput\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidZeroInputAmout\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Missing1inchCalldata\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MultipleFallbackDataForInputSingle\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MultipleOrdersForInputSingle\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMinimum\",\"type\":\"uint256\"}],\"name\":\"NotEnoughAmountOut\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OrderExpired\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"SellerAmountTooLargeOverflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAddressInput\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroFlexibleAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"onlyOwnerOrPauserCanCall\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"previousAdmin\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"}],\"name\":\"AdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"beacon\",\"type\":\"address\"}],\"name\":\"BeaconUpgraded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"EIP712DomainChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"widgetFeeSigner\",\"type\":\"address\"}],\"name\":\"SetWidgetFeeSigner\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"amountIn\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"amountOut\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"bytes16\",\"name\":\"quoteId\",\"type\":\"bytes16\"}],\"name\":\"Swap1inch\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"}],\"name\":\"SwapCalculations\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"amountIn\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"amountOut\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"bytes16\",\"name\":\"quoteId\",\"type\":\"bytes16\"}],\"name\":\"SwapPancake\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"amountIn\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"amountOut\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"bytes16\",\"name\":\"quoteId\",\"type\":\"bytes16\"}],\"name\":\"SwapUniswapV3\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"implementation\",\"type\":\"address\"}],\"name\":\"Upgraded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"widgetFeeRecipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"widgetFeeRate\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"widgetFeeAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"widgetFeeToken\",\"type\":\"address\"}],\"name\":\"WidgetFeeTransfer\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"ONE_INCH_ROUTER_ADDRESS\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PANCAKESWAP_ROUTER_ADDRESS\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"TEN_THOUSAND_DENOMINATOR\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"UNISWAP_V3_ROUTER_ADDRESS\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"WETH9\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"contractCallerWhitelist\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"contractCallerWhitelistEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"eip712Domain\",\"outputs\":[{\"internalType\":\"bytes1\",\"name\":\"fields\",\"type\":\"bytes1\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"version\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"verifyingContract\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"extensions\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes\",\"name\":\"orders\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMinimum\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"feeRecipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"feeRate\",\"type\":\"uint256\"}],\"internalType\":\"structINativeRouter.WidgetFee\",\"name\":\"widgetFee\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"widgetFeeSignature\",\"type\":\"bytes\"},{\"internalType\":\"bytes[]\",\"name\":\"fallbackSwapDataArray\",\"type\":\"bytes[]\"}],\"internalType\":\"structINativeRouter.ExactInputParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"exactInput\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes\",\"name\":\"orders\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMinimum\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"feeRecipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"feeRate\",\"type\":\"uint256\"}],\"internalType\":\"structINativeRouter.WidgetFee\",\"name\":\"widgetFee\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"widgetFeeSignature\",\"type\":\"bytes\"},{\"internalType\":\"bytes[]\",\"name\":\"fallbackSwapDataArray\",\"type\":\"bytes[]\"}],\"internalType\":\"structINativeRouter.ExactInputParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"exactInputSingle\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"factory\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getImplementation\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"weth9\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_widgetFeeSigner\",\"type\":\"address\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"bytes[]\",\"name\":\"data\",\"type\":\"bytes[]\"}],\"name\":\"multicall\",\"outputs\":[{\"internalType\":\"bytes[]\",\"name\":\"\",\"type\":\"bytes[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes[]\",\"name\":\"data\",\"type\":\"bytes[]\"}],\"name\":\"multicall\",\"outputs\":[{\"internalType\":\"bytes[]\",\"name\":\"results\",\"type\":\"bytes[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pancakeswapRouter\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pauser\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"proxiableUUID\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"pull\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"}],\"name\":\"refundETHRecipient\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"value\",\"type\":\"bool\"}],\"name\":\"setContractCallerWhitelist\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"value\",\"type\":\"bool\"}],\"name\":\"setContractCallerWhitelistToggle\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_pauser\",\"type\":\"address\"}],\"name\":\"setPauser\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"addresspayable\",\"name\":\"_weth9Unwrapper\",\"type\":\"address\"}],\"name\":\"setWeth9Unwrapper\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_widgetFeeSigner\",\"type\":\"address\"}],\"name\":\"setWidgetFeeSigner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"amount0Delta\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"amount1Delta\",\"type\":\"int256\"},{\"internalType\":\"bytes\",\"name\":\"_data\",\"type\":\"bytes\"}],\"name\":\"swapCallback\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountMinimum\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"}],\"name\":\"sweepToken\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountMinimum\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"}],\"name\":\"unwrapWETH9\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountMinimum\",\"type\":\"uint256\"}],\"name\":\"unwrapWETH9\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newImplementation\",\"type\":\"address\"}],\"name\":\"upgradeTo\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newImplementation\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"upgradeToAndCall\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"weth9Unwrapper\",\"outputs\":[{\"internalType\":\"addresspayable\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"widgetFeeSigner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"wrapETH\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// NativeRouterABI is the input ABI used to generate the binding from.
// Deprecated: Use NativeRouterMetaData.ABI instead.
var NativeRouterABI = NativeRouterMetaData.ABI

// NativeRouter is an auto generated Go binding around an Ethereum contract.
type NativeRouter struct {
	NativeRouterCaller     // Read-only binding to the contract
	NativeRouterTransactor // Write-only binding to the contract
	NativeRouterFilterer   // Log filterer for contract events
}

// NativeRouterCaller is an auto generated read-only Go binding around an Ethereum contract.
type NativeRouterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NativeRouterTransactor is an auto generated write-only Go binding around an Ethereum contract.
type NativeRouterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NativeRouterFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type NativeRouterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NativeRouterSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type NativeRouterSession struct {
	Contract     *NativeRouter     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// NativeRouterCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type NativeRouterCallerSession struct {
	Contract *NativeRouterCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// NativeRouterTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type NativeRouterTransactorSession struct {
	Contract     *NativeRouterTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// NativeRouterRaw is an auto generated low-level Go binding around an Ethereum contract.
type NativeRouterRaw struct {
	Contract *NativeRouter // Generic contract binding to access the raw methods on
}

// NativeRouterCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type NativeRouterCallerRaw struct {
	Contract *NativeRouterCaller // Generic read-only contract binding to access the raw methods on
}

// NativeRouterTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type NativeRouterTransactorRaw struct {
	Contract *NativeRouterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewNativeRouter creates a new instance of NativeRouter, bound to a specific deployed contract.
func NewNativeRouter(address common.Address, backend bind.ContractBackend) (*NativeRouter, error) {
	contract, err := bindNativeRouter(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &NativeRouter{NativeRouterCaller: NativeRouterCaller{contract: contract}, NativeRouterTransactor: NativeRouterTransactor{contract: contract}, NativeRouterFilterer: NativeRouterFilterer{contract: contract}}, nil
}

// NewNativeRouterCaller creates a new read-only instance of NativeRouter, bound to a specific deployed contract.
func NewNativeRouterCaller(address common.Address, caller bind.ContractCaller) (*NativeRouterCaller, error) {
	contract, err := bindNativeRouter(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &NativeRouterCaller{contract: contract}, nil
}

// NewNativeRouterTransactor creates a new write-only instance of NativeRouter, bound to a specific deployed contract.
func NewNativeRouterTransactor(address common.Address, transactor bind.ContractTransactor) (*NativeRouterTransactor, error) {
	contract, err := bindNativeRouter(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &NativeRouterTransactor{contract: contract}, nil
}

// NewNativeRouterFilterer creates a new log filterer instance of NativeRouter, bound to a specific deployed contract.
func NewNativeRouterFilterer(address common.Address, filterer bind.ContractFilterer) (*NativeRouterFilterer, error) {
	contract, err := bindNativeRouter(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &NativeRouterFilterer{contract: contract}, nil
}

// bindNativeRouter binds a generic wrapper to an already deployed contract.
func bindNativeRouter(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := NativeRouterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_NativeRouter *NativeRouterRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _NativeRouter.Contract.NativeRouterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_NativeRouter *NativeRouterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NativeRouter.Contract.NativeRouterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_NativeRouter *NativeRouterRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _NativeRouter.Contract.NativeRouterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_NativeRouter *NativeRouterCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _NativeRouter.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_NativeRouter *NativeRouterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NativeRouter.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_NativeRouter *NativeRouterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _NativeRouter.Contract.contract.Transact(opts, method, params...)
}

// ONEINCHROUTERADDRESS is a free data retrieval call binding the contract method 0x366117d4.
//
// Solidity: function ONE_INCH_ROUTER_ADDRESS() view returns(address)
func (_NativeRouter *NativeRouterCaller) ONEINCHROUTERADDRESS(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NativeRouter.contract.Call(opts, &out, "ONE_INCH_ROUTER_ADDRESS")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ONEINCHROUTERADDRESS is a free data retrieval call binding the contract method 0x366117d4.
//
// Solidity: function ONE_INCH_ROUTER_ADDRESS() view returns(address)
func (_NativeRouter *NativeRouterSession) ONEINCHROUTERADDRESS() (common.Address, error) {
	return _NativeRouter.Contract.ONEINCHROUTERADDRESS(&_NativeRouter.CallOpts)
}

// ONEINCHROUTERADDRESS is a free data retrieval call binding the contract method 0x366117d4.
//
// Solidity: function ONE_INCH_ROUTER_ADDRESS() view returns(address)
func (_NativeRouter *NativeRouterCallerSession) ONEINCHROUTERADDRESS() (common.Address, error) {
	return _NativeRouter.Contract.ONEINCHROUTERADDRESS(&_NativeRouter.CallOpts)
}

// PANCAKESWAPROUTERADDRESS is a free data retrieval call binding the contract method 0x7fca333d.
//
// Solidity: function PANCAKESWAP_ROUTER_ADDRESS() view returns(address)
func (_NativeRouter *NativeRouterCaller) PANCAKESWAPROUTERADDRESS(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NativeRouter.contract.Call(opts, &out, "PANCAKESWAP_ROUTER_ADDRESS")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PANCAKESWAPROUTERADDRESS is a free data retrieval call binding the contract method 0x7fca333d.
//
// Solidity: function PANCAKESWAP_ROUTER_ADDRESS() view returns(address)
func (_NativeRouter *NativeRouterSession) PANCAKESWAPROUTERADDRESS() (common.Address, error) {
	return _NativeRouter.Contract.PANCAKESWAPROUTERADDRESS(&_NativeRouter.CallOpts)
}

// PANCAKESWAPROUTERADDRESS is a free data retrieval call binding the contract method 0x7fca333d.
//
// Solidity: function PANCAKESWAP_ROUTER_ADDRESS() view returns(address)
func (_NativeRouter *NativeRouterCallerSession) PANCAKESWAPROUTERADDRESS() (common.Address, error) {
	return _NativeRouter.Contract.PANCAKESWAPROUTERADDRESS(&_NativeRouter.CallOpts)
}

// TENTHOUSANDDENOMINATOR is a free data retrieval call binding the contract method 0x7aed3f02.
//
// Solidity: function TEN_THOUSAND_DENOMINATOR() view returns(uint256)
func (_NativeRouter *NativeRouterCaller) TENTHOUSANDDENOMINATOR(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _NativeRouter.contract.Call(opts, &out, "TEN_THOUSAND_DENOMINATOR")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TENTHOUSANDDENOMINATOR is a free data retrieval call binding the contract method 0x7aed3f02.
//
// Solidity: function TEN_THOUSAND_DENOMINATOR() view returns(uint256)
func (_NativeRouter *NativeRouterSession) TENTHOUSANDDENOMINATOR() (*big.Int, error) {
	return _NativeRouter.Contract.TENTHOUSANDDENOMINATOR(&_NativeRouter.CallOpts)
}

// TENTHOUSANDDENOMINATOR is a free data retrieval call binding the contract method 0x7aed3f02.
//
// Solidity: function TEN_THOUSAND_DENOMINATOR() view returns(uint256)
func (_NativeRouter *NativeRouterCallerSession) TENTHOUSANDDENOMINATOR() (*big.Int, error) {
	return _NativeRouter.Contract.TENTHOUSANDDENOMINATOR(&_NativeRouter.CallOpts)
}

// UNISWAPV3ROUTERADDRESS is a free data retrieval call binding the contract method 0x192f0c04.
//
// Solidity: function UNISWAP_V3_ROUTER_ADDRESS() view returns(address)
func (_NativeRouter *NativeRouterCaller) UNISWAPV3ROUTERADDRESS(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NativeRouter.contract.Call(opts, &out, "UNISWAP_V3_ROUTER_ADDRESS")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// UNISWAPV3ROUTERADDRESS is a free data retrieval call binding the contract method 0x192f0c04.
//
// Solidity: function UNISWAP_V3_ROUTER_ADDRESS() view returns(address)
func (_NativeRouter *NativeRouterSession) UNISWAPV3ROUTERADDRESS() (common.Address, error) {
	return _NativeRouter.Contract.UNISWAPV3ROUTERADDRESS(&_NativeRouter.CallOpts)
}

// UNISWAPV3ROUTERADDRESS is a free data retrieval call binding the contract method 0x192f0c04.
//
// Solidity: function UNISWAP_V3_ROUTER_ADDRESS() view returns(address)
func (_NativeRouter *NativeRouterCallerSession) UNISWAPV3ROUTERADDRESS() (common.Address, error) {
	return _NativeRouter.Contract.UNISWAPV3ROUTERADDRESS(&_NativeRouter.CallOpts)
}

// WETH9 is a free data retrieval call binding the contract method 0x4aa4a4fc.
//
// Solidity: function WETH9() view returns(address)
func (_NativeRouter *NativeRouterCaller) WETH9(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NativeRouter.contract.Call(opts, &out, "WETH9")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WETH9 is a free data retrieval call binding the contract method 0x4aa4a4fc.
//
// Solidity: function WETH9() view returns(address)
func (_NativeRouter *NativeRouterSession) WETH9() (common.Address, error) {
	return _NativeRouter.Contract.WETH9(&_NativeRouter.CallOpts)
}

// WETH9 is a free data retrieval call binding the contract method 0x4aa4a4fc.
//
// Solidity: function WETH9() view returns(address)
func (_NativeRouter *NativeRouterCallerSession) WETH9() (common.Address, error) {
	return _NativeRouter.Contract.WETH9(&_NativeRouter.CallOpts)
}

// ContractCallerWhitelist is a free data retrieval call binding the contract method 0x31cfa1ac.
//
// Solidity: function contractCallerWhitelist(address ) view returns(bool)
func (_NativeRouter *NativeRouterCaller) ContractCallerWhitelist(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _NativeRouter.contract.Call(opts, &out, "contractCallerWhitelist", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ContractCallerWhitelist is a free data retrieval call binding the contract method 0x31cfa1ac.
//
// Solidity: function contractCallerWhitelist(address ) view returns(bool)
func (_NativeRouter *NativeRouterSession) ContractCallerWhitelist(arg0 common.Address) (bool, error) {
	return _NativeRouter.Contract.ContractCallerWhitelist(&_NativeRouter.CallOpts, arg0)
}

// ContractCallerWhitelist is a free data retrieval call binding the contract method 0x31cfa1ac.
//
// Solidity: function contractCallerWhitelist(address ) view returns(bool)
func (_NativeRouter *NativeRouterCallerSession) ContractCallerWhitelist(arg0 common.Address) (bool, error) {
	return _NativeRouter.Contract.ContractCallerWhitelist(&_NativeRouter.CallOpts, arg0)
}

// ContractCallerWhitelistEnabled is a free data retrieval call binding the contract method 0x9c7c21b8.
//
// Solidity: function contractCallerWhitelistEnabled() view returns(bool)
func (_NativeRouter *NativeRouterCaller) ContractCallerWhitelistEnabled(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _NativeRouter.contract.Call(opts, &out, "contractCallerWhitelistEnabled")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ContractCallerWhitelistEnabled is a free data retrieval call binding the contract method 0x9c7c21b8.
//
// Solidity: function contractCallerWhitelistEnabled() view returns(bool)
func (_NativeRouter *NativeRouterSession) ContractCallerWhitelistEnabled() (bool, error) {
	return _NativeRouter.Contract.ContractCallerWhitelistEnabled(&_NativeRouter.CallOpts)
}

// ContractCallerWhitelistEnabled is a free data retrieval call binding the contract method 0x9c7c21b8.
//
// Solidity: function contractCallerWhitelistEnabled() view returns(bool)
func (_NativeRouter *NativeRouterCallerSession) ContractCallerWhitelistEnabled() (bool, error) {
	return _NativeRouter.Contract.ContractCallerWhitelistEnabled(&_NativeRouter.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_NativeRouter *NativeRouterCaller) Eip712Domain(opts *bind.CallOpts) (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	var out []interface{}
	err := _NativeRouter.contract.Call(opts, &out, "eip712Domain")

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
func (_NativeRouter *NativeRouterSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _NativeRouter.Contract.Eip712Domain(&_NativeRouter.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_NativeRouter *NativeRouterCallerSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _NativeRouter.Contract.Eip712Domain(&_NativeRouter.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_NativeRouter *NativeRouterCaller) Factory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NativeRouter.contract.Call(opts, &out, "factory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_NativeRouter *NativeRouterSession) Factory() (common.Address, error) {
	return _NativeRouter.Contract.Factory(&_NativeRouter.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_NativeRouter *NativeRouterCallerSession) Factory() (common.Address, error) {
	return _NativeRouter.Contract.Factory(&_NativeRouter.CallOpts)
}

// GetImplementation is a free data retrieval call binding the contract method 0xaaf10f42.
//
// Solidity: function getImplementation() view returns(address)
func (_NativeRouter *NativeRouterCaller) GetImplementation(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NativeRouter.contract.Call(opts, &out, "getImplementation")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetImplementation is a free data retrieval call binding the contract method 0xaaf10f42.
//
// Solidity: function getImplementation() view returns(address)
func (_NativeRouter *NativeRouterSession) GetImplementation() (common.Address, error) {
	return _NativeRouter.Contract.GetImplementation(&_NativeRouter.CallOpts)
}

// GetImplementation is a free data retrieval call binding the contract method 0xaaf10f42.
//
// Solidity: function getImplementation() view returns(address)
func (_NativeRouter *NativeRouterCallerSession) GetImplementation() (common.Address, error) {
	return _NativeRouter.Contract.GetImplementation(&_NativeRouter.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_NativeRouter *NativeRouterCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NativeRouter.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_NativeRouter *NativeRouterSession) Owner() (common.Address, error) {
	return _NativeRouter.Contract.Owner(&_NativeRouter.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_NativeRouter *NativeRouterCallerSession) Owner() (common.Address, error) {
	return _NativeRouter.Contract.Owner(&_NativeRouter.CallOpts)
}

// PancakeswapRouter is a free data retrieval call binding the contract method 0xdb6754ed.
//
// Solidity: function pancakeswapRouter() view returns(address)
func (_NativeRouter *NativeRouterCaller) PancakeswapRouter(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NativeRouter.contract.Call(opts, &out, "pancakeswapRouter")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PancakeswapRouter is a free data retrieval call binding the contract method 0xdb6754ed.
//
// Solidity: function pancakeswapRouter() view returns(address)
func (_NativeRouter *NativeRouterSession) PancakeswapRouter() (common.Address, error) {
	return _NativeRouter.Contract.PancakeswapRouter(&_NativeRouter.CallOpts)
}

// PancakeswapRouter is a free data retrieval call binding the contract method 0xdb6754ed.
//
// Solidity: function pancakeswapRouter() view returns(address)
func (_NativeRouter *NativeRouterCallerSession) PancakeswapRouter() (common.Address, error) {
	return _NativeRouter.Contract.PancakeswapRouter(&_NativeRouter.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_NativeRouter *NativeRouterCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _NativeRouter.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_NativeRouter *NativeRouterSession) Paused() (bool, error) {
	return _NativeRouter.Contract.Paused(&_NativeRouter.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_NativeRouter *NativeRouterCallerSession) Paused() (bool, error) {
	return _NativeRouter.Contract.Paused(&_NativeRouter.CallOpts)
}

// Pauser is a free data retrieval call binding the contract method 0x9fd0506d.
//
// Solidity: function pauser() view returns(address)
func (_NativeRouter *NativeRouterCaller) Pauser(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NativeRouter.contract.Call(opts, &out, "pauser")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Pauser is a free data retrieval call binding the contract method 0x9fd0506d.
//
// Solidity: function pauser() view returns(address)
func (_NativeRouter *NativeRouterSession) Pauser() (common.Address, error) {
	return _NativeRouter.Contract.Pauser(&_NativeRouter.CallOpts)
}

// Pauser is a free data retrieval call binding the contract method 0x9fd0506d.
//
// Solidity: function pauser() view returns(address)
func (_NativeRouter *NativeRouterCallerSession) Pauser() (common.Address, error) {
	return _NativeRouter.Contract.Pauser(&_NativeRouter.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_NativeRouter *NativeRouterCaller) ProxiableUUID(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _NativeRouter.contract.Call(opts, &out, "proxiableUUID")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_NativeRouter *NativeRouterSession) ProxiableUUID() ([32]byte, error) {
	return _NativeRouter.Contract.ProxiableUUID(&_NativeRouter.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_NativeRouter *NativeRouterCallerSession) ProxiableUUID() ([32]byte, error) {
	return _NativeRouter.Contract.ProxiableUUID(&_NativeRouter.CallOpts)
}

// Weth9Unwrapper is a free data retrieval call binding the contract method 0x5131e1fb.
//
// Solidity: function weth9Unwrapper() view returns(address)
func (_NativeRouter *NativeRouterCaller) Weth9Unwrapper(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NativeRouter.contract.Call(opts, &out, "weth9Unwrapper")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Weth9Unwrapper is a free data retrieval call binding the contract method 0x5131e1fb.
//
// Solidity: function weth9Unwrapper() view returns(address)
func (_NativeRouter *NativeRouterSession) Weth9Unwrapper() (common.Address, error) {
	return _NativeRouter.Contract.Weth9Unwrapper(&_NativeRouter.CallOpts)
}

// Weth9Unwrapper is a free data retrieval call binding the contract method 0x5131e1fb.
//
// Solidity: function weth9Unwrapper() view returns(address)
func (_NativeRouter *NativeRouterCallerSession) Weth9Unwrapper() (common.Address, error) {
	return _NativeRouter.Contract.Weth9Unwrapper(&_NativeRouter.CallOpts)
}

// WidgetFeeSigner is a free data retrieval call binding the contract method 0x086eae40.
//
// Solidity: function widgetFeeSigner() view returns(address)
func (_NativeRouter *NativeRouterCaller) WidgetFeeSigner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NativeRouter.contract.Call(opts, &out, "widgetFeeSigner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WidgetFeeSigner is a free data retrieval call binding the contract method 0x086eae40.
//
// Solidity: function widgetFeeSigner() view returns(address)
func (_NativeRouter *NativeRouterSession) WidgetFeeSigner() (common.Address, error) {
	return _NativeRouter.Contract.WidgetFeeSigner(&_NativeRouter.CallOpts)
}

// WidgetFeeSigner is a free data retrieval call binding the contract method 0x086eae40.
//
// Solidity: function widgetFeeSigner() view returns(address)
func (_NativeRouter *NativeRouterCallerSession) WidgetFeeSigner() (common.Address, error) {
	return _NativeRouter.Contract.WidgetFeeSigner(&_NativeRouter.CallOpts)
}

// ExactInput is a paid mutator transaction binding the contract method 0x5dc7b981.
//
// Solidity: function exactInput((bytes,address,uint256,uint256,(address,address,uint256),bytes,bytes[]) params) payable returns(uint256 amountOut)
func (_NativeRouter *NativeRouterTransactor) ExactInput(opts *bind.TransactOpts, params INativeRouterExactInputParams) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "exactInput", params)
}

// ExactInput is a paid mutator transaction binding the contract method 0x5dc7b981.
//
// Solidity: function exactInput((bytes,address,uint256,uint256,(address,address,uint256),bytes,bytes[]) params) payable returns(uint256 amountOut)
func (_NativeRouter *NativeRouterSession) ExactInput(params INativeRouterExactInputParams) (*types.Transaction, error) {
	return _NativeRouter.Contract.ExactInput(&_NativeRouter.TransactOpts, params)
}

// ExactInput is a paid mutator transaction binding the contract method 0x5dc7b981.
//
// Solidity: function exactInput((bytes,address,uint256,uint256,(address,address,uint256),bytes,bytes[]) params) payable returns(uint256 amountOut)
func (_NativeRouter *NativeRouterTransactorSession) ExactInput(params INativeRouterExactInputParams) (*types.Transaction, error) {
	return _NativeRouter.Contract.ExactInput(&_NativeRouter.TransactOpts, params)
}

// ExactInputSingle is a paid mutator transaction binding the contract method 0xc7cd9748.
//
// Solidity: function exactInputSingle((bytes,address,uint256,uint256,(address,address,uint256),bytes,bytes[]) params) payable returns(uint256 amountOut)
func (_NativeRouter *NativeRouterTransactor) ExactInputSingle(opts *bind.TransactOpts, params INativeRouterExactInputParams) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "exactInputSingle", params)
}

// ExactInputSingle is a paid mutator transaction binding the contract method 0xc7cd9748.
//
// Solidity: function exactInputSingle((bytes,address,uint256,uint256,(address,address,uint256),bytes,bytes[]) params) payable returns(uint256 amountOut)
func (_NativeRouter *NativeRouterSession) ExactInputSingle(params INativeRouterExactInputParams) (*types.Transaction, error) {
	return _NativeRouter.Contract.ExactInputSingle(&_NativeRouter.TransactOpts, params)
}

// ExactInputSingle is a paid mutator transaction binding the contract method 0xc7cd9748.
//
// Solidity: function exactInputSingle((bytes,address,uint256,uint256,(address,address,uint256),bytes,bytes[]) params) payable returns(uint256 amountOut)
func (_NativeRouter *NativeRouterTransactorSession) ExactInputSingle(params INativeRouterExactInputParams) (*types.Transaction, error) {
	return _NativeRouter.Contract.ExactInputSingle(&_NativeRouter.TransactOpts, params)
}

// Initialize is a paid mutator transaction binding the contract method 0xc0c53b8b.
//
// Solidity: function initialize(address factory, address weth9, address _widgetFeeSigner) returns()
func (_NativeRouter *NativeRouterTransactor) Initialize(opts *bind.TransactOpts, factory common.Address, weth9 common.Address, _widgetFeeSigner common.Address) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "initialize", factory, weth9, _widgetFeeSigner)
}

// Initialize is a paid mutator transaction binding the contract method 0xc0c53b8b.
//
// Solidity: function initialize(address factory, address weth9, address _widgetFeeSigner) returns()
func (_NativeRouter *NativeRouterSession) Initialize(factory common.Address, weth9 common.Address, _widgetFeeSigner common.Address) (*types.Transaction, error) {
	return _NativeRouter.Contract.Initialize(&_NativeRouter.TransactOpts, factory, weth9, _widgetFeeSigner)
}

// Initialize is a paid mutator transaction binding the contract method 0xc0c53b8b.
//
// Solidity: function initialize(address factory, address weth9, address _widgetFeeSigner) returns()
func (_NativeRouter *NativeRouterTransactorSession) Initialize(factory common.Address, weth9 common.Address, _widgetFeeSigner common.Address) (*types.Transaction, error) {
	return _NativeRouter.Contract.Initialize(&_NativeRouter.TransactOpts, factory, weth9, _widgetFeeSigner)
}

// Multicall is a paid mutator transaction binding the contract method 0x5ae401dc.
//
// Solidity: function multicall(uint256 deadline, bytes[] data) payable returns(bytes[])
func (_NativeRouter *NativeRouterTransactor) Multicall(opts *bind.TransactOpts, deadline *big.Int, data [][]byte) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "multicall", deadline, data)
}

// Multicall is a paid mutator transaction binding the contract method 0x5ae401dc.
//
// Solidity: function multicall(uint256 deadline, bytes[] data) payable returns(bytes[])
func (_NativeRouter *NativeRouterSession) Multicall(deadline *big.Int, data [][]byte) (*types.Transaction, error) {
	return _NativeRouter.Contract.Multicall(&_NativeRouter.TransactOpts, deadline, data)
}

// Multicall is a paid mutator transaction binding the contract method 0x5ae401dc.
//
// Solidity: function multicall(uint256 deadline, bytes[] data) payable returns(bytes[])
func (_NativeRouter *NativeRouterTransactorSession) Multicall(deadline *big.Int, data [][]byte) (*types.Transaction, error) {
	return _NativeRouter.Contract.Multicall(&_NativeRouter.TransactOpts, deadline, data)
}

// Multicall0 is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) payable returns(bytes[] results)
func (_NativeRouter *NativeRouterTransactor) Multicall0(opts *bind.TransactOpts, data [][]byte) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "multicall0", data)
}

// Multicall0 is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) payable returns(bytes[] results)
func (_NativeRouter *NativeRouterSession) Multicall0(data [][]byte) (*types.Transaction, error) {
	return _NativeRouter.Contract.Multicall0(&_NativeRouter.TransactOpts, data)
}

// Multicall0 is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) payable returns(bytes[] results)
func (_NativeRouter *NativeRouterTransactorSession) Multicall0(data [][]byte) (*types.Transaction, error) {
	return _NativeRouter.Contract.Multicall0(&_NativeRouter.TransactOpts, data)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_NativeRouter *NativeRouterTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_NativeRouter *NativeRouterSession) Pause() (*types.Transaction, error) {
	return _NativeRouter.Contract.Pause(&_NativeRouter.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_NativeRouter *NativeRouterTransactorSession) Pause() (*types.Transaction, error) {
	return _NativeRouter.Contract.Pause(&_NativeRouter.TransactOpts)
}

// Pull is a paid mutator transaction binding the contract method 0xf2d5d56b.
//
// Solidity: function pull(address token, uint256 value) payable returns()
func (_NativeRouter *NativeRouterTransactor) Pull(opts *bind.TransactOpts, token common.Address, value *big.Int) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "pull", token, value)
}

// Pull is a paid mutator transaction binding the contract method 0xf2d5d56b.
//
// Solidity: function pull(address token, uint256 value) payable returns()
func (_NativeRouter *NativeRouterSession) Pull(token common.Address, value *big.Int) (*types.Transaction, error) {
	return _NativeRouter.Contract.Pull(&_NativeRouter.TransactOpts, token, value)
}

// Pull is a paid mutator transaction binding the contract method 0xf2d5d56b.
//
// Solidity: function pull(address token, uint256 value) payable returns()
func (_NativeRouter *NativeRouterTransactorSession) Pull(token common.Address, value *big.Int) (*types.Transaction, error) {
	return _NativeRouter.Contract.Pull(&_NativeRouter.TransactOpts, token, value)
}

// RefundETHRecipient is a paid mutator transaction binding the contract method 0xb2730c7b.
//
// Solidity: function refundETHRecipient(address recipient) payable returns()
func (_NativeRouter *NativeRouterTransactor) RefundETHRecipient(opts *bind.TransactOpts, recipient common.Address) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "refundETHRecipient", recipient)
}

// RefundETHRecipient is a paid mutator transaction binding the contract method 0xb2730c7b.
//
// Solidity: function refundETHRecipient(address recipient) payable returns()
func (_NativeRouter *NativeRouterSession) RefundETHRecipient(recipient common.Address) (*types.Transaction, error) {
	return _NativeRouter.Contract.RefundETHRecipient(&_NativeRouter.TransactOpts, recipient)
}

// RefundETHRecipient is a paid mutator transaction binding the contract method 0xb2730c7b.
//
// Solidity: function refundETHRecipient(address recipient) payable returns()
func (_NativeRouter *NativeRouterTransactorSession) RefundETHRecipient(recipient common.Address) (*types.Transaction, error) {
	return _NativeRouter.Contract.RefundETHRecipient(&_NativeRouter.TransactOpts, recipient)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_NativeRouter *NativeRouterTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_NativeRouter *NativeRouterSession) RenounceOwnership() (*types.Transaction, error) {
	return _NativeRouter.Contract.RenounceOwnership(&_NativeRouter.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_NativeRouter *NativeRouterTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _NativeRouter.Contract.RenounceOwnership(&_NativeRouter.TransactOpts)
}

// SetContractCallerWhitelist is a paid mutator transaction binding the contract method 0x27a92b53.
//
// Solidity: function setContractCallerWhitelist(address caller, bool value) returns()
func (_NativeRouter *NativeRouterTransactor) SetContractCallerWhitelist(opts *bind.TransactOpts, caller common.Address, value bool) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "setContractCallerWhitelist", caller, value)
}

// SetContractCallerWhitelist is a paid mutator transaction binding the contract method 0x27a92b53.
//
// Solidity: function setContractCallerWhitelist(address caller, bool value) returns()
func (_NativeRouter *NativeRouterSession) SetContractCallerWhitelist(caller common.Address, value bool) (*types.Transaction, error) {
	return _NativeRouter.Contract.SetContractCallerWhitelist(&_NativeRouter.TransactOpts, caller, value)
}

// SetContractCallerWhitelist is a paid mutator transaction binding the contract method 0x27a92b53.
//
// Solidity: function setContractCallerWhitelist(address caller, bool value) returns()
func (_NativeRouter *NativeRouterTransactorSession) SetContractCallerWhitelist(caller common.Address, value bool) (*types.Transaction, error) {
	return _NativeRouter.Contract.SetContractCallerWhitelist(&_NativeRouter.TransactOpts, caller, value)
}

// SetContractCallerWhitelistToggle is a paid mutator transaction binding the contract method 0xae61c65d.
//
// Solidity: function setContractCallerWhitelistToggle(bool value) returns()
func (_NativeRouter *NativeRouterTransactor) SetContractCallerWhitelistToggle(opts *bind.TransactOpts, value bool) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "setContractCallerWhitelistToggle", value)
}

// SetContractCallerWhitelistToggle is a paid mutator transaction binding the contract method 0xae61c65d.
//
// Solidity: function setContractCallerWhitelistToggle(bool value) returns()
func (_NativeRouter *NativeRouterSession) SetContractCallerWhitelistToggle(value bool) (*types.Transaction, error) {
	return _NativeRouter.Contract.SetContractCallerWhitelistToggle(&_NativeRouter.TransactOpts, value)
}

// SetContractCallerWhitelistToggle is a paid mutator transaction binding the contract method 0xae61c65d.
//
// Solidity: function setContractCallerWhitelistToggle(bool value) returns()
func (_NativeRouter *NativeRouterTransactorSession) SetContractCallerWhitelistToggle(value bool) (*types.Transaction, error) {
	return _NativeRouter.Contract.SetContractCallerWhitelistToggle(&_NativeRouter.TransactOpts, value)
}

// SetPauser is a paid mutator transaction binding the contract method 0x2d88af4a.
//
// Solidity: function setPauser(address _pauser) returns()
func (_NativeRouter *NativeRouterTransactor) SetPauser(opts *bind.TransactOpts, _pauser common.Address) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "setPauser", _pauser)
}

// SetPauser is a paid mutator transaction binding the contract method 0x2d88af4a.
//
// Solidity: function setPauser(address _pauser) returns()
func (_NativeRouter *NativeRouterSession) SetPauser(_pauser common.Address) (*types.Transaction, error) {
	return _NativeRouter.Contract.SetPauser(&_NativeRouter.TransactOpts, _pauser)
}

// SetPauser is a paid mutator transaction binding the contract method 0x2d88af4a.
//
// Solidity: function setPauser(address _pauser) returns()
func (_NativeRouter *NativeRouterTransactorSession) SetPauser(_pauser common.Address) (*types.Transaction, error) {
	return _NativeRouter.Contract.SetPauser(&_NativeRouter.TransactOpts, _pauser)
}

// SetWeth9Unwrapper is a paid mutator transaction binding the contract method 0x372a771b.
//
// Solidity: function setWeth9Unwrapper(address _weth9Unwrapper) returns()
func (_NativeRouter *NativeRouterTransactor) SetWeth9Unwrapper(opts *bind.TransactOpts, _weth9Unwrapper common.Address) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "setWeth9Unwrapper", _weth9Unwrapper)
}

// SetWeth9Unwrapper is a paid mutator transaction binding the contract method 0x372a771b.
//
// Solidity: function setWeth9Unwrapper(address _weth9Unwrapper) returns()
func (_NativeRouter *NativeRouterSession) SetWeth9Unwrapper(_weth9Unwrapper common.Address) (*types.Transaction, error) {
	return _NativeRouter.Contract.SetWeth9Unwrapper(&_NativeRouter.TransactOpts, _weth9Unwrapper)
}

// SetWeth9Unwrapper is a paid mutator transaction binding the contract method 0x372a771b.
//
// Solidity: function setWeth9Unwrapper(address _weth9Unwrapper) returns()
func (_NativeRouter *NativeRouterTransactorSession) SetWeth9Unwrapper(_weth9Unwrapper common.Address) (*types.Transaction, error) {
	return _NativeRouter.Contract.SetWeth9Unwrapper(&_NativeRouter.TransactOpts, _weth9Unwrapper)
}

// SetWidgetFeeSigner is a paid mutator transaction binding the contract method 0x72a8ddc9.
//
// Solidity: function setWidgetFeeSigner(address _widgetFeeSigner) returns()
func (_NativeRouter *NativeRouterTransactor) SetWidgetFeeSigner(opts *bind.TransactOpts, _widgetFeeSigner common.Address) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "setWidgetFeeSigner", _widgetFeeSigner)
}

// SetWidgetFeeSigner is a paid mutator transaction binding the contract method 0x72a8ddc9.
//
// Solidity: function setWidgetFeeSigner(address _widgetFeeSigner) returns()
func (_NativeRouter *NativeRouterSession) SetWidgetFeeSigner(_widgetFeeSigner common.Address) (*types.Transaction, error) {
	return _NativeRouter.Contract.SetWidgetFeeSigner(&_NativeRouter.TransactOpts, _widgetFeeSigner)
}

// SetWidgetFeeSigner is a paid mutator transaction binding the contract method 0x72a8ddc9.
//
// Solidity: function setWidgetFeeSigner(address _widgetFeeSigner) returns()
func (_NativeRouter *NativeRouterTransactorSession) SetWidgetFeeSigner(_widgetFeeSigner common.Address) (*types.Transaction, error) {
	return _NativeRouter.Contract.SetWidgetFeeSigner(&_NativeRouter.TransactOpts, _widgetFeeSigner)
}

// SwapCallback is a paid mutator transaction binding the contract method 0xfa483e72.
//
// Solidity: function swapCallback(int256 amount0Delta, int256 amount1Delta, bytes _data) returns()
func (_NativeRouter *NativeRouterTransactor) SwapCallback(opts *bind.TransactOpts, amount0Delta *big.Int, amount1Delta *big.Int, _data []byte) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "swapCallback", amount0Delta, amount1Delta, _data)
}

// SwapCallback is a paid mutator transaction binding the contract method 0xfa483e72.
//
// Solidity: function swapCallback(int256 amount0Delta, int256 amount1Delta, bytes _data) returns()
func (_NativeRouter *NativeRouterSession) SwapCallback(amount0Delta *big.Int, amount1Delta *big.Int, _data []byte) (*types.Transaction, error) {
	return _NativeRouter.Contract.SwapCallback(&_NativeRouter.TransactOpts, amount0Delta, amount1Delta, _data)
}

// SwapCallback is a paid mutator transaction binding the contract method 0xfa483e72.
//
// Solidity: function swapCallback(int256 amount0Delta, int256 amount1Delta, bytes _data) returns()
func (_NativeRouter *NativeRouterTransactorSession) SwapCallback(amount0Delta *big.Int, amount1Delta *big.Int, _data []byte) (*types.Transaction, error) {
	return _NativeRouter.Contract.SwapCallback(&_NativeRouter.TransactOpts, amount0Delta, amount1Delta, _data)
}

// SweepToken is a paid mutator transaction binding the contract method 0xdf2ab5bb.
//
// Solidity: function sweepToken(address token, uint256 amountMinimum, address recipient) payable returns()
func (_NativeRouter *NativeRouterTransactor) SweepToken(opts *bind.TransactOpts, token common.Address, amountMinimum *big.Int, recipient common.Address) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "sweepToken", token, amountMinimum, recipient)
}

// SweepToken is a paid mutator transaction binding the contract method 0xdf2ab5bb.
//
// Solidity: function sweepToken(address token, uint256 amountMinimum, address recipient) payable returns()
func (_NativeRouter *NativeRouterSession) SweepToken(token common.Address, amountMinimum *big.Int, recipient common.Address) (*types.Transaction, error) {
	return _NativeRouter.Contract.SweepToken(&_NativeRouter.TransactOpts, token, amountMinimum, recipient)
}

// SweepToken is a paid mutator transaction binding the contract method 0xdf2ab5bb.
//
// Solidity: function sweepToken(address token, uint256 amountMinimum, address recipient) payable returns()
func (_NativeRouter *NativeRouterTransactorSession) SweepToken(token common.Address, amountMinimum *big.Int, recipient common.Address) (*types.Transaction, error) {
	return _NativeRouter.Contract.SweepToken(&_NativeRouter.TransactOpts, token, amountMinimum, recipient)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_NativeRouter *NativeRouterTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_NativeRouter *NativeRouterSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _NativeRouter.Contract.TransferOwnership(&_NativeRouter.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_NativeRouter *NativeRouterTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _NativeRouter.Contract.TransferOwnership(&_NativeRouter.TransactOpts, newOwner)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_NativeRouter *NativeRouterTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_NativeRouter *NativeRouterSession) Unpause() (*types.Transaction, error) {
	return _NativeRouter.Contract.Unpause(&_NativeRouter.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_NativeRouter *NativeRouterTransactorSession) Unpause() (*types.Transaction, error) {
	return _NativeRouter.Contract.Unpause(&_NativeRouter.TransactOpts)
}

// UnwrapWETH9 is a paid mutator transaction binding the contract method 0x49404b7c.
//
// Solidity: function unwrapWETH9(uint256 amountMinimum, address recipient) payable returns()
func (_NativeRouter *NativeRouterTransactor) UnwrapWETH9(opts *bind.TransactOpts, amountMinimum *big.Int, recipient common.Address) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "unwrapWETH9", amountMinimum, recipient)
}

// UnwrapWETH9 is a paid mutator transaction binding the contract method 0x49404b7c.
//
// Solidity: function unwrapWETH9(uint256 amountMinimum, address recipient) payable returns()
func (_NativeRouter *NativeRouterSession) UnwrapWETH9(amountMinimum *big.Int, recipient common.Address) (*types.Transaction, error) {
	return _NativeRouter.Contract.UnwrapWETH9(&_NativeRouter.TransactOpts, amountMinimum, recipient)
}

// UnwrapWETH9 is a paid mutator transaction binding the contract method 0x49404b7c.
//
// Solidity: function unwrapWETH9(uint256 amountMinimum, address recipient) payable returns()
func (_NativeRouter *NativeRouterTransactorSession) UnwrapWETH9(amountMinimum *big.Int, recipient common.Address) (*types.Transaction, error) {
	return _NativeRouter.Contract.UnwrapWETH9(&_NativeRouter.TransactOpts, amountMinimum, recipient)
}

// UnwrapWETH90 is a paid mutator transaction binding the contract method 0x49616997.
//
// Solidity: function unwrapWETH9(uint256 amountMinimum) payable returns()
func (_NativeRouter *NativeRouterTransactor) UnwrapWETH90(opts *bind.TransactOpts, amountMinimum *big.Int) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "unwrapWETH90", amountMinimum)
}

// UnwrapWETH90 is a paid mutator transaction binding the contract method 0x49616997.
//
// Solidity: function unwrapWETH9(uint256 amountMinimum) payable returns()
func (_NativeRouter *NativeRouterSession) UnwrapWETH90(amountMinimum *big.Int) (*types.Transaction, error) {
	return _NativeRouter.Contract.UnwrapWETH90(&_NativeRouter.TransactOpts, amountMinimum)
}

// UnwrapWETH90 is a paid mutator transaction binding the contract method 0x49616997.
//
// Solidity: function unwrapWETH9(uint256 amountMinimum) payable returns()
func (_NativeRouter *NativeRouterTransactorSession) UnwrapWETH90(amountMinimum *big.Int) (*types.Transaction, error) {
	return _NativeRouter.Contract.UnwrapWETH90(&_NativeRouter.TransactOpts, amountMinimum)
}

// UpgradeTo is a paid mutator transaction binding the contract method 0x3659cfe6.
//
// Solidity: function upgradeTo(address newImplementation) returns()
func (_NativeRouter *NativeRouterTransactor) UpgradeTo(opts *bind.TransactOpts, newImplementation common.Address) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "upgradeTo", newImplementation)
}

// UpgradeTo is a paid mutator transaction binding the contract method 0x3659cfe6.
//
// Solidity: function upgradeTo(address newImplementation) returns()
func (_NativeRouter *NativeRouterSession) UpgradeTo(newImplementation common.Address) (*types.Transaction, error) {
	return _NativeRouter.Contract.UpgradeTo(&_NativeRouter.TransactOpts, newImplementation)
}

// UpgradeTo is a paid mutator transaction binding the contract method 0x3659cfe6.
//
// Solidity: function upgradeTo(address newImplementation) returns()
func (_NativeRouter *NativeRouterTransactorSession) UpgradeTo(newImplementation common.Address) (*types.Transaction, error) {
	return _NativeRouter.Contract.UpgradeTo(&_NativeRouter.TransactOpts, newImplementation)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_NativeRouter *NativeRouterTransactor) UpgradeToAndCall(opts *bind.TransactOpts, newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "upgradeToAndCall", newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_NativeRouter *NativeRouterSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _NativeRouter.Contract.UpgradeToAndCall(&_NativeRouter.TransactOpts, newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_NativeRouter *NativeRouterTransactorSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _NativeRouter.Contract.UpgradeToAndCall(&_NativeRouter.TransactOpts, newImplementation, data)
}

// WrapETH is a paid mutator transaction binding the contract method 0x1c58db4f.
//
// Solidity: function wrapETH(uint256 value) payable returns()
func (_NativeRouter *NativeRouterTransactor) WrapETH(opts *bind.TransactOpts, value *big.Int) (*types.Transaction, error) {
	return _NativeRouter.contract.Transact(opts, "wrapETH", value)
}

// WrapETH is a paid mutator transaction binding the contract method 0x1c58db4f.
//
// Solidity: function wrapETH(uint256 value) payable returns()
func (_NativeRouter *NativeRouterSession) WrapETH(value *big.Int) (*types.Transaction, error) {
	return _NativeRouter.Contract.WrapETH(&_NativeRouter.TransactOpts, value)
}

// WrapETH is a paid mutator transaction binding the contract method 0x1c58db4f.
//
// Solidity: function wrapETH(uint256 value) payable returns()
func (_NativeRouter *NativeRouterTransactorSession) WrapETH(value *big.Int) (*types.Transaction, error) {
	return _NativeRouter.Contract.WrapETH(&_NativeRouter.TransactOpts, value)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_NativeRouter *NativeRouterTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NativeRouter.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_NativeRouter *NativeRouterSession) Receive() (*types.Transaction, error) {
	return _NativeRouter.Contract.Receive(&_NativeRouter.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_NativeRouter *NativeRouterTransactorSession) Receive() (*types.Transaction, error) {
	return _NativeRouter.Contract.Receive(&_NativeRouter.TransactOpts)
}

// NativeRouterAdminChangedIterator is returned from FilterAdminChanged and is used to iterate over the raw logs and unpacked data for AdminChanged events raised by the NativeRouter contract.
type NativeRouterAdminChangedIterator struct {
	Event *NativeRouterAdminChanged // Event containing the contract specifics and raw log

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
func (it *NativeRouterAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeRouterAdminChanged)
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
		it.Event = new(NativeRouterAdminChanged)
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
func (it *NativeRouterAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeRouterAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeRouterAdminChanged represents a AdminChanged event raised by the NativeRouter contract.
type NativeRouterAdminChanged struct {
	PreviousAdmin common.Address
	NewAdmin      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterAdminChanged is a free log retrieval operation binding the contract event 0x7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f.
//
// Solidity: event AdminChanged(address previousAdmin, address newAdmin)
func (_NativeRouter *NativeRouterFilterer) FilterAdminChanged(opts *bind.FilterOpts) (*NativeRouterAdminChangedIterator, error) {

	logs, sub, err := _NativeRouter.contract.FilterLogs(opts, "AdminChanged")
	if err != nil {
		return nil, err
	}
	return &NativeRouterAdminChangedIterator{contract: _NativeRouter.contract, event: "AdminChanged", logs: logs, sub: sub}, nil
}

// WatchAdminChanged is a free log subscription operation binding the contract event 0x7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f.
//
// Solidity: event AdminChanged(address previousAdmin, address newAdmin)
func (_NativeRouter *NativeRouterFilterer) WatchAdminChanged(opts *bind.WatchOpts, sink chan<- *NativeRouterAdminChanged) (event.Subscription, error) {

	logs, sub, err := _NativeRouter.contract.WatchLogs(opts, "AdminChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeRouterAdminChanged)
				if err := _NativeRouter.contract.UnpackLog(event, "AdminChanged", log); err != nil {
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

// ParseAdminChanged is a log parse operation binding the contract event 0x7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f.
//
// Solidity: event AdminChanged(address previousAdmin, address newAdmin)
func (_NativeRouter *NativeRouterFilterer) ParseAdminChanged(log types.Log) (*NativeRouterAdminChanged, error) {
	event := new(NativeRouterAdminChanged)
	if err := _NativeRouter.contract.UnpackLog(event, "AdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeRouterBeaconUpgradedIterator is returned from FilterBeaconUpgraded and is used to iterate over the raw logs and unpacked data for BeaconUpgraded events raised by the NativeRouter contract.
type NativeRouterBeaconUpgradedIterator struct {
	Event *NativeRouterBeaconUpgraded // Event containing the contract specifics and raw log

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
func (it *NativeRouterBeaconUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeRouterBeaconUpgraded)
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
		it.Event = new(NativeRouterBeaconUpgraded)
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
func (it *NativeRouterBeaconUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeRouterBeaconUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeRouterBeaconUpgraded represents a BeaconUpgraded event raised by the NativeRouter contract.
type NativeRouterBeaconUpgraded struct {
	Beacon common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterBeaconUpgraded is a free log retrieval operation binding the contract event 0x1cf3b03a6cf19fa2baba4df148e9dcabedea7f8a5c07840e207e5c089be95d3e.
//
// Solidity: event BeaconUpgraded(address indexed beacon)
func (_NativeRouter *NativeRouterFilterer) FilterBeaconUpgraded(opts *bind.FilterOpts, beacon []common.Address) (*NativeRouterBeaconUpgradedIterator, error) {

	var beaconRule []interface{}
	for _, beaconItem := range beacon {
		beaconRule = append(beaconRule, beaconItem)
	}

	logs, sub, err := _NativeRouter.contract.FilterLogs(opts, "BeaconUpgraded", beaconRule)
	if err != nil {
		return nil, err
	}
	return &NativeRouterBeaconUpgradedIterator{contract: _NativeRouter.contract, event: "BeaconUpgraded", logs: logs, sub: sub}, nil
}

// WatchBeaconUpgraded is a free log subscription operation binding the contract event 0x1cf3b03a6cf19fa2baba4df148e9dcabedea7f8a5c07840e207e5c089be95d3e.
//
// Solidity: event BeaconUpgraded(address indexed beacon)
func (_NativeRouter *NativeRouterFilterer) WatchBeaconUpgraded(opts *bind.WatchOpts, sink chan<- *NativeRouterBeaconUpgraded, beacon []common.Address) (event.Subscription, error) {

	var beaconRule []interface{}
	for _, beaconItem := range beacon {
		beaconRule = append(beaconRule, beaconItem)
	}

	logs, sub, err := _NativeRouter.contract.WatchLogs(opts, "BeaconUpgraded", beaconRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeRouterBeaconUpgraded)
				if err := _NativeRouter.contract.UnpackLog(event, "BeaconUpgraded", log); err != nil {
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

// ParseBeaconUpgraded is a log parse operation binding the contract event 0x1cf3b03a6cf19fa2baba4df148e9dcabedea7f8a5c07840e207e5c089be95d3e.
//
// Solidity: event BeaconUpgraded(address indexed beacon)
func (_NativeRouter *NativeRouterFilterer) ParseBeaconUpgraded(log types.Log) (*NativeRouterBeaconUpgraded, error) {
	event := new(NativeRouterBeaconUpgraded)
	if err := _NativeRouter.contract.UnpackLog(event, "BeaconUpgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeRouterEIP712DomainChangedIterator is returned from FilterEIP712DomainChanged and is used to iterate over the raw logs and unpacked data for EIP712DomainChanged events raised by the NativeRouter contract.
type NativeRouterEIP712DomainChangedIterator struct {
	Event *NativeRouterEIP712DomainChanged // Event containing the contract specifics and raw log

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
func (it *NativeRouterEIP712DomainChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeRouterEIP712DomainChanged)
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
		it.Event = new(NativeRouterEIP712DomainChanged)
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
func (it *NativeRouterEIP712DomainChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeRouterEIP712DomainChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeRouterEIP712DomainChanged represents a EIP712DomainChanged event raised by the NativeRouter contract.
type NativeRouterEIP712DomainChanged struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterEIP712DomainChanged is a free log retrieval operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_NativeRouter *NativeRouterFilterer) FilterEIP712DomainChanged(opts *bind.FilterOpts) (*NativeRouterEIP712DomainChangedIterator, error) {

	logs, sub, err := _NativeRouter.contract.FilterLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return &NativeRouterEIP712DomainChangedIterator{contract: _NativeRouter.contract, event: "EIP712DomainChanged", logs: logs, sub: sub}, nil
}

// WatchEIP712DomainChanged is a free log subscription operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_NativeRouter *NativeRouterFilterer) WatchEIP712DomainChanged(opts *bind.WatchOpts, sink chan<- *NativeRouterEIP712DomainChanged) (event.Subscription, error) {

	logs, sub, err := _NativeRouter.contract.WatchLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeRouterEIP712DomainChanged)
				if err := _NativeRouter.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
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
func (_NativeRouter *NativeRouterFilterer) ParseEIP712DomainChanged(log types.Log) (*NativeRouterEIP712DomainChanged, error) {
	event := new(NativeRouterEIP712DomainChanged)
	if err := _NativeRouter.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeRouterInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the NativeRouter contract.
type NativeRouterInitializedIterator struct {
	Event *NativeRouterInitialized // Event containing the contract specifics and raw log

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
func (it *NativeRouterInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeRouterInitialized)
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
		it.Event = new(NativeRouterInitialized)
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
func (it *NativeRouterInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeRouterInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeRouterInitialized represents a Initialized event raised by the NativeRouter contract.
type NativeRouterInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_NativeRouter *NativeRouterFilterer) FilterInitialized(opts *bind.FilterOpts) (*NativeRouterInitializedIterator, error) {

	logs, sub, err := _NativeRouter.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &NativeRouterInitializedIterator{contract: _NativeRouter.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_NativeRouter *NativeRouterFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *NativeRouterInitialized) (event.Subscription, error) {

	logs, sub, err := _NativeRouter.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeRouterInitialized)
				if err := _NativeRouter.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_NativeRouter *NativeRouterFilterer) ParseInitialized(log types.Log) (*NativeRouterInitialized, error) {
	event := new(NativeRouterInitialized)
	if err := _NativeRouter.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeRouterOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the NativeRouter contract.
type NativeRouterOwnershipTransferredIterator struct {
	Event *NativeRouterOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *NativeRouterOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeRouterOwnershipTransferred)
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
		it.Event = new(NativeRouterOwnershipTransferred)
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
func (it *NativeRouterOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeRouterOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeRouterOwnershipTransferred represents a OwnershipTransferred event raised by the NativeRouter contract.
type NativeRouterOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_NativeRouter *NativeRouterFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*NativeRouterOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _NativeRouter.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &NativeRouterOwnershipTransferredIterator{contract: _NativeRouter.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_NativeRouter *NativeRouterFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *NativeRouterOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _NativeRouter.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeRouterOwnershipTransferred)
				if err := _NativeRouter.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_NativeRouter *NativeRouterFilterer) ParseOwnershipTransferred(log types.Log) (*NativeRouterOwnershipTransferred, error) {
	event := new(NativeRouterOwnershipTransferred)
	if err := _NativeRouter.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeRouterPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the NativeRouter contract.
type NativeRouterPausedIterator struct {
	Event *NativeRouterPaused // Event containing the contract specifics and raw log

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
func (it *NativeRouterPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeRouterPaused)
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
		it.Event = new(NativeRouterPaused)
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
func (it *NativeRouterPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeRouterPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeRouterPaused represents a Paused event raised by the NativeRouter contract.
type NativeRouterPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_NativeRouter *NativeRouterFilterer) FilterPaused(opts *bind.FilterOpts) (*NativeRouterPausedIterator, error) {

	logs, sub, err := _NativeRouter.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &NativeRouterPausedIterator{contract: _NativeRouter.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_NativeRouter *NativeRouterFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *NativeRouterPaused) (event.Subscription, error) {

	logs, sub, err := _NativeRouter.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeRouterPaused)
				if err := _NativeRouter.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_NativeRouter *NativeRouterFilterer) ParsePaused(log types.Log) (*NativeRouterPaused, error) {
	event := new(NativeRouterPaused)
	if err := _NativeRouter.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeRouterSetWidgetFeeSignerIterator is returned from FilterSetWidgetFeeSigner and is used to iterate over the raw logs and unpacked data for SetWidgetFeeSigner events raised by the NativeRouter contract.
type NativeRouterSetWidgetFeeSignerIterator struct {
	Event *NativeRouterSetWidgetFeeSigner // Event containing the contract specifics and raw log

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
func (it *NativeRouterSetWidgetFeeSignerIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeRouterSetWidgetFeeSigner)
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
		it.Event = new(NativeRouterSetWidgetFeeSigner)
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
func (it *NativeRouterSetWidgetFeeSignerIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeRouterSetWidgetFeeSignerIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeRouterSetWidgetFeeSigner represents a SetWidgetFeeSigner event raised by the NativeRouter contract.
type NativeRouterSetWidgetFeeSigner struct {
	WidgetFeeSigner common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterSetWidgetFeeSigner is a free log retrieval operation binding the contract event 0x39c7a830dbd5669f23ad7f1320ac9e96d275f9d97d54c7a428cd3a02b9588f70.
//
// Solidity: event SetWidgetFeeSigner(address widgetFeeSigner)
func (_NativeRouter *NativeRouterFilterer) FilterSetWidgetFeeSigner(opts *bind.FilterOpts) (*NativeRouterSetWidgetFeeSignerIterator, error) {

	logs, sub, err := _NativeRouter.contract.FilterLogs(opts, "SetWidgetFeeSigner")
	if err != nil {
		return nil, err
	}
	return &NativeRouterSetWidgetFeeSignerIterator{contract: _NativeRouter.contract, event: "SetWidgetFeeSigner", logs: logs, sub: sub}, nil
}

// WatchSetWidgetFeeSigner is a free log subscription operation binding the contract event 0x39c7a830dbd5669f23ad7f1320ac9e96d275f9d97d54c7a428cd3a02b9588f70.
//
// Solidity: event SetWidgetFeeSigner(address widgetFeeSigner)
func (_NativeRouter *NativeRouterFilterer) WatchSetWidgetFeeSigner(opts *bind.WatchOpts, sink chan<- *NativeRouterSetWidgetFeeSigner) (event.Subscription, error) {

	logs, sub, err := _NativeRouter.contract.WatchLogs(opts, "SetWidgetFeeSigner")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeRouterSetWidgetFeeSigner)
				if err := _NativeRouter.contract.UnpackLog(event, "SetWidgetFeeSigner", log); err != nil {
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

// ParseSetWidgetFeeSigner is a log parse operation binding the contract event 0x39c7a830dbd5669f23ad7f1320ac9e96d275f9d97d54c7a428cd3a02b9588f70.
//
// Solidity: event SetWidgetFeeSigner(address widgetFeeSigner)
func (_NativeRouter *NativeRouterFilterer) ParseSetWidgetFeeSigner(log types.Log) (*NativeRouterSetWidgetFeeSigner, error) {
	event := new(NativeRouterSetWidgetFeeSigner)
	if err := _NativeRouter.contract.UnpackLog(event, "SetWidgetFeeSigner", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeRouterSwap1inchIterator is returned from FilterSwap1inch and is used to iterate over the raw logs and unpacked data for Swap1inch events raised by the NativeRouter contract.
type NativeRouterSwap1inchIterator struct {
	Event *NativeRouterSwap1inch // Event containing the contract specifics and raw log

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
func (it *NativeRouterSwap1inchIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeRouterSwap1inch)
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
		it.Event = new(NativeRouterSwap1inch)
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
func (it *NativeRouterSwap1inchIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeRouterSwap1inchIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeRouterSwap1inch represents a Swap1inch event raised by the NativeRouter contract.
type NativeRouterSwap1inch struct {
	Sender    common.Address
	Recipient common.Address
	TokenIn   common.Address
	TokenOut  common.Address
	AmountIn  *big.Int
	AmountOut *big.Int
	QuoteId   [16]byte
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterSwap1inch is a free log retrieval operation binding the contract event 0xf4b5069130fb31d9604c0acfcb3c2f355140fb6f6395d7f12b88a93e3e563bcf.
//
// Solidity: event Swap1inch(address indexed sender, address indexed recipient, address tokenIn, address tokenOut, int256 amountIn, int256 amountOut, bytes16 quoteId)
func (_NativeRouter *NativeRouterFilterer) FilterSwap1inch(opts *bind.FilterOpts, sender []common.Address, recipient []common.Address) (*NativeRouterSwap1inchIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _NativeRouter.contract.FilterLogs(opts, "Swap1inch", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return &NativeRouterSwap1inchIterator{contract: _NativeRouter.contract, event: "Swap1inch", logs: logs, sub: sub}, nil
}

// WatchSwap1inch is a free log subscription operation binding the contract event 0xf4b5069130fb31d9604c0acfcb3c2f355140fb6f6395d7f12b88a93e3e563bcf.
//
// Solidity: event Swap1inch(address indexed sender, address indexed recipient, address tokenIn, address tokenOut, int256 amountIn, int256 amountOut, bytes16 quoteId)
func (_NativeRouter *NativeRouterFilterer) WatchSwap1inch(opts *bind.WatchOpts, sink chan<- *NativeRouterSwap1inch, sender []common.Address, recipient []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _NativeRouter.contract.WatchLogs(opts, "Swap1inch", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeRouterSwap1inch)
				if err := _NativeRouter.contract.UnpackLog(event, "Swap1inch", log); err != nil {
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

// ParseSwap1inch is a log parse operation binding the contract event 0xf4b5069130fb31d9604c0acfcb3c2f355140fb6f6395d7f12b88a93e3e563bcf.
//
// Solidity: event Swap1inch(address indexed sender, address indexed recipient, address tokenIn, address tokenOut, int256 amountIn, int256 amountOut, bytes16 quoteId)
func (_NativeRouter *NativeRouterFilterer) ParseSwap1inch(log types.Log) (*NativeRouterSwap1inch, error) {
	event := new(NativeRouterSwap1inch)
	if err := _NativeRouter.contract.UnpackLog(event, "Swap1inch", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeRouterSwapCalculationsIterator is returned from FilterSwapCalculations and is used to iterate over the raw logs and unpacked data for SwapCalculations events raised by the NativeRouter contract.
type NativeRouterSwapCalculationsIterator struct {
	Event *NativeRouterSwapCalculations // Event containing the contract specifics and raw log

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
func (it *NativeRouterSwapCalculationsIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeRouterSwapCalculations)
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
		it.Event = new(NativeRouterSwapCalculations)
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
func (it *NativeRouterSwapCalculationsIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeRouterSwapCalculationsIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeRouterSwapCalculations represents a SwapCalculations event raised by the NativeRouter contract.
type NativeRouterSwapCalculations struct {
	AmountIn  *big.Int
	Recipient common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterSwapCalculations is a free log retrieval operation binding the contract event 0x598150b82ea875d58e1d8f33db4ac9f8c9d57a83bda9a42d63a50ad741296df2.
//
// Solidity: event SwapCalculations(uint256 amountIn, address recipient)
func (_NativeRouter *NativeRouterFilterer) FilterSwapCalculations(opts *bind.FilterOpts) (*NativeRouterSwapCalculationsIterator, error) {

	logs, sub, err := _NativeRouter.contract.FilterLogs(opts, "SwapCalculations")
	if err != nil {
		return nil, err
	}
	return &NativeRouterSwapCalculationsIterator{contract: _NativeRouter.contract, event: "SwapCalculations", logs: logs, sub: sub}, nil
}

// WatchSwapCalculations is a free log subscription operation binding the contract event 0x598150b82ea875d58e1d8f33db4ac9f8c9d57a83bda9a42d63a50ad741296df2.
//
// Solidity: event SwapCalculations(uint256 amountIn, address recipient)
func (_NativeRouter *NativeRouterFilterer) WatchSwapCalculations(opts *bind.WatchOpts, sink chan<- *NativeRouterSwapCalculations) (event.Subscription, error) {

	logs, sub, err := _NativeRouter.contract.WatchLogs(opts, "SwapCalculations")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeRouterSwapCalculations)
				if err := _NativeRouter.contract.UnpackLog(event, "SwapCalculations", log); err != nil {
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

// ParseSwapCalculations is a log parse operation binding the contract event 0x598150b82ea875d58e1d8f33db4ac9f8c9d57a83bda9a42d63a50ad741296df2.
//
// Solidity: event SwapCalculations(uint256 amountIn, address recipient)
func (_NativeRouter *NativeRouterFilterer) ParseSwapCalculations(log types.Log) (*NativeRouterSwapCalculations, error) {
	event := new(NativeRouterSwapCalculations)
	if err := _NativeRouter.contract.UnpackLog(event, "SwapCalculations", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeRouterSwapPancakeIterator is returned from FilterSwapPancake and is used to iterate over the raw logs and unpacked data for SwapPancake events raised by the NativeRouter contract.
type NativeRouterSwapPancakeIterator struct {
	Event *NativeRouterSwapPancake // Event containing the contract specifics and raw log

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
func (it *NativeRouterSwapPancakeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeRouterSwapPancake)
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
		it.Event = new(NativeRouterSwapPancake)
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
func (it *NativeRouterSwapPancakeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeRouterSwapPancakeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeRouterSwapPancake represents a SwapPancake event raised by the NativeRouter contract.
type NativeRouterSwapPancake struct {
	Sender    common.Address
	Recipient common.Address
	TokenIn   common.Address
	TokenOut  common.Address
	AmountIn  *big.Int
	AmountOut *big.Int
	QuoteId   [16]byte
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterSwapPancake is a free log retrieval operation binding the contract event 0x2b2be1da2dbf0191baa47978bcb309c97970d85891aed15f6d97169e0c933055.
//
// Solidity: event SwapPancake(address indexed sender, address indexed recipient, address tokenIn, address tokenOut, int256 amountIn, int256 amountOut, bytes16 quoteId)
func (_NativeRouter *NativeRouterFilterer) FilterSwapPancake(opts *bind.FilterOpts, sender []common.Address, recipient []common.Address) (*NativeRouterSwapPancakeIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _NativeRouter.contract.FilterLogs(opts, "SwapPancake", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return &NativeRouterSwapPancakeIterator{contract: _NativeRouter.contract, event: "SwapPancake", logs: logs, sub: sub}, nil
}

// WatchSwapPancake is a free log subscription operation binding the contract event 0x2b2be1da2dbf0191baa47978bcb309c97970d85891aed15f6d97169e0c933055.
//
// Solidity: event SwapPancake(address indexed sender, address indexed recipient, address tokenIn, address tokenOut, int256 amountIn, int256 amountOut, bytes16 quoteId)
func (_NativeRouter *NativeRouterFilterer) WatchSwapPancake(opts *bind.WatchOpts, sink chan<- *NativeRouterSwapPancake, sender []common.Address, recipient []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _NativeRouter.contract.WatchLogs(opts, "SwapPancake", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeRouterSwapPancake)
				if err := _NativeRouter.contract.UnpackLog(event, "SwapPancake", log); err != nil {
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

// ParseSwapPancake is a log parse operation binding the contract event 0x2b2be1da2dbf0191baa47978bcb309c97970d85891aed15f6d97169e0c933055.
//
// Solidity: event SwapPancake(address indexed sender, address indexed recipient, address tokenIn, address tokenOut, int256 amountIn, int256 amountOut, bytes16 quoteId)
func (_NativeRouter *NativeRouterFilterer) ParseSwapPancake(log types.Log) (*NativeRouterSwapPancake, error) {
	event := new(NativeRouterSwapPancake)
	if err := _NativeRouter.contract.UnpackLog(event, "SwapPancake", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeRouterSwapUniswapV3Iterator is returned from FilterSwapUniswapV3 and is used to iterate over the raw logs and unpacked data for SwapUniswapV3 events raised by the NativeRouter contract.
type NativeRouterSwapUniswapV3Iterator struct {
	Event *NativeRouterSwapUniswapV3 // Event containing the contract specifics and raw log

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
func (it *NativeRouterSwapUniswapV3Iterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeRouterSwapUniswapV3)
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
		it.Event = new(NativeRouterSwapUniswapV3)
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
func (it *NativeRouterSwapUniswapV3Iterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeRouterSwapUniswapV3Iterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeRouterSwapUniswapV3 represents a SwapUniswapV3 event raised by the NativeRouter contract.
type NativeRouterSwapUniswapV3 struct {
	Sender    common.Address
	Recipient common.Address
	TokenIn   common.Address
	TokenOut  common.Address
	AmountIn  *big.Int
	AmountOut *big.Int
	QuoteId   [16]byte
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterSwapUniswapV3 is a free log retrieval operation binding the contract event 0x146a44aa20c37b7a1db8cbb095060f41a4be69b3fbbfbcabc7a563d23e1520fd.
//
// Solidity: event SwapUniswapV3(address indexed sender, address indexed recipient, address tokenIn, address tokenOut, int256 amountIn, int256 amountOut, bytes16 quoteId)
func (_NativeRouter *NativeRouterFilterer) FilterSwapUniswapV3(opts *bind.FilterOpts, sender []common.Address, recipient []common.Address) (*NativeRouterSwapUniswapV3Iterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _NativeRouter.contract.FilterLogs(opts, "SwapUniswapV3", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return &NativeRouterSwapUniswapV3Iterator{contract: _NativeRouter.contract, event: "SwapUniswapV3", logs: logs, sub: sub}, nil
}

// WatchSwapUniswapV3 is a free log subscription operation binding the contract event 0x146a44aa20c37b7a1db8cbb095060f41a4be69b3fbbfbcabc7a563d23e1520fd.
//
// Solidity: event SwapUniswapV3(address indexed sender, address indexed recipient, address tokenIn, address tokenOut, int256 amountIn, int256 amountOut, bytes16 quoteId)
func (_NativeRouter *NativeRouterFilterer) WatchSwapUniswapV3(opts *bind.WatchOpts, sink chan<- *NativeRouterSwapUniswapV3, sender []common.Address, recipient []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _NativeRouter.contract.WatchLogs(opts, "SwapUniswapV3", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeRouterSwapUniswapV3)
				if err := _NativeRouter.contract.UnpackLog(event, "SwapUniswapV3", log); err != nil {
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

// ParseSwapUniswapV3 is a log parse operation binding the contract event 0x146a44aa20c37b7a1db8cbb095060f41a4be69b3fbbfbcabc7a563d23e1520fd.
//
// Solidity: event SwapUniswapV3(address indexed sender, address indexed recipient, address tokenIn, address tokenOut, int256 amountIn, int256 amountOut, bytes16 quoteId)
func (_NativeRouter *NativeRouterFilterer) ParseSwapUniswapV3(log types.Log) (*NativeRouterSwapUniswapV3, error) {
	event := new(NativeRouterSwapUniswapV3)
	if err := _NativeRouter.contract.UnpackLog(event, "SwapUniswapV3", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeRouterUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the NativeRouter contract.
type NativeRouterUnpausedIterator struct {
	Event *NativeRouterUnpaused // Event containing the contract specifics and raw log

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
func (it *NativeRouterUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeRouterUnpaused)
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
		it.Event = new(NativeRouterUnpaused)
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
func (it *NativeRouterUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeRouterUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeRouterUnpaused represents a Unpaused event raised by the NativeRouter contract.
type NativeRouterUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_NativeRouter *NativeRouterFilterer) FilterUnpaused(opts *bind.FilterOpts) (*NativeRouterUnpausedIterator, error) {

	logs, sub, err := _NativeRouter.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &NativeRouterUnpausedIterator{contract: _NativeRouter.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_NativeRouter *NativeRouterFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *NativeRouterUnpaused) (event.Subscription, error) {

	logs, sub, err := _NativeRouter.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeRouterUnpaused)
				if err := _NativeRouter.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_NativeRouter *NativeRouterFilterer) ParseUnpaused(log types.Log) (*NativeRouterUnpaused, error) {
	event := new(NativeRouterUnpaused)
	if err := _NativeRouter.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeRouterUpgradedIterator is returned from FilterUpgraded and is used to iterate over the raw logs and unpacked data for Upgraded events raised by the NativeRouter contract.
type NativeRouterUpgradedIterator struct {
	Event *NativeRouterUpgraded // Event containing the contract specifics and raw log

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
func (it *NativeRouterUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeRouterUpgraded)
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
		it.Event = new(NativeRouterUpgraded)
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
func (it *NativeRouterUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeRouterUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeRouterUpgraded represents a Upgraded event raised by the NativeRouter contract.
type NativeRouterUpgraded struct {
	Implementation common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpgraded is a free log retrieval operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_NativeRouter *NativeRouterFilterer) FilterUpgraded(opts *bind.FilterOpts, implementation []common.Address) (*NativeRouterUpgradedIterator, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _NativeRouter.contract.FilterLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return &NativeRouterUpgradedIterator{contract: _NativeRouter.contract, event: "Upgraded", logs: logs, sub: sub}, nil
}

// WatchUpgraded is a free log subscription operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_NativeRouter *NativeRouterFilterer) WatchUpgraded(opts *bind.WatchOpts, sink chan<- *NativeRouterUpgraded, implementation []common.Address) (event.Subscription, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _NativeRouter.contract.WatchLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeRouterUpgraded)
				if err := _NativeRouter.contract.UnpackLog(event, "Upgraded", log); err != nil {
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

// ParseUpgraded is a log parse operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_NativeRouter *NativeRouterFilterer) ParseUpgraded(log types.Log) (*NativeRouterUpgraded, error) {
	event := new(NativeRouterUpgraded)
	if err := _NativeRouter.contract.UnpackLog(event, "Upgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeRouterWidgetFeeTransferIterator is returned from FilterWidgetFeeTransfer and is used to iterate over the raw logs and unpacked data for WidgetFeeTransfer events raised by the NativeRouter contract.
type NativeRouterWidgetFeeTransferIterator struct {
	Event *NativeRouterWidgetFeeTransfer // Event containing the contract specifics and raw log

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
func (it *NativeRouterWidgetFeeTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeRouterWidgetFeeTransfer)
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
		it.Event = new(NativeRouterWidgetFeeTransfer)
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
func (it *NativeRouterWidgetFeeTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeRouterWidgetFeeTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeRouterWidgetFeeTransfer represents a WidgetFeeTransfer event raised by the NativeRouter contract.
type NativeRouterWidgetFeeTransfer struct {
	WidgetFeeRecipient common.Address
	WidgetFeeRate      *big.Int
	WidgetFeeAmount    *big.Int
	WidgetFeeToken     common.Address
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterWidgetFeeTransfer is a free log retrieval operation binding the contract event 0x55be346d3a3628b5060716bacd516632c5a911ce5835123ea18a84ea0ff3ea93.
//
// Solidity: event WidgetFeeTransfer(address widgetFeeRecipient, uint256 widgetFeeRate, uint256 widgetFeeAmount, address widgetFeeToken)
func (_NativeRouter *NativeRouterFilterer) FilterWidgetFeeTransfer(opts *bind.FilterOpts) (*NativeRouterWidgetFeeTransferIterator, error) {

	logs, sub, err := _NativeRouter.contract.FilterLogs(opts, "WidgetFeeTransfer")
	if err != nil {
		return nil, err
	}
	return &NativeRouterWidgetFeeTransferIterator{contract: _NativeRouter.contract, event: "WidgetFeeTransfer", logs: logs, sub: sub}, nil
}

// WatchWidgetFeeTransfer is a free log subscription operation binding the contract event 0x55be346d3a3628b5060716bacd516632c5a911ce5835123ea18a84ea0ff3ea93.
//
// Solidity: event WidgetFeeTransfer(address widgetFeeRecipient, uint256 widgetFeeRate, uint256 widgetFeeAmount, address widgetFeeToken)
func (_NativeRouter *NativeRouterFilterer) WatchWidgetFeeTransfer(opts *bind.WatchOpts, sink chan<- *NativeRouterWidgetFeeTransfer) (event.Subscription, error) {

	logs, sub, err := _NativeRouter.contract.WatchLogs(opts, "WidgetFeeTransfer")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeRouterWidgetFeeTransfer)
				if err := _NativeRouter.contract.UnpackLog(event, "WidgetFeeTransfer", log); err != nil {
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

// ParseWidgetFeeTransfer is a log parse operation binding the contract event 0x55be346d3a3628b5060716bacd516632c5a911ce5835123ea18a84ea0ff3ea93.
//
// Solidity: event WidgetFeeTransfer(address widgetFeeRecipient, uint256 widgetFeeRate, uint256 widgetFeeAmount, address widgetFeeToken)
func (_NativeRouter *NativeRouterFilterer) ParseWidgetFeeTransfer(log types.Log) (*NativeRouterWidgetFeeTransfer, error) {
	event := new(NativeRouterWidgetFeeTransfer)
	if err := _NativeRouter.contract.UnpackLog(event, "WidgetFeeTransfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
