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

// IQuoteRFQTQuote is an auto generated low-level Go binding around an user-defined struct.
type IQuoteRFQTQuote struct {
	Pool                 common.Address
	Signer               common.Address
	Recipient            common.Address
	SellerToken          common.Address
	BuyerToken           common.Address
	SellerTokenAmount    *big.Int
	BuyerTokenAmount     *big.Int
	DeadlineTimestamp    *big.Int
	Nonce                *big.Int
	QuoteId              [16]byte
	MultiHop             bool
	Signature            []byte
	WidgetFee            IQuoteWidgetFee
	WidgetFeeSignature   []byte
	ExternalSwapCalldata []byte
	AmountOutMinimum     *big.Int
}

// IQuoteRFQTQuoteV2 is an auto generated low-level Go binding around an user-defined struct.
type IQuoteRFQTQuoteV2 struct {
	Pool                      common.Address
	Signer                    common.Address
	Recipient                 common.Address
	SellerToken               common.Address
	BuyerToken                common.Address
	SellerTokenAmount         *big.Int
	BuyerTokenAmount          *big.Int
	AmountOutMinimum          *big.Int
	DeadlineTimestamp         *big.Int
	Nonce                     *big.Int
	ConfidenceExtractedValueT *big.Int
	ConfidenceExtractedValueN *big.Int
	ConfidenceExtractedValueE *big.Int
	ConfidenceExtractedValueM *big.Int
	QuoteId                   [16]byte
	MultiHop                  bool
	Signature                 []byte
	WidgetFee                 IQuoteWidgetFee
	WidgetFeeSignature        []byte
}

// IQuoteWidgetFee is an auto generated low-level Go binding around an user-defined struct.
type IQuoteWidgetFee struct {
	FeeRecipient common.Address
	FeeRate      *big.Int
}

// NativeV2RouterMetaData contains all meta data concerning the NativeV2Router contract.
var NativeV2RouterMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_vault\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_WETH9\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_signer\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"ArraysLengthMismatch\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"},{\"internalType\":\"bytes4\",\"name\":\"selector\",\"type\":\"bytes4\"}],\"name\":\"ExternalCallFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientWETH9\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidNativePool\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidShortString\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSignature\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidWidgetFeeRate\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMinimum\",\"type\":\"uint256\"}],\"name\":\"NotEnoughAmountOut\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotEnoughTokenReceived\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyWETH9\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OrderExpired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"QuoteExpired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardReentrantCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"str\",\"type\":\"string\"}],\"name\":\"StringTooLong\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UnexpectedMsgValue\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAmount\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"EIP712DomainChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"externalRouter\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"amountIn\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"amountOut\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"bytes16\",\"name\":\"quoteId\",\"type\":\"bytes16\"}],\"name\":\"ExternalSwapExecuted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"isActive\",\"type\":\"bool\"}],\"name\":\"NativePoolUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"RefundERC20\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"RefundETH\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"isSigner\",\"type\":\"bool\"}],\"name\":\"SignerUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"UnwrapWETH9\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"router\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"isWhitelisted\",\"type\":\"bool\"}],\"name\":\"WhitelistRouterSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"widgetFeeRecipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"widgetFeeRate\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"widgetFeeAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"widgetFeeToken\",\"type\":\"address\"}],\"name\":\"WidgetFeeTransfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"WidgetFeesWithdrawn\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"WETH9\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"eip712Domain\",\"outputs\":[{\"internalType\":\"bytes1\",\"name\":\"fields\",\"type\":\"bytes1\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"version\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"verifyingContract\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"extensions\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"isNativePools\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"bytes[]\",\"name\":\"data\",\"type\":\"bytes[]\"}],\"name\":\"multicall\",\"outputs\":[{\"internalType\":\"bytes[]\",\"name\":\"\",\"type\":\"bytes[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes[]\",\"name\":\"data\",\"type\":\"bytes[]\"}],\"name\":\"multicall\",\"outputs\":[{\"internalType\":\"bytes[]\",\"name\":\"results\",\"type\":\"bytes[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"refundERC20\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"refundETH\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"isActive\",\"type\":\"bool\"}],\"name\":\"setNativePool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"isSigner\",\"type\":\"bool\"}],\"name\":\"setSigner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"routers\",\"type\":\"address[]\"},{\"internalType\":\"bool[]\",\"name\":\"values\",\"type\":\"bool[]\"}],\"name\":\"setWhitelistRouter\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"signers\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"sellerToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"buyerToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"sellerTokenAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"buyerTokenAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadlineTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"bytes16\",\"name\":\"quoteId\",\"type\":\"bytes16\"},{\"internalType\":\"bool\",\"name\":\"multiHop\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"feeRecipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"feeRate\",\"type\":\"uint256\"}],\"internalType\":\"structIQuote.WidgetFee\",\"name\":\"widgetFee\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"widgetFeeSignature\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"externalSwapCalldata\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMinimum\",\"type\":\"uint256\"}],\"internalType\":\"structIQuote.RFQTQuote\",\"name\":\"quote\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"actualSellerAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"actualMinOutputAmount\",\"type\":\"uint256\"}],\"name\":\"tradeRFQT\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"sellerToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"buyerToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"sellerTokenAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"buyerTokenAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMinimum\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadlineTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"confidenceExtractedValueT\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"confidenceExtractedValueN\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"confidenceExtractedValueE\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"confidenceExtractedValueM\",\"type\":\"uint256\"},{\"internalType\":\"bytes16\",\"name\":\"quoteId\",\"type\":\"bytes16\"},{\"internalType\":\"bool\",\"name\":\"multiHop\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"feeRecipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"feeRate\",\"type\":\"uint256\"}],\"internalType\":\"structIQuote.WidgetFee\",\"name\":\"widgetFee\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"widgetFeeSignature\",\"type\":\"bytes\"}],\"internalType\":\"structIQuote.RFQTQuoteV2\",\"name\":\"quote\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"actualSellerAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"actualMinOutputAmount\",\"type\":\"uint256\"}],\"name\":\"tradeRFQT\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"}],\"name\":\"unwrapWETH9\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vault\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"whitelistRouter\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// NativeV2RouterABI is the input ABI used to generate the binding from.
// Deprecated: Use NativeV2RouterMetaData.ABI instead.
var NativeV2RouterABI = NativeV2RouterMetaData.ABI

// NativeV2Router is an auto generated Go binding around an Ethereum contract.
type NativeV2Router struct {
	NativeV2RouterCaller     // Read-only binding to the contract
	NativeV2RouterTransactor // Write-only binding to the contract
	NativeV2RouterFilterer   // Log filterer for contract events
}

// NativeV2RouterCaller is an auto generated read-only Go binding around an Ethereum contract.
type NativeV2RouterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NativeV2RouterTransactor is an auto generated write-only Go binding around an Ethereum contract.
type NativeV2RouterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NativeV2RouterFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type NativeV2RouterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NativeV2RouterSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type NativeV2RouterSession struct {
	Contract     *NativeV2Router   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// NativeV2RouterCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type NativeV2RouterCallerSession struct {
	Contract *NativeV2RouterCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// NativeV2RouterTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type NativeV2RouterTransactorSession struct {
	Contract     *NativeV2RouterTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// NativeV2RouterRaw is an auto generated low-level Go binding around an Ethereum contract.
type NativeV2RouterRaw struct {
	Contract *NativeV2Router // Generic contract binding to access the raw methods on
}

// NativeV2RouterCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type NativeV2RouterCallerRaw struct {
	Contract *NativeV2RouterCaller // Generic read-only contract binding to access the raw methods on
}

// NativeV2RouterTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type NativeV2RouterTransactorRaw struct {
	Contract *NativeV2RouterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewNativeV2Router creates a new instance of NativeV2Router, bound to a specific deployed contract.
func NewNativeV2Router(address common.Address, backend bind.ContractBackend) (*NativeV2Router, error) {
	contract, err := bindNativeV2Router(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &NativeV2Router{NativeV2RouterCaller: NativeV2RouterCaller{contract: contract}, NativeV2RouterTransactor: NativeV2RouterTransactor{contract: contract}, NativeV2RouterFilterer: NativeV2RouterFilterer{contract: contract}}, nil
}

// NewNativeV2RouterCaller creates a new read-only instance of NativeV2Router, bound to a specific deployed contract.
func NewNativeV2RouterCaller(address common.Address, caller bind.ContractCaller) (*NativeV2RouterCaller, error) {
	contract, err := bindNativeV2Router(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &NativeV2RouterCaller{contract: contract}, nil
}

// NewNativeV2RouterTransactor creates a new write-only instance of NativeV2Router, bound to a specific deployed contract.
func NewNativeV2RouterTransactor(address common.Address, transactor bind.ContractTransactor) (*NativeV2RouterTransactor, error) {
	contract, err := bindNativeV2Router(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &NativeV2RouterTransactor{contract: contract}, nil
}

// NewNativeV2RouterFilterer creates a new log filterer instance of NativeV2Router, bound to a specific deployed contract.
func NewNativeV2RouterFilterer(address common.Address, filterer bind.ContractFilterer) (*NativeV2RouterFilterer, error) {
	contract, err := bindNativeV2Router(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &NativeV2RouterFilterer{contract: contract}, nil
}

// bindNativeV2Router binds a generic wrapper to an already deployed contract.
func bindNativeV2Router(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := NativeV2RouterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_NativeV2Router *NativeV2RouterRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _NativeV2Router.Contract.NativeV2RouterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_NativeV2Router *NativeV2RouterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NativeV2Router.Contract.NativeV2RouterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_NativeV2Router *NativeV2RouterRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _NativeV2Router.Contract.NativeV2RouterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_NativeV2Router *NativeV2RouterCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _NativeV2Router.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_NativeV2Router *NativeV2RouterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NativeV2Router.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_NativeV2Router *NativeV2RouterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _NativeV2Router.Contract.contract.Transact(opts, method, params...)
}

// WETH9 is a free data retrieval call binding the contract method 0x4aa4a4fc.
//
// Solidity: function WETH9() view returns(address)
func (_NativeV2Router *NativeV2RouterCaller) WETH9(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NativeV2Router.contract.Call(opts, &out, "WETH9")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WETH9 is a free data retrieval call binding the contract method 0x4aa4a4fc.
//
// Solidity: function WETH9() view returns(address)
func (_NativeV2Router *NativeV2RouterSession) WETH9() (common.Address, error) {
	return _NativeV2Router.Contract.WETH9(&_NativeV2Router.CallOpts)
}

// WETH9 is a free data retrieval call binding the contract method 0x4aa4a4fc.
//
// Solidity: function WETH9() view returns(address)
func (_NativeV2Router *NativeV2RouterCallerSession) WETH9() (common.Address, error) {
	return _NativeV2Router.Contract.WETH9(&_NativeV2Router.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_NativeV2Router *NativeV2RouterCaller) Eip712Domain(opts *bind.CallOpts) (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	var out []interface{}
	err := _NativeV2Router.contract.Call(opts, &out, "eip712Domain")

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
func (_NativeV2Router *NativeV2RouterSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _NativeV2Router.Contract.Eip712Domain(&_NativeV2Router.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_NativeV2Router *NativeV2RouterCallerSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _NativeV2Router.Contract.Eip712Domain(&_NativeV2Router.CallOpts)
}

// IsNativePools is a free data retrieval call binding the contract method 0x14eaf7f4.
//
// Solidity: function isNativePools(address ) view returns(bool)
func (_NativeV2Router *NativeV2RouterCaller) IsNativePools(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _NativeV2Router.contract.Call(opts, &out, "isNativePools", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsNativePools is a free data retrieval call binding the contract method 0x14eaf7f4.
//
// Solidity: function isNativePools(address ) view returns(bool)
func (_NativeV2Router *NativeV2RouterSession) IsNativePools(arg0 common.Address) (bool, error) {
	return _NativeV2Router.Contract.IsNativePools(&_NativeV2Router.CallOpts, arg0)
}

// IsNativePools is a free data retrieval call binding the contract method 0x14eaf7f4.
//
// Solidity: function isNativePools(address ) view returns(bool)
func (_NativeV2Router *NativeV2RouterCallerSession) IsNativePools(arg0 common.Address) (bool, error) {
	return _NativeV2Router.Contract.IsNativePools(&_NativeV2Router.CallOpts, arg0)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_NativeV2Router *NativeV2RouterCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NativeV2Router.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_NativeV2Router *NativeV2RouterSession) Owner() (common.Address, error) {
	return _NativeV2Router.Contract.Owner(&_NativeV2Router.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_NativeV2Router *NativeV2RouterCallerSession) Owner() (common.Address, error) {
	return _NativeV2Router.Contract.Owner(&_NativeV2Router.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_NativeV2Router *NativeV2RouterCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _NativeV2Router.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_NativeV2Router *NativeV2RouterSession) Paused() (bool, error) {
	return _NativeV2Router.Contract.Paused(&_NativeV2Router.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_NativeV2Router *NativeV2RouterCallerSession) Paused() (bool, error) {
	return _NativeV2Router.Contract.Paused(&_NativeV2Router.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_NativeV2Router *NativeV2RouterCaller) PendingOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NativeV2Router.contract.Call(opts, &out, "pendingOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_NativeV2Router *NativeV2RouterSession) PendingOwner() (common.Address, error) {
	return _NativeV2Router.Contract.PendingOwner(&_NativeV2Router.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_NativeV2Router *NativeV2RouterCallerSession) PendingOwner() (common.Address, error) {
	return _NativeV2Router.Contract.PendingOwner(&_NativeV2Router.CallOpts)
}

// Signers is a free data retrieval call binding the contract method 0x736c0d5b.
//
// Solidity: function signers(address ) view returns(bool)
func (_NativeV2Router *NativeV2RouterCaller) Signers(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _NativeV2Router.contract.Call(opts, &out, "signers", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Signers is a free data retrieval call binding the contract method 0x736c0d5b.
//
// Solidity: function signers(address ) view returns(bool)
func (_NativeV2Router *NativeV2RouterSession) Signers(arg0 common.Address) (bool, error) {
	return _NativeV2Router.Contract.Signers(&_NativeV2Router.CallOpts, arg0)
}

// Signers is a free data retrieval call binding the contract method 0x736c0d5b.
//
// Solidity: function signers(address ) view returns(bool)
func (_NativeV2Router *NativeV2RouterCallerSession) Signers(arg0 common.Address) (bool, error) {
	return _NativeV2Router.Contract.Signers(&_NativeV2Router.CallOpts, arg0)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_NativeV2Router *NativeV2RouterCaller) Vault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NativeV2Router.contract.Call(opts, &out, "vault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_NativeV2Router *NativeV2RouterSession) Vault() (common.Address, error) {
	return _NativeV2Router.Contract.Vault(&_NativeV2Router.CallOpts)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_NativeV2Router *NativeV2RouterCallerSession) Vault() (common.Address, error) {
	return _NativeV2Router.Contract.Vault(&_NativeV2Router.CallOpts)
}

// WhitelistRouter is a free data retrieval call binding the contract method 0xdb2c656b.
//
// Solidity: function whitelistRouter(address ) view returns(bool)
func (_NativeV2Router *NativeV2RouterCaller) WhitelistRouter(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _NativeV2Router.contract.Call(opts, &out, "whitelistRouter", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// WhitelistRouter is a free data retrieval call binding the contract method 0xdb2c656b.
//
// Solidity: function whitelistRouter(address ) view returns(bool)
func (_NativeV2Router *NativeV2RouterSession) WhitelistRouter(arg0 common.Address) (bool, error) {
	return _NativeV2Router.Contract.WhitelistRouter(&_NativeV2Router.CallOpts, arg0)
}

// WhitelistRouter is a free data retrieval call binding the contract method 0xdb2c656b.
//
// Solidity: function whitelistRouter(address ) view returns(bool)
func (_NativeV2Router *NativeV2RouterCallerSession) WhitelistRouter(arg0 common.Address) (bool, error) {
	return _NativeV2Router.Contract.WhitelistRouter(&_NativeV2Router.CallOpts, arg0)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_NativeV2Router *NativeV2RouterTransactor) AcceptOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NativeV2Router.contract.Transact(opts, "acceptOwnership")
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_NativeV2Router *NativeV2RouterSession) AcceptOwnership() (*types.Transaction, error) {
	return _NativeV2Router.Contract.AcceptOwnership(&_NativeV2Router.TransactOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_NativeV2Router *NativeV2RouterTransactorSession) AcceptOwnership() (*types.Transaction, error) {
	return _NativeV2Router.Contract.AcceptOwnership(&_NativeV2Router.TransactOpts)
}

// Multicall is a paid mutator transaction binding the contract method 0x5ae401dc.
//
// Solidity: function multicall(uint256 deadline, bytes[] data) payable returns(bytes[])
func (_NativeV2Router *NativeV2RouterTransactor) Multicall(opts *bind.TransactOpts, deadline *big.Int, data [][]byte) (*types.Transaction, error) {
	return _NativeV2Router.contract.Transact(opts, "multicall", deadline, data)
}

// Multicall is a paid mutator transaction binding the contract method 0x5ae401dc.
//
// Solidity: function multicall(uint256 deadline, bytes[] data) payable returns(bytes[])
func (_NativeV2Router *NativeV2RouterSession) Multicall(deadline *big.Int, data [][]byte) (*types.Transaction, error) {
	return _NativeV2Router.Contract.Multicall(&_NativeV2Router.TransactOpts, deadline, data)
}

// Multicall is a paid mutator transaction binding the contract method 0x5ae401dc.
//
// Solidity: function multicall(uint256 deadline, bytes[] data) payable returns(bytes[])
func (_NativeV2Router *NativeV2RouterTransactorSession) Multicall(deadline *big.Int, data [][]byte) (*types.Transaction, error) {
	return _NativeV2Router.Contract.Multicall(&_NativeV2Router.TransactOpts, deadline, data)
}

// Multicall0 is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) payable returns(bytes[] results)
func (_NativeV2Router *NativeV2RouterTransactor) Multicall0(opts *bind.TransactOpts, data [][]byte) (*types.Transaction, error) {
	return _NativeV2Router.contract.Transact(opts, "multicall0", data)
}

// Multicall0 is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) payable returns(bytes[] results)
func (_NativeV2Router *NativeV2RouterSession) Multicall0(data [][]byte) (*types.Transaction, error) {
	return _NativeV2Router.Contract.Multicall0(&_NativeV2Router.TransactOpts, data)
}

// Multicall0 is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) payable returns(bytes[] results)
func (_NativeV2Router *NativeV2RouterTransactorSession) Multicall0(data [][]byte) (*types.Transaction, error) {
	return _NativeV2Router.Contract.Multicall0(&_NativeV2Router.TransactOpts, data)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_NativeV2Router *NativeV2RouterTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NativeV2Router.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_NativeV2Router *NativeV2RouterSession) Pause() (*types.Transaction, error) {
	return _NativeV2Router.Contract.Pause(&_NativeV2Router.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_NativeV2Router *NativeV2RouterTransactorSession) Pause() (*types.Transaction, error) {
	return _NativeV2Router.Contract.Pause(&_NativeV2Router.TransactOpts)
}

// RefundERC20 is a paid mutator transaction binding the contract method 0x48c44712.
//
// Solidity: function refundERC20(address token, address recipient, uint256 amount) payable returns()
func (_NativeV2Router *NativeV2RouterTransactor) RefundERC20(opts *bind.TransactOpts, token common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _NativeV2Router.contract.Transact(opts, "refundERC20", token, recipient, amount)
}

// RefundERC20 is a paid mutator transaction binding the contract method 0x48c44712.
//
// Solidity: function refundERC20(address token, address recipient, uint256 amount) payable returns()
func (_NativeV2Router *NativeV2RouterSession) RefundERC20(token common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _NativeV2Router.Contract.RefundERC20(&_NativeV2Router.TransactOpts, token, recipient, amount)
}

// RefundERC20 is a paid mutator transaction binding the contract method 0x48c44712.
//
// Solidity: function refundERC20(address token, address recipient, uint256 amount) payable returns()
func (_NativeV2Router *NativeV2RouterTransactorSession) RefundERC20(token common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _NativeV2Router.Contract.RefundERC20(&_NativeV2Router.TransactOpts, token, recipient, amount)
}

// RefundETH is a paid mutator transaction binding the contract method 0x4bd22766.
//
// Solidity: function refundETH(address recipient, uint256 amount) payable returns()
func (_NativeV2Router *NativeV2RouterTransactor) RefundETH(opts *bind.TransactOpts, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _NativeV2Router.contract.Transact(opts, "refundETH", recipient, amount)
}

// RefundETH is a paid mutator transaction binding the contract method 0x4bd22766.
//
// Solidity: function refundETH(address recipient, uint256 amount) payable returns()
func (_NativeV2Router *NativeV2RouterSession) RefundETH(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _NativeV2Router.Contract.RefundETH(&_NativeV2Router.TransactOpts, recipient, amount)
}

// RefundETH is a paid mutator transaction binding the contract method 0x4bd22766.
//
// Solidity: function refundETH(address recipient, uint256 amount) payable returns()
func (_NativeV2Router *NativeV2RouterTransactorSession) RefundETH(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _NativeV2Router.Contract.RefundETH(&_NativeV2Router.TransactOpts, recipient, amount)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_NativeV2Router *NativeV2RouterTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NativeV2Router.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_NativeV2Router *NativeV2RouterSession) RenounceOwnership() (*types.Transaction, error) {
	return _NativeV2Router.Contract.RenounceOwnership(&_NativeV2Router.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_NativeV2Router *NativeV2RouterTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _NativeV2Router.Contract.RenounceOwnership(&_NativeV2Router.TransactOpts)
}

// SetNativePool is a paid mutator transaction binding the contract method 0x49927653.
//
// Solidity: function setNativePool(address pool, bool isActive) returns()
func (_NativeV2Router *NativeV2RouterTransactor) SetNativePool(opts *bind.TransactOpts, pool common.Address, isActive bool) (*types.Transaction, error) {
	return _NativeV2Router.contract.Transact(opts, "setNativePool", pool, isActive)
}

// SetNativePool is a paid mutator transaction binding the contract method 0x49927653.
//
// Solidity: function setNativePool(address pool, bool isActive) returns()
func (_NativeV2Router *NativeV2RouterSession) SetNativePool(pool common.Address, isActive bool) (*types.Transaction, error) {
	return _NativeV2Router.Contract.SetNativePool(&_NativeV2Router.TransactOpts, pool, isActive)
}

// SetNativePool is a paid mutator transaction binding the contract method 0x49927653.
//
// Solidity: function setNativePool(address pool, bool isActive) returns()
func (_NativeV2Router *NativeV2RouterTransactorSession) SetNativePool(pool common.Address, isActive bool) (*types.Transaction, error) {
	return _NativeV2Router.Contract.SetNativePool(&_NativeV2Router.TransactOpts, pool, isActive)
}

// SetSigner is a paid mutator transaction binding the contract method 0x31cb6105.
//
// Solidity: function setSigner(address signer, bool isSigner) returns()
func (_NativeV2Router *NativeV2RouterTransactor) SetSigner(opts *bind.TransactOpts, signer common.Address, isSigner bool) (*types.Transaction, error) {
	return _NativeV2Router.contract.Transact(opts, "setSigner", signer, isSigner)
}

// SetSigner is a paid mutator transaction binding the contract method 0x31cb6105.
//
// Solidity: function setSigner(address signer, bool isSigner) returns()
func (_NativeV2Router *NativeV2RouterSession) SetSigner(signer common.Address, isSigner bool) (*types.Transaction, error) {
	return _NativeV2Router.Contract.SetSigner(&_NativeV2Router.TransactOpts, signer, isSigner)
}

// SetSigner is a paid mutator transaction binding the contract method 0x31cb6105.
//
// Solidity: function setSigner(address signer, bool isSigner) returns()
func (_NativeV2Router *NativeV2RouterTransactorSession) SetSigner(signer common.Address, isSigner bool) (*types.Transaction, error) {
	return _NativeV2Router.Contract.SetSigner(&_NativeV2Router.TransactOpts, signer, isSigner)
}

// SetWhitelistRouter is a paid mutator transaction binding the contract method 0x832eb648.
//
// Solidity: function setWhitelistRouter(address[] routers, bool[] values) returns()
func (_NativeV2Router *NativeV2RouterTransactor) SetWhitelistRouter(opts *bind.TransactOpts, routers []common.Address, values []bool) (*types.Transaction, error) {
	return _NativeV2Router.contract.Transact(opts, "setWhitelistRouter", routers, values)
}

// SetWhitelistRouter is a paid mutator transaction binding the contract method 0x832eb648.
//
// Solidity: function setWhitelistRouter(address[] routers, bool[] values) returns()
func (_NativeV2Router *NativeV2RouterSession) SetWhitelistRouter(routers []common.Address, values []bool) (*types.Transaction, error) {
	return _NativeV2Router.Contract.SetWhitelistRouter(&_NativeV2Router.TransactOpts, routers, values)
}

// SetWhitelistRouter is a paid mutator transaction binding the contract method 0x832eb648.
//
// Solidity: function setWhitelistRouter(address[] routers, bool[] values) returns()
func (_NativeV2Router *NativeV2RouterTransactorSession) SetWhitelistRouter(routers []common.Address, values []bool) (*types.Transaction, error) {
	return _NativeV2Router.Contract.SetWhitelistRouter(&_NativeV2Router.TransactOpts, routers, values)
}

// TradeRFQT is a paid mutator transaction binding the contract method 0xaf706539.
//
// Solidity: function tradeRFQT((address,address,address,address,address,uint256,uint256,uint256,uint256,bytes16,bool,bytes,(address,uint256),bytes,bytes,uint256) quote, uint256 actualSellerAmount, uint256 actualMinOutputAmount) payable returns()
func (_NativeV2Router *NativeV2RouterTransactor) TradeRFQT(opts *bind.TransactOpts, quote IQuoteRFQTQuote, actualSellerAmount *big.Int, actualMinOutputAmount *big.Int) (*types.Transaction, error) {
	return _NativeV2Router.contract.Transact(opts, "tradeRFQT", quote, actualSellerAmount, actualMinOutputAmount)
}

// TradeRFQT is a paid mutator transaction binding the contract method 0xaf706539.
//
// Solidity: function tradeRFQT((address,address,address,address,address,uint256,uint256,uint256,uint256,bytes16,bool,bytes,(address,uint256),bytes,bytes,uint256) quote, uint256 actualSellerAmount, uint256 actualMinOutputAmount) payable returns()
func (_NativeV2Router *NativeV2RouterSession) TradeRFQT(quote IQuoteRFQTQuote, actualSellerAmount *big.Int, actualMinOutputAmount *big.Int) (*types.Transaction, error) {
	return _NativeV2Router.Contract.TradeRFQT(&_NativeV2Router.TransactOpts, quote, actualSellerAmount, actualMinOutputAmount)
}

// TradeRFQT is a paid mutator transaction binding the contract method 0xaf706539.
//
// Solidity: function tradeRFQT((address,address,address,address,address,uint256,uint256,uint256,uint256,bytes16,bool,bytes,(address,uint256),bytes,bytes,uint256) quote, uint256 actualSellerAmount, uint256 actualMinOutputAmount) payable returns()
func (_NativeV2Router *NativeV2RouterTransactorSession) TradeRFQT(quote IQuoteRFQTQuote, actualSellerAmount *big.Int, actualMinOutputAmount *big.Int) (*types.Transaction, error) {
	return _NativeV2Router.Contract.TradeRFQT(&_NativeV2Router.TransactOpts, quote, actualSellerAmount, actualMinOutputAmount)
}

// TradeRFQT0 is a paid mutator transaction binding the contract method 0x0947c2d9.
//
// Solidity: function tradeRFQT((address,address,address,address,address,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,bytes16,bool,bytes,(address,uint256),bytes) quote, uint256 actualSellerAmount, uint256 actualMinOutputAmount) payable returns()
func (_NativeV2Router *NativeV2RouterTransactor) TradeRFQT0(opts *bind.TransactOpts, quote IQuoteRFQTQuoteV2, actualSellerAmount *big.Int, actualMinOutputAmount *big.Int) (*types.Transaction, error) {
	return _NativeV2Router.contract.Transact(opts, "tradeRFQT0", quote, actualSellerAmount, actualMinOutputAmount)
}

// TradeRFQT0 is a paid mutator transaction binding the contract method 0x0947c2d9.
//
// Solidity: function tradeRFQT((address,address,address,address,address,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,bytes16,bool,bytes,(address,uint256),bytes) quote, uint256 actualSellerAmount, uint256 actualMinOutputAmount) payable returns()
func (_NativeV2Router *NativeV2RouterSession) TradeRFQT0(quote IQuoteRFQTQuoteV2, actualSellerAmount *big.Int, actualMinOutputAmount *big.Int) (*types.Transaction, error) {
	return _NativeV2Router.Contract.TradeRFQT0(&_NativeV2Router.TransactOpts, quote, actualSellerAmount, actualMinOutputAmount)
}

// TradeRFQT0 is a paid mutator transaction binding the contract method 0x0947c2d9.
//
// Solidity: function tradeRFQT((address,address,address,address,address,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,bytes16,bool,bytes,(address,uint256),bytes) quote, uint256 actualSellerAmount, uint256 actualMinOutputAmount) payable returns()
func (_NativeV2Router *NativeV2RouterTransactorSession) TradeRFQT0(quote IQuoteRFQTQuoteV2, actualSellerAmount *big.Int, actualMinOutputAmount *big.Int) (*types.Transaction, error) {
	return _NativeV2Router.Contract.TradeRFQT0(&_NativeV2Router.TransactOpts, quote, actualSellerAmount, actualMinOutputAmount)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_NativeV2Router *NativeV2RouterTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _NativeV2Router.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_NativeV2Router *NativeV2RouterSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _NativeV2Router.Contract.TransferOwnership(&_NativeV2Router.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_NativeV2Router *NativeV2RouterTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _NativeV2Router.Contract.TransferOwnership(&_NativeV2Router.TransactOpts, newOwner)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_NativeV2Router *NativeV2RouterTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NativeV2Router.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_NativeV2Router *NativeV2RouterSession) Unpause() (*types.Transaction, error) {
	return _NativeV2Router.Contract.Unpause(&_NativeV2Router.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_NativeV2Router *NativeV2RouterTransactorSession) Unpause() (*types.Transaction, error) {
	return _NativeV2Router.Contract.Unpause(&_NativeV2Router.TransactOpts)
}

// UnwrapWETH9 is a paid mutator transaction binding the contract method 0xa1b75446.
//
// Solidity: function unwrapWETH9(address recipient) payable returns()
func (_NativeV2Router *NativeV2RouterTransactor) UnwrapWETH9(opts *bind.TransactOpts, recipient common.Address) (*types.Transaction, error) {
	return _NativeV2Router.contract.Transact(opts, "unwrapWETH9", recipient)
}

// UnwrapWETH9 is a paid mutator transaction binding the contract method 0xa1b75446.
//
// Solidity: function unwrapWETH9(address recipient) payable returns()
func (_NativeV2Router *NativeV2RouterSession) UnwrapWETH9(recipient common.Address) (*types.Transaction, error) {
	return _NativeV2Router.Contract.UnwrapWETH9(&_NativeV2Router.TransactOpts, recipient)
}

// UnwrapWETH9 is a paid mutator transaction binding the contract method 0xa1b75446.
//
// Solidity: function unwrapWETH9(address recipient) payable returns()
func (_NativeV2Router *NativeV2RouterTransactorSession) UnwrapWETH9(recipient common.Address) (*types.Transaction, error) {
	return _NativeV2Router.Contract.UnwrapWETH9(&_NativeV2Router.TransactOpts, recipient)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_NativeV2Router *NativeV2RouterTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NativeV2Router.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_NativeV2Router *NativeV2RouterSession) Receive() (*types.Transaction, error) {
	return _NativeV2Router.Contract.Receive(&_NativeV2Router.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_NativeV2Router *NativeV2RouterTransactorSession) Receive() (*types.Transaction, error) {
	return _NativeV2Router.Contract.Receive(&_NativeV2Router.TransactOpts)
}

// NativeV2RouterEIP712DomainChangedIterator is returned from FilterEIP712DomainChanged and is used to iterate over the raw logs and unpacked data for EIP712DomainChanged events raised by the NativeV2Router contract.
type NativeV2RouterEIP712DomainChangedIterator struct {
	Event *NativeV2RouterEIP712DomainChanged // Event containing the contract specifics and raw log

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
func (it *NativeV2RouterEIP712DomainChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeV2RouterEIP712DomainChanged)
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
		it.Event = new(NativeV2RouterEIP712DomainChanged)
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
func (it *NativeV2RouterEIP712DomainChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeV2RouterEIP712DomainChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeV2RouterEIP712DomainChanged represents a EIP712DomainChanged event raised by the NativeV2Router contract.
type NativeV2RouterEIP712DomainChanged struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterEIP712DomainChanged is a free log retrieval operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_NativeV2Router *NativeV2RouterFilterer) FilterEIP712DomainChanged(opts *bind.FilterOpts) (*NativeV2RouterEIP712DomainChangedIterator, error) {

	logs, sub, err := _NativeV2Router.contract.FilterLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return &NativeV2RouterEIP712DomainChangedIterator{contract: _NativeV2Router.contract, event: "EIP712DomainChanged", logs: logs, sub: sub}, nil
}

// WatchEIP712DomainChanged is a free log subscription operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_NativeV2Router *NativeV2RouterFilterer) WatchEIP712DomainChanged(opts *bind.WatchOpts, sink chan<- *NativeV2RouterEIP712DomainChanged) (event.Subscription, error) {

	logs, sub, err := _NativeV2Router.contract.WatchLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeV2RouterEIP712DomainChanged)
				if err := _NativeV2Router.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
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
func (_NativeV2Router *NativeV2RouterFilterer) ParseEIP712DomainChanged(log types.Log) (*NativeV2RouterEIP712DomainChanged, error) {
	event := new(NativeV2RouterEIP712DomainChanged)
	if err := _NativeV2Router.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeV2RouterExternalSwapExecutedIterator is returned from FilterExternalSwapExecuted and is used to iterate over the raw logs and unpacked data for ExternalSwapExecuted events raised by the NativeV2Router contract.
type NativeV2RouterExternalSwapExecutedIterator struct {
	Event *NativeV2RouterExternalSwapExecuted // Event containing the contract specifics and raw log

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
func (it *NativeV2RouterExternalSwapExecutedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeV2RouterExternalSwapExecuted)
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
		it.Event = new(NativeV2RouterExternalSwapExecuted)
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
func (it *NativeV2RouterExternalSwapExecutedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeV2RouterExternalSwapExecutedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeV2RouterExternalSwapExecuted represents a ExternalSwapExecuted event raised by the NativeV2Router contract.
type NativeV2RouterExternalSwapExecuted struct {
	ExternalRouter common.Address
	Sender         common.Address
	TokenIn        common.Address
	TokenOut       common.Address
	AmountIn       *big.Int
	AmountOut      *big.Int
	QuoteId        [16]byte
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterExternalSwapExecuted is a free log retrieval operation binding the contract event 0x679a8e79c31ffa245861a334d96f7e721a18c6768899314967d6f0819322eb85.
//
// Solidity: event ExternalSwapExecuted(address externalRouter, address sender, address tokenIn, address tokenOut, int256 amountIn, int256 amountOut, bytes16 quoteId)
func (_NativeV2Router *NativeV2RouterFilterer) FilterExternalSwapExecuted(opts *bind.FilterOpts) (*NativeV2RouterExternalSwapExecutedIterator, error) {

	logs, sub, err := _NativeV2Router.contract.FilterLogs(opts, "ExternalSwapExecuted")
	if err != nil {
		return nil, err
	}
	return &NativeV2RouterExternalSwapExecutedIterator{contract: _NativeV2Router.contract, event: "ExternalSwapExecuted", logs: logs, sub: sub}, nil
}

// WatchExternalSwapExecuted is a free log subscription operation binding the contract event 0x679a8e79c31ffa245861a334d96f7e721a18c6768899314967d6f0819322eb85.
//
// Solidity: event ExternalSwapExecuted(address externalRouter, address sender, address tokenIn, address tokenOut, int256 amountIn, int256 amountOut, bytes16 quoteId)
func (_NativeV2Router *NativeV2RouterFilterer) WatchExternalSwapExecuted(opts *bind.WatchOpts, sink chan<- *NativeV2RouterExternalSwapExecuted) (event.Subscription, error) {

	logs, sub, err := _NativeV2Router.contract.WatchLogs(opts, "ExternalSwapExecuted")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeV2RouterExternalSwapExecuted)
				if err := _NativeV2Router.contract.UnpackLog(event, "ExternalSwapExecuted", log); err != nil {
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

// ParseExternalSwapExecuted is a log parse operation binding the contract event 0x679a8e79c31ffa245861a334d96f7e721a18c6768899314967d6f0819322eb85.
//
// Solidity: event ExternalSwapExecuted(address externalRouter, address sender, address tokenIn, address tokenOut, int256 amountIn, int256 amountOut, bytes16 quoteId)
func (_NativeV2Router *NativeV2RouterFilterer) ParseExternalSwapExecuted(log types.Log) (*NativeV2RouterExternalSwapExecuted, error) {
	event := new(NativeV2RouterExternalSwapExecuted)
	if err := _NativeV2Router.contract.UnpackLog(event, "ExternalSwapExecuted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeV2RouterNativePoolUpdatedIterator is returned from FilterNativePoolUpdated and is used to iterate over the raw logs and unpacked data for NativePoolUpdated events raised by the NativeV2Router contract.
type NativeV2RouterNativePoolUpdatedIterator struct {
	Event *NativeV2RouterNativePoolUpdated // Event containing the contract specifics and raw log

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
func (it *NativeV2RouterNativePoolUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeV2RouterNativePoolUpdated)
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
		it.Event = new(NativeV2RouterNativePoolUpdated)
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
func (it *NativeV2RouterNativePoolUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeV2RouterNativePoolUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeV2RouterNativePoolUpdated represents a NativePoolUpdated event raised by the NativeV2Router contract.
type NativeV2RouterNativePoolUpdated struct {
	Pool     common.Address
	IsActive bool
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterNativePoolUpdated is a free log retrieval operation binding the contract event 0xfaf49cc693ce3c0463a5ee92d3dd6d6b1ee310fe10c4ccd1e345431f9b62f1cd.
//
// Solidity: event NativePoolUpdated(address indexed pool, bool isActive)
func (_NativeV2Router *NativeV2RouterFilterer) FilterNativePoolUpdated(opts *bind.FilterOpts, pool []common.Address) (*NativeV2RouterNativePoolUpdatedIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _NativeV2Router.contract.FilterLogs(opts, "NativePoolUpdated", poolRule)
	if err != nil {
		return nil, err
	}
	return &NativeV2RouterNativePoolUpdatedIterator{contract: _NativeV2Router.contract, event: "NativePoolUpdated", logs: logs, sub: sub}, nil
}

// WatchNativePoolUpdated is a free log subscription operation binding the contract event 0xfaf49cc693ce3c0463a5ee92d3dd6d6b1ee310fe10c4ccd1e345431f9b62f1cd.
//
// Solidity: event NativePoolUpdated(address indexed pool, bool isActive)
func (_NativeV2Router *NativeV2RouterFilterer) WatchNativePoolUpdated(opts *bind.WatchOpts, sink chan<- *NativeV2RouterNativePoolUpdated, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _NativeV2Router.contract.WatchLogs(opts, "NativePoolUpdated", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeV2RouterNativePoolUpdated)
				if err := _NativeV2Router.contract.UnpackLog(event, "NativePoolUpdated", log); err != nil {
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

// ParseNativePoolUpdated is a log parse operation binding the contract event 0xfaf49cc693ce3c0463a5ee92d3dd6d6b1ee310fe10c4ccd1e345431f9b62f1cd.
//
// Solidity: event NativePoolUpdated(address indexed pool, bool isActive)
func (_NativeV2Router *NativeV2RouterFilterer) ParseNativePoolUpdated(log types.Log) (*NativeV2RouterNativePoolUpdated, error) {
	event := new(NativeV2RouterNativePoolUpdated)
	if err := _NativeV2Router.contract.UnpackLog(event, "NativePoolUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeV2RouterOwnershipTransferStartedIterator is returned from FilterOwnershipTransferStarted and is used to iterate over the raw logs and unpacked data for OwnershipTransferStarted events raised by the NativeV2Router contract.
type NativeV2RouterOwnershipTransferStartedIterator struct {
	Event *NativeV2RouterOwnershipTransferStarted // Event containing the contract specifics and raw log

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
func (it *NativeV2RouterOwnershipTransferStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeV2RouterOwnershipTransferStarted)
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
		it.Event = new(NativeV2RouterOwnershipTransferStarted)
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
func (it *NativeV2RouterOwnershipTransferStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeV2RouterOwnershipTransferStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeV2RouterOwnershipTransferStarted represents a OwnershipTransferStarted event raised by the NativeV2Router contract.
type NativeV2RouterOwnershipTransferStarted struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferStarted is a free log retrieval operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_NativeV2Router *NativeV2RouterFilterer) FilterOwnershipTransferStarted(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*NativeV2RouterOwnershipTransferStartedIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _NativeV2Router.contract.FilterLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &NativeV2RouterOwnershipTransferStartedIterator{contract: _NativeV2Router.contract, event: "OwnershipTransferStarted", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferStarted is a free log subscription operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_NativeV2Router *NativeV2RouterFilterer) WatchOwnershipTransferStarted(opts *bind.WatchOpts, sink chan<- *NativeV2RouterOwnershipTransferStarted, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _NativeV2Router.contract.WatchLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeV2RouterOwnershipTransferStarted)
				if err := _NativeV2Router.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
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

// ParseOwnershipTransferStarted is a log parse operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_NativeV2Router *NativeV2RouterFilterer) ParseOwnershipTransferStarted(log types.Log) (*NativeV2RouterOwnershipTransferStarted, error) {
	event := new(NativeV2RouterOwnershipTransferStarted)
	if err := _NativeV2Router.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeV2RouterOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the NativeV2Router contract.
type NativeV2RouterOwnershipTransferredIterator struct {
	Event *NativeV2RouterOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *NativeV2RouterOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeV2RouterOwnershipTransferred)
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
		it.Event = new(NativeV2RouterOwnershipTransferred)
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
func (it *NativeV2RouterOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeV2RouterOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeV2RouterOwnershipTransferred represents a OwnershipTransferred event raised by the NativeV2Router contract.
type NativeV2RouterOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_NativeV2Router *NativeV2RouterFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*NativeV2RouterOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _NativeV2Router.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &NativeV2RouterOwnershipTransferredIterator{contract: _NativeV2Router.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_NativeV2Router *NativeV2RouterFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *NativeV2RouterOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _NativeV2Router.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeV2RouterOwnershipTransferred)
				if err := _NativeV2Router.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_NativeV2Router *NativeV2RouterFilterer) ParseOwnershipTransferred(log types.Log) (*NativeV2RouterOwnershipTransferred, error) {
	event := new(NativeV2RouterOwnershipTransferred)
	if err := _NativeV2Router.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeV2RouterPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the NativeV2Router contract.
type NativeV2RouterPausedIterator struct {
	Event *NativeV2RouterPaused // Event containing the contract specifics and raw log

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
func (it *NativeV2RouterPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeV2RouterPaused)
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
		it.Event = new(NativeV2RouterPaused)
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
func (it *NativeV2RouterPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeV2RouterPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeV2RouterPaused represents a Paused event raised by the NativeV2Router contract.
type NativeV2RouterPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_NativeV2Router *NativeV2RouterFilterer) FilterPaused(opts *bind.FilterOpts) (*NativeV2RouterPausedIterator, error) {

	logs, sub, err := _NativeV2Router.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &NativeV2RouterPausedIterator{contract: _NativeV2Router.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_NativeV2Router *NativeV2RouterFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *NativeV2RouterPaused) (event.Subscription, error) {

	logs, sub, err := _NativeV2Router.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeV2RouterPaused)
				if err := _NativeV2Router.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_NativeV2Router *NativeV2RouterFilterer) ParsePaused(log types.Log) (*NativeV2RouterPaused, error) {
	event := new(NativeV2RouterPaused)
	if err := _NativeV2Router.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeV2RouterRefundERC20Iterator is returned from FilterRefundERC20 and is used to iterate over the raw logs and unpacked data for RefundERC20 events raised by the NativeV2Router contract.
type NativeV2RouterRefundERC20Iterator struct {
	Event *NativeV2RouterRefundERC20 // Event containing the contract specifics and raw log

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
func (it *NativeV2RouterRefundERC20Iterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeV2RouterRefundERC20)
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
		it.Event = new(NativeV2RouterRefundERC20)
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
func (it *NativeV2RouterRefundERC20Iterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeV2RouterRefundERC20Iterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeV2RouterRefundERC20 represents a RefundERC20 event raised by the NativeV2Router contract.
type NativeV2RouterRefundERC20 struct {
	Token     common.Address
	Recipient common.Address
	Amount    *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterRefundERC20 is a free log retrieval operation binding the contract event 0xdbdf8eb487847e4c0f22847f5dac07f2d3690f96f581a6ae4b102769917645a8.
//
// Solidity: event RefundERC20(address token, address recipient, uint256 amount)
func (_NativeV2Router *NativeV2RouterFilterer) FilterRefundERC20(opts *bind.FilterOpts) (*NativeV2RouterRefundERC20Iterator, error) {

	logs, sub, err := _NativeV2Router.contract.FilterLogs(opts, "RefundERC20")
	if err != nil {
		return nil, err
	}
	return &NativeV2RouterRefundERC20Iterator{contract: _NativeV2Router.contract, event: "RefundERC20", logs: logs, sub: sub}, nil
}

// WatchRefundERC20 is a free log subscription operation binding the contract event 0xdbdf8eb487847e4c0f22847f5dac07f2d3690f96f581a6ae4b102769917645a8.
//
// Solidity: event RefundERC20(address token, address recipient, uint256 amount)
func (_NativeV2Router *NativeV2RouterFilterer) WatchRefundERC20(opts *bind.WatchOpts, sink chan<- *NativeV2RouterRefundERC20) (event.Subscription, error) {

	logs, sub, err := _NativeV2Router.contract.WatchLogs(opts, "RefundERC20")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeV2RouterRefundERC20)
				if err := _NativeV2Router.contract.UnpackLog(event, "RefundERC20", log); err != nil {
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

// ParseRefundERC20 is a log parse operation binding the contract event 0xdbdf8eb487847e4c0f22847f5dac07f2d3690f96f581a6ae4b102769917645a8.
//
// Solidity: event RefundERC20(address token, address recipient, uint256 amount)
func (_NativeV2Router *NativeV2RouterFilterer) ParseRefundERC20(log types.Log) (*NativeV2RouterRefundERC20, error) {
	event := new(NativeV2RouterRefundERC20)
	if err := _NativeV2Router.contract.UnpackLog(event, "RefundERC20", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeV2RouterRefundETHIterator is returned from FilterRefundETH and is used to iterate over the raw logs and unpacked data for RefundETH events raised by the NativeV2Router contract.
type NativeV2RouterRefundETHIterator struct {
	Event *NativeV2RouterRefundETH // Event containing the contract specifics and raw log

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
func (it *NativeV2RouterRefundETHIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeV2RouterRefundETH)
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
		it.Event = new(NativeV2RouterRefundETH)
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
func (it *NativeV2RouterRefundETHIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeV2RouterRefundETHIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeV2RouterRefundETH represents a RefundETH event raised by the NativeV2Router contract.
type NativeV2RouterRefundETH struct {
	Recipient common.Address
	Amount    *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterRefundETH is a free log retrieval operation binding the contract event 0x289360176646a5f99cb4b6300628426dca46b723f40db3c04449d6ed1745a0e7.
//
// Solidity: event RefundETH(address recipient, uint256 amount)
func (_NativeV2Router *NativeV2RouterFilterer) FilterRefundETH(opts *bind.FilterOpts) (*NativeV2RouterRefundETHIterator, error) {

	logs, sub, err := _NativeV2Router.contract.FilterLogs(opts, "RefundETH")
	if err != nil {
		return nil, err
	}
	return &NativeV2RouterRefundETHIterator{contract: _NativeV2Router.contract, event: "RefundETH", logs: logs, sub: sub}, nil
}

// WatchRefundETH is a free log subscription operation binding the contract event 0x289360176646a5f99cb4b6300628426dca46b723f40db3c04449d6ed1745a0e7.
//
// Solidity: event RefundETH(address recipient, uint256 amount)
func (_NativeV2Router *NativeV2RouterFilterer) WatchRefundETH(opts *bind.WatchOpts, sink chan<- *NativeV2RouterRefundETH) (event.Subscription, error) {

	logs, sub, err := _NativeV2Router.contract.WatchLogs(opts, "RefundETH")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeV2RouterRefundETH)
				if err := _NativeV2Router.contract.UnpackLog(event, "RefundETH", log); err != nil {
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

// ParseRefundETH is a log parse operation binding the contract event 0x289360176646a5f99cb4b6300628426dca46b723f40db3c04449d6ed1745a0e7.
//
// Solidity: event RefundETH(address recipient, uint256 amount)
func (_NativeV2Router *NativeV2RouterFilterer) ParseRefundETH(log types.Log) (*NativeV2RouterRefundETH, error) {
	event := new(NativeV2RouterRefundETH)
	if err := _NativeV2Router.contract.UnpackLog(event, "RefundETH", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeV2RouterSignerUpdatedIterator is returned from FilterSignerUpdated and is used to iterate over the raw logs and unpacked data for SignerUpdated events raised by the NativeV2Router contract.
type NativeV2RouterSignerUpdatedIterator struct {
	Event *NativeV2RouterSignerUpdated // Event containing the contract specifics and raw log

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
func (it *NativeV2RouterSignerUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeV2RouterSignerUpdated)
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
		it.Event = new(NativeV2RouterSignerUpdated)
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
func (it *NativeV2RouterSignerUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeV2RouterSignerUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeV2RouterSignerUpdated represents a SignerUpdated event raised by the NativeV2Router contract.
type NativeV2RouterSignerUpdated struct {
	Signer   common.Address
	IsSigner bool
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSignerUpdated is a free log retrieval operation binding the contract event 0xfcaa24b1276bfa7dbf77797c0a984b9df924acbeaabd48cd2f1b0eca379b78fa.
//
// Solidity: event SignerUpdated(address signer, bool isSigner)
func (_NativeV2Router *NativeV2RouterFilterer) FilterSignerUpdated(opts *bind.FilterOpts) (*NativeV2RouterSignerUpdatedIterator, error) {

	logs, sub, err := _NativeV2Router.contract.FilterLogs(opts, "SignerUpdated")
	if err != nil {
		return nil, err
	}
	return &NativeV2RouterSignerUpdatedIterator{contract: _NativeV2Router.contract, event: "SignerUpdated", logs: logs, sub: sub}, nil
}

// WatchSignerUpdated is a free log subscription operation binding the contract event 0xfcaa24b1276bfa7dbf77797c0a984b9df924acbeaabd48cd2f1b0eca379b78fa.
//
// Solidity: event SignerUpdated(address signer, bool isSigner)
func (_NativeV2Router *NativeV2RouterFilterer) WatchSignerUpdated(opts *bind.WatchOpts, sink chan<- *NativeV2RouterSignerUpdated) (event.Subscription, error) {

	logs, sub, err := _NativeV2Router.contract.WatchLogs(opts, "SignerUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeV2RouterSignerUpdated)
				if err := _NativeV2Router.contract.UnpackLog(event, "SignerUpdated", log); err != nil {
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

// ParseSignerUpdated is a log parse operation binding the contract event 0xfcaa24b1276bfa7dbf77797c0a984b9df924acbeaabd48cd2f1b0eca379b78fa.
//
// Solidity: event SignerUpdated(address signer, bool isSigner)
func (_NativeV2Router *NativeV2RouterFilterer) ParseSignerUpdated(log types.Log) (*NativeV2RouterSignerUpdated, error) {
	event := new(NativeV2RouterSignerUpdated)
	if err := _NativeV2Router.contract.UnpackLog(event, "SignerUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeV2RouterUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the NativeV2Router contract.
type NativeV2RouterUnpausedIterator struct {
	Event *NativeV2RouterUnpaused // Event containing the contract specifics and raw log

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
func (it *NativeV2RouterUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeV2RouterUnpaused)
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
		it.Event = new(NativeV2RouterUnpaused)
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
func (it *NativeV2RouterUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeV2RouterUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeV2RouterUnpaused represents a Unpaused event raised by the NativeV2Router contract.
type NativeV2RouterUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_NativeV2Router *NativeV2RouterFilterer) FilterUnpaused(opts *bind.FilterOpts) (*NativeV2RouterUnpausedIterator, error) {

	logs, sub, err := _NativeV2Router.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &NativeV2RouterUnpausedIterator{contract: _NativeV2Router.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_NativeV2Router *NativeV2RouterFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *NativeV2RouterUnpaused) (event.Subscription, error) {

	logs, sub, err := _NativeV2Router.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeV2RouterUnpaused)
				if err := _NativeV2Router.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_NativeV2Router *NativeV2RouterFilterer) ParseUnpaused(log types.Log) (*NativeV2RouterUnpaused, error) {
	event := new(NativeV2RouterUnpaused)
	if err := _NativeV2Router.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeV2RouterUnwrapWETH9Iterator is returned from FilterUnwrapWETH9 and is used to iterate over the raw logs and unpacked data for UnwrapWETH9 events raised by the NativeV2Router contract.
type NativeV2RouterUnwrapWETH9Iterator struct {
	Event *NativeV2RouterUnwrapWETH9 // Event containing the contract specifics and raw log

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
func (it *NativeV2RouterUnwrapWETH9Iterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeV2RouterUnwrapWETH9)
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
		it.Event = new(NativeV2RouterUnwrapWETH9)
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
func (it *NativeV2RouterUnwrapWETH9Iterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeV2RouterUnwrapWETH9Iterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeV2RouterUnwrapWETH9 represents a UnwrapWETH9 event raised by the NativeV2Router contract.
type NativeV2RouterUnwrapWETH9 struct {
	Recipient common.Address
	Amount    *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterUnwrapWETH9 is a free log retrieval operation binding the contract event 0x788ab6452512428d16fe809d92c0dd69b99bc3db368437d73455c5e371638dcf.
//
// Solidity: event UnwrapWETH9(address indexed recipient, uint256 amount)
func (_NativeV2Router *NativeV2RouterFilterer) FilterUnwrapWETH9(opts *bind.FilterOpts, recipient []common.Address) (*NativeV2RouterUnwrapWETH9Iterator, error) {

	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _NativeV2Router.contract.FilterLogs(opts, "UnwrapWETH9", recipientRule)
	if err != nil {
		return nil, err
	}
	return &NativeV2RouterUnwrapWETH9Iterator{contract: _NativeV2Router.contract, event: "UnwrapWETH9", logs: logs, sub: sub}, nil
}

// WatchUnwrapWETH9 is a free log subscription operation binding the contract event 0x788ab6452512428d16fe809d92c0dd69b99bc3db368437d73455c5e371638dcf.
//
// Solidity: event UnwrapWETH9(address indexed recipient, uint256 amount)
func (_NativeV2Router *NativeV2RouterFilterer) WatchUnwrapWETH9(opts *bind.WatchOpts, sink chan<- *NativeV2RouterUnwrapWETH9, recipient []common.Address) (event.Subscription, error) {

	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _NativeV2Router.contract.WatchLogs(opts, "UnwrapWETH9", recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeV2RouterUnwrapWETH9)
				if err := _NativeV2Router.contract.UnpackLog(event, "UnwrapWETH9", log); err != nil {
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

// ParseUnwrapWETH9 is a log parse operation binding the contract event 0x788ab6452512428d16fe809d92c0dd69b99bc3db368437d73455c5e371638dcf.
//
// Solidity: event UnwrapWETH9(address indexed recipient, uint256 amount)
func (_NativeV2Router *NativeV2RouterFilterer) ParseUnwrapWETH9(log types.Log) (*NativeV2RouterUnwrapWETH9, error) {
	event := new(NativeV2RouterUnwrapWETH9)
	if err := _NativeV2Router.contract.UnpackLog(event, "UnwrapWETH9", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeV2RouterWhitelistRouterSetIterator is returned from FilterWhitelistRouterSet and is used to iterate over the raw logs and unpacked data for WhitelistRouterSet events raised by the NativeV2Router contract.
type NativeV2RouterWhitelistRouterSetIterator struct {
	Event *NativeV2RouterWhitelistRouterSet // Event containing the contract specifics and raw log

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
func (it *NativeV2RouterWhitelistRouterSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeV2RouterWhitelistRouterSet)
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
		it.Event = new(NativeV2RouterWhitelistRouterSet)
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
func (it *NativeV2RouterWhitelistRouterSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeV2RouterWhitelistRouterSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeV2RouterWhitelistRouterSet represents a WhitelistRouterSet event raised by the NativeV2Router contract.
type NativeV2RouterWhitelistRouterSet struct {
	Router        common.Address
	IsWhitelisted bool
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterWhitelistRouterSet is a free log retrieval operation binding the contract event 0x79add9381c7fcbebf829640f96bb6b401fd1455920a01d072260989d8675b7ca.
//
// Solidity: event WhitelistRouterSet(address indexed router, bool isWhitelisted)
func (_NativeV2Router *NativeV2RouterFilterer) FilterWhitelistRouterSet(opts *bind.FilterOpts, router []common.Address) (*NativeV2RouterWhitelistRouterSetIterator, error) {

	var routerRule []interface{}
	for _, routerItem := range router {
		routerRule = append(routerRule, routerItem)
	}

	logs, sub, err := _NativeV2Router.contract.FilterLogs(opts, "WhitelistRouterSet", routerRule)
	if err != nil {
		return nil, err
	}
	return &NativeV2RouterWhitelistRouterSetIterator{contract: _NativeV2Router.contract, event: "WhitelistRouterSet", logs: logs, sub: sub}, nil
}

// WatchWhitelistRouterSet is a free log subscription operation binding the contract event 0x79add9381c7fcbebf829640f96bb6b401fd1455920a01d072260989d8675b7ca.
//
// Solidity: event WhitelistRouterSet(address indexed router, bool isWhitelisted)
func (_NativeV2Router *NativeV2RouterFilterer) WatchWhitelistRouterSet(opts *bind.WatchOpts, sink chan<- *NativeV2RouterWhitelistRouterSet, router []common.Address) (event.Subscription, error) {

	var routerRule []interface{}
	for _, routerItem := range router {
		routerRule = append(routerRule, routerItem)
	}

	logs, sub, err := _NativeV2Router.contract.WatchLogs(opts, "WhitelistRouterSet", routerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeV2RouterWhitelistRouterSet)
				if err := _NativeV2Router.contract.UnpackLog(event, "WhitelistRouterSet", log); err != nil {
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

// ParseWhitelistRouterSet is a log parse operation binding the contract event 0x79add9381c7fcbebf829640f96bb6b401fd1455920a01d072260989d8675b7ca.
//
// Solidity: event WhitelistRouterSet(address indexed router, bool isWhitelisted)
func (_NativeV2Router *NativeV2RouterFilterer) ParseWhitelistRouterSet(log types.Log) (*NativeV2RouterWhitelistRouterSet, error) {
	event := new(NativeV2RouterWhitelistRouterSet)
	if err := _NativeV2Router.contract.UnpackLog(event, "WhitelistRouterSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeV2RouterWidgetFeeTransferIterator is returned from FilterWidgetFeeTransfer and is used to iterate over the raw logs and unpacked data for WidgetFeeTransfer events raised by the NativeV2Router contract.
type NativeV2RouterWidgetFeeTransferIterator struct {
	Event *NativeV2RouterWidgetFeeTransfer // Event containing the contract specifics and raw log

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
func (it *NativeV2RouterWidgetFeeTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeV2RouterWidgetFeeTransfer)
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
		it.Event = new(NativeV2RouterWidgetFeeTransfer)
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
func (it *NativeV2RouterWidgetFeeTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeV2RouterWidgetFeeTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeV2RouterWidgetFeeTransfer represents a WidgetFeeTransfer event raised by the NativeV2Router contract.
type NativeV2RouterWidgetFeeTransfer struct {
	WidgetFeeRecipient common.Address
	WidgetFeeRate      *big.Int
	WidgetFeeAmount    *big.Int
	WidgetFeeToken     common.Address
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterWidgetFeeTransfer is a free log retrieval operation binding the contract event 0x55be346d3a3628b5060716bacd516632c5a911ce5835123ea18a84ea0ff3ea93.
//
// Solidity: event WidgetFeeTransfer(address widgetFeeRecipient, uint256 widgetFeeRate, uint256 widgetFeeAmount, address widgetFeeToken)
func (_NativeV2Router *NativeV2RouterFilterer) FilterWidgetFeeTransfer(opts *bind.FilterOpts) (*NativeV2RouterWidgetFeeTransferIterator, error) {

	logs, sub, err := _NativeV2Router.contract.FilterLogs(opts, "WidgetFeeTransfer")
	if err != nil {
		return nil, err
	}
	return &NativeV2RouterWidgetFeeTransferIterator{contract: _NativeV2Router.contract, event: "WidgetFeeTransfer", logs: logs, sub: sub}, nil
}

// WatchWidgetFeeTransfer is a free log subscription operation binding the contract event 0x55be346d3a3628b5060716bacd516632c5a911ce5835123ea18a84ea0ff3ea93.
//
// Solidity: event WidgetFeeTransfer(address widgetFeeRecipient, uint256 widgetFeeRate, uint256 widgetFeeAmount, address widgetFeeToken)
func (_NativeV2Router *NativeV2RouterFilterer) WatchWidgetFeeTransfer(opts *bind.WatchOpts, sink chan<- *NativeV2RouterWidgetFeeTransfer) (event.Subscription, error) {

	logs, sub, err := _NativeV2Router.contract.WatchLogs(opts, "WidgetFeeTransfer")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeV2RouterWidgetFeeTransfer)
				if err := _NativeV2Router.contract.UnpackLog(event, "WidgetFeeTransfer", log); err != nil {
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
func (_NativeV2Router *NativeV2RouterFilterer) ParseWidgetFeeTransfer(log types.Log) (*NativeV2RouterWidgetFeeTransfer, error) {
	event := new(NativeV2RouterWidgetFeeTransfer)
	if err := _NativeV2Router.contract.UnpackLog(event, "WidgetFeeTransfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NativeV2RouterWidgetFeesWithdrawnIterator is returned from FilterWidgetFeesWithdrawn and is used to iterate over the raw logs and unpacked data for WidgetFeesWithdrawn events raised by the NativeV2Router contract.
type NativeV2RouterWidgetFeesWithdrawnIterator struct {
	Event *NativeV2RouterWidgetFeesWithdrawn // Event containing the contract specifics and raw log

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
func (it *NativeV2RouterWidgetFeesWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NativeV2RouterWidgetFeesWithdrawn)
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
		it.Event = new(NativeV2RouterWidgetFeesWithdrawn)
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
func (it *NativeV2RouterWidgetFeesWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NativeV2RouterWidgetFeesWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NativeV2RouterWidgetFeesWithdrawn represents a WidgetFeesWithdrawn event raised by the NativeV2Router contract.
type NativeV2RouterWidgetFeesWithdrawn struct {
	Recipient common.Address
	Token     common.Address
	Amount    *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterWidgetFeesWithdrawn is a free log retrieval operation binding the contract event 0x3f868e6a0c049500ae95d9a479af9e0553e48d1d587d814489a0361c936900cc.
//
// Solidity: event WidgetFeesWithdrawn(address indexed recipient, address token, uint256 amount)
func (_NativeV2Router *NativeV2RouterFilterer) FilterWidgetFeesWithdrawn(opts *bind.FilterOpts, recipient []common.Address) (*NativeV2RouterWidgetFeesWithdrawnIterator, error) {

	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _NativeV2Router.contract.FilterLogs(opts, "WidgetFeesWithdrawn", recipientRule)
	if err != nil {
		return nil, err
	}
	return &NativeV2RouterWidgetFeesWithdrawnIterator{contract: _NativeV2Router.contract, event: "WidgetFeesWithdrawn", logs: logs, sub: sub}, nil
}

// WatchWidgetFeesWithdrawn is a free log subscription operation binding the contract event 0x3f868e6a0c049500ae95d9a479af9e0553e48d1d587d814489a0361c936900cc.
//
// Solidity: event WidgetFeesWithdrawn(address indexed recipient, address token, uint256 amount)
func (_NativeV2Router *NativeV2RouterFilterer) WatchWidgetFeesWithdrawn(opts *bind.WatchOpts, sink chan<- *NativeV2RouterWidgetFeesWithdrawn, recipient []common.Address) (event.Subscription, error) {

	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _NativeV2Router.contract.WatchLogs(opts, "WidgetFeesWithdrawn", recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NativeV2RouterWidgetFeesWithdrawn)
				if err := _NativeV2Router.contract.UnpackLog(event, "WidgetFeesWithdrawn", log); err != nil {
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

// ParseWidgetFeesWithdrawn is a log parse operation binding the contract event 0x3f868e6a0c049500ae95d9a479af9e0553e48d1d587d814489a0361c936900cc.
//
// Solidity: event WidgetFeesWithdrawn(address indexed recipient, address token, uint256 amount)
func (_NativeV2Router *NativeV2RouterFilterer) ParseWidgetFeesWithdrawn(log types.Log) (*NativeV2RouterWidgetFeesWithdrawn, error) {
	event := new(NativeV2RouterWidgetFeesWithdrawn)
	if err := _NativeV2Router.contract.UnpackLog(event, "WidgetFeesWithdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
